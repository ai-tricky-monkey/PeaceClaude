import Foundation
import UIKit

/// Interactive offline simulation engine so App Store reviewers and new users
/// can test every PeaceSwitch workflow (including P0 Mobile Shield & P1 Fleet/Approval Guard)
/// without pairing a live workstation.
struct DemoStateEngine {
    static func initialState() -> PeaceState {
        let nowISO = ISO8601DateFormatter().string(from: Date())
        let expiresISO = ISO8601DateFormatter().string(from: Date().addingTimeInterval(110))
        let sampleProbe = ProbeResult(
            checkedAt: nowISO,
            ok: true,
            egressIP: "198.51.100.42",
            country: "United States",
            region: "Wyoming",
            city: "Cheyenne",
            timezone: "America/Denver",
            asn: 396982,
            isp: "Static Residential ISP (Demo)",
            latencyMS: 86,
            failureReason: ""
        )
        return PeaceState(
            version: "0.3.0",
            platform: "darwin",
            hostID: "host-demo-studio01",
            hostName: "studio-macbook.local (Demo)",
            activeProfile: "alpha-studio",
            uiLocked: false,
            requireMobileApproval: true,
            gate: GateState(
                open: true,
                manualLock: false,
                lockReason: "",
                activeStreams: 3,
                effectiveTimezone: "America/Denver",
                effectiveLanguage: "en-US",
                effectiveLocale: "en_US",
                lastProbe: sampleProbe,
                lastGood: sampleProbe
            ),
            stats: TrafficStats(
                proxiedRequests: 482,
                blockedFailclosed: 2,
                blockedTelemetry: 19,
                leakCount: 0
            ),
            upstreamRoute: UpstreamRoute(
                bypassEnabled: true,
                configuredInterface: "en0",
                activeInterface: "en0",
                boundPhysical: true,
                usingFallback: false,
                fallbackReason: nil,
                skippedReason: nil
            ),
            mobileEgressSummary: MobileEgressSummary(
                allowSync: true,
                upstreamMode: "direct-socks5",
                upstreamHost: "203.0.113.88",
                upstreamPort: 1080,
                directReachable: true,
                expectedEgressIP: "198.51.100.42",
                enabledProviderPacks: ["claude", "openai", "gemini", "cursor"],
                protectedDomainCount: 18,
                timezone: "America/Denver",
                locale: "en_US",
                note: ""
            ),
            browserPAC: BrowserPAC(
                pacURL: "http://127.0.0.1:18899/peaceclaude.pac",
                systemPACEnabled: true,
                currentPACURL: "http://127.0.0.1:18899/peaceclaude.pac",
                activeServices: ["Wi-Fi"],
                matchesPeaceclaude: true,
                note: "Browser PAC active for scoped Claude domains only."
            ),
            doctorSummary: DoctorSummary(
                score: 100,
                grade: "safe",
                criticalPassed: 11,
                criticalTotal: 11
            ),
            accounts: [
                AccountProfile(
                    name: "alpha-studio",
                    displayName: "Alpha Studio",
                    active: true,
                    activated: true,
                    runningDesktopPID: "41221",
                    planLabel: "Pro",
                    email: "alpha.demo@example.test",
                    emailHash: "a1b2c3d4e5f6",
                    leaseState: "active",
                    fencedReason: "",
                    accountAgeText: "Registered 11mo ago (isolated slot)",
                    usage: UsageData(
                        profile: "alpha-studio",
                        status: "ok",
                        source: "oauth_api",
                        subscriptionType: "Pro",
                        fetchedAt: nowISO,
                        fiveHour: UsageWindow(
                            key: "five_hour",
                            label: "5-Hour Window",
                            utilization: 88,
                            resetsAt: nil,
                            resetInText: "1h 12m"
                        ),
                        weekly: UsageWindow(
                            key: "weekly",
                            label: "Weekly Quota",
                            utilization: 61,
                            resetsAt: nil,
                            resetInText: "Thu 14:00"
                        )
                    )
                ),
                AccountProfile(
                    name: "beta-research",
                    displayName: "Beta Research",
                    active: false,
                    activated: true,
                    runningDesktopPID: "",
                    planLabel: "Max 5x",
                    email: "beta.demo@example.test",
                    emailHash: "b2c3d4e5f6a1",
                    leaseState: "standby",
                    fencedReason: "",
                    accountAgeText: "Registered 6mo ago (isolated slot)",
                    usage: UsageData(
                        profile: "beta-research",
                        status: "ok",
                        source: "oauth_api",
                        subscriptionType: "Max 5x",
                        fetchedAt: nowISO,
                        fiveHour: UsageWindow(
                            key: "five_hour",
                            label: "5-Hour Window",
                            utilization: 12,
                            resetsAt: nil,
                            resetInText: "4h 50m"
                        ),
                        weekly: UsageWindow(
                            key: "weekly",
                            label: "Weekly Quota",
                            utilization: 19,
                            resetsAt: nil,
                            resetInText: "Mon 09:00"
                        )
                    )
                ),
                AccountProfile(
                    name: "gamma-free",
                    displayName: "Gamma Free",
                    active: false,
                    activated: true,
                    runningDesktopPID: "",
                    planLabel: "Free",
                    email: "gamma.demo@example.test",
                    emailHash: "c3d4e5f6a1b2",
                    leaseState: "standby",
                    fencedReason: "",
                    accountAgeText: "Free standby slot",
                    usage: UsageData(
                        profile: "gamma-free",
                        status: "ok",
                        source: "none",
                        subscriptionType: "Free",
                        fetchedAt: nowISO,
                        fiveHour: nil,
                        weekly: nil
                    )
                )
            ],
            alerts: [
                SecurityAlert(
                    seq: 1,
                    id: "alt-demo-quota",
                    severity: "warning",
                    category: "quota_high",
                    title: "账号 Alpha Studio 配额已达 88%",
                    detail: "5-Hour 配额接近限流阈值，建议一键切换至备用账号 Beta Max（仅占用 12%）。",
                    profile: "alpha-studio",
                    createdAt: nowISO,
                    acknowledged: false
                )
            ],
            pendingApprovals: [
                ApprovalRequest(
                    id: "apr-demo-pac01",
                    action: "disable_pac",
                    summary: "桌面端请求关闭系统浏览器 PAC 盾牌",
                    detail: "关闭系统 PAC 可能导致系统浏览器直连风险，请使用 FaceID 审批后放行。",
                    requestedBy: "local_console",
                    status: "pending",
                    createdAt: nowISO,
                    expiresAt: expiresISO
                )
            ]
        )
    }

