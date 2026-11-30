import AVFoundation
import Foundation

enum PeaceAPIError: LocalizedError, Equatable {
    case invalidURL
    case unauthorized
    case serverError(String)
    case transportError(String)
    case decodingError

    var errorDescription: String? {
        switch self {
        case .invalidURL:
            return "Invalid PeaceClaude daemon URL."
        case .unauthorized:
            return "Device token expired or revoked. Please re-pair."
        case .serverError(let msg):
            return msg
        case .transportError(let msg):
            return msg
        case .decodingError:
            return "Unexpected response format from daemon."
        }
    }
}

final class PeaceAPIClient: Sendable {
    private let session: URLSession
    private let streamSession: URLSession

    init(timeout: TimeInterval = 12) {
        let config = URLSessionConfiguration.ephemeral
        config.timeoutIntervalForRequest = timeout
        config.timeoutIntervalForResource = timeout + 8
        config.waitsForConnectivity = false
        self.session = URLSession(configuration: config)

        let sConfig = URLSessionConfiguration.ephemeral
        sConfig.timeoutIntervalForRequest = 300
        sConfig.timeoutIntervalForResource = 3600
        sConfig.waitsForConnectivity = false
        self.streamSession = URLSession(configuration: sConfig)
    }

    func redeem(serverURL: String, code: String, deviceName: String) async throws -> PairingRecord {
        guard let norm = PairingQRParser.normalizeBaseURL(serverURL),
              let url = URL(string: norm + "/mobile/api/redeem") else {
            throw PeaceAPIError.invalidURL
        }
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.timeoutInterval = 12
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try JSONEncoder().encode(
            RedeemRequest(code: code, deviceName: deviceName, os: "iOS")
        )

        let (data, http) = try await perform(request)
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
        guard let decoded = try? JSONDecoder().decode(RedeemResponse.self, from: data),
              decoded.ok, let token = decoded.token, !token.isEmpty else {
            throw PeaceAPIError.serverError(
                (try? JSONDecoder().decode(RedeemResponse.self, from: data).error)
                    ?? "Pairing failed"
            )
        }
        return PairingRecord(
            baseURL: norm,
            bearerToken: token,
            deviceID: decoded.device?.id ?? UUID().uuidString,
            deviceName: decoded.device?.name ?? deviceName,
            pairedAt: Date()
        )
    }

    func fetchState(record: PairingRecord, forceProbe: Bool = false) async throws -> PeaceState {
        let suffix = forceProbe ? "/mobile/api/state?refresh=1" : "/mobile/api/state"
        guard let url = URL(string: record.baseURL + suffix) else {
            throw PeaceAPIError.invalidURL
        }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        request.timeoutInterval = forceProbe ? 18 : 12
        request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")

        let (data, http) = try await perform(request)
        if http.statusCode == 401 || http.statusCode == 403 {
            throw PeaceAPIError.unauthorized
        }
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
        guard let state = try? JSONDecoder().decode(PeaceState.self, from: data) else {
            throw PeaceAPIError.decodingError
        }
        return state
    }

    /// Fetches workstation static upstream credentials + scoped Fail-Closed PAC into iOS Keychain.
    /// Note: distinguishes 401 (revoked pairing token -> `.unauthorized`) from 403 (`allow_mobile_proxy_sync = false`).
    func fetchEgressProfile(record: PairingRecord) async throws -> MobileEgressProfile {
        guard let url = URL(string: record.baseURL + "/mobile/api/egress-profile") else {
            throw PeaceAPIError.invalidURL
        }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        request.timeoutInterval = 12
        request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")

        let (data, http) = try await perform(request)
        if http.statusCode == 401 {
            throw PeaceAPIError.unauthorized
        }
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
        guard let profile = try? JSONDecoder().decode(MobileEgressProfile.self, from: data) else {
            throw PeaceAPIError.decodingError
        }
        return profile
    }

    /// Opens a real-time SSE stream (`/mobile/api/events`) for out-of-band security alerts and approvals.
    func streamEvents(record: PairingRecord) -> AsyncStream<GuardEvent> {
        AsyncStream { continuation in
            let task = Task {
                guard let url = URL(string: record.baseURL + "/mobile/api/events") else {
                    continuation.finish()
                    return
                }
                var request = URLRequest(url: url)
                request.httpMethod = "GET"
                request.timeoutInterval = 3600
                request.setValue("text/event-stream", forHTTPHeaderField: "Accept")
                request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")

                do {
                    let (bytes, response) = try await session.bytes(for: request)
                    guard let http = response as? HTTPURLResponse, (200...299).contains(http.statusCode) else {
                        continuation.finish()
                        return
                    }
                    var dataLines: [String] = []
                    for try await line in bytes.lines {
                        if Task.isCancelled { break }
                        if line.hasPrefix(":") { continue }
                        if line.isEmpty {
                            if !dataLines.isEmpty {
                                let raw = dataLines.joined(separator: "\n")
                                dataLines.removeAll(keepingCapacity: true)
                                if let jsonData = raw.data(using: .utf8),
                                   let ev = try? JSONDecoder().decode(GuardEvent.self, from: jsonData) {
                                    continuation.yield(ev)
                                }
                            }
                            continue
                        }
                        if line.hasPrefix("data:") {
                            let val = String(line.dropFirst(5)).trimmingCharacters(in: .whitespaces)
                            dataLines.append(val)
                        }
                    }
                } catch {
                    // Caller restarts SSE stream on reconnect.
                }
                continuation.finish()
            }
            continuation.onTermination = { @Sendable _ in
                task.cancel()
            }
        }
    }

