import Combine
import Foundation
import SwiftUI
import UIKit

enum ConnectionMode: Equatable {
    case onboarding
    case demo
    case connected(PairingRecord)

    var isDemo: Bool {
        if case .demo = self { return true }
        return false
    }

    var record: PairingRecord? {
        if case .connected(let rec) = self { return rec }
        return nil
    }
}

enum AppLanguage: String, CaseIterable, Identifiable {
    case zh = "zh"
    case en = "en"

    var id: String { rawValue }

    var label: String {
        switch self {
        case .zh: return "简体中文"
        case .en: return "English"
        }
    }
}

@MainActor
final class CockpitStore: ObservableObject {
    @Published private(set) var mode: ConnectionMode
    @Published private(set) var state: PeaceState = PeaceState()
    @Published private(set) var workstations: [WorkstationSession] = []
    @Published private(set) var activeSessionID: String = ""
    @Published private(set) var conflicts: [FleetConflict] = []
    @Published private(set) var isLoading: Bool = false
    @Published private(set) var isBusyAction: Bool = false
    @Published private(set) var isOffline: Bool = false
    @Published private(set) var lastSyncedAt: Date?
    @Published var errorMessage: String?
    @Published var toastMessage: String?
    @Published var language: AppLanguage {
        didSet {
            UserDefaults.standard.set(language.rawValue, forKey: Self.langDefaultsKey)
        }
    }

    @Published var shieldManager = MobileShieldManager()
    let chatStore = ChatStore()

    private static let langDefaultsKey = "peace_switch_lang"
    private let apiClient = PeaceAPIClient()
    private let biometricGuard: BiometricAuthenticating
    private let notificationManager = AlertNotificationManager()
    private var pollTask: Task<Void, Never>?
    private var sseTasks: [String: Task<Void, Never>] = [:]
    private var toastTask: Task<Void, Never>?
    private var shieldCancellable: AnyCancellable?
    private var stateRevision: Int = 0
    private var consecutivePollFails: [String: Int] = [:]

    var pendingApprovalsCount: Int {
        allPendingApprovals.count
    }

    var unackedAlertsCount: Int {
        allActiveAlerts.count
    }

    var securityBadgeCount: Int {
        pendingApprovalsCount + unackedAlertsCount + conflicts.count
    }

    var allPendingApprovals: [(session: WorkstationSession, approval: ApprovalRequest)] {
        if mode.isDemo {
            let cur = workstations.first(where: { $0.id == activeSessionID }) ?? WorkstationSession(
                record: PairingRecord(baseURL: "", bearerToken: "", deviceID: "demo", deviceName: "Demo", pairedAt: Date()),
                state: state,
                isOffline: false,
                lastSyncedAt: Date()
            )
            return state.pendingApprovals.filter { $0.status == "pending" }.map { (cur, $0) }
        }
        return workstations.flatMap { ws in
            (ws.state?.pendingApprovals ?? [])
                .filter { $0.status == "pending" }
                .map { (ws, $0) }
        }
    }

    var allActiveAlerts: [(session: WorkstationSession, alert: SecurityAlert)] {
        if mode.isDemo {
            let cur = workstations.first(where: { $0.id == activeSessionID }) ?? WorkstationSession(
                record: PairingRecord(baseURL: "", bearerToken: "", deviceID: "demo", deviceName: "Demo", pairedAt: Date()),
                state: state,
                isOffline: false,
                lastSyncedAt: Date()
            )
            return state.alerts.filter { !$0.acknowledged }.map { (cur, $0) }
        }
        return workstations.flatMap { ws in
            (ws.state?.alerts ?? [])
                .filter { !$0.acknowledged }
                .map { (ws, $0) }
        }
    }

    init(biometricGuard: BiometricAuthenticating = BiometricGuard()) {
        self.biometricGuard = biometricGuard
        if let savedLang = UserDefaults.standard.string(forKey: Self.langDefaultsKey),
           let parsedLang = AppLanguage(rawValue: savedLang) {
            self.language = parsedLang
        } else {
            let preferred = Locale.preferredLanguages.first ?? "en"
            self.language = preferred.lowercased().hasPrefix("zh") ? .zh : .en
        }

        let saved = KeychainStore.loadWorkstations()
        if !saved.isEmpty {
            let preferredID = KeychainStore.activeWorkstationID()
            let activeRec = saved.first(where: { $0.id == preferredID }) ?? saved[0]
            self.workstations = saved.map { WorkstationSession(record: $0, state: nil, isOffline: false, lastSyncedAt: nil) }
            self.activeSessionID = activeRec.id
            self.mode = .connected(activeRec)
        } else if let legacy = KeychainStore.load() {
            self.workstations = [WorkstationSession(record: legacy, state: nil, isOffline: false, lastSyncedAt: nil)]
            self.activeSessionID = legacy.id
            self.mode = .connected(legacy)
        } else {
            self.mode = .onboarding
        }

        self.shieldCancellable = shieldManager.objectWillChange.sink { [weak self] _ in
            self?.objectWillChange.send()
        }
    }