    /// Dual-workstation fleet state illustrating cross-host Split-IP conflict detection & handoff.
    static func initialWorkstations() -> [WorkstationSession] {
        let now = Date()
        let nowISO = ISO8601DateFormatter().string(from: now)
        let primaryState = initialState()
        let primaryRec = PairingRecord(
            baseURL: "https://demo-studio.peaceclaude.local",
            bearerToken: "demo-token-studio",
            deviceID: "demo-studio-01",
            deviceName: "MacBook Studio (Demo)",
            pairedAt: now
        )

        let secondaryProbe = ProbeResult(
            checkedAt: nowISO,
            ok: true,
            egressIP: "203.0.113.77",
            country: "Japan",
            region: "Tokyo",
            city: "Tokyo",
            timezone: "Asia/Tokyo",
            asn: 2516,
            isp: "KDDI Static Fiber (Demo)",
            latencyMS: 42,
            failureReason: ""
        )
        let secondaryState = PeaceState(
            version: "0.3.0",
            platform: "darwin",
            hostID: "host-demo-mini02",
            hostName: "build-macmini.local (Demo)",
            activeProfile: "alpha-studio",
            uiLocked: false,
            requireMobileApproval: false,
            gate: GateState(
                open: true,
                manualLock: false,
                lockReason: "",
                activeStreams: 1,
                effectiveTimezone: "Asia/Tokyo",
                effectiveLanguage: "en-US",
                effectiveLocale: "en_US",
                lastProbe: secondaryProbe,
                lastGood: secondaryProbe
            ),
            stats: TrafficStats(proxiedRequests: 146, blockedFailclosed: 0, blockedTelemetry: 6, leakCount: 0),
            upstreamRoute: UpstreamRoute(bypassEnabled: false, configuredInterface: nil, activeInterface: "en1", boundPhysical: true),
            mobileEgressSummary: MobileEgressSummary(
                allowSync: true,
                upstreamMode: "direct-http",
                upstreamHost: "203.0.113.77",
                upstreamPort: 8443,
                directReachable: true,
                expectedEgressIP: "203.0.113.77",
                enabledProviderPacks: ["claude", "cursor"],
                protectedDomainCount: 11,
                timezone: "Asia/Tokyo",
                locale: "en_US",
                note: ""
            ),
            browserPAC: BrowserPAC(
                pacURL: "http://127.0.0.1:18899/peaceclaude.pac",
                systemPACEnabled: true,
                currentPACURL: "http://127.0.0.1:18899/peaceclaude.pac",
                activeServices: ["Ethernet"],
                matchesPeaceclaude: true,
                note: "Scoped Claude domains protected"
            ),
            doctorSummary: DoctorSummary(score: 100, grade: "safe", criticalPassed: 11, criticalTotal: 11),
            accounts: [
                AccountProfile(
                    name: "alpha-studio",
                    displayName: "Alpha Studio",
                    active: true,
                    activated: true,
                    runningDesktopPID: "7820",
                    planLabel: "Pro",
                    email: "alpha.demo@example.test",
                    emailHash: "a1b2c3d4e5f6",
                    leaseState: "active",
                    fencedReason: "",
                    accountAgeText: "Registered 11mo ago (synced slot)",
                    usage: primaryState.accounts[0].usage
                ),
                AccountProfile(
                    name: "beta-research",
                    displayName: "Beta Research",
                    active: false,
                    activated: true,
                    runningDesktopPID: "",
                    planLabel: "Max 5x",
                    email: "beta.demo@example.test",
                    emailHash: "b2c3d4e5f6a1",
                    leaseState: "standby",
                    fencedReason: "",
                    accountAgeText: "Standby slot",
                    usage: primaryState.accounts[1].usage
                )
            ],
            alerts: [],
            pendingApprovals: []
        )
        let secondaryRec = PairingRecord(
            baseURL: "https://demo-mini.peaceclaude.local",
            bearerToken: "demo-token-mini",
            deviceID: "demo-mini-02",
            deviceName: "Mac mini Runner (Demo)",
            pairedAt: now
        )

        return [
            WorkstationSession(record: primaryRec, state: primaryState, isOffline: false, lastSyncedAt: now),
            WorkstationSession(record: secondaryRec, state: secondaryState, isOffline: false, lastSyncedAt: now)
        ]
    }

