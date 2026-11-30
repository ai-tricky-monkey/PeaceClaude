# PeaceClaude iOS 上架与签名指南（App Store Guide）

**PeaceClaude（iOS 伴侣端，底层工程 `ios/PeaceSwitch`）** 是 **PeaceClaude** 套件的原生 SwiftUI 移动端安全控制台，零第三方 SDK、零 WebView 包装，包含完整的离线互动演示模式（Interactive Demo Mode），确保在无桌面宿主机环境下也可直接完成 App Store Connect 审核流程。

## 1. 生成与打开 Xcode 工程

```bash
cd ios/PeaceSwitch
xcodegen generate
open PeaceSwitch.xcodeproj
```

> 仓库已提交生成好的 `PeaceSwitch.xcodeproj`，未安装 `xcodegen` 时也可直接打开。

## 2. 签名与 Bundle Identifier 设置

1. 打开 `PeaceSwitch.xcodeproj`，分别选中 Target `PeaceSwitch` 与扩展 Target `PeaceTunnelExtension` -> `Signing & Capabilities`。
2. 勾选 `Automatically manage signing`，选择同一 Apple Developer `Team`。
3. 调整主 App `Bundle Identifier`（如 `com.yourname.peaceswitch`），并同步将 `PeaceTunnelExtension` 设为主 ID 子前缀（如 `com.yourname.peaceswitch.tunnel`）。
4. 确保在 Apple Developer 后台为两个 App ID 均启用 **Network Extensions (`Packet Tunnel`)** 与 **App Groups**（例如 `group.com.peaceclaude.switch`），并在 `.entitlements` 中保留相同的 `keychain-access-groups`（`$(AppIdentifierPrefix)com.peaceclaude.switch.shared`），以便主 App 与隧道扩展通过 Keychain 安全共享静态出口凭证。
5. 同步调整 `PeaceSwitchTests` Target 的 `Team` 或测试签名设置。

## 3. 应用图标、权限说明与隐私清单核查

- **AppIcon**：`Resources/Assets.xcassets/AppIcon.appiconset/AppIcon-1024.png` 已校验为 `1024x1024`、无 Alpha 通道（24-bit RGB）满幅构图，满足 App Store Connect 提交规范。
- **Network Extension 与 Face ID**：已声明 `NSFaceIDUsageDescription`（同步桌面静态出口凭证写入系统 Keychain 与批准桌面端解封/关闭 PAC 操作前完成机主鉴权）；`PeaceTunnelExtension` 通过 `NEProxySettings` + `matchDomains` 仅分流用户启用的 AI 域名，不捕获系统全部流量。
- **PrivacyInfo.xcprivacy**：已声明仅使用受限范围内的 `UserDefaults`（原因码 `CA92.1`：保存本地语言偏好及当前多工作站焦点 ID），`NSPrivacyTracking = false`。
- **ATS 网络安全**：`Info.plist` 仅开启 `NSAllowsLocalNetworking = true`（支持局域网 / Tailscale 直连宿主机），未开放 `NSAllowsArbitraryLoads`。
- **加密合规**：`ITSAppUsesNonExemptEncryption = NO`（仅使用系统标准 TLS / HTTPS）。

## 4. 真机打包与上传 TestFlight / App Store

1. 将 Xcode Run Destination 切至 `Any iOS Device (arm64)`。
2. 菜单栏执行 `Product -> Archive`。
3. 在 Organizer 中点击 `Distribute App -> App Store Connect -> Upload`。

## 5. 提交 App Review 的「Notes for Reviewer」模板（可直接复制）

> **How to test PeaceClaude iOS without external desktop hardware:**
> 1. Launch PeaceClaude (v0.3.0). On the onboarding screen, tap **"Launch Interactive Demo Mode"** (bottom card).
> 2. You can immediately explore all 4 tabs using realistic dual-workstation simulated state:
>    - **Cockpit**: multi-workstation focus switcher, real-time egress monitor, **Emergency Lock / Unlock** fail-closed switch, **Re-Probe**, **Browser PAC Shield** toggle, and telemetry counters.
>    - **Shield** (On-Demand Static AI Tunnel): preview synced workstation egress credentials and toggle simulated scoped AI-domain tunnel routing (`claude.ai`, `api.anthropic.com`, `openai`, `gemini`, `cursor`) while keeping general messaging/auth (`WeChat`, `Feishu`, `Apple`, `accounts.google.com`) direct.
>    - **Fleet**: multi-host workstation cards, cross-host **Split-IP Conflict** alert banner with one-tap exclusive handoff & remote **Profile Fence** locking, plus isolated multi-account switching and Pro/Max quota bars.
>    - **Guard**: out-of-band biometric **Approval Queue** (`Approve` / `Deny`) and high-signal security alert actions (`Switch to Standby Pro`, remote lock), plus `Security & Session` policy settings.
> 3. Camera QR scanning, LAN/Tailscale pairing, Face ID verification, and `NEPacketTunnelProvider` activation are companion workflows when connecting to an existing PeaceClaude desktop daemon (`v0.3.0+`). No account login, third-party analytics/tracking SDK, or in-app subscription is required.
