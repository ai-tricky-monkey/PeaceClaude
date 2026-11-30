import AVFoundation
import Foundation
import SwiftUI

@MainActor
final class ChatStore: ObservableObject {
    @Published private(set) var options: ChatOptionsResponse?
    @Published private(set) var sessions: [ChatSessionSummary] = []
    @Published private(set) var workspaces: [ChatWorkspaceOption] = []
    @Published var activeDetail: ChatSessionDetail?

    @Published var searchQuery: String = ""
    @Published var selectedWorkspaceFilter: String = ""
    @Published var selectedModel: String = "default"
    @Published var selectedEffort: ChatEffortLevel = .high
    @Published var selectedPermissionMode: ChatPermissionMode = .plan

    @Published private(set) var isLoadingList: Bool = false
    @Published private(set) var isLoadingDetail: Bool = false
    @Published private(set) var isStreaming: Bool = false
    @Published private(set) var activeRunID: String = ""
    @Published var errorMessage: String?

    @Published var showBypassWarningAlert: Bool = false
    private var pendingBypassTargetMode: ChatPermissionMode?

    private let apiClient = PeaceAPIClient()
    private var streamTask: Task<Void, Never>?
    private var lastLoadedKey: String = ""
    private var demoCustomSessions: [String: ChatSessionDetail] = [:]

    func requestPermissionModeChange(_ next: ChatPermissionMode) {
        if next.isDangerous && selectedPermissionMode != .bypassPermissions {
            pendingBypassTargetMode = next
            showBypassWarningAlert = true
            return
        }
        selectedPermissionMode = next
    }

    func confirmBypassPermission() {
        selectedPermissionMode = pendingBypassTargetMode ?? .bypassPermissions
        pendingBypassTargetMode = nil
    }

    func cancelBypassPermission() {
        pendingBypassTargetMode = nil
    }

    func resetForDisconnect() {
        streamTask?.cancel()
        streamTask = nil
        isStreaming = false
        activeRunID = ""
        options = nil
        sessions = []
        workspaces = []
        activeDetail = nil
        demoCustomSessions = [:]
        lastLoadedKey = ""
        errorMessage = nil
    }

    func loadAll(mode: ConnectionMode, force: Bool = false) async {
        let modeKey: String
        switch mode {
        case .onboarding:
            resetForDisconnect()
            return
        case .demo:
            modeKey = "demo"
        case .connected(let rec):
            modeKey = rec.baseURL + "|" + rec.deviceID
        }
        if !force && lastLoadedKey == modeKey && !sessions.isEmpty {
            return
        }
        lastLoadedKey = modeKey
        isLoadingList = true
        defer { isLoadingList = false }

        if mode.isDemo {
            let opt = DemoStateEngine.demoChatOptions()
            self.options = opt
            var list = DemoStateEngine.demoChatSessions()
            for d in demoCustomSessions.values {
                list.removeAll { $0.id == d.summary.id }
                list.insert(d.summary, at: 0)
            }
            self.workspaces = opt.workspaces
            self.sessions = applyDemoFilters(list)
            self.errorMessage = nil
            return
        }

        guard let rec = mode.record else { return }
        do {
            async let optTask = apiClient.fetchChatOptions(record: rec)
            async let sessTask = apiClient.fetchChatSessions(
                record: rec,
                query: searchQuery,
                cwd: selectedWorkspaceFilter,
                limit: 50
            )
            let (opt, sessResp) = try await (optTask, sessTask)
            self.options = opt
            self.sessions = sessResp.sessions
            self.workspaces = sessResp.workspaces.isEmpty ? opt.workspaces : sessResp.workspaces
            self.errorMessage = nil
        } catch {
            self.errorMessage = error.localizedDescription
        }
    }

    func refreshSessions(mode: ConnectionMode) async {
        if mode.isDemo {
            var list = DemoStateEngine.demoChatSessions()
            for d in demoCustomSessions.values {
                list.removeAll { $0.id == d.summary.id }
                list.insert(d.summary, at: 0)
            }
            sessions = applyDemoFilters(list)
            return
        }
        guard let rec = mode.record else { return }
        isLoadingList = true
        defer { isLoadingList = false }
        do {
            let resp = try await apiClient.fetchChatSessions(
                record: rec,
                query: searchQuery,
                cwd: selectedWorkspaceFilter,
                limit: 50
            )
            self.sessions = resp.sessions
            if !resp.workspaces.isEmpty {
                self.workspaces = resp.workspaces
            }
            self.errorMessage = nil
        } catch {
            self.errorMessage = error.localizedDescription
        }
    }