    static func demoEgressProfile(for state: PeaceState) -> MobileEgressProfile {
        let nowISO = ISO8601DateFormatter().string(from: Date())
        let summary = state.mobileEgressSummary ?? MobileEgressSummary()
        let host = summary.upstreamHost.isEmpty ? "203.0.113.88" : summary.upstreamHost
        let port = summary.upstreamPort > 0 ? summary.upstreamPort : 1080
        let mode = summary.upstreamMode == "local-proxy" ? "direct-socks5" : summary.upstreamMode
        let expectedIP = state.gate.lastProbe?.egressIP ?? summary.expectedEgressIP
        let packs = summary.enabledProviderPacks.isEmpty ? ["claude", "openai"] : summary.enabledProviderPacks
        let protectedDomains = [
            "claude.ai", "api.anthropic.com", "console.anthropic.com",
            "auth.anthropic.com", "claude.com", "statsig.anthropic.com",
            "api.openai.com", "chatgpt.com", "gemini.google.com", "api2.cursor.sh"
        ]
        let directDomains = [
            "accounts.google.com", "apple.com", "icloud.com",
            "feishu.cn", "larkoffice.com", "wechat.com", "qq.com"
        ]
        let proxyLine = state.gate.manualLock
            ? "PROXY 127.0.0.1:9"
            : (mode.contains("socks") ? "SOCKS5 \(host):\(port); SOCKS \(host):\(port)" : "PROXY \(host):\(port)")
        let pac = """
        // PeaceClaude Mobile PAC (iOS Fail-Closed Demo)
        function FindProxyForURL(url, host) {
          var PROXY = "\(proxyLine)";
          if (dnsDomainIs(host, ".claude.ai") || host === "claude.ai" || dnsDomainIs(host, ".anthropic.com")) return PROXY;
          if (dnsDomainIs(host, ".openai.com") || host === "chatgpt.com" || host === "gemini.google.com") return PROXY;
          return "DIRECT";
        }
        """
        return MobileEgressProfile(
            ok: true,
            hostID: state.hostID.isEmpty ? "host-demo-studio01" : state.hostID,
            hostName: state.hostName,
            version: 1,
            syncedAt: nowISO,
            upstream: MobileUpstreamPayload(
                mode: mode,
                host: host,
                port: port,
                username: "demo-static-user",
                password: "demo-secret-token",
                directReachable: true,
                note: ""
            ),
            expectedIP: expectedIP.isEmpty ? "198.51.100.42" : expectedIP,
            country: state.gate.lastProbe?.country ?? "United States",
            city: state.gate.lastProbe?.city ?? "Cheyenne",
            timezone: state.gate.effectiveTimezone.isEmpty ? "America/Denver" : state.gate.effectiveTimezone,
            language: state.gate.effectiveLanguage.isEmpty ? "en-US" : state.gate.effectiveLanguage,
            locale: state.gate.effectiveLocale.isEmpty ? "en_US" : state.gate.effectiveLocale,
            enabledProviderPacks: packs,
            protectedDomains: protectedDomains,
            directDomains: directDomains,
            failClosed: true,
            pacScript: pac
        )
    }

