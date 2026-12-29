# PeaceClaude（兼容命令行别名 peacegate / pgate）— Project Context & Domain Glossary

## Purpose
`peaceclaude`（**PeaceClaude**，主命令推荐 `peaceclaude`，兼容别名 `pclaude` / `peacegate` / `pgate`）是一套面向 macOS 等全平台的**零虚拟机、轻量级、Fail-Closed 静态 IP 隔离与全链路安全工具套件**，定位为 **Started for Claude, built for every AI**：最初起步于安全守护 **Claude Desktop / Claude Code CLI**，现通过 **Provider Pack（AI 安全域包）** 与 **Multi-Product Profile（多产品独立隔离档案）** 同时覆盖 **Claude / GPT·Codex / Antigravity / Cursor / Gemini CLI**，并通过 **Workbench Integration（工作台接入）** 幂等一键接入 **Orca 与 T3 Code**。数据目录 `~/.peaceclaude/`、端口 18897/18898/18899、LaunchAgent `com.peaceclaude.daemon` 与 PAC `/peaceclaude.pac`（含 `/peacegate.pac` 别名）保持兼容。当前版本 **v0.5.0**（新增 `internal/onestop` 一站式 AI 产品下载与配置中心、上手智能浏览器路由全链路引导、严格两态软件更新弹窗与官网 `latest.json` 动态最新下载），`go.mod` 声明 `go 1.25.0` 且保持 **0 外部第三方依赖**（纯 Go 标准库，Orca SQLite 通过系统 `/usr/bin/sqlite3` CLI 操作）；`go test -race ./...` 覆盖全仓 Go 包并通过测试。

