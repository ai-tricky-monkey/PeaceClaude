import Foundation
import Network
import NetworkExtension

/// iOS On-Demand scoped proxy tunnel provider.
/// Only AI provider domains (and optionally OAuth auth domains) route via the workstation's
/// static residential egress; WeChat, Feishu/Lark, iCloud, and general apps remain DIRECT.
final class PacketTunnelProvider: NEPacketTunnelProvider {
    private var bridge: LoopbackConnectSocks5Bridge?
    private let stateQueue = DispatchQueue(label: "com.peaceclaude.switch.tunnel.state")

    override func startTunnel(options: [String: NSObject]?, completionHandler: @escaping (Error?) -> Void) {
        guard let profile = SharedEgressKeychain.load() else {
            completionHandler(NSError(
                domain: "com.peaceclaude.switch.tunnel",
                code: 1001,
                userInfo: [NSLocalizedDescriptionKey: "未找到钥匙串中的桌面端静态出口配置，请先在「手机护盾」同步。"]
            ))
            return
        }

        let failClosedLock = profile.pacScript.contains("PROXY 127.0.0.1:9") ||
            !profile.upstream.directReachable ||
            profile.upstream.host.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ||
            profile.upstream.port <= 0

        let upstreamMode = profile.upstream.mode.lowercased()
        let needsSocksBridge = (upstreamMode == "direct-socks5" || upstreamMode == "socks5") &&
            profile.upstream.directReachable

        var bridgePort: UInt16 = 0
        if needsSocksBridge {
            let newBridge = LoopbackConnectSocks5Bridge(
                upstreamHost: profile.upstream.host,
                upstreamPort: UInt16(max(1, min(65535, profile.upstream.port))),
                username: profile.upstream.username,
                password: profile.upstream.password,
                failClosedLocked: failClosedLock
            )
            do {
                bridgePort = try newBridge.start()
                stateQueue.sync {
                    self.bridge = newBridge
                }
            } catch {
                completionHandler(error)
                return
            }
        }

        let settings = buildNetworkSettings(
            profile: profile,
            bridgePort: bridgePort,
            usesSocksBridge: needsSocksBridge,
            failClosedLock: failClosedLock
        )
        setTunnelNetworkSettings(settings) { [weak self] err in
            if err != nil {
                self?.stopBridge()
            }
            completionHandler(err)
        }
    }

    override func stopTunnel(with reason: NEProviderStopReason, completionHandler: @escaping () -> Void) {
        stopBridge()
        completionHandler()
    }

    override func handleAppMessage(_ messageData: Data, completionHandler: ((Data?) -> Void)?) {
        let cmd = String(data: messageData, encoding: .utf8) ?? ""
        if cmd == "reload" {
            guard let profile = SharedEgressKeychain.load() else {
                completionHandler?(Data("no_profile".utf8))
                return
            }
            let failClosedLock = profile.pacScript.contains("PROXY 127.0.0.1:9") || !profile.upstream.directReachable
            let mode = profile.upstream.mode.lowercased()
            let usesSocksBridge = (mode == "direct-socks5" || mode == "socks5") && profile.upstream.directReachable
            stopBridge()
            var port: UInt16 = 0
            if usesSocksBridge {
                let b = LoopbackConnectSocks5Bridge(
                    upstreamHost: profile.upstream.host,
                    upstreamPort: UInt16(max(1, min(65535, profile.upstream.port))),
                    username: profile.upstream.username,
                    password: profile.upstream.password,
                    failClosedLocked: failClosedLock
                )
                if let p = try? b.start() {
                    port = p
                    stateQueue.sync { self.bridge = b }
                }
            }
            let settings = buildNetworkSettings(
                profile: profile,
                bridgePort: port,
                usesSocksBridge: usesSocksBridge,
                failClosedLock: failClosedLock
            )
            setTunnelNetworkSettings(settings) { err in
                completionHandler?(Data((err == nil ? "reloaded" : "error").utf8))
            }
            return
        }
        let activePort: UInt16 = stateQueue.sync { bridge?.listeningPort ?? 0 }
        completionHandler?(Data("ok:\(activePort)".utf8))
    }

    private func stopBridge() {
        let current: LoopbackConnectSocks5Bridge? = stateQueue.sync {
            let b = self.bridge
            self.bridge = nil
            return b
        }
        current?.stop()
    }