    static func apply(action: ActionRequest, to state: PeaceState) -> PeaceState {
        var next = state
        switch action.action {
        case "set_active":
            if let profile = action.profile,
               let target = next.accounts.first(where: { $0.name == profile }) {
                if target.leaseState == "fenced" && action.releaseFence != true {
                    break
                }
                next.activeProfile = profile
                for i in next.accounts.indices {
                    if next.accounts[i].name == profile {
                        next.accounts[i].active = true
                        next.accounts[i].leaseState = "active"
                        next.accounts[i].fencedReason = ""
                    } else {
                        next.accounts[i].active = false
                        if next.accounts[i].leaseState == "active" {
                            next.accounts[i].leaseState = next.accounts[i].runningDesktopPID.isEmpty ? "standby" : "active"
                        }
                    }
                }
            }
        case "launch_desktop":
            if let profile = action.profile,
               let idx = next.accounts.firstIndex(where: { $0.name == profile }) {
                if next.accounts[idx].leaseState == "fenced" && action.releaseFence != true {
                    break
                }
                next.accounts[idx].leaseState = "active"
                next.accounts[idx].fencedReason = ""
                next.accounts[idx].runningDesktopPID = "48\(10 + idx)9"
                next.gate.activeStreams = max(1, next.gate.activeStreams + 1)
            }
        case "stop_desktop":
            if let profile = action.profile,
               let idx = next.accounts.firstIndex(where: { $0.name == profile }) {
                next.accounts[idx].runningDesktopPID = ""
                if !next.accounts[idx].active && next.accounts[idx].leaseState == "active" {
                    next.accounts[idx].leaseState = "standby"
                }
            }
        case "fence_profile":
            if let profile = action.profile,
               let idx = next.accounts.firstIndex(where: { $0.name == profile }) {
                next.accounts[idx].leaseState = "fenced"
                next.accounts[idx].active = false
                next.accounts[idx].runningDesktopPID = ""
                next.accounts[idx].fencedReason = action.reason ?? "Fenced by PeaceClaude anti-Split-IP"
            }
        case "release_fence":
            if let profile = action.profile,
               let idx = next.accounts.firstIndex(where: { $0.name == profile }) {
                if next.accounts[idx].leaseState == "fenced" {
                    next.accounts[idx].leaseState = "standby"
                }
                next.accounts[idx].fencedReason = ""
            }
        case "check_gate":
            let delta = Int64.random(in: -8...12)
            let lat = max(48, (next.gate.lastProbe?.latencyMS ?? 86) + delta)
            let nowISO = ISO8601DateFormatter().string(from: Date())
            if !next.gate.manualLock {
                next.gate.open = true
                next.gate.lastProbe?.checkedAt = nowISO
                next.gate.lastProbe?.latencyMS = lat
                next.stats.proxiedRequests += 1
            }
        case "lock_gate":
            next.gate.manualLock = true
            next.gate.open = false
            next.gate.lockReason = action.reason ?? "Manual emergency lock from PeaceClaude iOS"
            next.stats.blockedFailclosed += 1
        case "unlock_gate":
            next.gate.manualLock = false
            next.gate.open = true
            next.gate.lockReason = ""
            next.stats.proxiedRequests += 1
        case "lock_ui":
            if let explicit = action.locked {
                next.uiLocked = explicit
            } else {
                next.uiLocked.toggle()
            }
        case "toggle_pac":
            let nextEnabled = action.enabled ?? !next.browserPAC.systemPACEnabled
            next.browserPAC.systemPACEnabled = nextEnabled
            next.browserPAC.matchesPeaceclaude = nextEnabled
            next.browserPAC.currentPACURL = nextEnabled ? next.browserPAC.pacURL : ""
            next.browserPAC.note = nextEnabled
                ? "Browser PAC active for scoped Claude domains only."
                : "System PAC disabled in demo mode."
        case "approve_request":
            if let aid = action.approvalID,
               let idx = next.pendingApprovals.firstIndex(where: { $0.id == aid }) {
                let req = next.pendingApprovals.remove(at: idx)
                if req.action == "unlock_gate" {
                    next.gate.manualLock = false
                    next.gate.open = true
                    next.gate.lockReason = ""
                } else if req.action == "disable_pac" {
                    next.browserPAC.systemPACEnabled = false
                    next.browserPAC.matchesPeaceclaude = false
                    next.browserPAC.currentPACURL = ""
                    next.browserPAC.note = "System PAC disabled after FaceID approval."
                }
            }
        case "deny_request":
            if let aid = action.approvalID {
                next.pendingApprovals.removeAll { $0.id == aid }
            }
        case "ack_alert":
            if let alertID = action.alertID {
                next.alerts.removeAll { $0.id == alertID }
            }
        case "set_mobile_approval":
            if let enabled = action.enabled {
                next.requireMobileApproval = enabled
            }
        default:
            break
        }
        return next
    }

