import Foundation
import NetworkExtension

enum MobileShieldTunnelState: Equatable, Sendable {
    case notConfigured
    case disconnected
    case connecting
    case connected
    case reasserting
    case disconnecting
    case error(String)

    var isActive: Bool {
        self == .connected || self == .connecting || self == .reasserting
    }
}

/// Manages the iOS `PeaceTunnelExtension` (`NETunnelProviderManager`) lifecycle while
/// keeping all upstream proxy credentials securely inside `SharedEgressKeychain`.
@MainActor
final class MobileShieldManager: ObservableObject {
    @Published private(set) var tunnelState: MobileShieldTunnelState = .notConfigured
    @Published private(set) var syncedProfile: MobileEgressProfile?
    @Published var isBusy = false

    private var statusObserver: NSObjectProtocol?
    private let tunnelBundleIdentifier = "com.peaceclaude.switch.tunnel"
    private let managerDescription = "PeaceClaude Static AI Shield"

    static var isSimulatorEnvironment: Bool {
        #if targetEnvironment(simulator)
        return true
        #else
        return false
        #endif
    }

    init() {
        syncedProfile = SharedEgressKeychain.load()
        refreshSystemManagerStatus()
    }

    deinit {
        if let obs = statusObserver {
            NotificationCenter.default.removeObserver(obs)
        }
    }

    func applySyncedProfile(_ profile: MobileEgressProfile) {
        SharedEgressKeychain.save(profile)
        syncedProfile = profile
        if tunnelState.isActive {
            Task {
                await sendReloadIfConnected()
            }
        }
    }

    func setDemoProfile(_ profile: MobileEgressProfile?) {
        // Keep demo profile strictly in memory so it never leaks into real Keychain sessions.
        syncedProfile = profile
    }

    func setDemoTunnelActive(_ active: Bool) {
        tunnelState = active ? .connected : .disconnected
    }

    func restorePersistedProfile() {
        syncedProfile = SharedEgressKeychain.load()
        refreshSystemManagerStatus()
    }

    func clearProfile() {
        SharedEgressKeychain.clear()
        syncedProfile = nil
        refreshSystemManagerStatus()
    }

    func refreshSystemManagerStatus() {
        if Self.isSimulatorEnvironment {
            if !tunnelState.isActive {
                tunnelState = syncedProfile == nil ? .notConfigured : .disconnected
            }
            return
        }
        NETunnelProviderManager.loadAllFromPreferences { [weak self] managers, err in
            Task { @MainActor in
                guard let self else { return }
                if let err {
                    let nsErr = err as NSError
                    let isIPCUnavailable = nsErr.domain == NEVPNErrorDomain
                        && err.localizedDescription.localizedCaseInsensitiveContains("IPC failed")
                    if isIPCUnavailable {
                        self.tunnelState = self.syncedProfile == nil ? .notConfigured : .disconnected
                    } else {
                        self.tunnelState = .error(err.localizedDescription)
                    }
                    return
                }
                guard let mgr = managers?.first(where: {
                    ($0.protocolConfiguration as? NETunnelProviderProtocol)?.providerBundleIdentifier == self.tunnelBundleIdentifier
                }) else {
                    self.tunnelState = .notConfigured
                    return
                }
                self.observe(session: mgr.connection)
                self.updateState(from: mgr.connection.status)
            }
        }
    }

    func toggleTunnel(isDemo: Bool) async throws {
        guard let profile = syncedProfile else {
            throw NSError(domain: "com.peaceclaude.switch.shield", code: 1, userInfo: [
                NSLocalizedDescriptionKey: "请先从桌面端同步静态出口配置后再开启手机护盾。"
            ])
        }
        if isDemo {
            isBusy = true
            defer { isBusy = false }
            try? await Task.sleep(for: .milliseconds(280))
            tunnelState = tunnelState.isActive ? .disconnected : .connected
            return
        }

        if tunnelState.isActive {
            try await stopTunnel()
        } else {
            try await startTunnel(profile: profile)
        }
    }