    func tr(_ zh: String, _ en: String) -> String {
        language == .zh ? zh : en
    }

    // MARK: - Polling & Real-Time SSE Lifecycle

    func startPollingIfNeeded() {
        stopPolling()
        guard case .connected = mode else { return }
        notificationManager.requestPermissionIfNeeded()
        startSSEStreams()
        pollTask = Task { [weak self] in
            guard let self else { return }
            await self.refresh(forceProbe: false, silent: false)
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(6))
                if Task.isCancelled { break }
                await self.refresh(forceProbe: false, silent: true)
            }
        }
    }

    func stopPolling() {
        pollTask?.cancel()
        pollTask = nil
        stopAllSSEStreams()
    }

    private func startSSEStreams() {
        stopAllSSEStreams()
        for session in workstations {
            let sid = session.id
            let rec = session.record
            let hostLabel = session.displayHostName
            sseTasks[sid] = Task { [weak self] in
                guard let self else { return }
                while !Task.isCancelled {
                    let stream = self.apiClient.streamEvents(record: rec)
                    for await ev in stream {
                        if Task.isCancelled { break }
                        self.handleSSEEvent(ev, sessionID: sid, hostLabel: hostLabel)
                    }
                    if Task.isCancelled { break }
                    try? await Task.sleep(for: .seconds(3))
                }
            }
        }
    }

    private func stopAllSSEStreams() {
        for (_, t) in sseTasks {
            t.cancel()
        }
        sseTasks.removeAll()
    }

    private func handleSSEEvent(_ ev: GuardEvent, sessionID: String, hostLabel: String) {
        guard let idx = workstations.firstIndex(where: { $0.id == sessionID }),
              var wsState = workstations[idx].state else {
            Task { await refresh(forceProbe: false, silent: true) }
            return
        }
        switch ev.type {
        case "snapshot":
            if let alerts = ev.alerts { wsState.alerts = alerts }
            if let apps = ev.pendingApprovals { wsState.pendingApprovals = apps }
        case "alert_added":
            if let al = ev.alert {
                wsState.alerts.removeAll { $0.id == al.id }
                wsState.alerts.insert(al, at: 0)
            }
        case "alert_acked":
            if let al = ev.alert {
                wsState.alerts.removeAll { $0.id == al.id }
            }
        case "approval_created":
            if let apr = ev.approval {
                wsState.pendingApprovals.removeAll { $0.id == apr.id }
                wsState.pendingApprovals.insert(apr, at: 0)
            }
        case "approval_resolved":
            if let apr = ev.approval {
                wsState.pendingApprovals.removeAll { $0.id == apr.id }
            }
        default:
            break
        }
        workstations[idx].state = wsState
        if sessionID == activeSessionID {
            state = wsState
        }
        notificationManager.process(hostName: hostLabel, alerts: wsState.alerts, pendingApprovals: wsState.pendingApprovals)
        if ev.type == "fence_changed" || ev.type == "approval_resolved" {
            Task { await refresh(forceProbe: false, silent: true) }
        }
    }

    // MARK: - Demo & Pairing

    func enterDemoMode() {
        stopPolling()
        errorMessage = nil
        let demoHosts = DemoStateEngine.initialWorkstations()
        workstations = demoHosts
        activeSessionID = demoHosts.first?.id ?? ""
        if let firstState = demoHosts.first?.state {
            state = firstState
            shieldManager.setDemoProfile(DemoStateEngine.demoEgressProfile(for: firstState))
            shieldManager.setDemoTunnelActive(false)
        } else {
            state = DemoStateEngine.initialState()
        }
        recomputeConflicts()
        mode = .demo
        hapticSuccess()
        showToast(tr("已进入双机互动演示（含手机护盾与 Split-IP 冲突演练）", "Entered Interactive Multi-Host Demo"))
    }

    func exitDemoToPair() {
        stopPolling()
        chatStore.resetForDisconnect()
        errorMessage = nil
        workstations = []
        activeSessionID = ""
        conflicts = []
        state = PeaceState()
        shieldManager.restorePersistedProfile()
        mode = .onboarding
    }

    func pair(rawInput: String, manualServerURL: String = "", manualCode: String = "") async {
        errorMessage = nil
        let resolved: PairingQRPayload?
        if let parsed = PairingQRParser.parse(rawInput) {
            resolved = parsed
        } else if let normURL = PairingQRParser.normalizeBaseURL(manualServerURL),
                  !manualCode.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            resolved = PairingQRPayload(
                serverURL: normURL,
                pairCode: manualCode.trimmingCharacters(in: .whitespacesAndNewlines)
            )
        } else {
            resolved = nil
        }

        guard let payload = resolved else {
            errorMessage = tr(
                "未能识别配对信息，请扫描电脑端二维码或填写正确的局域网/Tailscale 地址与配对码。",
                "Invalid pairing info. Scan the desktop QR code or enter a valid server URL and pair code."
            )
            hapticError()
            return
        }

        isLoading = true
        defer { isLoading = false }

        do {
            let deviceName = UIDevice.current.name
            let record = try await apiClient.redeem(
                serverURL: payload.serverURL,
                code: payload.pairCode,
                deviceName: deviceName
            )
            let updatedRecords = KeychainStore.upsertWorkstation(record)
            guard KeychainStore.save(record) else {
                errorMessage = tr(
                    "无法将设备令牌安全写入系统 Keychain，请检查设备解锁状态后重试。",
                    "Failed to save pairing token into iOS Keychain."
                )
                hapticError()
                return
            }

            let fetched = try? await apiClient.fetchState(record: record, forceProbe: false)
            var nextSessions = updatedRecords.map { rec -> WorkstationSession in
                if rec.id == record.id {
                    return WorkstationSession(record: rec, state: fetched, isOffline: fetched == nil, lastSyncedAt: fetched == nil ? nil : Date())
                }
                if let existing = workstations.first(where: { $0.id == rec.id || $0.record.baseURL == rec.baseURL }) {
                    return existing
                }
                return WorkstationSession(record: rec, state: nil, isOffline: false, lastSyncedAt: nil)
            }
            if nextSessions.isEmpty {
                nextSessions = [WorkstationSession(record: record, state: fetched, isOffline: fetched == nil, lastSyncedAt: fetched == nil ? nil : Date())]
            }

            workstations = nextSessions
            activeSessionID = record.id
            if let fetched {
                state = fetched
                isOffline = false
                lastSyncedAt = Date()
            } else {
                isOffline = true
            }
            recomputeConflicts()
            stateRevision &+= 1
            mode = .connected(record)
            startPollingIfNeeded()
            hapticSuccess()
            showToast(tr("已接入工作站：\(fetched?.hostName ?? record.hostLabel)", "Paired workstation"))
        } catch {
            errorMessage = error.localizedDescription
            hapticError()
        }
    }

    func selectWorkstation(_ sessionID: String) {
        guard let target = workstations.first(where: { $0.id == sessionID }) else { return }
        activeSessionID = target.id
        if let wsState = target.state {
            state = wsState
        }
        isOffline = target.isOffline
        lastSyncedAt = target.lastSyncedAt
        if !mode.isDemo {
            KeychainStore.setActiveWorkstationID(target.id)
            mode = .connected(target.record)
        }
        hapticTap()
    }

    func removeWorkstation(_ sessionID: String) {
        if mode.isDemo {
            workstations.removeAll { $0.id == sessionID }
            if workstations.isEmpty {
                exitDemoToPair()
                return
            }
            if activeSessionID == sessionID, let first = workstations.first {
                selectWorkstation(first.id)
            }
            recomputeConflicts()
            return
        }

        let remaining = KeychainStore.removeWorkstation(id: sessionID)
        sseTasks[sessionID]?.cancel()
        sseTasks.removeValue(forKey: sessionID)
        workstations.removeAll { $0.id == sessionID }

        if remaining.isEmpty {
            unpair()
            return
        }
        if activeSessionID == sessionID, let first = workstations.first {
            selectWorkstation(first.id)
        }
        recomputeConflicts()
        showToast(tr("已移除该工作站配对", "Workstation removed"))
    }

    func unpair() {
        stopPolling()
        KeychainStore.clear()
        workstations = []
        activeSessionID = ""
        conflicts = []
        errorMessage = nil
        isOffline = false
        consecutivePollFails.removeAll()
        lastSyncedAt = nil
        stateRevision &+= 1
        state = PeaceState()
        shieldManager.clearProfile()
        chatStore.resetForDisconnect()
        mode = .onboarding
        showToast(tr("已解除所有本地配对", "Unpaired all workstations"))
    }

    // MARK: - Refresh & Conflict Detection

    func refresh(forceProbe: Bool = false, silent: Bool = false) async {
        switch mode {
        case .onboarding:
            return
        case .demo:
            if forceProbe {
                isLoading = true
                try? await Task.sleep(for: .milliseconds(220))
                stateRevision &+= 1
                state = DemoStateEngine.apply(action: ActionRequest(action: "check_gate"), to: state)
                if let idx = workstations.firstIndex(where: { $0.id == activeSessionID }) {
                    workstations[idx].state = state
                    workstations[idx].lastSyncedAt = Date()
                }
                recomputeConflicts()
                lastSyncedAt = Date()
                isLoading = false
                hapticTap()
                showToast(tr("演示出口测速完成", "Demo egress probe finished"))
            }
        case .connected:
            if silent && isBusyAction { return }
            let startRevision = stateRevision
            if !silent { isLoading = true }
            defer {
                if !silent { isLoading = false }
            }

            let snapshots = workstations
            var revokedIDs: [String] = []

            await withTaskGroup(of: (String, Result<PeaceState, Error>).self) { group in
                for ws in snapshots {
                    let sid = ws.id
                    let rec = ws.record
                    let isActive = (sid == activeSessionID)
                    group.addTask {
                        do {
                            let s = try await self.apiClient.fetchState(record: rec, forceProbe: forceProbe && isActive)
                            return (sid, .success(s))
                        } catch {
                            return (sid, .failure(error))
                        }
                    }
                }

                for await (sid, res) in group {
                    if Task.isCancelled { return }
                    guard let idx = workstations.firstIndex(where: { $0.id == sid }) else { continue }
                    switch res {
                    case .success(let latest):
                        if silent && startRevision != stateRevision { continue }
                        workstations[idx].state = latest
                        workstations[idx].isOffline = false
                        workstations[idx].lastSyncedAt = Date()
                        consecutivePollFails[sid] = 0
                        notificationManager.process(
                            hostName: latest.hostName.isEmpty ? workstations[idx].displayHostName : latest.hostName,
                            alerts: latest.alerts,
                            pendingApprovals: latest.pendingApprovals
                        )
                        if sid == activeSessionID {
                            state = latest
                            isOffline = false
                            lastSyncedAt = Date()
                            if !silent { errorMessage = nil }
                        }
                    case .failure(let err):
                        let nsErr = err as NSError
                        if err is CancellationError
                            || (err as? URLError)?.code == .cancelled
                            || (nsErr.domain == NSURLErrorDomain && nsErr.code == NSURLErrorCancelled) {
                            continue
                        }
                        if case PeaceAPIError.unauthorized = err {
                            revokedIDs.append(sid)
                        } else {
                            let fails = (consecutivePollFails[sid] ?? 0) + 1
                            consecutivePollFails[sid] = fails
                            if !silent || fails >= 2 {
                                workstations[idx].isOffline = true
                                if sid == activeSessionID {
                                    isOffline = true
                                }
                            }
                            if sid == activeSessionID && !silent {
                                errorMessage = err.localizedDescription
                            }
                        }
                    }
                }
            }

            for sid in revokedIDs {
                removeWorkstation(sid)
                if mode == .onboarding {
                    errorMessage = tr(
                        "设备令牌已被电脑端撤销或失效，请重新扫码配对。",
                        "Device authorization expired or was revoked. Please re-pair."
                    )
                    hapticError()
                    return
                }
            }

            recomputeConflicts()
            if forceProbe && !isOffline {
                hapticTap()
                showToast(tr("出口状态已刷新", "Egress state refreshed"))
            }
        }
    }

    private func recomputeConflicts() {
        let hostSnaps: [FleetHostSnapshot] = workstations.compactMap { ws in
            guard let st = ws.state else { return nil }
            return FleetHostSnapshot(
                sessionID: ws.id,
                hostID: st.hostID.isEmpty ? ws.id : st.hostID,
                hostName: st.hostName.isEmpty ? ws.displayHostName : st.hostName,
                egressIP: st.gate.lastProbe?.egressIP ?? st.gate.lastGood?.egressIP ?? "",
                accounts: st.accounts
            )
        }
        conflicts = FleetConflictDetector.detectConflicts(in: hostSnaps)
    }

    // MARK: - P0 Mobile Tunnel & Static Egress Sync

    func syncMobileEgressWithBiometrics() async {
        errorMessage = nil
        switch mode {
        case .onboarding:
            return
        case .demo:
            isBusyAction = true
            defer { isBusyAction = false }
            try? await Task.sleep(for: .milliseconds(260))
            let profile = DemoStateEngine.demoEgressProfile(for: state)
            shieldManager.setDemoProfile(profile)
            hapticSuccess()
            showToast(tr("已通过面容鉴权并同步静态出口到手机钥匙串", "Synced static egress profile into iOS Keychain"))
        case .connected(let record):
            isBusyAction = true
            defer { isBusyAction = false }
            do {
                try await biometricGuard.verify(reason: tr("同步桌面端静态代理凭证至 iPhone 钥匙串", "Sync workstation static proxy credentials to iOS Keychain"))
                let profile = try await apiClient.fetchEgressProfile(record: record)
                shieldManager.applySyncedProfile(profile)
                hapticSuccess()
                showToast(tr("已同步 \(profile.hostName) 的静态 IP 与 \(profile.protectedDomains.count) 个 AI 域名规则", "Synced static IP & \(profile.protectedDomains.count) AI domains"))
            } catch PeaceAPIError.unauthorized {
                removeWorkstation(record.id)
                errorMessage = tr("设备会话失效，请重新扫码配对", "Session revoked, please re-pair")
                hapticError()
            } catch {
                errorMessage = error.localizedDescription
                hapticError()
            }
        }
    }

    func toggleMobileShield() async {
        errorMessage = nil
        do {
            try await shieldManager.toggleTunnel(isDemo: mode.isDemo)
            hapticSuccess()
            showToast(
                shieldManager.tunnelState.isActive
                    ? tr("已开启 iPhone AI 域名静态 IP 护盾（WeChat/飞书直连）", "Mobile Static Shield active (non-AI apps DIRECT)")
                    : tr("已关闭 iPhone 静态 IP 隧道", "Mobile Static Shield stopped")
            )
        } catch {
            errorMessage = error.localizedDescription
            hapticError()
        }
    }

    // MARK: - P1-A Multi-Host Lease & Conflict Handoff

    func resolveFleetConflict(_ conflict: FleetConflict, keepTargetHostID targetHostID: String) async {
        let targetName = conflict.hosts.first(where: { $0.hostID == targetHostID })?.hostName ?? targetHostID
        let steps = FleetConflictDetector.planExclusiveHandoff(
            conflict: conflict,
            targetHostID: targetHostID,
            targetHostName: targetName
        )
        guard !steps.isEmpty else { return }

        errorMessage = nil
        isBusyAction = true
        defer { isBusyAction = false }

        if mode.isDemo {
            try? await Task.sleep(for: .milliseconds(250))
            for step in steps {
                if let idx = workstations.firstIndex(where: { $0.id == step.sessionID }),
                   let curState = workstations[idx].state {
                    let updated = DemoStateEngine.apply(action: step.action, to: curState)
                    workstations[idx].state = updated
                    if workstations[idx].id == activeSessionID {
                        state = updated
                    }
                }
            }
            recomputeConflicts()
            hapticSuccess()
            showToast(tr("已完成独占交接：已保留 \(targetName) 并隔离冲突主机", "Exclusive handoff complete on \(targetName)"))
            return
        }

        for step in steps {
            guard let ws = workstations.first(where: { $0.id == step.sessionID }) else { continue }
            do {
                let updated = try await apiClient.performAction(record: ws.record, payload: step.action)
                if let idx = workstations.firstIndex(where: { $0.id == step.sessionID }) {
                    workstations[idx].state = updated
                    workstations[idx].lastSyncedAt = Date()
                    if ws.id == activeSessionID { state = updated }
                }
            } catch {
                errorMessage = "\(ws.displayHostName): \(error.localizedDescription)"
                hapticError()
                return
            }
        }
        recomputeConflicts()
        hapticSuccess()
        showToast(tr("已完成防 Split-IP 独占交接，冲突主机已锁定隔离", "Anti-Split-IP exclusive handoff completed"))
    }

    func fenceProfile(sessionID: String, profile: String, reason: String = "Locked from PeaceClaude iOS") async {
        await runActionOnSession(
            sessionID: sessionID,
            payload: ActionRequest(action: "fence_profile", profile: profile, reason: reason),
            toast: tr("已远程隔离账号 \(profile)", "Fenced profile \(profile)")
        )
    }

    func releaseFence(sessionID: String, profile: String) async {
        await runActionOnSession(
            sessionID: sessionID,
            payload: ActionRequest(action: "release_fence", profile: profile),
            toast: tr("已解除账号 \(profile) 隔离锁", "Released fence on \(profile)")
        )
    }

    // MARK: - P1-B Biometric Approval & Alert Response

    func approveRequest(sessionID: String, request: ApprovalRequest) async {
        errorMessage = nil
        if !mode.isDemo {
            do {
                try await biometricGuard.verify(reason: tr("批准桌面端请求：\(request.summary)", "Approve workstation request: \(request.summary)"))
            } catch {
                errorMessage = error.localizedDescription
                hapticError()
                return
            }
        }
        await runActionOnSession(
            sessionID: sessionID,
            payload: ActionRequest(action: "approve_request", approvalID: request.id, biometricVerified: true),
            toast: tr("FaceID 审批已通过，桌面端已执行", "FaceID approval confirmed & executed")
        )
    }

    func denyRequest(sessionID: String, request: ApprovalRequest) async {
        await runActionOnSession(
            sessionID: sessionID,
            payload: ActionRequest(action: "deny_request", approvalID: request.id),
            toast: tr("已拒绝该桌面端敏感操作", "Denied workstation request")
        )
    }

    func ackAlert(sessionID: String, alert: SecurityAlert) async {
        await runActionOnSession(
            sessionID: sessionID,
            payload: ActionRequest(action: "ack_alert", alertID: alert.id),
            toast: tr("已标记告警为已读", "Alert acknowledged")
        )
    }

    func setMobileApproval(enabled: Bool) async {
        await runAction(
            ActionRequest(action: "set_mobile_approval", enabled: enabled),
            toast: enabled
                ? tr("已开启敏感操作手机 FaceID 二次审批", "FaceID out-of-band approval enabled")
                : tr("已关闭手机 FaceID 二次审批", "FaceID approval disabled")
        )
    }

    func switchToFallbackProAccount(sessionID: String) async {
        let targetSession = workstations.first(where: { $0.id == sessionID })
        let candidates = (targetSession?.state?.accounts ?? state.accounts).filter {
            $0.activated && !$0.active && $0.leaseState != "fenced" && $0.usage.hasPaidQuota
        }
        guard let fallback = candidates.min(by: {
            ($0.usage.fiveHour?.utilization ?? 0) < ($1.usage.fiveHour?.utilization ?? 0)
        }) else {
            errorMessage = tr("当前工作站没有可用的低负载付费备用账号", "No standby paid account available on this host")
            hapticError()
            return
        }
        await runActionOnSession(
            sessionID: sessionID,
            payload: ActionRequest(action: "set_active", profile: fallback.name),
            toast: tr("已紧急切换至备用账号：\(fallback.displayName.isEmpty ? fallback.name : fallback.displayName)", "Switched to standby account \(fallback.name)")
        )
    }

    // MARK: - Legacy Single-Host Control Surface

    func setActive(profile: String) async {
        await runAction(
            ActionRequest(action: "set_active", profile: profile),
            toast: tr("已切换当前账号：\(profile)", "Switched active account: \(profile)")
        )
    }

    func launchDesktop(profile: String) async {
        await runAction(
            ActionRequest(action: "launch_desktop", profile: profile),
            toast: tr("正在唤醒 \(profile) 隔离桌面端", "Launched isolated Desktop: \(profile)")
        )
    }

    func stopDesktop(profile: String) async {
        await runAction(
            ActionRequest(action: "stop_desktop", profile: profile),
            toast: tr("已停止 \(profile) 桌面端进程", "Stopped Desktop process: \(profile)")
        )
    }

    func checkGate() async {
        await runAction(
            ActionRequest(action: "check_gate"),
            toast: tr("已完成静态出口复检", "Egress gate verified")
        )
    }

    func toggleGateLock(sessionID: String? = nil) async {
        let sid = sessionID ?? activeSessionID
        let targetState = workstations.first(where: { $0.id == sid })?.state ?? state
        if targetState.gate.manualLock || !targetState.gate.open {
            await runActionOnSession(
                sessionID: sid,
                payload: ActionRequest(action: "unlock_gate"),
                toast: tr("已恢复静默放行，直连流量继续受控", "Gate unlocked and egress opened")
            )
        } else {
            await runActionOnSession(
                sessionID: sid,
                payload: ActionRequest(action: "lock_gate", reason: "Emergency lock from PeaceClaude iOS"),
                toast: tr("已触发紧急熔断并断开受控长连接", "Emergency fail-closed lock engaged")
            )
        }
    }

    func toggleUILock() async {
        let target = !state.uiLocked
        await runAction(
            ActionRequest(action: "lock_ui", locked: target),
            toast: target
                ? tr("已锁定桌面端操作面板", "Desktop console UI locked")
                : tr("已解锁桌面端操作面板", "Desktop console UI unlocked")
        )
    }

    func togglePAC() async {
        let target = !state.browserPAC.matchesPeaceclaude
        await runAction(
            ActionRequest(action: "toggle_pac", enabled: target),
            toast: target
                ? tr("已开启本机浏览器域内 PAC 护航", "Browser domain-scoped PAC enabled")
                : tr("已暂停本机浏览器系统 PAC", "Browser system PAC paused")
        )
    }

    func clearError() {
        errorMessage = nil
    }

    private func runAction(_ payload: ActionRequest, toast: String) async {
        await runActionOnSession(sessionID: activeSessionID, payload: payload, toast: toast)
    }

    private func runActionOnSession(sessionID: String, payload: ActionRequest, toast: String) async {
        errorMessage = nil
        switch mode {
        case .onboarding:
            return
        case .demo:
            isBusyAction = true
            stateRevision &+= 1
            try? await Task.sleep(for: .milliseconds(180))
            if let idx = workstations.firstIndex(where: { $0.id == sessionID }),
               let cur = workstations[idx].state {
                let updated = DemoStateEngine.apply(action: payload, to: cur)
                workstations[idx].state = updated
                workstations[idx].lastSyncedAt = Date()
                if sessionID == activeSessionID { state = updated }
            } else {
                state = DemoStateEngine.apply(action: payload, to: state)
            }
            recomputeConflicts()
            lastSyncedAt = Date()
            isBusyAction = false
            hapticTap()
            showToast(toast)
        case .connected(let fallbackRecord):
            let wsIdx = workstations.firstIndex(where: { $0.id == sessionID })
            let record = wsIdx.map { workstations[$0].record } ?? fallbackRecord
            isBusyAction = true
            stateRevision &+= 1
            defer { isBusyAction = false }
            do {
                let updated = try await apiClient.performAction(record: record, payload: payload)
                stateRevision &+= 1
                if let wsIdx {
                    workstations[wsIdx].state = updated
                    workstations[wsIdx].isOffline = false
                    workstations[wsIdx].lastSyncedAt = Date()
                }
                if sessionID == activeSessionID || sessionID.isEmpty {
                    state = updated
                    isOffline = false
                    lastSyncedAt = Date()
                }
                consecutivePollFails[record.id] = 0
                recomputeConflicts()
                hapticSuccess()
                showToast(toast)
            } catch PeaceAPIError.unauthorized {
                removeWorkstation(record.id)
                if mode == .onboarding {
                    errorMessage = tr(
                        "设备令牌已被撤销或失效，请重新扫码配对。",
                        "Device authorization expired or was revoked. Please re-pair."
                    )
                    hapticError()
                }
            } catch {
                errorMessage = error.localizedDescription
                hapticError()
            }
        }
    }

    private func showToast(_ text: String) {
        toastTask?.cancel()
        toastMessage = text
        toastTask = Task { [weak self] in
            try? await Task.sleep(for: .seconds(2.8))
            if !Task.isCancelled {
                self?.toastMessage = nil
            }
        }
    }

    private func hapticTap() {
        UIImpactFeedbackGenerator(style: .medium).impactOccurred()
    }

    private func hapticSuccess() {
        UINotificationFeedbackGenerator().notificationOccurred(.success)
    }

    private func hapticError() {
        UINotificationFeedbackGenerator().notificationOccurred(.error)
    }
}
