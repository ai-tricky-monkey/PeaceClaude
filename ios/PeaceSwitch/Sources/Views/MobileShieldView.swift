import SwiftUI

struct MobileShieldView: View {
    @EnvironmentObject private var store: CockpitStore
    @State private var showDomainsDetail = false

    private var profile: MobileEgressProfile? {
        store.shieldManager.syncedProfile
    }

    private var summary: MobileEgressSummary? {
        store.state.mobileEgressSummary
    }

    private var isTunnelActive: Bool {
        store.shieldManager.tunnelState.isActive
    }

    private var upstreamMode: String {
        profile?.upstream.mode ?? summary?.upstreamMode ?? "local-proxy"
    }

    private var directReachable: Bool {
        profile?.upstream.directReachable ?? summary?.directReachable ?? false
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 14) {
                    if let err = store.errorMessage {
                        errorBanner(err)
                    }

                    shieldStatusHeroCard

                    syncAndReachabilityCard

                    splitRoutingGuaranteeCard

                    if let profile {
                        syncedScopeDetailsCard(profile)
                    }
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 14)
            }
            .background(PeaceTheme.paper.ignoresSafeArea())
            .navigationTitle(store.tr("手机静态 IP 护盾", "Mobile Static Shield"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button {
                        Task { await store.syncMobileEgressWithBiometrics() }
                    } label: {
                        Image(systemName: "faceid")
                    }
                    .disabled(store.isBusyAction)
                    .accessibilityLabel(store.tr("通过 FaceID 同步出口", "Sync Egress via FaceID"))
                }
            }
        }
    }

    private var shieldStatusHeroCard: some View {
        let statusTint: Color = isTunnelActive ? PeaceTheme.emerald : (profile != nil ? PeaceTheme.navy : PeaceTheme.amber)
        let activeIP = [
            profile?.expectedIP,
            store.state.gate.lastProbe?.egressIP,
            store.state.gate.lastGood?.egressIP,
            summary?.expectedEgressIP
        ]
        .compactMap { $0 }
        .first(where: { !$0.isEmpty }) ?? "--"

        return VStack(alignment: .leading, spacing: 14) {
            HStack {
                HStack(spacing: 8) {
                    Circle()
                        .fill(statusTint)
                        .frame(width: 11, height: 11)
                    Text(tunnelStatusTitle)
                        .font(.headline)
                        .foregroundStyle(statusTint)
                }
                Spacer()
                Text(store.tr("Fail-Closed 黑洞", "Fail-Closed"))
                    .font(.caption2.weight(.bold))
                    .padding(.horizontal, 8)
                    .padding(.vertical, 4)
                    .background(PeaceTheme.emerald.opacity(0.12), in: Capsule())
                    .foregroundStyle(PeaceTheme.emerald)
            }

            VStack(alignment: .leading, spacing: 4) {
                Text(store.tr("iPhone 对齐静态出口 IP（与工作站同源）", "Synced Static Egress IP (Same as Workstation)"))
                    .font(.caption)
                    .foregroundStyle(PeaceTheme.inkMuted)
                Text(activeIP.isEmpty ? "--" : activeIP)
                    .font(.system(size: 26, weight: .bold, design: .monospaced))
                    .foregroundStyle(PeaceTheme.ink)
            }

            if let profile {
                HStack(spacing: 12) {
                    Label("\(profile.country.isEmpty ? "--" : profile.country) · \(profile.city.isEmpty ? "--" : profile.city)", systemImage: "globe.americas.fill")
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.inkMuted)
                    Label(profile.timezone.isEmpty ? "--" : profile.timezone, systemImage: "clock")
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
            }

            Button {
                Task {
                    if profile == nil {
                        await store.syncMobileEgressWithBiometrics()
                    }
                    if store.shieldManager.syncedProfile != nil {
                        await store.toggleMobileShield()
                    }
                }
            } label: {
                HStack(spacing: 8) {
                    Image(systemName: isTunnelActive ? "shield.slash.fill" : "shield.lefthalf.filled")
                    Text(primaryButtonTitle)
                        .fontWeight(.semibold)
                }
                .frame(maxWidth: .infinity)
                .padding(.vertical, 13)
                .background(isTunnelActive ? PeaceTheme.crimson : (directReachable ? PeaceTheme.emerald : PeaceTheme.vermilion))
                .foregroundStyle(.white)
                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            }
            .disabled(store.isBusyAction || store.shieldManager.isBusy)
        }
        .atelierCard(borderColor: isTunnelActive ? PeaceTheme.emerald.opacity(0.55) : PeaceTheme.border)
    }

    private var syncAndReachabilityCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text(store.tr("工作站静态出口同步（Keychain）", "Keychain Egress Sync"))
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                Spacer()
                Text(upstreamMode)
                    .font(.caption.monospaced())
                    .padding(.horizontal, 8)
                    .padding(.vertical, 3)
                    .background(PeaceTheme.surfaceMuted, in: Capsule())
                    .foregroundStyle(PeaceTheme.inkMuted)
            }

            if !directReachable {
                HStack(alignment: .top, spacing: 8) {
                    Image(systemName: "exclamationmark.triangle.fill")
                        .foregroundStyle(PeaceTheme.amber)
                    Text(summary?.note.isEmpty == false
                         ? (summary?.note ?? "")
                         : store.tr(
                            "当前工作站采用本机 local-proxy 模式，iPhone 无法直连静态代理；请在桌面端切换为 direct-socks5 / direct-http 后同步。",
                            "Workstation uses local-proxy mode; switch to direct-socks5 or direct-http on desktop before syncing to iPhone."
                         ))
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.ink)
                }
                .padding(10)
                .background(PeaceTheme.amber.opacity(0.1))
                .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
            } else if let profile {
                let hostDisplay = profile.hostName.isEmpty ? store.state.hostName : profile.hostName
                HStack {
                    Text(store.tr("已同步主机：\(hostDisplay)", "Synced from \(hostDisplay)"))
                        .font(.caption.weight(.medium))
                        .foregroundStyle(PeaceTheme.ink)
                    Spacer()
                    Text("\(profile.upstream.host):\(String(profile.upstream.port))")
                        .font(.caption.monospaced())
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
                Text(store.tr(
                    "已安全写入 iOS Keychain 共享容器（绝不落地明文 UserDefaults）；SOCKS5 模式内建本机 ATYP=0x03 远端 DNS 防泄露桥。",
                    "Credentials stored in iOS Keychain only; SOCKS5 mode uses an in-extension loopback CONNECT bridge with ATYP=0x03 remote DNS."
                ))
                .font(.caption)
                .foregroundStyle(PeaceTheme.inkMuted)
            }

            let packs = profile?.enabledProviderPacks ?? summary?.enabledProviderPacks ?? ["claude"]
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 6) {
                    ForEach(packs, id: \.self) { pack in
                        Text(pack.uppercased())
                            .font(.caption2.weight(.bold))
                            .padding(.horizontal, 9)
                            .padding(.vertical, 4)
                            .background(PeaceTheme.vermilion.opacity(0.12), in: Capsule())
                            .foregroundStyle(PeaceTheme.vermilion)
                    }
                }
            }

            Button {
                Task { await store.syncMobileEgressWithBiometrics() }
            } label: {
                HStack(spacing: 8) {
                    Image(systemName: "faceid")
                    Text(store.tr("FaceID 验证并从当前工作站同步", "Verify Face ID & Sync from Workstation"))
                        .fontWeight(.semibold)
                }
                .frame(maxWidth: .infinity)
                .padding(.vertical, 11)
                .background(PeaceTheme.surfaceMuted)
                .foregroundStyle(PeaceTheme.ink)
                .clipShape(RoundedRectangle(cornerRadius: 11, style: .continuous))
            }
            .disabled(store.isBusyAction)

            if MobileShieldManager.isSimulatorEnvironment && !store.mode.isDemo {
                Text(store.tr(
                    "模拟器环境：支持实时同步配置与校验静态出口；系统级 NEPacketTunnelProvider 隧道仅支持签名真机开启。",
                    "Simulator note: Egress verification & Keychain sync run live; NEPacketTunnelProvider requires a physical iOS device."
                ))
                .font(.caption2)
                .foregroundStyle(PeaceTheme.inkMuted)
            }
        }
        .atelierCard()
    }

    private var splitRoutingGuaranteeCard: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(store.tr("出差/通勤防封号按需分流原则", "On-Demand Domain Scoping"))
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(PeaceTheme.ink)

            routeRuleRow(
                icon: "checkmark.shield.fill",
                tint: PeaceTheme.emerald,
                title: store.tr("AI 域包强制走静态住宅 IP（Fail-Closed）", "AI Domains -> Static IP Only (Fail-Closed)"),
                detail: store.tr("Claude App / Safari claude.ai / Codex / Gemini 等与桌面工作站出口严格同 IP；隧道断开时黑洞拦截，绝不回落手机蜂窝直连。", "Claude, Codex, Gemini traffic pins to desktop static IP; drops to loopback blackhole if upstream fails.")
            )
            routeRuleRow(
                icon: "bolt.horizontal.fill",
                tint: PeaceTheme.navy,
                title: store.tr("日常沟通与系统认证直连", "Feishu / WeChat / Apple / Google -> DIRECT"),
                detail: store.tr("飞书、微信、iCloud、accounts.google.com 等直接放行，既不卡顿也不污染静态 IP 信誉。", "General messaging and OAuth logins stay direct without touching your residential node.")
            )
        }
        .atelierCard()
    }

    private func syncedScopeDetailsCard(_ profile: MobileEgressProfile) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Button {
                withAnimation(.easeInOut(duration: 0.2)) {
                    showDomainsDetail.toggle()
                }
            } label: {
                HStack {
                    Text(store.tr(
                        "分流规则明细（\(profile.protectedDomains.count) 个代理域名 · \(profile.directDomains.count) 个直连白名单）",
                        "Routing Rules (\(profile.protectedDomains.count) proxied · \(profile.directDomains.count) direct)"
                    ))
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                    Spacer()
                    Image(systemName: showDomainsDetail ? "chevron.up" : "chevron.down")
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
            }

            if showDomainsDetail {
                Divider()
                Text(store.tr("强制经由静态出口域名：", "Proxied AI Domains:"))
                    .font(.caption2.weight(.bold))
                    .foregroundStyle(PeaceTheme.vermilion)
                Text(profile.protectedDomains.joined(separator: ", "))
                    .font(.caption.monospaced())
                    .foregroundStyle(PeaceTheme.inkMuted)

                Text(store.tr("显式直连白名单：", "Explicit DIRECT Domains:"))
                    .font(.caption2.weight(.bold))
                    .foregroundStyle(PeaceTheme.emerald)
                    .padding(.top, 4)
                Text(profile.directDomains.joined(separator: ", "))
                    .font(.caption.monospaced())
                    .foregroundStyle(PeaceTheme.inkMuted)
            }
        }
        .atelierCard()
    }

    private func routeRuleRow(icon: String, tint: Color, title: String, detail: String) -> some View {
        HStack(alignment: .top, spacing: 10) {
            Image(systemName: icon)
                .foregroundStyle(tint)
                .padding(.top, 2)
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                Text(detail)
                    .font(.caption2)
                    .foregroundStyle(PeaceTheme.inkMuted)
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

    private var tunnelStatusTitle: String {
        switch store.shieldManager.tunnelState {
        case .notConfigured: return store.tr("护盾未同步", "Shield Not Configured")
        case .disconnected: return store.tr("规则已就绪（待机）", "Synced (Standby)")
        case .connecting: return store.tr("正在接管 AI 流量…", "Connecting Tunnel…")
        case .connected: return store.tr("手机 AI 静默护航中", "Static Shield Active")
        case .reasserting: return store.tr("网络切换重建中…", "Reasserting Tunnel…")
        case .disconnecting: return store.tr("正在断开隧道…", "Disconnecting…")
        case .error(let msg): return store.tr("隧道异常：\(msg)", "Tunnel Error: \(msg)")
        }
    }

    private var primaryButtonTitle: String {
        if isTunnelActive {
            return store.tr("关闭手机静态 IP 护盾", "Stop Mobile Static Shield")
        }
        if profile == nil {
            return store.tr("FaceID 同步并开启护盾", "Sync via Face ID & Enable")
        }
        return store.tr("开启手机 AI 静态 IP 护盾", "Enable Mobile Static Shield")
    }
}