它融合了：
- **ReClaude (`recode.cat`)** 的轻量单二进制体验：统一托管 CLI 与 Desktop、共用本地代理守护进程、原生 macOS `.app` 启动器、直通域名泄漏审计（`leaks`）、脱敏本地抓包（`capture`）、多账号 Profile 隔离、全局规则共享（`rules`）、macOS Cowork `vm-proxy` 与医生自检（`doctor`）。
- **Claude-Cage (`Lee-xeo/Claude-Cage`)** 的核心防风控安全理念：Fail-Closed 永不直连回退、多源出口 IP 强验证、时区/语言随出口 IP 自动同步、环境与指纹体检（含 FuckClaude 浏览器侧检查项）、多环境隔离与可恢复指纹清理、现代化可视化控制台。
- **macOS 原生界面入口 (`/Applications/PeaceClaude.app`)**: 双击打开基于 Swift + WKWebView 的原生管理窗口（默认进入 `http://127.0.0.1:18899/#guide` 总览与引导页，新设备未配置默认 `127.0.0.1:7897` 时自动显示温和引导卡与 **30 秒 3 路径接入向导** —— 支持粘贴 `socks5://`/`http://`/`ip:port:user:pass` 自动解析测通并锁定预期 IP、GitHub 私有库云同步恢复、或自动扫描本机代理并标出高危 `7890`，全链路报错大白话分诊且 Doctor 修复按钮直达向导/物理网卡直出；勾选「下次直接进入多账号中心」后进 `#accounts`），严格按 **Unslop** (`@heydamir`, CC-BY-4.0) 极简精密仪器规范为 PeaceClaude 原创设计，采用单一分组固定侧栏（共 12 个导航分页：工作台区 `#guide`/`#accounts`/`#integrations`/`#security`/`#leaks`/`#capture` + 系统与连接区 `#cloud`/`#remote`/`#appearance`/`#network`/`#storage`/`#cli`）、单行顶部遥测轨与非对称工作流：
  - **多账号中心**：顶部紧凑「多 AI 安心护航矩阵」状态带（一眼掌握 Claude / Antigravity / GPT·Codex / Gemini CLI / Cursor 域包、档案与实时流量并直达管理）+「当前使用」账号宽幅焦点仪表卡（随当前主题主色 `--accent` 边框高亮 + 实心胶囊标签）+ 下方列对齐待命账号清单（准确区分 `已激活` vs `未登录` 与独立 `Desktop PID`、自动识别仅 Desktop 登录的 `Free` 档案及无付费配额明确提示、彩色套餐胶囊、每账号直接显示可跳转的 0-100 安全得分与二次确认删除，长名称自动截断并悬停显示全名）；
  - **AI 产品与工作台中心（`#integrations`）**：上半区「受护 AI 产品矩阵」按产品聚合 5 个 AI 的域包开关、受护域名展开、放行/拦截/泄漏流量、Claude Desktop 一键升级胶囊（绕开 `Squirrel.Mac`/`NSURLSession` 忽略进程代理撞 `pf` 超时的问题，直连官方源下载并校验 Anthropic 代码签名 `Q6L2SF6YDW` 后优雅退出旧版、原子替换并自动重启原隔离窗口）、CLI 版本角标、独立隔离 Profile 切换/新建/删除/路径复制/Finder 打开与 `peaceclaude run` 启动命令；中段「版本与更新」子 Tab 实时检测本机 Claude Desktop / Claude Code / Codex / Gemini CLI 版本与远端更新并支持一键升级（升级 Claude CLI 后自动保留 PeaceClaude 静态 IP 包装，升级 Codex 不破坏本地 wrapper）；下半区提供 Claude Code CLI、Orca、T3 Code 的只读检测、严格无变更短路幂等一键接入（已一致则不新建冗余备份也不重启）、当前绑定档案的 Claude CLI 登录态提醒（绝不跨号复制 `~/.claude` 凭据）、`CODEX_HOME` 联动、读回校验、回滚与切号自动同步开关；
  - **大白话泄漏审计与脱敏抓包（`#leaks` / `#capture`）**：支持按 AI 产品筛选计数、通俗事件/动作翻译、点击任意记录从右侧滑出结构化详情抽屉 `#inspect-drawer`（说明发生了什么、脱敏 Header 表与一键复制脱敏 JSON）；
  - **三端登录态健康感知与临时 PAC 护航（`#accounts`）**：实时检测 `Desktop`（含 `oauth:staleSessionLatch` 检测）、`CLI`（Keychain / `.credentials.json` 过期时间）与 `隔离 Web` 三端状态；`Desktop Code 需重登` 时给出融合修复条，支持 5 分钟临时 PAC 护航（完成或超时自动还原，不改 `auto_enable_browser_pac`）与剪贴板 OAuth 链接校验后直入隔离 Chrome；
  - **原生浏览器、Arc Space 护航与智能浏览器路由（`#network`）**：开启系统 PAC 后独立打开浏览器即自动走静态出口；解析 Arc `StorableSidebar.json` 按 Space 分组多选护航（持久化 `ShieldConfig.ArcProtectedProfiles`）；`PeaceClaude.app` 声明 `http`/`https`/`peaceclaude` URL Scheme，支持可选设为系统默认浏览器（AI/OAuth 链接进隔离 Chrome，日常网页显式 `-b` 转交原浏览器，内置防自递归守卫与卸载自动还原），CLI 启动亦自动注入 `BROWSER`/`open` 垫片；
  - **CLI 使用指南页（`#cli`）**：左侧导航独立分区，汇总 5 大分类常用 CLI 命令卡片（含 `peaceclaude run` / `product-profile`）与一键复制，并醒目提示 CLI 唤起系统浏览器（Arc 等）时须保持系统 PAC 开启或改用隔离浏览器；
  - **7:5 外观工坊（`#appearance`）**：左侧实时微缩 PeaceClaude 仪表画布（实时预览亮/暗、三态安全语义条、表面质感纹理与终端等宽字体）+ 右侧鲜明高辨识度 6+6 原创色板矩阵（浅色 6 套 `paper`/`linen`/`frost`/`stone`/`chalk`/`porcelain` 与深色 6 套 `obsidian`/`midnight`/`slate`/`amber`/`moss`/`plum`，向后兼容历史预设别名）、6 款可叠加表面材质纹理（`none`/`glass`/`droplets`/`wood`/`marble`/`linen-weave`）与自定义前景/底色/强调色及字体尺度调节；
  - **账号与多机同步台（`#cloud`）**：支持复用本机 `gh` CLI、PAT 直连或 GitHub OAuth Device Flow 登录，在用户本人 **Private 私有仓库**（默认 `peaceclaude-sync`，硬拒绝公开库）零后端同步多机 Profile、真实应用层 ID（`.claude.json` 的 `machineID`/`userID` 与 `desktop-data/ant-did`）、多设备环境检测雷达（出口 IP、OS、飞连/Clash、PAC/pf、CLI 版本与跨机差异诊断）与活跃设备软租约（`locks/<profile>.json`），并通过 **PBKDF2-SHA256 (600,000 次) + AES-256-GCM** 本地 E2EE 加密同步上游静态代理账密与 CLI OAuth 凭据（绝不上传 Desktop/浏览器 Cookies）；
  - **7:5 远程配对台与手机端 PeaceClaude 联动**：左侧三节点连接拓扑、`Host ID` 标识、「手机安全联动与多机护栏」（允许手机同步静态出口开关、敏感操作 FaceID 二次审批开关、待审批请求与多机防 Split-IP 隔离账号管理）与授权设备管理 + 右侧四角定位配对通行证（纯 Go ISO-18004 SVG 二维码 + 120s 实时倒计时进度条，驱动 `/mobile` 与原生 iOS 应用 **PeaceClaude**（源码模块 `ios/PeaceSwitch`，内含 `PeaceTunnelExtension`））；
  - **左下角一体式身份控制托盘**：呼出带内联浅/深/跟随速切与 2×2 快捷入口的控制面板，支持 `⌘L` 锁定控制台（代理持续守护不中断）。
