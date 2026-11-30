import SwiftUI

struct MainTabView: View {
    @EnvironmentObject private var store: CockpitStore
    @Environment(\.scenePhase) private var scenePhase
    @State private var selectedTab: Int = 0

    var body: some View {
        VStack(spacing: 0) {
            topModeBanner

            TabView(selection: $selectedTab) {
                CockpitDashboardView(selectedTab: $selectedTab)
                    .tabItem {
                        Label(store.tr("总览", "Cockpit"), systemImage: "shield.checkered")
                    }
                    .tag(0)

                ChatSessionsView(chatStore: store.chatStore)
                    .tabItem {
                        Label(store.tr("对话", "Chat"), systemImage: "bubble.left.and.bubble.right.fill")
                    }
                    .tag(4)

                MobileShieldView()
                    .tabItem {
                        Label(store.tr("手机护盾", "Shield"), systemImage: "iphone.gen3.radiowaves.left.and.right")
                    }
                    .tag(1)

                FleetConsoleView()
                    .tabItem {
                        Label(store.tr("多机中控", "Fleet"), systemImage: "desktopcomputer")
                    }
                    .badge(store.conflicts.count)
                    .tag(2)

                SecurityGuardView()
                    .tabItem {
                        Label(store.tr("安全守护", "Guard"), systemImage: "checkmark.shield")
                    }
                    .badge(store.securityBadgeCount)
                    .tag(3)
            }
            .tint(PeaceTheme.vermilion)
        }
        .overlay(alignment: .bottom) {
            if let toast = store.toastMessage {
                HStack(spacing: 8) {
                    Image(systemName: "checkmark.circle.fill")
                        .foregroundStyle(PeaceTheme.emerald)
                    Text(toast)
                        .font(.caption.weight(.medium))
                        .foregroundStyle(PeaceTheme.ink)
                    Spacer(minLength: 0)
                }
                .id(toast)
                .padding(.horizontal, 14)
                .padding(.vertical, 10)
                .background(PeaceTheme.surface, in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                .overlay(
                    RoundedRectangle(cornerRadius: 12, style: .continuous)
                        .stroke(PeaceTheme.emerald.opacity(0.45), lineWidth: 1)
                )
                .shadow(color: .black.opacity(0.12), radius: 10, y: 3)
                .padding(.horizontal, 16)
                .padding(.bottom, 96)
                .allowsHitTesting(false)
                .transition(.opacity)
            }
        }
        .animation(.easeInOut(duration: 0.2), value: store.toastMessage)
        .onAppear {
            store.startPollingIfNeeded()
        }
        .onDisappear {
            store.stopPolling()
        }
        .onChange(of: scenePhase) { _, phase in
            if phase == .active {
                store.startPollingIfNeeded()
            } else if phase == .background {
                store.stopPolling()
            }
        }
    }

    @ViewBuilder
    private var topModeBanner: some View {
        if store.mode.isDemo {
            HStack(spacing: 8) {
                Image(systemName: "sparkles")
                    .font(.caption.weight(.bold))
                Text(store.tr("互动演示模式 · 状态修改仅在本地沙盒生效",
                              "Interactive Demo Mode · Local sandbox state"))
                    .font(.caption.weight(.medium))
                    .lineLimit(1)
                Spacer()
                Button(store.tr("去配对", "Pair PC")) {
                    store.exitDemoToPair()
                }
                .font(.caption.weight(.bold))
                .padding(.horizontal, 10)
                .padding(.vertical, 4)
                .background(.white.opacity(0.22), in: Capsule())
            }
            .foregroundStyle(.white)
            .padding(.horizontal, 14)
            .padding(.vertical, 8)
            .background(PeaceTheme.navy)
        } else if store.isOffline {
            HStack(spacing: 8) {
                Image(systemName: "wifi.slash")
                    .font(.caption.weight(.bold))
                Text(store.tr("暂与电脑端失联，正在后台自动重连…",
                              "Workstation unreachable, retrying…"))
                    .font(.caption.weight(.medium))
                    .lineLimit(1)
                Spacer()
                Button(store.tr("立即重连", "Retry")) {
                    Task { await store.refresh(forceProbe: false, silent: false) }
                }
                .font(.caption.weight(.bold))
                .padding(.horizontal, 10)
                .padding(.vertical, 4)
                .background(.white.opacity(0.24), in: Capsule())
            }
            .foregroundStyle(.white)
            .padding(.horizontal, 14)
            .padding(.vertical, 8)
            .background(PeaceTheme.amber)
        }
    }
}