    func startTunnel(profile: MobileEgressProfile) async throws {
        if Self.isSimulatorEnvironment {
            throw NSError(domain: "com.peaceclaude.switch.shield", code: 2, userInfo: [
                NSLocalizedDescriptionKey: "iOS 模拟器不支持启动系统级 NEPacketTunnelProvider VPN 扩展；请在真机签名安装后启用护盾，或进入互动演示模式体验。"
            ])
        }
        isBusy = true
        defer { isBusy = false }
        SharedEgressKeychain.save(profile)

        let mgr = try await loadOrCreateManager(profile: profile)
        observe(session: mgr.connection)
        try mgr.connection.startVPNTunnel()
        updateState(from: mgr.connection.status)
    }

    func stopTunnel() async throws {
        isBusy = true
        defer { isBusy = false }
        let mgr = try await findExistingManager()
        mgr?.connection.stopVPNTunnel()
        tunnelState = .disconnected
    }

    private func sendReloadIfConnected() async {
        guard let mgr = try? await findExistingManager(),
              let session = mgr.connection as? NETunnelProviderSession,
              session.status == .connected else {
            return
        }
        try? session.sendProviderMessage(Data("reload".utf8)) { _ in }
    }

    private func findExistingManager() async throws -> NETunnelProviderManager? {
        try await withCheckedThrowingContinuation { cont in
            NETunnelProviderManager.loadAllFromPreferences { managers, err in
                if let err {
                    cont.resume(throwing: err)
                    return
                }
                let found = managers?.first(where: {
                    ($0.protocolConfiguration as? NETunnelProviderProtocol)?.providerBundleIdentifier == self.tunnelBundleIdentifier
                })
                cont.resume(returning: found)
            }
        }
    }

    private func loadOrCreateManager(profile: MobileEgressProfile) async throws -> NETunnelProviderManager {
        let existing = try await findExistingManager()
        let mgr = existing ?? NETunnelProviderManager()
        let proto = (mgr.protocolConfiguration as? NETunnelProviderProtocol) ?? NETunnelProviderProtocol()
        proto.providerBundleIdentifier = tunnelBundleIdentifier
        proto.serverAddress = profile.expectedIP.isEmpty ? "PeaceClaude-Static" : profile.expectedIP
        // Credentials stay strictly in Keychain, never inside providerConfiguration!
        proto.providerConfiguration = [
            "host_id": profile.hostID,
            "host_name": profile.hostName
        ]
        mgr.protocolConfiguration = proto
        mgr.localizedDescription = managerDescription
        mgr.isEnabled = true
        if profile.failClosed {
            let rule = NEOnDemandRuleConnect()
            rule.interfaceTypeMatch = .any
            mgr.onDemandRules = [rule]
            mgr.isOnDemandEnabled = false
        }

        try await withCheckedThrowingContinuation { (cont: CheckedContinuation<Void, Error>) in
            mgr.saveToPreferences { err in
                if let err {
                    cont.resume(throwing: err)
                    return
                }
                mgr.loadFromPreferences { loadErr in
                    if let loadErr {
                        cont.resume(throwing: loadErr)
                    } else {
                        cont.resume(returning: ())
                    }
                }
            }
        }
        return mgr
    }

    private func observe(session: NEVPNConnection) {
        if let obs = statusObserver {
            NotificationCenter.default.removeObserver(obs)
        }
        statusObserver = NotificationCenter.default.addObserver(
            forName: .NEVPNStatusDidChange,
            object: session,
            queue: .main
        ) { [weak self, weak session] _ in
            Task { @MainActor [weak self, weak session] in
                guard let self, let session else { return }
                self.updateState(from: session.status)
            }
        }
    }

    private func updateState(from status: NEVPNStatus) {
        switch status {
        case .invalid: tunnelState = .notConfigured
        case .disconnected: tunnelState = .disconnected
        case .connecting: tunnelState = .connecting
        case .connected: tunnelState = .connected
        case .reasserting: tunnelState = .reasserting
        case .disconnecting: tunnelState = .disconnecting
        @unknown default: tunnelState = .disconnected
        }
    }
}