- **网络韧性与 PAC/Policy 单一源**：`egress` 探针采用多源并行竞速 + 瞬态超时 1 次宽容/快速复检（IP/国家违规仍 0 容忍秒锁）；`upstream` / `proxy` 开启 `TCP_NODELAY`、瞬断重试与主备无缝切换、`tunnelBidirectional` 半关闭防泄漏；`pac.go` 与 `policy.go` 共用 Provider Packs 与策略单源：默认 `proxy_auth_domains=false` 时 `accounts.google.com` 与 `www.google.com` 保持 `DIRECT` 直连；启用 `antigravity` 域包时仅纯 API/令牌刷新域（如 `oauth2.googleapis.com`、`cloudcode-pa.googleapis.com`）走静态 IP；勾选 `proxy_auth_domains=true` 后才在 PAC 中代理完整登录辅助域。
- **本机存储与防关联边界**: 账号数据与隔离环境均存于 `~/.peaceclaude/` 下的 `0700`/`0600` 目录与 JSON 文件（PeaceClaude 自身存储为目录 + JSON，非 SQLite；仅在接入第三方 Orca 时通过系统 `/usr/bin/sqlite3` CLI 读写 Orca 数据库），可消除本机文件/Cookie/DeviceUUID 串号，但不能替代多 IP（多号共享同一静态 IP 或相同硬件指纹仍存在服务端关联风险）。
- **官方个人版 (`1p`) 主端与三方模型边界**: 官方 `Claude.app` 个人版聊天使用私有 Web 会话协议，不支持在保持 `1p` 原生交互体验的同时挂接三方模型 API；三方模型应仅在宿主机独立 CLI 通道使用，绝不强行破解桌面主端。