    // MARK: - Demo Remote Claude Chat Engine

    static func demoChatOptions() -> ChatOptionsResponse {
        ChatOptionsResponse(
            ok: true,
            activeProfile: "alpha-studio",
            claudeCLIReady: true,
            gateOpen: true,
            defaultCWD: "/Users/studio/.peaceclaude/mobile-chat",
            workspaces: [
                ChatWorkspaceOption(path: "/Users/studio/workspace/peaceclaude", name: "peaceclaude", sessionCount: 5, lastUsedAt: ISO8601DateFormatter().string(from: Date()), isDefault: false),
                ChatWorkspaceOption(path: "/Users/studio/workspace/agent-sdk", name: "agent-sdk", sessionCount: 2, lastUsedAt: ISO8601DateFormatter().string(from: Date().addingTimeInterval(-3600)), isDefault: false),
                ChatWorkspaceOption(path: "/Users/studio/.peaceclaude/mobile-chat", name: "随手对话沙盒 (mobile-chat)", sessionCount: 1, lastUsedAt: ISO8601DateFormatter().string(from: Date().addingTimeInterval(-7200)), isDefault: true)
            ],
            activeRuns: nil,
            models: [
                ChatModelOption(id: "default", label: "默认配置", desc: "跟随当前隔离档案设置"),
                ChatModelOption(id: "opus", label: "Claude Opus", desc: "最高推理深度与复杂代码架构"),
                ChatModelOption(id: "sonnet", label: "Claude Sonnet", desc: "均衡响应速度与工程能力"),
                ChatModelOption(id: "haiku", label: "Claude Haiku", desc: "极速轻量问答与日常检索")
            ],
            efforts: [
                ChatEffortOption(id: "low", label: "Low · 快速"),
                ChatEffortOption(id: "medium", label: "Medium · 均衡"),
                ChatEffortOption(id: "high", label: "High · 深度"),
                ChatEffortOption(id: "xhigh", label: "xHigh · 极深"),
                ChatEffortOption(id: "max", label: "Max · 极限")
            ],
            permissionModes: [
                ChatPermissionOption(id: "plan", label: "Plan · 只读规划", desc: "仅分析与制定方案，不改写文件或执行命令", dangerous: false),
                ChatPermissionOption(id: "default", label: "Default · 问答受控", desc: "安全问答与基础只读", dangerous: false),
                ChatPermissionOption(id: "acceptEdits", label: "Accept Edits · 自动编辑", desc: "允许直接修改工作区文件", dangerous: false),
                ChatPermissionOption(id: "auto", label: "Auto · 智能审批", desc: "由 Claude 分类器自动放行", dangerous: false),
                ChatPermissionOption(id: "bypassPermissions", label: "Bypass · 全放行模式", desc: "跳过全部文件与命令权限检查", dangerous: true)
            ]
        )
    }