    private func buildNetworkSettings(
        profile: MobileEgressProfile,
        bridgePort: UInt16,
        usesSocksBridge: Bool,
        failClosedLock: Bool
    ) -> NEPacketTunnelNetworkSettings {
        let tunnelRemote = profile.expectedIP.isEmpty ? "198.18.0.1" : profile.expectedIP
        let settings = NEPacketTunnelNetworkSettings(tunnelRemoteAddress: tunnelRemote)
        settings.mtu = 1400

        // Scoped virtual interface without default gateway claim so non-AI apps stay DIRECT.
        let ipv4 = NEIPv4Settings(addresses: ["198.18.0.2"], subnetMasks: ["255.255.255.0"])
        ipv4.includedRoutes = []
        ipv4.excludedRoutes = [NEIPv4Route.default()]
        settings.ipv4Settings = ipv4

        let proxy = NEProxySettings()
        proxy.excludeSimpleHostnames = true

        var match = profile.protectedDomains
        for telemetryDomain in [
            "o1158394.ingest.us.sentry.io",
            "o1158394.ingest.sentry.io",
            "o298668.ingest.sentry.io",
            "statsig.anthropic.com"
        ] where !match.contains(telemetryDomain) {
            match.append(telemetryDomain)
        }
        proxy.matchDomains = match

        let mode = profile.upstream.mode.lowercased()
        if failClosedLock && !usesSocksBridge {
            // Blackhole proxy server on loopback discard port 9 -> zero fallback to DIRECT.
            let discard = NEProxyServer(address: "127.0.0.1", port: 9)
            proxy.httpServer = discard
            proxy.httpsServer = discard
            proxy.httpEnabled = true
            proxy.httpsEnabled = true
            proxy.autoProxyConfigurationEnabled = false
        } else if usesSocksBridge, bridgePort > 0 {
            let localServer = NEProxyServer(address: "127.0.0.1", port: Int(bridgePort))
            proxy.httpServer = localServer
            proxy.httpsServer = localServer
            proxy.httpEnabled = true
            proxy.httpsEnabled = true
            proxy.autoProxyConfigurationEnabled = false
        } else if mode == "direct-http" || mode == "http", profile.upstream.directReachable {
            let srv = NEProxyServer(address: profile.upstream.host, port: profile.upstream.port)
            if !profile.upstream.username.isEmpty || !profile.upstream.password.isEmpty {
                srv.authenticationRequired = true
                srv.username = profile.upstream.username
                srv.password = profile.upstream.password
            }
            proxy.httpServer = srv
            proxy.httpsServer = srv
            proxy.httpEnabled = true
            proxy.httpsEnabled = true
            if !profile.pacScript.isEmpty {
                proxy.proxyAutoConfigurationJavaScript = profile.pacScript
                proxy.autoProxyConfigurationEnabled = true
            }
        } else if !profile.pacScript.isEmpty {
            proxy.proxyAutoConfigurationJavaScript = profile.pacScript
            proxy.autoProxyConfigurationEnabled = true
        } else {
            let discard = NEProxyServer(address: "127.0.0.1", port: 9)
            proxy.httpServer = discard
            proxy.httpsServer = discard
            proxy.httpEnabled = true
            proxy.httpsEnabled = true
        }

        settings.proxySettings = proxy
        return settings
    }
}

/// Loopback HTTP CONNECT -> Upstream SOCKS5 (RFC 1928 + RFC 1929 auth + ATYP=0x03 remote DNS) bridge.
/// iOS NEProxySettings natively handles authenticated HTTP proxies but cannot supply credentials
/// to PAC `SOCKS5 host:port`, so this zero-dep in-extension bridge fills that exact gap Fail-Closed.
private final class LoopbackConnectSocks5Bridge: @unchecked Sendable {
    let upstreamHost: String
    let upstreamPort: UInt16
    let username: String
    let password: String
    let failClosedLocked: Bool

    private let queue = DispatchQueue(label: "com.peaceclaude.switch.socks5bridge", qos: .userInitiated)
    private var listener: NWListener?
    private(set) var listeningPort: UInt16 = 0

    init(upstreamHost: String, upstreamPort: UInt16, username: String, password: String, failClosedLocked: Bool) {
        self.upstreamHost = upstreamHost
        self.upstreamPort = upstreamPort
        self.username = username
        self.password = password
        self.failClosedLocked = failClosedLocked
    }

    func start() throws -> UInt16 {
        let params = NWParameters.tcp
        params.allowLocalEndpointReuse = true
        params.requiredInterfaceType = .loopback
        let ln = try NWListener(using: params, on: .any)

        let readySem = DispatchSemaphore(value: 0)
        var startErr: Error?
        var assignedPort: UInt16 = 0

        ln.stateUpdateHandler = { state in
            switch state {
            case .ready:
                assignedPort = ln.port?.rawValue ?? 0
                readySem.signal()
            case .failed(let err):
                startErr = err
                readySem.signal()
            case .cancelled:
                readySem.signal()
            default:
                break
            }
        }

        ln.newConnectionHandler = { [weak self] clientConn in
            self?.handleClient(clientConn)
        }

        ln.start(queue: queue)
        _ = readySem.wait(timeout: .now() + 3)

        if let startErr {
            ln.cancel()
            throw startErr
        }
        guard assignedPort > 0 else {
            ln.cancel()
            throw NSError(domain: "com.peaceclaude.switch.socks5bridge", code: 2, userInfo: [
                NSLocalizedDescriptionKey: "无法启动本地回环代理桥端口"
            ])
        }
        self.listener = ln
        self.listeningPort = assignedPort
        return assignedPort
    }