    /// Posts a control action and immediately refreshes full `/mobile/api/state`
    /// because Go `handleMobileAction` returns concise confirmation payloads (`{"ok":true,...}`).
    func performAction(record: PairingRecord, payload: ActionRequest) async throws -> PeaceState {
        guard let url = URL(string: record.baseURL + "/mobile/api/action") else {
            throw PeaceAPIError.invalidURL
        }
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        let longAction = payload.action == "check_gate" || payload.action == "unlock_gate" || payload.action == "launch_desktop" || payload.action == "approve_request"
        request.timeoutInterval = longAction ? 18 : 12
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")
        request.httpBody = try JSONEncoder().encode(payload)

        let (data, http) = try await perform(request)
        if http.statusCode == 401 || http.statusCode == 403 {
            throw PeaceAPIError.unauthorized
        }
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
        return try await fetchState(record: record, forceProbe: false)
    }

    private func perform(_ request: URLRequest) async throws -> (Data, HTTPURLResponse) {
        do {
            let (data, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse else {
                throw PeaceAPIError.transportError("Non-HTTP response")
            }
            return (data, http)
        } catch let err as PeaceAPIError {
            throw err
        } catch is CancellationError {
            throw CancellationError()
        } catch let urlErr as URLError where urlErr.code == .cancelled {
            throw urlErr
        } catch {
            let nsErr = error as NSError
            if nsErr.domain == NSURLErrorDomain && nsErr.code == NSURLErrorCancelled {
                throw CancellationError()
            }
            throw PeaceAPIError.transportError(error.localizedDescription)
        }
    }

    private func parseServerError(data: Data, statusCode: Int) -> PeaceAPIError {
        if let msg = try? JSONDecoder().decode(APIErrorPayload.self, from: data).error,
           !msg.isEmpty {
            return .serverError(msg)
        }
        return .serverError("Daemon returned HTTP \(statusCode)")
    }

    // MARK: - Remote Claude Sessions & Streaming Chat

    func fetchChatOptions(record: PairingRecord, profile: String? = nil) async throws -> ChatOptionsResponse {
        var comps = URLComponents(string: record.baseURL + "/mobile/api/chat/options")
        if let p = profile, !p.isEmpty {
            comps?.queryItems = [URLQueryItem(name: "profile", value: p)]
        }
        guard let url = comps?.url else { throw PeaceAPIError.invalidURL }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        request.timeoutInterval = 12
        request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")

        let (data, http) = try await perform(request)
        if http.statusCode == 401 || http.statusCode == 403 {
            throw PeaceAPIError.unauthorized
        }
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
        guard let decoded = try? JSONDecoder().decode(ChatOptionsResponse.self, from: data) else {
            throw PeaceAPIError.decodingError
        }
        return decoded
    }

    func fetchChatSessions(
        record: PairingRecord,
        profile: String? = nil,
        query: String = "",
        cwd: String = "",
        limit: Int = 50
    ) async throws -> ChatSessionsResponse {
        var comps = URLComponents(string: record.baseURL + "/mobile/api/chat/sessions")
        var items = [URLQueryItem(name: "limit", value: "\(limit)")]
        if let p = profile, !p.isEmpty { items.append(URLQueryItem(name: "profile", value: p)) }
        if !query.isEmpty { items.append(URLQueryItem(name: "q", value: query)) }
        if !cwd.isEmpty { items.append(URLQueryItem(name: "cwd", value: cwd)) }
        comps?.queryItems = items
        guard let url = comps?.url else { throw PeaceAPIError.invalidURL }

        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        request.timeoutInterval = 14
        request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")

        let (data, http) = try await perform(request)
        if http.statusCode == 401 || http.statusCode == 403 {
            throw PeaceAPIError.unauthorized
        }
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
        guard let decoded = try? JSONDecoder().decode(ChatSessionsResponse.self, from: data) else {
            throw PeaceAPIError.decodingError
        }
        return decoded
    }

    func fetchChatSessionDetail(
        record: PairingRecord,
        sessionID: String,
        profile: String? = nil,
        maxMessages: Int = 120
    ) async throws -> ChatSessionDetail {
        var comps = URLComponents(string: record.baseURL + "/mobile/api/chat/sessions/detail")
        var items = [
            URLQueryItem(name: "id", value: sessionID),
            URLQueryItem(name: "max_messages", value: "\(maxMessages)")
        ]
        if let p = profile, !p.isEmpty { items.append(URLQueryItem(name: "profile", value: p)) }
        comps?.queryItems = items
        guard let url = comps?.url else { throw PeaceAPIError.invalidURL }

        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        request.timeoutInterval = 18
        request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")

        let (data, http) = try await perform(request)
        if http.statusCode == 401 || http.statusCode == 403 {
            throw PeaceAPIError.unauthorized
        }
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
        guard let decoded = try? JSONDecoder().decode(ChatSessionDetailResponse.self, from: data) else {
            throw PeaceAPIError.decodingError
        }
        return decoded.detail
    }

    func streamChatSend(record: PairingRecord, payload: ChatSendRequest) -> AsyncThrowingStream<ChatStreamEvent, Error> {
        AsyncThrowingStream { continuation in
            let task = Task {
                guard let url = URL(string: record.baseURL + "/mobile/api/chat/send") else {
                    continuation.finish(throwing: PeaceAPIError.invalidURL)
                    return
                }
                var request = URLRequest(url: url)
                request.httpMethod = "POST"
                request.timeoutInterval = 1800
                request.setValue("application/json", forHTTPHeaderField: "Content-Type")
                request.setValue("text/event-stream", forHTTPHeaderField: "Accept")
                request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")
                do {
                    request.httpBody = try JSONEncoder().encode(payload)
                    let (bytes, response) = try await streamSession.bytes(for: request)
                    guard let http = response as? HTTPURLResponse else {
                        continuation.finish(throwing: PeaceAPIError.transportError("Non-HTTP response"))
                        return
                    }
                    if !(200...299).contains(http.statusCode) {
                        var errBytes = Data()
                        for try await b in bytes {
                            errBytes.append(b)
                            if errBytes.count >= 16_384 { break }
                        }
                        if http.statusCode == 401 {
                            continuation.finish(throwing: PeaceAPIError.unauthorized)
                        } else {
                            continuation.finish(throwing: parseServerError(data: errBytes, statusCode: http.statusCode))
                        }
                        return
                    }

                    var dataLines: [String] = []
                    for try await line in bytes.lines {
                        if Task.isCancelled { break }
                        if line.hasPrefix(":") { continue }
                        if line.isEmpty {
                            if !dataLines.isEmpty {
                                let raw = dataLines.joined(separator: "\n")
                                dataLines.removeAll(keepingCapacity: true)
                                if let jsonData = raw.data(using: .utf8),
                                   let ev = try? JSONDecoder().decode(ChatStreamEvent.self, from: jsonData) {
                                    continuation.yield(ev)
                                }
                            }
                            continue
                        }
                        if line.hasPrefix("data:") {
                            let val = String(line.dropFirst(5)).trimmingCharacters(in: .whitespaces)
                            dataLines.append(val)
                        }
                    }
                    if !dataLines.isEmpty {
                        let raw = dataLines.joined(separator: "\n")
                        if let jsonData = raw.data(using: .utf8),
                           let ev = try? JSONDecoder().decode(ChatStreamEvent.self, from: jsonData) {
                            continuation.yield(ev)
                        }
                    }
                    continuation.finish()
                } catch is CancellationError {
                    continuation.finish()
                } catch {
                    continuation.finish(throwing: PeaceAPIError.transportError(error.localizedDescription))
                }
            }
            continuation.onTermination = { @Sendable _ in
                task.cancel()
            }
        }
    }

    func cancelChatRun(record: PairingRecord, runID: String) async throws {
        guard let url = URL(string: record.baseURL + "/mobile/api/chat/runs/cancel") else {
            throw PeaceAPIError.invalidURL
        }
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.timeoutInterval = 8
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")
        request.httpBody = try JSONEncoder().encode(["run_id": runID])

        let (data, http) = try await perform(request)
        if http.statusCode == 401 {
            throw PeaceAPIError.unauthorized
        }
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
    }

    func fetchChatMediaData(record: PairingRecord, localPath: String) async throws -> Data {
        var comps = URLComponents(string: record.baseURL + "/mobile/api/chat/media")
        comps?.queryItems = [URLQueryItem(name: "path", value: localPath)]
        guard let url = comps?.url else { throw PeaceAPIError.invalidURL }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        request.timeoutInterval = 25
        request.setValue("Bearer \(record.bearerToken)", forHTTPHeaderField: "Authorization")
        let (data, http) = try await perform(request)
        if http.statusCode == 401 {
            throw PeaceAPIError.unauthorized
        }
        if !(200...299).contains(http.statusCode) {
            throw parseServerError(data: data, statusCode: http.statusCode)
        }
        return data
    }

    static func makeAuthedMediaURLAsset(record: PairingRecord, localPath: String) -> AVURLAsset? {
        var comps = URLComponents(string: record.baseURL + "/mobile/api/chat/media")
        comps?.queryItems = [URLQueryItem(name: "path", value: localPath)]
        guard let url = comps?.url else { return nil }
        return AVURLAsset(
            url: url,
            options: [
                "AVURLAssetHTTPHeaderFieldsKey": [
                    "Authorization": "Bearer \(record.bearerToken)"
                ]
            ]
        )
    }
}