    static func demoChatSessions() -> [ChatSessionSummary] {
        let now = Date()
        let fmt = ISO8601DateFormatter()
        return [
            ChatSessionSummary(
                id: "demo-sess-egress-001",
                title: "排查 Claude Code 静态出口与 Markdown 渲染汇总",
                preview: "已核验出口 IP 198.51.100.42 稳定，附上对比表格、代码片段与示例图。",
                cwd: "/Users/studio/workspace/peaceclaude",
                projectName: "peaceclaude",
                gitBranch: "main",
                model: "claude-opus-4-6",
                effort: "high",
                messageCount: 4,
                updatedAt: fmt.string(from: now.addingTimeInterval(-180)),
                createdAt: fmt.string(from: now.addingTimeInterval(-1800)),
                running: false,
                profile: "alpha-studio"
            ),
            ChatSessionSummary(
                id: "demo-sess-sdk-002",
                title: "重构 SSE 断线重连与 iOS 隧道分流白名单",
                preview: "建议保留 accounts.google.com 直连，AI API 全量经 Fail-Closed 隧道。",
                cwd: "/Users/studio/workspace/agent-sdk",
                projectName: "agent-sdk",
                gitBranch: "feat/mobile-chat",
                model: "claude-sonnet-4-6",
                effort: "medium",
                messageCount: 2,
                updatedAt: fmt.string(from: now.addingTimeInterval(-5400)),
                createdAt: fmt.string(from: now.addingTimeInterval(-7200)),
                running: false,
                profile: "alpha-studio"
            )
        ]
    }

    static func demoChatDetail(sessionID: String) -> ChatSessionDetail {
        let fmt = ISO8601DateFormatter()
        let sessions = demoChatSessions()
        let summary = sessions.first(where: { $0.id == sessionID }) ?? sessions[0]
        if summary.id == "demo-sess-sdk-002" {
            return ChatSessionDetail(
                summary: summary,
                messages: [
                    ChatMessage(
                        id: "demo-m-101",
                        role: "user",
                        timestamp: fmt.string(from: Date().addingTimeInterval(-7200)),
                        blocks: [ChatContentBlock(type: "text", text: "帮我检查 iOS 分流 PAC 规则是否包含 `accounts.google.com`？")]
                    ),
                    ChatMessage(
                        id: "demo-m-102",
                        role: "assistant",
                        timestamp: fmt.string(from: Date().addingTimeInterval(-5400)),
                        model: "claude-sonnet-4-6",
                        effort: "medium",
                        blocks: [
                            ChatContentBlock(type: "thinking", thinking: "检查 PACGenerator 中的 direct_domains 与 protected_domains 顺序，确认 OAuth 域名优先命中 DIRECT。"),
                            ChatContentBlock(type: "text", text: "已确认 **accounts.google.com** 位于直连名单首位，`claude.ai` 与 `api.anthropic.com` 严格走静态住宅出口：\n\n```swift\nif host.hasSuffix(\"accounts.google.com\") {\n    return \"DIRECT\"\n}\nreturn \"SOCKS5 127.0.0.1:18898\"\n```")
                        ]
                    )
                ],
                truncated: false
            )
        }

        let sampleDataURI = makeDemoPreviewImageDataURI()
        return ChatSessionDetail(
            summary: summary,
            messages: [
                ChatMessage(
                    id: "demo-m-1",
                    role: "user",
                    timestamp: fmt.string(from: Date().addingTimeInterval(-1200)),
                    blocks: [ChatContentBlock(type: "text", text: "总结下当前静态出口验证结果，用 Markdown 表格、代码片段和项目主页卡片展示给我。")]
                ),
                ChatMessage(
                    id: "demo-m-2",
                    role: "assistant",
                    timestamp: fmt.string(from: Date().addingTimeInterval(-900)),
                    model: "claude-opus-4-6",
                    effort: "high",
                    blocks: [
                        ChatContentBlock(type: "thinking", thinking: "先调用 gateway status 检查 198.51.100.42 静态 IP 与 pf 规则，再把对比维度组织成表格与 Swift 配置示例。"),
                        ChatContentBlock(type: "tool_use", toolID: "tool_demo_1", toolName: "Bash", toolInput: "{\n  \"command\": \"peaceclaude doctor --json\"\n}"),
                        ChatContentBlock(type: "tool_result", toolUseID: "tool_demo_1", content: "{\"score\": 100, \"grade\": \"safe\", \"egress_ip\": \"198.51.100.42\"}", isError: false),
                        ChatContentBlock(type: "text", text: "# 静态出口巡检结论\n\n> 所有 Claude 会话均在隔离 `CLAUDE_CONFIG_DIR` 下运行，零 Split-IP 风险。\n\n| 检查项 | 当前状态 | 出口节点 |\n| --- | --- | --- |\n| Claude CLI / API | 已护航 | 198.51.100.42 |\n| iOS Tunnel 隧道 | Fail-Closed | 同源静态 IP |\n| Google OAuth | 本机直连 | DIRECT |\n\n```bash\npeaceclaude cli --profile alpha-studio --resume demo-sess-egress-001\n```\n\n更多说明可点击下方项目页：https://github.com/ai-tricky-monkey/PeaceClaude"),
                        ChatContentBlock(type: "image", mediaType: "image/png", imageURL: sampleDataURI)
                    ],
                    attachments: [
                        ChatAttachment(kind: "web", title: "github.com", url: "https://github.com/ai-tricky-monkey/PeaceClaude", localPath: nil, mimeType: "text/html")
                    ]
                )
            ],
            truncated: false
        )
    }