    func stop() {
        queue.async {
            self.listener?.cancel()
            self.listener = nil
            self.listeningPort = 0
        }
    }

    private func handleClient(_ client: NWConnection) {
        client.start(queue: queue)
        readConnectRequest(client: client, accumulated: Data())
    }

    private func readConnectRequest(client: NWConnection, accumulated: Data) {
        client.receive(minimumIncompleteLength: 1, maximumLength: 8192) { [weak self] data, _, isComplete, error in
            guard let self else {
                client.cancel()
                return
            }
            if error != nil {
                client.cancel()
                return
            }
            var buffer = accumulated
            if let data {
                buffer.append(data)
            }
            if let req = Socks5WireCodec.parseHTTPConnectHeader(buffer) {
                if self.failClosedLocked {
                    self.sendErrorAndClose(client, status: "503 Service Unavailable", reason: "PeaceClaude Fail-Closed Lock")
                    return
                }
                let trailing = req.remainderOffset < buffer.count
                    ? buffer.subdata(in: req.remainderOffset..<buffer.count)
                    : Data()
                self.dialUpstreamSocks5(client: client, targetHost: req.host, targetPort: req.port, trailingData: trailing)
                return
            }
            if isComplete || buffer.count > 16384 {
                self.sendErrorAndClose(client, status: "400 Bad Request", reason: "Expected HTTP CONNECT")
                return
            }
            self.readConnectRequest(client: client, accumulated: buffer)
        }
    }