## Domain Glossary (Canonical Terms)
- **Egress Gate (出口门禁)**: `peaceclaude` 守护网关内置的 Fail-Closed 状态机。未验证或出口 IP 偏离预期时处于 `LOCKED`，拒绝一切 Claude/Anthropic 流量，永不回退 DIRECT。_Avoid_: `fallback`、`auto-direct`。
- **Upstream (上游链路)**: 出口流量实际发往的代理目标，支持 `direct-socks5` / `direct-http`（直连 Webshare 静态 IP，零 Split-IP）与 `local-proxy`（接入本机 Clash Verge `127.0.0.1:7897`）。
- **Profile (隔离档案)**: 位于 `~/.peaceclaude/profiles/<name>/` 的独立身份沙箱，包含独立 `CLAUDE_CONFIG_DIR`、Desktop `--user-data-dir`、隔离登录浏览器目录与模拟指纹元数据。_Avoid_: `org`（无第三方拼车组织语义）、`default slot`。
- **Shared Rules (共享规则)**: 通过 `peaceclaude rules` 在所有 Profile 之间共享的全局 `CLAUDE.md`、`skills/`、`agents/`、`hooks/`，保持身份隔离而工作流一致。
- **Telemetry Shield (遥测阻断盾)**: 网关层与环境变量层联合阻断 `sentry.io`、`statsigapi.net` 等遥测域名与错误上报。
- **Leak Audit (直通泄漏审计)**: 记录所有经过网关的非白名单/直通域名决策，以及后台 `lsof` 扫描到的宿主机直连 Anthropic socket。
- **Sanitized Capture (脱敏抓包)**: 网关层可选开启的请求元数据审计，严格剥离 `Authorization`、`Cookie`、`x-api-key`、`Proxy-Authorization` 等一切凭据。
- **Provider Pack (AI 安全域包)**: 按 AI 服务划分的域名与策略集合，ids 为 `claude`（必选）/ `openai`（GPT·Codex）/ `antigravity` / `cursor`，由 `peaceclaude providers [list|enable <id>|disable <id>]` 管理；开启即对 PAC、网关策略与原生浏览器护航同时热生效。`accounts.google.com` 等登录页仍走本机直连，仅纯 API 域名（如 Antigravity OAuth 令牌刷新）走静态 IP。_Avoid_: `plugin`、`whitelist`、`profile`（与 Profile 隔离档案混淆）。
- **Workbench Integration (工作台接入)**: 把 Orca、T3 Code 与全机 `claude` 命令接入 PeaceClaude 门禁的一键流程（`peaceclaude integrate status|<orca|t3code|claude-cli|all>|sync|rollback` 与 Web 控制台「工作台接入」页）；改写前自动备份到 `~/.peaceclaude/backups/integrations/`，写后读回校验，可回滚；切换账号档案时可自动同步。_Avoid_: `patch`、`hook`、`inject`（暗示不可逆或侵入式改写）。
- **PeaceClaude 全平台统一品牌**: 桌面端守护进程 + CLI（主命令 `peaceclaude`，兼容别名 `pclaude` / `peacegate` / `pgate`）+ macOS `/Applications/PeaceClaude.app` + Web 工作台 + iOS 应用全量统一命名为 **PeaceClaude**（底层工程目录仍保留 `ios/PeaceSwitch`，Bundle ID `com.peaceclaude.switch` / `com.peaceclaude.switch.tunnel`，`App Group` `group.com.peaceclaude.switch`；升级自动清理历史 `PeaceGate.app`）。_Avoid_: 对用户混用 `PeaceGate` 或 `PeaceSwitch`。
- **Split-IP Risk (分流双出口风险)**: 使用分流型本地代理时，Claude 主域名走静态 IP 而页面辅助域名走宿主机/企业 VPN 出口，或多台宿主机同时在不同静态 IP 下激活同一账号的现象。
- **Host ID / Email Hash (`host_id` / `email_hash`)**: 宿主机持久化写入 `~/.peaceclaude/state/host_identity.json` 的唯一工作站标识，与对归一化邮箱作 SHA-256 前 12 hex 截断生成的不可逆账号指纹，专供 iOS 端 PeaceClaude 多机中控识别跨机双活冲突而无需传输额外明文关联索引。
- **Profile Fence (多机防 Split-IP 隔离锁)**: 由 PeaceClaude iOS 远程下发并持久化在 `~/.peaceclaude/state/profile_fences.json` 的租约隔离状态（`lease_state = "fenced"`）；桌面端切换档案（HTTP `423`）或启动 Desktop（HTTP `412`）前强制检查并在交接时终止冲突桌面端与长连接。
- **Mobile Approval Gate (带外 FaceID 二次审批)**: 开启 `remote.require_mobile_approval` 且存在至少一台已配对手机设备（未配对时不自锁）时，本地解除熔断（`unlock_gate`）或关闭浏览器 PAC（`disable_pac`）返回 HTTP `202 Accepted` 并推送 SSE/本地高优先级通知，须由 PeaceClaude iOS 完成生物识别校验并持单次 TTL 凭证原子放行。
- **PeaceTunnelExtension (iOS 按需 AI 域静态隧道)**: PeaceClaude iOS 内嵌的 `NEPacketTunnelProvider` 扩展（Bundle ID `com.peaceclaude.switch.tunnel`），通过共享 Keychain Access Group 读取受 FaceID 保护同步的静态上游与 `RenderMobilePAC` 规则（零密码落盘 `UserDefaults`），对 `direct-socks5` 内置本机回环 HTTP CONNECT -> RFC 1928/1929 SOCKS5 桥（`ATYP=0x03` 远端 DNS 解析）且异常黑洞 `127.0.0.1:9`，日常通信/OAuth 登录维持 `DIRECT`。
- **Cloud Sync Vault (GitHub 私有库加密同步金库)**: 通过 GitHub 认证绑定用户本人私有仓库（`internal/cloudsync`，硬拒绝公开仓库），明文层仅存设备快照、Profile 元数据/应用层 ID 与活跃软租约，敏感代理账密与 CLI 凭据经 `PBKDF2-SHA256 (600,000) + AES-256-GCM` 本地端到端加密并绑定文件路径 AAD；Desktop/浏览器 `Cookies` 绑定本机 Keychain/DPAPI，严禁跨机上传。

## Hard Security Boundaries
1. **Fail-Closed Only**: Egress Gate 未通过时，所有 Claude/Anthropic/OAuth 域名必须硬拒绝（503 / 拒连），绝不回退直连。
2. **No Secret Leakage**: 上游代理密码、API Key、OAuth Token、Cookie 严禁写入日志、抓包、诊断报告、Web UI、iOS `UserDefaults`、`NEVPNProtocol.providerConfiguration` 或 CLI stdout。
3. **Never Enable TUN**: 绝不修改 Clash Verge 开启 TUN 模式，绝不破坏宿主机企业 VPN（如飞连）与内网路由。
4. **Loopback-Only Control Plane + CSRF Guard**: Control API/Web UI 仅绑定 `127.0.0.1`，所有状态变更端点校验 `Host` 与同源 `Origin`。
5. **Non-Destructive Coexistence**: 不覆盖宿主机原生 `claude`、现有 `reclaude`、现有 `claude-egress-guard` 或原生 `Claude.app` 数据。
6. **Workbench Integration Safety**: 工作台接入只改写已备份且可回滚的应用配置；运行中应用只优雅重启，绝不强杀。