    static func demoStreamReply(
        sessionID: String?,
        cwd: String,
        prompt: String,
        model: String,
        effort: String,
        permissionMode: String
    ) -> AsyncThrowingStream<ChatStreamEvent, Error> {
        let resolvedSID = (sessionID?.isEmpty == false) ? sessionID! : "demo-sess-\(UUID().uuidString.prefix(8))"
        let runID = "run-demo-\(UUID().uuidString.prefix(6))"
        let effModel = (model == "default" || model.isEmpty) ? "claude-opus-4-6" : model
        let replyChunks = [
            "### 已收到指令（演示流式响应）\n\n",
            "工作目录：`\(cwd)`\n",
            "模型：`\(effModel)` · 推理：`\(effort)` · 权限：`\(permissionMode)`\n\n",
            "> 你发送的任务：「\(prompt.prefix(60))」\n\n",
            "```swift\nlet status = \"PeaceClaude Static IP Active\"\nprint(status)\n```\n\n",
            "在连接真实 Mac 工作站后，这里将直接驱动本机 `claude -p --output-format stream-json` 在静态住宅 IP 隔离环境中执行并返回真实改动。"
        ]
        return AsyncThrowingStream { continuation in
            let task = Task {
                continuation.yield(ChatStreamEvent(
                    event: "run_started", runID: runID, sessionID: resolvedSID,
                    model: effModel, cwd: cwd, effort: effort, permissionMode: permissionMode,
                    delta: nil, toolID: nil, toolName: nil, toolInput: nil, content: nil,
                    isError: nil, costUSD: nil, durationMS: nil, status: nil, error: nil, attachments: nil
                ))
                try? await Task.sleep(nanoseconds: 140_000_000)
                if Task.isCancelled { return }
                continuation.yield(ChatStreamEvent(
                    event: "thinking_delta", runID: runID, sessionID: resolvedSID,
                    model: nil, cwd: nil, effort: nil, permissionMode: nil,
                    delta: "正在验证 Fail-Closed 静态出口门禁与隔离工作区上下文…",
                    toolID: nil, toolName: nil, toolInput: nil, content: nil,
                    isError: nil, costUSD: nil, durationMS: nil, status: nil, error: nil, attachments: nil
                ))
                try? await Task.sleep(nanoseconds: 180_000_000)
                if Task.isCancelled { return }
                continuation.yield(ChatStreamEvent(
                    event: "tool_start", runID: runID, sessionID: resolvedSID,
                    model: nil, cwd: nil, effort: nil, permissionMode: nil,
                    delta: nil, toolID: "demo-tool-read", toolName: "ReadWorkspace",
                    toolInput: "{\n  \"cwd\": \"\(cwd)\",\n  \"permission_mode\": \"\(permissionMode)\"\n}",
                    content: nil, isError: nil, costUSD: nil, durationMS: nil, status: nil, error: nil, attachments: nil
                ))
                try? await Task.sleep(nanoseconds: 160_000_000)
                if Task.isCancelled { return }
                continuation.yield(ChatStreamEvent(
                    event: "tool_result", runID: runID, sessionID: resolvedSID,
                    model: nil, cwd: nil, effort: nil, permissionMode: nil,
                    delta: nil, toolID: "demo-tool-read", toolName: "ReadWorkspace", toolInput: nil,
                    content: "Static IP verified: 198.51.100.42 (US Cheyenne)", isError: false,
                    costUSD: nil, durationMS: nil, status: nil, error: nil, attachments: nil
                ))
                for chunk in replyChunks {
                    if Task.isCancelled { break }
                    try? await Task.sleep(nanoseconds: 90_000_000)
                    continuation.yield(ChatStreamEvent(
                        event: "text_delta", runID: runID, sessionID: resolvedSID,
                        model: nil, cwd: nil, effort: nil, permissionMode: nil,
                        delta: chunk, toolID: nil, toolName: nil, toolInput: nil, content: nil,
                        isError: nil, costUSD: nil, durationMS: nil, status: nil, error: nil, attachments: nil
                    ))
                }
                let cancelled = Task.isCancelled
                continuation.yield(ChatStreamEvent(
                    event: "done", runID: runID, sessionID: resolvedSID,
                    model: nil, cwd: nil, effort: nil, permissionMode: nil,
                    delta: nil, toolID: nil, toolName: nil, toolInput: nil, content: nil,
                    isError: nil, costUSD: 0.012, durationMS: 820,
                    status: cancelled ? "cancelled" : "completed",
                    error: nil, attachments: nil
                ))
                continuation.finish()
            }
            continuation.onTermination = { @Sendable _ in
                task.cancel()
            }
        }
    }