    func openSession(mode: ConnectionMode, summary: ChatSessionSummary) async {
        errorMessage = nil
        isLoadingDetail = true
        defer { isLoadingDetail = false }

        if mode.isDemo {
            let detail = demoCustomSessions[summary.id] ?? DemoStateEngine.demoChatDetail(sessionID: summary.id)
            self.activeDetail = detail
            syncDefaultsFromSummary(detail.summary)
            return
        }

        guard let rec = mode.record else { return }
        do {
            let detail = try await apiClient.fetchChatSessionDetail(
                record: rec,
                sessionID: summary.id,
                profile: summary.profile
            )
            self.activeDetail = detail
            syncDefaultsFromSummary(detail.summary)
        } catch {
            self.errorMessage = error.localizedDescription
        }
    }

    func prepareDraftNewSession(cwd: String, model: String, effort: ChatEffortLevel, permission: ChatPermissionMode) {
        let nowISO = ISO8601DateFormatter().string(from: Date())
        let cleanCWD = cwd.trimmingCharacters(in: .whitespacesAndNewlines)
        let projectName = (cleanCWD as NSString).lastPathComponent
        self.selectedModel = model
        self.selectedEffort = effort
        self.selectedPermissionMode = permission
        self.activeDetail = ChatSessionDetail(
            summary: ChatSessionSummary(
                id: "",
                title: "新建 Claude 对话",
                preview: "",
                cwd: cleanCWD,
                projectName: projectName.isEmpty ? "mobile-chat" : projectName,
                gitBranch: nil,
                model: model == "default" ? nil : model,
                effort: effort.rawValue,
                messageCount: 0,
                updatedAt: nowISO,
                createdAt: nowISO,
                running: false,
                profile: options?.activeProfile ?? "default"
            ),
            messages: [],
            truncated: false
        )
    }

    func sendPrompt(
        mode: ConnectionMode,
        prompt: String,
        explicitCWD: String? = nil,
        explicitSessionID: String? = nil,
        onSessionCreated: ((ChatSessionDetail) -> Void)? = nil
    ) {
        let cleanPrompt = prompt.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !cleanPrompt.isEmpty else { return }
        guard !isStreaming else { return }

        errorMessage = nil
        let targetSID = explicitSessionID ?? activeDetail?.summary.id
        let cleanSID = (targetSID?.isEmpty == false) ? targetSID : nil
        let targetCWD = (explicitCWD?.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty == false)
            ? explicitCWD!.trimmingCharacters(in: .whitespacesAndNewlines)
            : (activeDetail?.summary.cwd ?? options?.defaultCWD ?? "")

        if activeDetail == nil {
            prepareDraftNewSession(cwd: targetCWD, model: selectedModel, effort: selectedEffort, permission: selectedPermissionMode)
        }

        let nowISO = ISO8601DateFormatter().string(from: Date())
        let userMsg = ChatMessage(
            id: "user-" + UUID().uuidString,
            role: "user",
            timestamp: nowISO,
            model: nil,
            effort: selectedEffort.rawValue,
            blocks: [ChatContentBlock(type: "text", text: cleanPrompt)],
            attachments: nil
        )
        let assistantMsgID = "assistant-stream-" + UUID().uuidString
        let assistantPlaceholder = ChatMessage(
            id: assistantMsgID,
            role: "assistant",
            timestamp: nowISO,
            model: selectedModel == "default" ? nil : selectedModel,
            effort: selectedEffort.rawValue,
            blocks: [],
            attachments: nil
        )

        var nextDetail = activeDetail!
        if nextDetail.summary.title == "新建 Claude 对话" || nextDetail.summary.title.isEmpty {
            nextDetail.summary.title = String(cleanPrompt.prefix(48))
        }
        nextDetail.summary.running = true
        nextDetail.messages.append(userMsg)
        nextDetail.messages.append(assistantPlaceholder)
        activeDetail = nextDetail
        if let onSessionCreated {
            onSessionCreated(nextDetail)
        }

        isStreaming = true
        activeRunID = ""

        let capturedModel = selectedModel
        let capturedEffort = selectedEffort.rawValue
        let capturedPerm = selectedPermissionMode.rawValue
        let capturedProfile = nextDetail.summary.profile.isEmpty ? options?.activeProfile : nextDetail.summary.profile

        streamTask?.cancel()
        streamTask = Task {
            let stream: AsyncThrowingStream<ChatStreamEvent, Error>
            if mode.isDemo {
                stream = DemoStateEngine.demoStreamReply(
                    sessionID: cleanSID,
                    cwd: targetCWD.isEmpty ? "/Users/studio/.peaceclaude/mobile-chat" : targetCWD,
                    prompt: cleanPrompt,
                    model: capturedModel,
                    effort: capturedEffort,
                    permissionMode: capturedPerm
                )
            } else if let rec = mode.record {
                let req = ChatSendRequest(
                    sessionID: cleanSID,
                    cwd: targetCWD.isEmpty ? nil : targetCWD,
                    prompt: cleanPrompt,
                    model: capturedModel,
                    effort: capturedEffort,
                    permissionMode: capturedPerm,
                    profile: capturedProfile
                )
                stream = apiClient.streamChatSend(record: rec, payload: req)
            } else {
                isStreaming = false
                return
            }

            do {
                for try await ev in stream {
                    if Task.isCancelled { break }
                    applyStreamEvent(ev, assistantMessageID: assistantMsgID)
                }
            } catch {
                errorMessage = error.localizedDescription
                appendErrorToAssistant(messageID: assistantMsgID, errText: error.localizedDescription)
            }

            isStreaming = false
            activeRunID = ""
            if var cur = activeDetail {
                cur.summary.running = false
                cur.summary.messageCount = cur.messages.count
                activeDetail = cur
                if mode.isDemo && !cur.summary.id.isEmpty {
                    demoCustomSessions[cur.summary.id] = cur
                }
            }
            await refreshSessions(mode: mode)
            if !mode.isDemo, let rec = mode.record, let finalSID = activeDetail?.summary.id, !finalSID.isEmpty {
                if let synced = try? await apiClient.fetchChatSessionDetail(record: rec, sessionID: finalSID, profile: capturedProfile) {
                    activeDetail = synced
                }
            }
        }
    }

