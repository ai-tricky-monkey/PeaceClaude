import SwiftUI

struct FleetConsoleView: View {
    @EnvironmentObject private var store: CockpitStore
    @State private var showPairSheet = false
    @State private var manualServerURL = ""
    @State private var manualCode = ""
    @State private var showScanner = false

    private var activeSession: WorkstationSession? {
        store.workstations.first(where: { $0.id == store.activeSessionID }) ?? store.workstations.first
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 14) {
                    if let err = store.errorMessage {
                        errorBanner(err)
                    }

                    ForEach(store.conflicts) { conflict in
                        conflictAlertCard(conflict)
                    }

                    workstationsSection

                    activeHostAccountsSection
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 14)
            }
            .background(PeaceTheme.paper.ignoresSafeArea())
            .refreshable {
                await store.refresh(forceProbe: false)
            }
            .navigationTitle(store.tr("多机账号中控", "Fleet & Accounts"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button {
                        showPairSheet = true
                    } label: {
                        Image(systemName: "plus.circle")
                    }
                    .accessibilityLabel(store.tr("新增配对工作站", "Pair Additional Workstation"))
                }
            }
            .sheet(isPresented: $showPairSheet) {
                addWorkstationSheet
            }
        }
    }

    private func conflictAlertCard(_ conflict: FleetConflict) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 8) {
                Image(systemName: "exclamationmark.octagon.fill")
                    .foregroundStyle(PeaceTheme.crimson)
                Text(store.tr("检测到 Split-IP 跨机双活风险", "Cross-Host Split-IP Conflict"))
                    .font(.subheadline.weight(.bold))
                    .foregroundStyle(PeaceTheme.crimson)
                Spacer()
                Text(conflict.emailHash.prefix(8))
                    .font(.caption2.monospaced())
                    .padding(.horizontal, 7)
                    .padding(.vertical, 3)
                    .background(PeaceTheme.crimson.opacity(0.12), in: Capsule())
                    .foregroundStyle(PeaceTheme.crimson)
            }

            Text(store.tr(
                "同一账号「\(conflict.accountLabel)」正在 \(conflict.hosts.count) 台不同静态 IP 主机上同时处于 Active 状态，极易触发 Claude 风控封号！请选择唯一主工作站并一键隔离其他机器：",
                "Account \(conflict.accountLabel) is simultaneously active on \(conflict.hosts.count) workstations. Choose one exclusive host and fence others:"
            ))
            .font(.caption)
            .foregroundStyle(PeaceTheme.ink)

            VStack(spacing: 8) {
                ForEach(conflict.hosts) { h in
                    HStack(spacing: 10) {
                        VStack(alignment: .leading, spacing: 2) {
                            Text(h.hostName)
                                .font(.caption.weight(.semibold))
                                .foregroundStyle(PeaceTheme.ink)
                            Text("IP: \(h.egressIP.isEmpty ? "--" : h.egressIP) · \(h.profileName)")
                                .font(.caption2.monospaced())
                                .foregroundStyle(PeaceTheme.inkMuted)
                        }
                        Spacer()
                        Button {
                            Task { await store.resolveFleetConflict(conflict, keepTargetHostID: h.hostID) }
                        } label: {
                            Text(store.tr("仅保留此机", "Keep Here"))
                                .font(.caption2.weight(.bold))
                                .padding(.horizontal, 10)
                                .padding(.vertical, 6)
                                .background(PeaceTheme.vermilion)
                                .foregroundStyle(.white)
                                .clipShape(Capsule())
                        }
                        .disabled(store.isBusyAction)
                    }
                    .padding(10)
                    .background(PeaceTheme.surfaceMuted.opacity(0.75))
                    .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                }
            }
        }
        .atelierCard(borderColor: PeaceTheme.crimson.opacity(0.65))
    }

    private var workstationsSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text(store.tr("已接入工作站 (\(store.workstations.count))", "Paired Workstations (\(store.workstations.count))"))
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                Spacer()
                Button {
                    showPairSheet = true
                } label: {
                    Label(store.tr("新增主机", "Add Host"), systemImage: "qrcode.viewfinder")
                        .font(.caption.weight(.semibold))
                }
            }

            if store.workstations.isEmpty {
                Text(store.tr("暂未接入任何工作站", "No workstation paired"))
                    .font(.caption)
                    .foregroundStyle(PeaceTheme.inkMuted)
                    .padding(.vertical, 8)
            } else {
                ForEach(store.workstations) { ws in
                    workstationRow(ws)
                }
            }
        }
        .atelierCard()
    }

    private func workstationRow(_ ws: WorkstationSession) -> some View {
        let isSelected = ws.id == store.activeSessionID
        let wsState = ws.state
        let ip = [
            wsState?.gate.lastProbe?.egressIP,
            wsState?.gate.lastGood?.egressIP,
            wsState?.mobileEgressSummary?.expectedEgressIP
        ]
        .compactMap { $0 }
        .first(where: { !$0.isEmpty }) ?? "--"
        let gateOK = (wsState?.gate.open ?? false) && !(wsState?.gate.manualLock ?? false)

        return HStack(spacing: 12) {
            Button {
                store.selectWorkstation(ws.id)
            } label: {
                HStack(spacing: 10) {
                    Circle()
                        .fill(ws.isOffline ? PeaceTheme.amber : (gateOK ? PeaceTheme.emerald : PeaceTheme.crimson))
                        .frame(width: 10, height: 10)

                    VStack(alignment: .leading, spacing: 2) {
                        HStack(spacing: 6) {
                            Text(ws.displayHostName)
                                .font(.subheadline.weight(.semibold))
                                .foregroundStyle(PeaceTheme.ink)
                                .lineLimit(1)
                            if isSelected {
                                Text(store.tr("主视角", "FOCUS"))
                                    .font(.caption2.weight(.bold))
                                    .padding(.horizontal, 6)
                                    .padding(.vertical, 2)
                                    .background(PeaceTheme.vermilion.opacity(0.16), in: Capsule())
                                    .foregroundStyle(PeaceTheme.vermilion)
                            }
                        }
                        Text("\(ip) · \(wsState?.activeProfile.isEmpty == false ? (wsState?.activeProfile ?? "--") : "--")")
                            .font(.caption.monospaced())
                            .foregroundStyle(PeaceTheme.inkMuted)
                    }
                    Spacer()
                }
            }
            .buttonStyle(.plain)

            if store.workstations.count > 1 {
                Button(role: .destructive) {
                    store.removeWorkstation(ws.id)
                } label: {
                    Image(systemName: "trash")
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.inkMuted)
                        .padding(6)
                }
            }
        }
        .padding(11)
        .background(isSelected ? PeaceTheme.vermilion.opacity(0.06) : PeaceTheme.surfaceMuted.opacity(0.5))
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 12, style: .continuous)
                .stroke(isSelected ? PeaceTheme.vermilion.opacity(0.55) : Color.clear, lineWidth: 1)
        )
    }

    private var activeHostAccountsSection: some View {
        let hostName = activeSession?.displayHostName ?? store.state.hostName
        let sid = activeSession?.id ?? store.activeSessionID
        let accounts = (activeSession?.state?.accounts ?? store.state.accounts).sorted { lhs, rhs in
            if lhs.active != rhs.active { return lhs.active }
            return lhs.name < rhs.name
        }

        return VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text(store.tr("\(hostName) 账号租约管理", "Accounts on \(hostName)"))
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                    .lineLimit(1)
                Spacer()
                NavigationLink {
                    AccountsListView()
                } label: {
                    Text(store.tr("详情视图", "Full List"))
                        .font(.caption.weight(.semibold))
                }
            }

            ForEach(accounts) { account in
                fleetAccountCard(account, sessionID: sid)
            }
        }
    }

    private func fleetAccountCard(_ account: AccountProfile, sessionID: String) -> some View {
        let isFenced = account.leaseState == "fenced"
        let isRunning = !account.runningDesktopPID.isEmpty
        let title = account.displayName.isEmpty ? account.name : account.displayName
        let border = isFenced ? PeaceTheme.crimson.opacity(0.6) : (account.active ? PeaceTheme.vermilion : PeaceTheme.border)

        return VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .center, spacing: 10) {
                ZStack {
                    Circle()
                        .fill((isFenced ? PeaceTheme.crimson : (account.active ? PeaceTheme.vermilion : PeaceTheme.surfaceMuted)).opacity(isFenced || account.active ? 0.16 : 1))
                        .frame(width: 40, height: 40)
                    Text(String(title.prefix(1)).uppercased())
                        .font(.subheadline.weight(.bold))
                        .foregroundStyle(isFenced ? PeaceTheme.crimson : (account.active ? PeaceTheme.vermilion : PeaceTheme.ink))
                }
                .frame(width: 40, height: 40)

                VStack(alignment: .leading, spacing: 2) {
                    HStack(spacing: 6) {
                        Text(title)
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(PeaceTheme.ink)
                            .lineLimit(1)
                        if !account.planLabel.isEmpty {
                            Text(account.planLabel)
                                .font(.caption2.weight(.semibold))
                                .padding(.horizontal, 6)
                                .padding(.vertical, 2)
                                .background(PeaceTheme.surfaceMuted, in: Capsule())
                                .foregroundStyle(PeaceTheme.inkMuted)
                        }
                    }
                    Text(account.email.isEmpty ? account.name : account.email)
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.inkMuted)
                        .lineLimit(1)
                        .truncationMode(.middle)
                }

                Spacer()

                leaseBadge(account)
            }

            if isFenced && !account.fencedReason.isEmpty {
                Text(store.tr("隔离原因：\(account.fencedReason)", "Fence reason: \(account.fencedReason)"))
                    .font(.caption2)
                    .foregroundStyle(PeaceTheme.crimson)
            }

            if account.usage.hasPaidQuota {
                VStack(spacing: 6) {
                    if let fiveH = account.usage.fiveHour {
                        compactMeter(label: "5h", utilization: fiveH.utilization, resetText: fiveH.resetInText)
                    }
                    if let weekly = account.usage.weekly {
                        compactMeter(label: "7d", utilization: weekly.utilization, resetText: weekly.resetInText)
                    }
                }
            }

            HStack(spacing: 8) {
                if isFenced {
                    Button {
                        Task { await store.releaseFence(sessionID: sessionID, profile: account.name) }
                    } label: {
                        Text(store.tr("解除多机隔离", "Release Fence"))
                            .font(.caption.weight(.semibold))
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 8)
                            .background(PeaceTheme.emerald)
                            .foregroundStyle(.white)
                            .clipShape(RoundedRectangle(cornerRadius: 9, style: .continuous))
                    }
                    .disabled(store.isBusyAction)
                } else {
                    Button {
                        Task { await store.setActive(profile: account.name) }
                    } label: {
                        Text(account.active ? store.tr("当前使用中", "Active") : store.tr("设为主用", "Set Active"))
                            .font(.caption.weight(.semibold))
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 8)
                            .background(account.active ? PeaceTheme.surfaceMuted : PeaceTheme.vermilion)
                            .foregroundStyle(account.active ? PeaceTheme.inkMuted : .white)
                            .clipShape(RoundedRectangle(cornerRadius: 9, style: .continuous))
                    }
                    .disabled(account.active || store.isBusyAction)

                    Button {
                        Task { await store.fenceProfile(sessionID: sessionID, profile: account.name) }
                    } label: {
                        Image(systemName: "lock.fill")
                            .font(.caption.weight(.semibold))
                            .padding(.horizontal, 12)
                            .padding(.vertical, 8)
                            .background(PeaceTheme.crimson.opacity(0.12))
                            .foregroundStyle(PeaceTheme.crimson)
                            .clipShape(RoundedRectangle(cornerRadius: 9, style: .continuous))
                    }
                    .disabled(store.isBusyAction)
                    .accessibilityLabel(store.tr("远程隔离账号", "Fence Profile"))
                }

                if isRunning {
                    Button {
                        Task { await store.stopDesktop(profile: account.name) }
                    } label: {
                        Text(store.tr("停机", "Stop"))
                            .font(.caption.weight(.semibold))
                            .padding(.horizontal, 12)
                            .padding(.vertical, 8)
                            .background(PeaceTheme.surfaceMuted)
                            .foregroundStyle(PeaceTheme.crimson)
                            .clipShape(RoundedRectangle(cornerRadius: 9, style: .continuous))
                    }
                    .disabled(store.isBusyAction)
                } else if !isFenced {
                    Button {
                        Task { await store.launchDesktop(profile: account.name) }
                    } label: {
                        Text(store.tr("启动", "Launch"))
                            .font(.caption.weight(.semibold))
                            .padding(.horizontal, 12)
                            .padding(.vertical, 8)
                            .background(PeaceTheme.surfaceMuted)
                            .foregroundStyle(PeaceTheme.ink)
                            .clipShape(RoundedRectangle(cornerRadius: 9, style: .continuous))
                    }
                    .disabled(store.isBusyAction)
                }
            }
        }
        .atelierCard(borderColor: border)
    }

    private func leaseBadge(_ acc: AccountProfile) -> some View {
        let (title, color): (String, Color) = {
            if acc.leaseState == "fenced" { return (store.tr("FENCED", "FENCED"), PeaceTheme.crimson) }
            if acc.active || acc.leaseState == "active" { return (store.tr("ACTIVE", "ACTIVE"), PeaceTheme.emerald) }
            return (store.tr("STANDBY", "STANDBY"), PeaceTheme.inkMuted)
        }()
        return Text(title)
            .font(.caption2.weight(.bold))
            .padding(.horizontal, 7)
            .padding(.vertical, 3)
            .background(color.opacity(0.14), in: Capsule())
            .foregroundStyle(color)
    }

    private func compactMeter(label: String, utilization: Double, resetText: String?) -> some View {
        let clamped = min(max(utilization, 0), 100)
        let color: Color = clamped >= 85 ? PeaceTheme.crimson : (clamped >= 65 ? PeaceTheme.amber : PeaceTheme.vermilion)
        return HStack(spacing: 8) {
            Text(label)
                .font(.caption2.weight(.semibold))
                .foregroundStyle(PeaceTheme.inkMuted)
                .frame(width: 24, alignment: .leading)
            ProgressView(value: clamped, total: 100)
                .tint(color)
            Text("\(Int(clamped.rounded()))%")
                .font(.caption2.weight(.bold).monospacedDigit())
                .foregroundStyle(color)
            if let resetText, !resetText.isEmpty {
                Text(resetText)
                    .font(.caption2)
                    .foregroundStyle(PeaceTheme.inkMuted)
            }
        }
    }

    private var addWorkstationSheet: some View {
        NavigationStack {
            Form {
                Section(store.tr("扫码配对新工作站", "Scan Desktop QR")) {
                    Button {
                        showScanner = true
                    } label: {
                        Label(store.tr("打开相机扫一扫", "Scan Pairing QR Code"), systemImage: "qrcode.viewfinder")
                    }
                }
                Section(store.tr("或手动输入配对信息", "Or Enter Manually")) {
                    TextField("http://100.x.x.x:18900", text: $manualServerURL)
                        .keyboardType(.URL)
                        .autocapitalization(.none)
                        .autocorrectionDisabled()
                    TextField("PEACE-XXXX", text: $manualCode)
                        .autocapitalization(.allCharacters)
                        .autocorrectionDisabled()
                    Button(store.tr("接入该工作站", "Pair Workstation")) {
                        Task {
                            await store.pair(rawInput: "", manualServerURL: manualServerURL, manualCode: manualCode)
                            if store.errorMessage == nil {
                                manualServerURL = ""
                                manualCode = ""
                                showPairSheet = false
                            }
                        }
                    }
                    .disabled(manualServerURL.isEmpty || manualCode.isEmpty || store.isLoading)
                }
            }
            .navigationTitle(store.tr("添加工作站", "Add Workstation"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(store.tr("关闭", "Close")) { showPairSheet = false }
                }
            }
            .sheet(isPresented: $showScanner) {
                QRScannerView { scanned in
                    Task {
                        await store.pair(rawInput: scanned)
                        if store.errorMessage == nil {
                            showPairSheet = false
                        }
                    }
                }
            }
        }
    }

    private func errorBanner(_ message: String) -> some View {
        HStack(spacing: 8) {
            Image(systemName: "exclamationmark.triangle.fill")
                .foregroundStyle(PeaceTheme.crimson)
            Text(message)
                .font(.caption)
                .foregroundStyle(PeaceTheme.ink)
            Spacer()
            Button { store.clearError() } label: {
                Image(systemName: "xmark.circle.fill")
                    .foregroundStyle(PeaceTheme.inkMuted)
            }
        }
        .padding(12)
        .background(PeaceTheme.crimson.opacity(0.08))
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
    }
}