    private static func makeDemoPreviewImageDataURI() -> String {
        let size = CGSize(width: 480, height: 220)
        let renderer = UIGraphicsImageRenderer(size: size)
        let img = renderer.image { ctx in
            UIColor(red: 0.11, green: 0.17, blue: 0.28, alpha: 1.0).setFill()
            ctx.fill(CGRect(origin: .zero, size: size))
            let cardRect = CGRect(x: 20, y: 20, width: 440, height: 180)
            let path = UIBezierPath(roundedRect: cardRect, cornerRadius: 16)
            UIColor(red: 0.16, green: 0.24, blue: 0.39, alpha: 1.0).setFill()
            path.fill()

            let attrsTitle: [NSAttributedString.Key: Any] = [
                .font: UIFont.boldSystemFont(ofSize: 22),
                .foregroundColor: UIColor.white
            ]
            let attrsSub: [NSAttributedString.Key: Any] = [
                .font: UIFont.monospacedSystemFont(ofSize: 15, weight: .medium),
                .foregroundColor: UIColor(red: 0.45, green: 0.89, blue: 0.65, alpha: 1.0)
            ]
            "PeaceClaude Static IP Verified".draw(at: CGPoint(x: 42, y: 54), withAttributes: attrsTitle)
            "Egress: 198.51.100.42  ·  Score 100/100".draw(at: CGPoint(x: 42, y: 102), withAttributes: attrsSub)
            "Isolated Profile: alpha-studio".draw(at: CGPoint(x: 42, y: 136), withAttributes: [
                .font: UIFont.systemFont(ofSize: 14),
                .foregroundColor: UIColor(white: 0.82, alpha: 1.0)
            ])
        }
        let b64 = (img.pngData() ?? Data()).base64EncodedString()
        return "data:image/png;base64,\(b64)"
    }
}