    func cancelStreaming(mode: ConnectionMode) async {
        let rid = activeRunID
        streamTask?.cancel()
        streamTask = nil
        isStreaming = false
        activeRunID = ""
        if var cur = activeDetail {
            cur.summary.running = false
            activeDetail = cur
        }
        if !mode.isDemo, let rec = mode.record, !rid.isEmpty {
            try? await apiClient.cancelChatRun(record: rec, runID: rid)
        }
    }

    func fetchAuthenticatedMediaData(mode: ConnectionMode, localPath: String) async throws -> Data {
        guard let rec = mode.record else {
            throw PeaceAPIError.unauthorized
        }
        return try await apiClient.fetchChatMediaData(record: rec, localPath: localPath)
    }

    func makeAuthenticatedVideoAsset(mode: ConnectionMode, localPath: String) -> AVURLAsset? {
        guard let rec = mode.record else { return nil }
        return PeaceAPIClient.makeAuthedMediaURLAsset(record: rec, localPath: localPath)
    }

    // MARK: - Helpers

    private func syncDefaultsFromSummary(_ sum: ChatSessionSummary) {
        if let ef = sum.effort, let parsed = ChatEffortLevel(rawValue: ef) {
            selectedEffort = parsed
        }
        if let m = sum.model?.lowercased() {
            if m.contains("opus") { selectedModel = "opus" }
            else if m.contains("sonnet") { selectedModel = "sonnet" }
            else if m.contains("haiku") { selectedModel = "haiku" }
        }
    }

    private func applyDemoFilters(_ list: [ChatSessionSummary]) -> [ChatSessionSummary] {
        let q = searchQuery.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        let cwd = selectedWorkspaceFilter.trimmingCharacters(in: .whitespacesAndNewlines)
        return list.filter { s in
            if !cwd.isEmpty && s.cwd != cwd { return false }
            if !q.isEmpty {
                let hay = (s.title + "\n" + s.preview + "\n" + s.projectName + "\n" + s.cwd).lowercased()
                if !hay.contains(q) { return false }
            }
            return true
        }
    }