    private func dialUpstreamSocks5(client: NWConnection, targetHost: String, targetPort: UInt16, trailingData: Data) {
        guard let port = NWEndpoint.Port(rawValue: upstreamPort) else {
            sendErrorAndClose(client, status: "502 Bad Gateway", reason: "Invalid upstream port")
            return
        }
        let upstream = NWConnection(host: NWEndpoint.Host(upstreamHost), port: port, using: .tcp)
        var settled = false

        upstream.stateUpdateHandler = { [weak self] state in
            guard let self else { return }
            switch state {
            case .ready:
                guard !settled else { return }
                settled = true
                let hasCreds = !self.username.isEmpty || !self.password.isEmpty
                let greeting = Socks5WireCodec.greeting(supportsUserPass: hasCreds)
                upstream.send(content: greeting, completion: .contentProcessed { sendErr in
                    if sendErr != nil {
                        self.closeBoth(client, upstream)
                        return
                    }
                    self.awaitGreetingReply(client: client, upstream: upstream, targetHost: targetHost, targetPort: targetPort, trailingData: trailingData, acc: Data())
                })
            case .failed, .cancelled:
                if !settled {
                    settled = true
                    self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "Static SOCKS5 unreachable")
                }
            default:
                break
            }
        }
        upstream.start(queue: queue)
    }

    private func awaitGreetingReply(client: NWConnection, upstream: NWConnection, targetHost: String, targetPort: UInt16, trailingData: Data, acc: Data) {
        upstream.receive(minimumIncompleteLength: 2, maximumLength: 256) { [weak self] data, _, isComplete, error in
            guard let self else { return }
            if error != nil {
                self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "SOCKS5 greeting failed")
                upstream.cancel()
                return
            }
            var buf = acc
            if let data { buf.append(data) }
            guard let method = Socks5WireCodec.parseGreetingReply(buf) else {
                if isComplete {
                    self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "SOCKS5 EOF")
                    upstream.cancel()
                } else {
                    self.awaitGreetingReply(client: client, upstream: upstream, targetHost: targetHost, targetPort: targetPort, trailingData: trailingData, acc: buf)
                }
                return
            }
            switch method {
            case Socks5WireCodec.methodNoAuth:
                self.sendSocksConnect(client: client, upstream: upstream, targetHost: targetHost, targetPort: targetPort, trailingData: trailingData)
            case Socks5WireCodec.methodUserPass:
                guard let authPkt = Socks5WireCodec.usernamePasswordAuth(username: self.username, password: self.password) else {
                    self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "Invalid credentials length")
                    upstream.cancel()
                    return
                }
                upstream.send(content: authPkt, completion: .contentProcessed { err in
                    if err != nil {
                        self.closeBoth(client, upstream)
                        return
                    }
                    self.awaitAuthReply(client: client, upstream: upstream, targetHost: targetHost, targetPort: targetPort, trailingData: trailingData, acc: Data())
                })
            default:
                self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "SOCKS5 auth rejected")
                upstream.cancel()
            }
        }
    }

    private func awaitAuthReply(client: NWConnection, upstream: NWConnection, targetHost: String, targetPort: UInt16, trailingData: Data, acc: Data) {
        upstream.receive(minimumIncompleteLength: 2, maximumLength: 64) { [weak self] data, _, isComplete, error in
            guard let self else { return }
            if error != nil {
                self.closeBoth(client, upstream)
                return
            }
            var buf = acc
            if let data { buf.append(data) }
            guard let ok = Socks5WireCodec.parseAuthReply(buf) else {
                if isComplete {
                    self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "SOCKS5 auth EOF")
                    upstream.cancel()
                } else {
                    self.awaitAuthReply(client: client, upstream: upstream, targetHost: targetHost, targetPort: targetPort, trailingData: trailingData, acc: buf)
                }
                return
            }
            guard ok else {
                self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "SOCKS5 username/password invalid")
                upstream.cancel()
                return
            }
            self.sendSocksConnect(client: client, upstream: upstream, targetHost: targetHost, targetPort: targetPort, trailingData: trailingData)
        }
    }

    private func sendSocksConnect(client: NWConnection, upstream: NWConnection, targetHost: String, targetPort: UInt16, trailingData: Data) {
        guard let pkt = Socks5WireCodec.connectDomainRequest(host: targetHost, port: targetPort) else {
            sendErrorAndClose(client, status: "400 Bad Request", reason: "Invalid target host")
            upstream.cancel()
            return
        }
        upstream.send(content: pkt, completion: .contentProcessed { [weak self] err in
            guard let self else { return }
            if err != nil {
                self.closeBoth(client, upstream)
                return
            }
            self.awaitConnectReply(client: client, upstream: upstream, trailingData: trailingData, acc: Data())
        })
    }

    private func awaitConnectReply(client: NWConnection, upstream: NWConnection, trailingData: Data, acc: Data) {
        upstream.receive(minimumIncompleteLength: 4, maximumLength: 512) { [weak self] data, _, isComplete, error in
            guard let self else { return }
            if error != nil {
                self.closeBoth(client, upstream)
                return
            }
            var buf = acc
            if let data { buf.append(data) }
            let rep = Socks5WireCodec.parseConnectReply(buf)
            if !rep.complete {
                if isComplete {
                    self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "SOCKS5 connect reply EOF")
                    upstream.cancel()
                } else {
                    self.awaitConnectReply(client: client, upstream: upstream, trailingData: trailingData, acc: buf)
                }
                return
            }
            guard rep.succeeded else {
                self.sendErrorAndClose(client, status: "502 Bad Gateway", reason: "SOCKS5 error \(rep.replyCode)")
                upstream.cancel()
                return
            }
            let ack = Data("HTTP/1.1 200 Connection Established\r\n\r\n".utf8)
            client.send(content: ack, completion: .contentProcessed { err in
                if err != nil {
                    self.closeBoth(client, upstream)
                    return
                }
                if !trailingData.isEmpty {
                    upstream.send(content: trailingData, completion: .contentProcessed { _ in })
                }
                if buf.count > rep.headerBytes {
                    let upTrailing = buf.subdata(in: rep.headerBytes..<buf.count)
                    client.send(content: upTrailing, completion: .contentProcessed { _ in })
                }
                self.pump(from: client, to: upstream)
                self.pump(from: upstream, to: client)
            })
        }
    }

    private func pump(from src: NWConnection, to dst: NWConnection) {
        src.receive(minimumIncompleteLength: 1, maximumLength: 32768) { [weak self] data, _, isComplete, error in
            guard let self else { return }
            if let data, !data.isEmpty {
                dst.send(content: data, completion: .contentProcessed { sendErr in
                    if sendErr != nil || isComplete {
                        self.closeBoth(src, dst)
                    } else {
                        self.pump(from: src, to: dst)
                    }
                })
                return
            }
            if isComplete || error != nil {
                self.closeBoth(src, dst)
            } else {
                self.pump(from: src, to: dst)
            }
        }
    }

    private func sendErrorAndClose(_ client: NWConnection, status: String, reason: String) {
        let payload = "HTTP/1.1 \(status)\r\nX-PeaceClaude-Block: fail-closed\r\nConnection: close\r\n\r\n\(reason)\n"
        client.send(content: Data(payload.utf8), completion: .contentProcessed { _ in
            client.cancel()
        })
    }

    private func closeBoth(_ a: NWConnection, _ b: NWConnection) {
        a.cancel()
        b.cancel()
    }
}
