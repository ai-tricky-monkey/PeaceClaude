import SwiftUI

struct SecurityGuardView: View {
    @EnvironmentObject private var store: CockpitStore

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 14) {
                    if let err = store.errorMessage {
                        errorBanner(err)
                    }

                    approvalsSection

                    alertsSection

                    policyControlsCard
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 14)
            }
            .background(PeaceTheme.paper.ignoresSafeArea())
            .refreshable {
                await store.refresh(forceProbe: false)
            }
            .navigationTitle(store.tr("带外安全守护", "OOB Security Guard"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    NavigationLink {
                        SettingsConnectionView()
                    } label: {
                        Image(systemName: "gearshape")
                    }
                    .accessibilityLabel(store.tr("连接与系统设置", "Connection & Settings"))
                }
            }
        }
    }

    private var approvalsSection: some View {
        let pending = store.allPendingApprovals
        return VStack(alignment: .leading, spacing: 12) {
            HStack {
                Label(store.tr("FaceID 带外二次审批队列", "Out-of-Band Face ID Queue"), systemImage: "faceid")
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                Spacer()
                Text("\(pending.count)")
                    .font(.caption2.weight(.bold).monospacedDigit())
                    .padding(.horizontal, 8)
                    .padding(.vertical, 3)
                    .background((pending.isEmpty ? PeaceTheme.inkMuted : PeaceTheme.vermilion).opacity(0.14), in: Capsule())
                    .foregroundStyle(pending.isEmpty ? PeaceTheme.inkMuted : PeaceTheme.vermilion)
            }

            if pending.isEmpty {
                Text(store.tr(
                    "当前无待审批请求。开启“敏感操作 FaceID 二次审批”后，桌面端解除熔断或关闭浏览器 PAC 必须经你在此确认。",
                    "No pending approvals. When enabled, unlocking fail-closed gates or disabling desktop PAC requires your Face ID confirmation here."
                ))
                .font(.caption)
                .foregroundStyle(PeaceTheme.inkMuted)
            } else {
                ForEach(pending, id: \.approval.id) { item in
                    approvalCard(session: item.session, req: item.approval)
                }
            }
        }
        .atelierCard(borderColor: pending.isEmpty ? PeaceTheme.border : PeaceTheme.vermilion.opacity(0.6))
    }

    private func approvalCard(session: WorkstationSession, req: ApprovalRequest) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text(session.displayHostName)
                    .font(.caption2.weight(.bold))
                    .padding(.horizontal, 7)
                    .padding(.vertical, 3)
                    .background(PeaceTheme.navy.opacity(0.12), in: Capsule())
                    .foregroundStyle(PeaceTheme.navy)
                Spacer()
                Text(req.action)
                    .font(.caption2.monospaced())
                    .foregroundStyle(PeaceTheme.amber)
            }

            Text(req.summary)
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(PeaceTheme.ink)
            if !req.detail.isEmpty {
                Text(req.detail)
                    .font(.caption)
                    .foregroundStyle(PeaceTheme.inkMuted)
            }

            HStack(spacing: 10) {
                Button {
                    Task { await store.denyRequest(sessionID: session.id, request: req) }
                } label: {
                    Text(store.tr("拒绝拦截", "Deny"))
                        .font(.caption.weight(.semibold))
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 9)
                        .background(PeaceTheme.crimson.opacity(0.12))
                        .foregroundStyle(PeaceTheme.crimson)
                        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                }
                .disabled(store.isBusyAction)

                Button {
                    Task { await store.approveRequest(sessionID: session.id, request: req) }
                } label: {
                    HStack(spacing: 6) {
                        Image(systemName: "faceid")
                        Text(store.tr("FaceID 批准放行", "Approve with Face ID"))
                    }
                    .font(.caption.weight(.semibold))
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 9)
                    .background(PeaceTheme.emerald)
                    .foregroundStyle(.white)
                    .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                }
                .disabled(store.isBusyAction)
            }
        }
        .padding(12)
        .background(PeaceTheme.surfaceMuted.opacity(0.6))
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
    }

    private var alertsSection: some View {
        let alerts = store.allActiveAlerts
        return VStack(alignment: .leading, spacing: 12) {
            HStack {
                Label(store.tr("高信号安全与限额告警", "High-Signal Security Alerts"), systemImage: "bell.badge.fill")
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                Spacer()
                Text("\(alerts.count)")
                    .font(.caption2.weight(.bold).monospacedDigit())
                    .padding(.horizontal, 8)
                    .padding(.vertical, 3)
                    .background((alerts.isEmpty ? PeaceTheme.emerald : PeaceTheme.crimson).opacity(0.14), in: Capsule())
                    .foregroundStyle(alerts.isEmpty ? PeaceTheme.emerald : PeaceTheme.crimson)
            }

            if alerts.isEmpty {
                HStack(spacing: 8) {
                    Image(systemName: "checkmark.seal.fill")
                        .foregroundStyle(PeaceTheme.emerald)
                    Text(store.tr("未发现出口漂移、宿主机直连或限额预警", "All workstations clear — no drift, leaks or quota alerts"))
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
                .padding(.vertical, 4)
            } else {
                ForEach(alerts, id: \.alert.id) { item in
                    alertRow(session: item.session, alert: item.alert)
                }
            }
        }
        .atelierCard()
    }

    private func alertRow(session: WorkstationSession, alert: SecurityAlert) -> some View {
        let tint: Color = alert.severity == "critical" ? PeaceTheme.crimson : PeaceTheme.amber

        return VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text(alert.severity.uppercased())
                    .font(.caption2.weight(.bold))
                    .padding(.horizontal, 6)
                    .padding(.vertical, 2)
                    .background(tint.opacity(0.14), in: Capsule())
                    .foregroundStyle(tint)
                Text(session.displayHostName)
                    .font(.caption2.weight(.medium))
                    .foregroundStyle(PeaceTheme.inkMuted)
                Spacer()
                Button {
                    Task { await store.ackAlert(sessionID: session.id, alert: alert) }
                } label: {
                    Text(store.tr("已读关闭", "Ack"))
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
                .disabled(store.isBusyAction)
            }

            Text(alert.title)
                .font(.caption.weight(.bold))
                .foregroundStyle(PeaceTheme.ink)
            Text(alert.detail)
                .font(.caption2)
                .foregroundStyle(PeaceTheme.inkMuted)

            if alert.category == "quota_high" {
                Button {
                    Task { await store.switchToFallbackProAccount(sessionID: session.id) }
                } label: {
                    Label(store.tr("一键切换至低负载备用 Pro 号", "Switch to Standby Pro Account"), systemImage: "arrow.triangle.2.circlepath")
                        .font(.caption2.weight(.semibold))
                        .padding(.horizontal, 10)
                        .padding(.vertical, 6)
                        .background(PeaceTheme.vermilion)
                        .foregroundStyle(.white)
                        .clipShape(Capsule())
                }
                .disabled(store.isBusyAction)
            } else if alert.category == "host_direct_leak" || alert.category == "egress_drift" {
                Button {
                    Task { await store.toggleGateLock(sessionID: session.id) }
                } label: {
                    Label(store.tr("远程确认锁止出站网关", "Confirm Remote Lock"), systemImage: "hand.raised.fill")
                        .font(.caption2.weight(.semibold))
                        .padding(.horizontal, 10)
                        .padding(.vertical, 6)
                        .background(PeaceTheme.crimson)
                        .foregroundStyle(.white)
                        .clipShape(Capsule())
                }
                .disabled(store.isBusyAction)
            }
        }
        .padding(11)
        .background(tint.opacity(0.06))
        .clipShape(RoundedRectangle(cornerRadius: 11, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 11, style: .continuous)
                .stroke(tint.opacity(0.35), lineWidth: 1)
        )
    }

    private var policyControlsCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(store.tr("带外安全策略与工作站设置", "Out-of-Band Security Policy"))
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(PeaceTheme.ink)

            Toggle(isOn: Binding(
                get: { store.state.requireMobileApproval },
                set: { newValue in Task { await store.setMobileApproval(enabled: newValue) } }
            )) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(store.tr("敏感操作须经手机 FaceID 二次审批", "Require Mobile Face ID for Sensitive Actions"))
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(PeaceTheme.ink)
                    Text(store.tr("解除出口熔断、关闭浏览器 PAC 时挂起并等待 iPhone 同意", "Holds gate unlock & PAC disable until approved via Face ID"))
                        .font(.caption2)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
            }
            .tint(PeaceTheme.vermilion)
            .disabled(store.isBusyAction)

            Divider()

            NavigationLink {
                SettingsConnectionView()
            } label: {
                HStack {
                    Label(store.tr("连接详情、桌面 UI 锁定与隐私声明 (v0.3.0)", "Connection, Desktop Lock & Privacy (v0.3.0)"), systemImage: "slider.horizontal.3")
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(PeaceTheme.ink)
                    Spacer()
                    Image(systemName: "chevron.right")
                        .font(.caption2)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
            }
        }
        .atelierCard()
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