    private func applyStreamEvent(_ ev: ChatStreamEvent, assistantMessageID: String) {
        guard var detail = activeDetail else { return }
        if !ev.runID.isEmpty {
            activeRunID = ev.runID
        }
        if let sid = ev.sessionID, !sid.isEmpty {
            if detail.summary.id != sid {
                detail.summary = ChatSessionSummary(
                    id: sid,
                    title: detail.summary.title,
                    preview: detail.summary.preview,
                    cwd: ev.cwd ?? detail.summary.cwd,
                    projectName: detail.summary.projectName,
                    gitBranch: detail.summary.gitBranch,
                    model: ev.model ?? detail.summary.model,
                    effort: ev.effort ?? detail.summary.effort,
                    messageCount: detail.messages.count,
                    updatedAt: ISO8601DateFormatter().string(from: Date()),
                    createdAt: detail.summary.createdAt,
                    running: true,
                    profile: detail.summary.profile
                )
            }
        }

        guard let msgIdx = detail.messages.firstIndex(where: { $0.id == assistantMessageID }) else {
            activeDetail = detail
            return
        }
        var msg = detail.messages[msgIdx]
        if let m = ev.model, !m.isEmpty { msg.model = m }

        switch ev.event {
        case "thinking_delta":
            if let d = ev.delta, !d.isEmpty {
                if let lastIdx = msg.blocks.indices.last, msg.blocks[lastIdx].type == "thinking" {
                    msg.blocks[lastIdx].thinking = (msg.blocks[lastIdx].thinking ?? "") + d
                } else {
                    msg.blocks.append(ChatContentBlock(type: "thinking", thinking: d))
                }
            }
        case "text_delta":
            if let d = ev.delta, !d.isEmpty {
                if let lastIdx = msg.blocks.indices.last, msg.blocks[lastIdx].type == "text" {
                    msg.blocks[lastIdx].text = (msg.blocks[lastIdx].text ?? "") + d
                } else {
                    msg.blocks.append(ChatContentBlock(type: "text", text: d))
                }
                detail.summary.preview = String((msg.blocks.last?.text ?? d).prefix(120))
            }
        case "tool_start":
            let tid = ev.toolID ?? UUID().uuidString
            if let existingIdx = msg.blocks.firstIndex(where: { $0.type == "tool_use" && $0.toolID == tid }) {
                if let name = ev.toolName, !name.isEmpty { msg.blocks[existingIdx].toolName = name }
                if let inp = ev.toolInput, !inp.isEmpty { msg.blocks[existingIdx].toolInput = inp }
            } else {
                msg.blocks.append(ChatContentBlock(
                    type: "tool_use",
                    toolID: tid,
                    toolName: ev.toolName ?? "Tool",
                    toolInput: ev.toolInput
                ))
            }
        case "tool_delta":
            if let d = ev.delta, !d.isEmpty,
               let toolIdx = msg.blocks.lastIndex(where: { $0.type == "tool_use" }) {
                msg.blocks[toolIdx].toolInput = (msg.blocks[toolIdx].toolInput ?? "") + d
            }
        case "tool_result":
            msg.blocks.append(ChatContentBlock(
                type: "tool_result",
                toolUseID: ev.toolID,
                content: ev.content ?? "",
                isError: ev.isError ?? false
            ))
        case "attachments":
            if let atts = ev.attachments, !atts.isEmpty {
                var merged = msg.attachments ?? []
                for a in atts where !merged.contains(a) {
                    merged.append(a)
                }
                msg.attachments = merged
            }
        case "error":
            if let errTxt = ev.error, !errTxt.isEmpty {
                errorMessage = errTxt
                msg.blocks.append(ChatContentBlock(type: "text", text: "\n\n**执行提示**：\(errTxt)"))
            }
        case "done":
            detail.summary.running = false
            if ev.status == "cancelled" {
                msg.blocks.append(ChatContentBlock(type: "text", text: "\n\n_（已手动停止生成）_"))
            }
        default:
            break
        }

        detail.messages[msgIdx] = msg
        activeDetail = detail
    }

    private func appendErrorToAssistant(messageID: String, errText: String) {
        guard var detail = activeDetail,
              let idx = detail.messages.firstIndex(where: { $0.id == messageID }) else { return }
        detail.messages[idx].blocks.append(ChatContentBlock(type: "text", text: "**请求失败**：\(errText)"))
        activeDetail = detail
    }
}
