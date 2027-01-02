<h1 align="center">
  <a href="https://ai-tricky-monkey.github.io/PeaceClaude/"><img src="internal/ui/assets/peace-logo.png" alt="PeaceClaude Logo" width="52" valign="middle" /></a> PeaceClaude
</h1>

<p align="center">
  <img src="https://img.shields.io/badge/版本-v0.5.3-E57A54?style=flat-square" alt="Version v0.5.3" />
  <img src="https://img.shields.io/badge/全平台-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%7C%20iOS-18181B?style=flat-square" alt="macOS Windows Ubuntu iOS" />
  <img src="https://img.shields.io/badge/资源占用-~18MB%20内存%20%7C%20零虚拟机-10B981?style=flat-square" alt="Zero VM ~18MB RAM" />
  <img src="https://img.shields.io/badge/浏览器检测-2%2F100%20LOW%20RISK-0D9488?style=flat-square" alt="2/100 Low Risk" />
  <img src="https://img.shields.io/badge/Go-零外部依赖标准库-00ADD8?style=flat-square&logo=go" alt="Zero Dependencies Go" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/开源协议-AGPL--3.0--only-2563EB?style=flat-square" alt="License AGPL-3.0" /></a>
</p>

<p align="center">
  <sub><a href="README.md">English</a> · <strong>简体中文</strong> · <a href="https://ai-tricky-monkey.github.io/PeaceClaude/">介绍官网</a> · <a href="docs/CLI_GUIDE.md">CLI 完整指南</a> · <a href="ios/APP_STORE_GUIDE.md">PeaceClaude iOS 指南</a> · <a href="docs/DEPLOYMENT_GUIDE.md">官网部署指南</a> · <a href="#社群与支持">社群与支持</a></sub>
</p>

<h2 align="center">始于守护 Claude，一站锁稳所有 AI 入口 —— 桌面端与 iPhone 同源护航。</h2>

<p align="center">
  告别 6 GB 重量级 Linux 虚拟机与高风险的改包重签名。以 `~18 MB` 原生 Go Fail-Closed 门禁守护 Claude Desktop、Claude Code CLI、GPT·Codex、Antigravity、Cursor、Gemini、Orca 与 T3 Code；内置**实证风控暴露面体检雷达**与**官方隐私开关矩阵**（零改包、保留 `Claude.app` 原版签名），浏览器实测 `2 / 100 LOW RISK`；搭配 **PeaceClaude iOS**，随时在手机上直连本机隔离对话、同步静态 IP 并执行 Face ID 带外熔断。
</p>

<h3 align="center">
  <a href="https://github.com/ai-tricky-monkey/PeaceClaude/releases/latest"><ins>下载 PeaceClaude</ins></a> &nbsp;·&nbsp; <a href="https://ai-tricky-monkey.github.io/PeaceClaude/"><ins>访问官网首页 →</ins></a> &nbsp;·&nbsp; <a href="ios/APP_STORE_GUIDE.md"><ins>体验 iOS 端 →</ins></a>
</h3>

<p align="center">
  <img src="docs/screenshots/hero-desktop-ios.png" alt="PeaceClaude macOS 多账号安心工作台与 iOS 直连 Claude 对话中心协同全景" width="960" />
</p>

## 核心特性

<table>
<tr>
<td width="46%" valign="middle">

### 小白级安心交互重构、默认自动巡检自愈与弱网抗抖动拨号（v0.5.3 新上线）

- **大白话 UX 全面重塑 + 双层渐进披露**：多账号待命行「他机活跃」重构为单行精致胶囊（去 `.local` 后缀、严防账号名塌陷、修复首屏未拉 `host_id` 误标本机）；隐私保护改为单路径「保存隐私保护」（`核心全开 7/7`）+ 可选「同时保护终端直接运行的 `claude`」勾选框，进阶开关与 Docker 命令折叠收纳；泄漏审计抽屉升级为「安心防护记录」暖心结论卡（对称 `1+2×2` 信息格、彻底屏蔽 Go 英文超时堆栈、原始 JSON 默认折叠）与累计拦截安心条；账号与多机同步页头升级为「● 自动双向同步已开启」胶囊 +「高级 ▾」下拉菜单，核心开关变动即自动保存。
- **后台定期自动巡检修复（默认开启）**：守护进程每 3 分钟自动静默自愈（并在出口恢复放行时异步触发复检），通过严格白名单覆盖 `recheck_egress`、`enable_hardening`、`repair_browser_shields`、`enable_pac`、`repair_binaries`，绝不擅自弹管理员密码或解开手动紧急熔断；含连续 2 次失败 15 分钟冷却熔断与页头一键开关胶囊。左侧 `11/11` 角标由后台 `doctor_summary` 实时同步。
- **弱网与企业 VPN 抗抖动引擎**：上线 **Hedged Dial 并发竞速拨号**，将 `en0` 物理网卡绑定超时从 `4.5s` 降至 `1.8s` 并引入 `30s → 2m → 5m → 10m` 指数退避冷却与 `5s` 日志节流，新增节流结构化 `[upstream-dial]` 断流诊断日志（全程坚守 Fail-Closed，绝不回退本机直连）。

### 多产品账号身份识别、180 天长效免登与双机无感接力（v0.5.2）

- **多产品账号中心 + 纯本地只读身份解析**：点击顶部矩阵卡片（**Claude** / **GPT·Codex** / **Antigravity** / **Cursor** / **Gemini CLI**）即可就地切换账号列表与产品详情。纯离线、零联网只读解析各产品真实昵称、邮箱、套餐徽章（`Pro` / `Ultra` / `Google AI Ultra 5x`）、登录方式与 Cursor 隐私模式，**绝不触碰任何 Token、API Key 或 Cookie 原文**；Antigravity 自动跨 `app_storage.json`、`token_usage_archive_v2.json` 与 `state.vscdb` 按时间新鲜度选举主账号，仅同邮箱互补，杜绝旧 IDE 账号串号污染。
- **GitHub 180 天滚动续期 + 原地重登免重输同步密码**：完整接入 GitHub Device Flow `refresh_token` 自动续期（到期前 30 分钟静默刷新、401 透明重试、`0600` 原子落盘，无需 `client_secret`）；原地重新授权、指定导入本机 `gh` 账号（`gh auth token --user &lt;账号&gt;`，无 8 小时过期）或绑定长效 PAT 时，经云端 Canary 验签后自动保留本地 E2EE 派生密钥，**同账号同仓库永远无需重输同步密码**。
- **双机无感接力 + 60 秒自动让出防并发**：启动隔离 Claude Desktop、隔离浏览器或运行 `peaceclaude cli` 时，后台 0ms 无阻塞静默接管租约（零确认弹窗打扰）；60 秒轻量租约巡检配合四重防误杀/防死循环守卫，在另一台 Mac 接管后自动温柔退出本机遗忘的同账号 Desktop 窗口。同时提供 **「一键设为双机独立 CLI」**（根治 `refresh_token` 轮换撞车）与全局双机出口 IP 漂移待办条。
- **更顺手的日常工作台**：已配置老用户启动直达「多账号中心」，4/4 已完成新手清单自动折叠为一行极简绿条，**`⌘K` 极速命令面板**键盘直达任意账号/产品/页面，软件更新说明支持精美 Markdown 排版。

### 一站式 AI 产品下载与配置中心（v0.5.0）

- **Claude / GPT·Codex / Antigravity / Cursor 一键安装并配好**：不用再去 4 个官网逐个找包。自由多选产品与环节（默认全选，已安装组件自动跳过下载只补配置），实时进度面板滚动展示下载 MB/百分比、分步耗时、脱敏日志，失败或待确认步骤支持一键重试。
- **全走官方源 + SHA-256 与 Apple 公证签名强校验（零改包）**：严格校验官方 HTTPS 域名白名单、可选 SHA-256 哈希与 `TeamIdentifier`（`Q6L2SF6YDW` / `2DC432GLL2` / `EQHXZ8M8AV` / `VDXQ22DGB9`）；配套 `claude` / `codex` CLI 自动安装至 `~/.local`，并串联开启域包、隔离目录、推荐隐私开关、Orca/T3 工作台联动与智能浏览器路由。
- **双入口打通 + 上手浏览器路由前置 + 更新弹窗严格两态**：在「总览与引导」、30 秒配置向导成功页以及每张「AI 产品与工作台」卡片均可直达；macOS 上手清单将「智能浏览器路由」前置为第 2 步（自动记住原默认浏览器，未激活 Desktop 启动前主动护航）；软件更新弹窗严格区分置灰 **`✓ 已安装`** 与高亮 **`安装 vX.Y.Z`**（CLI 保留 `peaceclaude upgrade --force`）。

### 软件内部自助升级（v0.4.1 新上线）

- **自动检测 + 确认后再更新**：守护进程每 6 小时静默检查 GitHub Releases（直连优先，失败自动回退本地静态出口代理）。发现新版本时展示顶部温和横幅与左下角红点，绝不静默强重启——确认更新说明后再执行升级，支持「稍后提醒 (24h)」、「忽略此版本」与随时主动检查更新。
- **SHA-256 强制校验 + 原子替换与失败回滚**：仅信任官方 GitHub Release 域并强制核对 `SHA256SUMS.txt`；解压后先运行 `peaceclaude version` 自检，原子替换主二进制并同步刷新 `PeaceClaude.app`，失败自动回滚旧版并平滑重启。命令行也支持 `peaceclaude upgrade [--check] [--yes]`。
- **全平台安全降级**：macOS 与 Linux 可写路径支持一键自动升级与重启；Windows 与 Linux 只读目录（如 `/usr/bin`）自动完成下载与 SHA-256 校验，并提供一键打开目录与清晰替换指引。

### 全新「总览与引导」起始页 + 新设备 30 秒接入向导（v0.4.0 新上线）

新电脑首次打开不再被 `connection refused` 满屏红错或死循环「重检出口」按钮劝退：自动识别新设备未配置状态，提供大白话中文分诊与 **3 路径接入向导**（粘贴单行 `socks5://user:pass@ip:port` 或 `ip:port:user:pass` 自动测通并锁定预期 IP / 从老设备 GitHub 私有库一键云同步恢复 / 自动扫描本机 Clash Verge、Surge、V2Ray 等端口并标出高危 `7890`）。同时用 **4 步运作机制** 与实时保护卡片讲清全链路，并在控制面板浏览器自检中明确标注宿主视图边界，零恐慌上手。

[方案对比 →](#覆盖范围与零虚拟机方案对比) · [极速安装 →](#极速安装与上手)

</td>
<td width="54%">
  <img src="docs/screenshots/guide-onboarding.png" alt="PeaceClaude v0.4.0 全新总览与引导起始页（含 100 分仪表盘、4 步运作原理、6 项实时保护状态与 3 步上手引导）" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 风控暴露面体检雷达 + Claude Code 全量隐私开关矩阵（v0.4.2 增强 · 零改包）

汲取开源社区公开风控调研结论，**绝不修改 `app.asar`、绝不重签名注入插件**。在「安全检测」内置只读暴露面自检：`7890` 等常见代理特征端口扫描（PeaceClaude 使用 `18897–18899`）、`/etc/hosts` 污染检查、钥匙串 MITM 自定义抓包根证书检查、macOS `Claude.app` 官方签名校验（`TeamID Q6L2SF6YDW`）；同时提供 **9 项 Claude Code 隐私开关矩阵**，自动同步写入全部隔离档案 `settings.json`（含 `DISABLE_TELEMETRY`、`DISABLE_ERROR_REPORTING`、调查/反馈禁用、`DISABLE_BUG_COMMAND`、可选 `DISABLE_AUTOUPDATER` / `DISABLE_NONESSENTIAL_TRAFFIC` 及 **11 条 `permissions.deny` 敏感文件读取黑名单**，**关闭项直接删除键，绝不写 `"0"`** 并完整保留用户自定义规则）。启动 CLI 时自动剥离 `VSCODE_*`、`CURSOR_*`、`GITHUB_*`、`JETBRAINS_*`、`ZED_*`、`ITERM_*`、`TERM_PROGRAM*`、`CI`、`SSH_*`、`SWE_BENCH_*` 等宿主指纹变量（保留 `TERM` 不影响终端显示）；新增 `peaceclaude privacy [status|sync --include-host|docker-cmd]`、宿主 `~/.claude/settings.json` 显式差量同步按钮与高敏仓库 Docker 隔离启动命令。

[诚实安全边界 →](#诚实透明的安全边界零虚拟机设计) · [CLI 手册 →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/privacy-exposure-shield.png" alt="Claude Code 官方隐私开关矩阵与只读设备风险暴露面透视界面" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 多账号物理隔离工作台与三端登录融合感知

多个 Pro、Max 与 Free 账号同机并存无需反复登出。每个隔离档案拥有独立 `CLAUDE_CONFIG_DIR`、Desktop 数据目录、隔离浏览器 Profile 与设备 UUID，实时展示 **三端登录微状态灯**（`Desktop` 含 `oauth:staleSessionLatch` 过旧检测、`CLI` 过期时间、`隔离 Web`）、5 分钟临时 PAC 护航重登、剪贴板 OAuth 链接校验直入隔离 Chrome、Desktop 更新提醒，以及 5-Hour / Weekly 配额与安全分。

[CLI 使用手册](docs/CLI_GUIDE.md) · [多账号机制详解 →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/accounts-overview.png" alt="PeaceClaude 多账号中心（含三端登录微状态灯、Desktop 过旧会话融合修复条与 5 大 AI 护航矩阵）" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### iOS 手机直连本机 Claude 对话中心

在手机端「对话」Tab 直接检索 Mac 隔离档案中的全部历史会话，按仓库项目筛选，或自选历史项目目录 / `mobile-chat` 随手沙盒 / 自定义路径发起全新任务。支持自由切换模型（`Opus` / `Sonnet` / `Haiku`）、推理深度（`Low`–`Max`）与执行权限（含弹窗二次确认的 `Bypass` 全放行），SSE 实时流式响应与中途停止生成；原生渲染 Markdown 表格、代码复制块、Thinking 思考、Tool 调用、内置网页卡与 Bearer 鉴权图片/视频。**绝不逆向 `claude.ai`** —— 由 Mac 网关同时校验 Fail-Closed 门禁（`503`）与防 Split-IP 档案围栏（`423`）后安全调用官方 `claude -p`。

[iOS 伴侣端指南 →](ios/APP_STORE_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/ios-chat-suite.png" alt="PeaceClaude iOS 对话列表、Markdown 与图片富媒体渲染、以及自选工作区新建会话界面" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 手机同源静态 IP 护盾 · Split-IP 隔离 · Face ID 审批

出差通勤也能保持出口一致：**iOS 随身 AI 护盾（P0）**通过 `NEPacketTunnelProvider` 仅将 AI 域名经 Mac 同源静态住宅出口代理（内置 SOCKS5 `ATYP=0x03` 远端解析防 DNS 泄漏，断开立即 Fail-Closed 黑洞拦截，微信/飞书直连零卡顿）；**多机中控（P1-A）**自动侦测跨机双活风险并一键隔离冲突主机（`FENCED`）；**带外安全守护（P1-B）**拦截敏感操作并用 **Face ID** 二次审批放行。

[零虚拟机架构 →](#零虚拟机架构) · [iOS 部署指南 →](ios/APP_STORE_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/ios-shield-fleet-guard.png" alt="PeaceClaude iOS 静态 IP 随身护盾、多机 Split-IP 隔离与 Face ID 带外二次审批" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 五大 AI 安全域包 · 工作台接入与 Claude Desktop 官方签名升级

始于守护 Claude，覆盖全套 AI 研发工具。按需热启闭 **Claude**、**GPT·Codex**、**Antigravity**、**Cursor**、**Gemini** 安全域包（`accounts.google.com` 保持本机直连）；一键无损接入 **Orca**、**T3 Code** 与本机 `claude` CLI——先备份至 `~/.peaceclaude/backups/integrations/`、写后校验、优雅重启可随时回滚。同时支持 **Claude Desktop 一键直装升级**（直连官方源校验 Anthropic `Q6L2SF6YDW` 签名、原子替换并自动重启原隔离窗口），以及 `claude` / `codex` / `gemini` CLI 无损升级。

[工作台接入安全 →](#t3-code--orca--ios-接入安全与风控边界) · [CLI 手册 →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/integrations-workbench.png" alt="五大 AI 安全域包、隔离档案矩阵与 Orca / T3 Code 一键接入页面" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 智能浏览器路由与原生浏览器定向护航

告别 AI 登录链接误在裸连默认浏览器里打开。可选将 `PeaceClaude.app` 设为 macOS 默认智能路由浏览器：AI 与 OAuth 回调链接（含携带受护 `redirect_uri` 的第三方登录）自动进入当前隔离 Chrome，日常网页显式转交原浏览器（Dia / Arc / Chrome / Safari），内置防循环护卫与卸载自动还原；CLI 同步注入 `BROWSER` / `open` 垫片，且所有路由日志强制剥离 query 与 fragment，绝不记录 OAuth `code` / `state` / Token。协同本地 **MV3 护航扩展**，`fuck-claude.app` 实测达成 **`2 / 100 LOW RISK`**。

[体检与浏览器护盾说明 →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/browser-router-shield.png" alt="PeaceClaude 智能浏览器路由与 URL 脱敏测试器界面" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 11 项全链路安全体检与 403 三分诊

实时核查 IPv4/IPv6 内核 `pf` 锚点、SOCKS5 远端域名解析、隔离环境变量、Chrome `Preferences`、`--disable-quic`、WebRTC UDP 限制与出口 IP 一致性；异常项支持一键修复并即时重算评分（`0–100`）。遇到 403 或连接波动时，运行 `peaceclaude diagnose` 快速分诊网络、认证与未知原因。

[诊断命令参考 →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/security-doctor.png" alt="11 项全链路安全体检仪表盘与浏览器指纹信号校验" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 外观工坊、脱敏抓包审计与内置 CLI 速查

零前端框架依赖的本机控制台（`http://127.0.0.1:18899`）与原生 macOS 应用：浅深共 12 套精选调色板、6 款质感纹理（素面/毛玻璃/水珠/木质/大理石/亚麻）、主题色自定义与 `⌘L` 一键隐私锁屏；大白话泄漏审计与 `0600` 脱敏抓包（支持按 AI 产品筛选与详情抽屉，30 天滚动清理）；120 秒局域网/Tailscale QR 扫码配对（零云端中继）与 5 大分类 CLI 速查复制卡。

[访问官网展示 →](https://ai-tricky-monkey.github.io/PeaceClaude/#inspect-grid)

</td>
<td width="54%">
  <img src="docs/screenshots/appearance-studio.png" alt="外观工坊 12 套配色与 6 款表面材质实时微缩预览界面" width="100%" />
</td>
</tr>
</table>

**同包内置更多工程细节：**

- **`~18 MB` 内存与 `&lt; 0.2s` 秒开**：纯 Go 零外部依赖单一守护进程 + 原生 Swift/SwiftUI，比 6 GB Linux 虚拟机轻 340 倍。
- **GitHub 私有仓库零后端 E2EE 多机同步（`#cloud`）**：复用本机多账号 `gh` CLI、长效 PAT 或 Device Flow 绑定本人 **Private 私有库**（硬拒绝公开库），内置 **180 天滚动 `refresh_token` 自动续期**、**同账号原位重登保留 E2EE 密钥**与 **双机无感接力 / 60 秒自动让出防并发**；敏感代理账密与可选 CLI 凭据经 `PBKDF2-SHA256 (600,000)` + `AES-256-GCM` 本地加密同步（绝不上传 Desktop/浏览器 Cookies）。
- **零改包、保留官方原版签名**：绝不篡改 `app.asar`、绝不注入三方插件、绝不安装 HTTPS MITM 根证书，端到端保留 Anthropic 官方 `Q6L2SF6YDW` 代码签名。
- **企业 VPN（飞连等）彻底共存（`IP_BOUND_IF`）**：绝不开启全局 TUN 劫持系统路由表，静态出口探针与受护 AI 请求直接绑定宿主机物理网卡出口。
- **Smart Desktop PAC 放行公司内网 SSO**：默认启用 `desktop_proxy_mode: "pac"`，Claude Desktop 访问内网登录页与私有地址走 `DIRECT`，AI 接口与遥测走静态出口。
- **Fail-Closed 秒锁 + macOS 内核 `pf` 丢包**：静态 IP 漂移或手动锁网立即返回 `HTTP 503`、切断活跃 SSE 长连接，并由内核锚点静默拦截未走代理的 Anthropic 直连包。
- **本机 CLI 无损升级保护**：穿透 nvm/wrapper 自动识别版本并提醒，升级 `claude` 后自动补全静态 IP 包装器，升级 `codex` 不破坏用户本地 wrapper。
- **零迁移平滑兼容**：`peaceclaude` 主命令与兼容别名 `pclaude` / `peacegate` / `pgate` 共用同一份 `~/.peaceclaude/` 目录、`18897`–`18899` 端口与 LaunchAgent `com.peaceclaude.daemon`。

---

## 覆盖范围与零虚拟机方案对比

> **AI 安全域包：** `Claude Desktop & Code CLI` · `GPT · Codex` · `Antigravity` · `Cursor` · `Gemini CLI`  
> **工作台与 CLI：** `Orca` · `T3 Code` · `原生 claude / codex / agy / gemini CLI`  
> **浏览器矩阵：** `Arc（支持 Space 分组）` · `Google Chrome` · `Brave` · `Microsoft Edge` · `隔离登录 Chrome`  
> **操作系统：** `macOS Universal (arm64 + x86_64)` · `Windows 10/11 (amd64 + arm64)` · `Ubuntu / Debian (.deb / tar.gz)` · `iOS 17+`

| 对比维度 | 裸系统代理 / 全局 TUN | 重量级 Linux 桌面虚拟机 | **PeaceClaude（零虚拟机架构）** |
|---|---|---|---|
| **内存与磁盘开销** | `50–200 MB`，规则易漏 | `4–8 GB` 内存 + `15–30 GB` 磁盘 | **`~18 MB` 内存 · `16 MB` 安装包** |
| **冷启动速度** | `< 1s` | `25–45s` 启动系统与桌面 | **`< 0.2s` 秒开工作台** |
| **原生客户端体验** | 原生（易 Split-IP / 泄漏时区） | 画面压缩卡顿、剪贴板割裂 | **100% 原生 Desktop、CLI、Arc 与 iPhone** |
| **Fail-Closed 防泄漏** | 代理闪断直接回退本地直连 | 依赖虚拟机内防火墙 | **秒锁 `503` + 断活跃流 + `pf` 内核丢包** |
| **时区 / 语言 / 字体对齐** | 暴露 `Asia/Shanghai` + `zh-CN` | 需全套改造虚拟机环境 | **随静态节点城市自动对齐 `TZ` / `LANG` / `Intl` / Canvas** |
| **零改包原版签名** | 易误混用改包 / 重签名注入方案 | 依赖虚拟机内独立环境 | **完整保留官方签名（`Q6L2SF6YDW`）· 零 MITM** |
| **企业 VPN（飞连）共存** | 开启 TUN 极易断网冲突 | 虚拟网卡桥接冲突 | **绝不开 TUN · 物理网卡旁路无冲突** |

---

## 零虚拟机架构

```mermaid
flowchart LR
    U1["Claude Code CLI 与手机远程对话"] --> P1["进程级隔离 (CLAUDE_CONFIG_DIR + TZ + en-US)"]
    U2["Claude Desktop (PeaceClaude)"] --> P2["独立 user-data-dir + 禁 QUIC + 智能 PAC"]
    U3["Arc / Chrome / Brave / Edge"] --> P3["系统 PAC + 域名定向 MV3 护航扩展"]
    U4["Codex / Antigravity / Cursor / Gemini / Orca / T3"] --> P4["AI 域包 PAC + 可回滚工作台接入"]
    U5["PeaceClaude iOS (LAN / Tailscale)"] --> M["移动端安全接口 :18900 (Bearer + SSE + 门禁校验)"]

    M --> P1
    P1 --> GW["PeaceClaude 本地网关 (HTTP :18897 / SOCKS5 :18898)"]
    P2 --> GW
    P3 --> GW
    P4 --> GW

    GW --> FG{"Fail-Closed 出口门禁"}
    FG -- "静态 IP 核验通过 (OPEN)" --> UP["静态住宅 IP 上游 (SOCKS5 / HTTP / 本地代理)"]
    FG -- "IP 漂移或手动锁屏" --> BLK["硬阻断 HTTP 503 并切断活跃连接"]
    HOST["绕过代理的直连兜底"] -.-> PF["macOS pf 内核防泄漏锚点"]
    PF -.-> DROP["静默丢弃未代理 IPv4 / IPv6 / UDP"]
```

---

## 极速安装与上手

### 桌面与服务端（macOS · Windows · Ubuntu Linux）

前往 [**GitHub Releases (`v0.5.3`)**](https://github.com/ai-tricky-monkey/PeaceClaude/releases/latest) 下载离线包或一键脚本安装：

- **macOS 通用版（同时支持 Apple Silicon 与 Intel，免 Go 编译环境）**：
  - **DMG 图形安装 ([`PeaceClaude-v0.5.3-macos-universal.dmg`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.3/PeaceClaude-v0.5.3-macos-universal.dmg))**：将 **`PeaceClaude.app`** 拖入 `Applications`，再双击镜像内的 **`Install-PeaceClaude-CLI.command`** 安装命令行并启动后台服务。
  - **命令行一键安装（自动解析最新官方 Release）**：
    ```bash
    curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
    ```
  - *开源 ad-hoc 签名首次打开若提示未认证*，在终端运行一次即可：
    ```bash
    xattr -dr com.apple.quarantine /Applications/PeaceClaude.app ~/.local/bin/peaceclaude
    ```
- **Windows 10 / 11 (`amd64` / `arm64`)**：下载 [`PeaceClaude-v0.5.3-windows-amd64.zip`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.3/PeaceClaude-v0.5.3-windows-amd64.zip) 解压后运行 `peaceclaude.exe service install`。
- **Ubuntu / Debian Linux (`amd64` / `arm64`)**：下载 [`PeaceClaude-v0.5.3-ubuntu-amd64.deb`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.3/PeaceClaude-v0.5.3-ubuntu-amd64.deb)，执行 `sudo apt-get install -y` 后运行 `peaceclaude service install`。
- **源码编译安装（需 Go 1.25+）**：
  ```bash
  chmod +x ./install.sh && ./install.sh
  ```

### 手机伴侣端 — PeaceClaude iOS（纯 SwiftUI 原生）

支持通过二维码免云端中继配对桌面网关，或直接在 iPhone 首页点击「**进入互动演示模式**」离线完整体验全部五 Tab 功能（[iOS 编译与上架指南 →](ios/APP_STORE_GUIDE.md)）：

```bash
cd ios/PeaceSwitch && xcodegen generate && open PeaceSwitch.xcodeproj
```

### 常用高频命令

```bash
# 日常安全入口
peaceclaude cli                                   # 启动隔离版 Claude Code CLI
peaceclaude cli --profile atlas-work              # 指定特定隔离档案运行 CLI
peaceclaude app                                   # 启动隔离版 Claude Desktop
peaceclaude login-browser                         # 打开 2/100 LOW RISK 隔离登录 Chrome

# 多 AI 域包、工作台接入与 CLI 升级
peaceclaude providers enable openai               # 启用 GPT·Codex 域包（PAC 与扩展热同步）
peaceclaude integrate status                      # 检测 Orca / T3 Code / claude CLI 状态
peaceclaude integrate all --providers claude,antigravity,cursor,codex
peaceclaude integrate rollback all                # 一键回滚到备份前的原配置
peaceclaude tools check && peaceclaude tools upgrade claude

# 原生浏览器护航与日常诊断
peaceclaude browser-pac on                        # 开启智能域名分流系统 PAC
peaceclaude browser-shield open --browser arc     # 定位 MV3 扩展目录并打开 Arc 指引
peaceclaude config set-upstream --mode direct-socks5 --addr <IP>:<PORT> --user <U> --pass <P> --expected-ip <IP>
peaceclaude status                                # 查看门禁、静态出口 IP、时区与防御概况
peaceclaude doctor --fix                          # 11 项全链路安全体检并自动修复
peaceclaude diagnose                              # 403 / 断流原因三分诊（network / auth / unknown）
peaceclaude lock "maintenance"                    # 触发 Fail-Closed 紧急断网锁屏
```

完整命令行文档请查阅：[docs/CLI_GUIDE.md](docs/CLI_GUIDE.md)。

---

## 诚实透明的安全边界（零虚拟机设计）

1. **PeaceClaude 明确担保的能力**：Fail-Closed 静态出口网关（绝不回退直连）、IP 漂移秒锁与活跃连接强拆、macOS 内核 `pf` IPv4/IPv6/UDP 丢包防线、物理 `~/.peaceclaude/profiles/<id>/` 配置/Desktop/浏览器目录隔离、宿主环境变量剥离（`ANTHROPIC_BASE_URL`、`CI`、`SSH_CONNECTION`、`SWE_BENCH_*`）、Claude Code 官方隐私开关同步（关闭项删除键、绝不写 `"0"`）、只读暴露面自检（`7890` / `/etc/hosts` / MITM CA / 官方 `Q6L2SF6YDW` 签名）、隐私遥测域名拦截，以及对齐静态节点城市的 `TZ` / `LANG` / `Intl` / Canvas CJK 字体护盾。
2. **与完整硬件虚拟机的边界差异**：进程仍在当前 macOS 用户空间运行，共享正常用户文件权限；若需让 Agent 执行高度不可信代码，请搭配系统权限、容器或虚拟机做文件系统沙盒。
3. **官方安全链与第一方统计边界**：`1p` Desktop 的 `device_check_token` 与 Apple App Attest 属于官方安全链，PeaceClaude 坚持零拦截零篡改；如需关闭第一方统计 Cookie，请直接在 `claude.ai` 隐私设置中手动关闭。
4. **Host 浏览器扩展机制**：现代 Chromium/Arc 禁止软件静默写入未上架商店的扩展；PeaceClaude 在本地生成源码公开的 MV3 扩展并引导您 10 秒开启开发者模式载入，随后只读核验 `Preferences` 确保护航已激活。
5. **不绕过服务条款**：PeaceClaude 聚焦静态 IP 一致性与浏览器/终端指纹对齐，不绕过任何服务商规则，也无法承诺账号永不受限，请遵守各平台使用政策。
6. **工作台写入可逆**：对 Orca（SQLite 乐观锁）与 T3 Code（原子写入 `settings.json`）的修改均先备份至 `~/.peaceclaude/backups/integrations/` 并写后校验，支持一键 `rollback`。

### T3 Code / Orca / iOS 接入安全与风控边界

- **源码可审计的安全保证**：
  1. **零 TLS 解密（无 MITM）、不篡改官方二进制**：HTTPS 仅走标准 `CONNECT` 透传，不安装自签根证书、不伪造 TLS/User-Agent；以纯净隔离环境 `exec` 原生官方 `claude` / `agy` CLI。
  2. **绝不跨目录窃取或复制 OAuth 凭据**：`CLAUDE_CONFIG_DIR` / `CODEX_HOME` / `GEMINI_CLI_HOME` 严格分档存放，绝不读取宿主机 `~/.claude` 并关闭 Orca 裸用量探测。
  3. **`accounts.google.com` 登录页保持本机直连**：Google 登录页面不绕行静态 IP，减少登录验证触发；仅后台纯 API 域名走静态出口。
  4. **手机到桌面安全桥**：**PeaceClaude iOS** 绝不逆向 `claude.ai` 或在手机留存 Anthropic 凭据，所有远程对话请求均经 SHA-256 Bearer 通道送达 Mac 网关，依次受 Fail-Closed 门禁（`503`）与 Split-IP 档案围栏（`423`）保护后再调用官方 CLI。
- **用户侧务必遵守的 4 条防封红线**：
  1. 遵守官方订阅使用规范：高频自动化任务优先用官方 API Key，**严禁**使用篡改 Client ID 或抓取免费额度的三方逆向工具。
  2. 使用干净独享的静态住宅 / ISP IP（避免万人骑或已被污染的机房 IP 段）。
  3. 在 PeaceClaude 切号后及时点击「同步当前档案」（`peaceclaude integrate sync`），多电脑切换时先启用 iOS `FENCED` 隔离锁，严防同一账号 Split-IP 双活。
  4. 始终通过已接入的工作台或 `peaceclaude cli` 启动，切勿绕过包装器裸跑泄漏真实 IP 与 `Asia/Shanghai` 时区。

---

## 社群与支持

- **Twitter / X**：关注 [`@dreamflyer2026`](https://x.com/dreamflyer2026)，获取版本更新、多 AI 防封实战与日常迭代动态。
- **微信交流群**：扫码添加作者 **Tricky Monkey**（备注 **`PeaceClaude`**），受邀加入 PeaceClaude 用户交流群。

  <p><img src="docs/screenshots/wechat-community-qr.png" alt="PeaceClaude 微信交流群二维码" width="180" /></p>

- **需求反馈与共建**：快速迭代中，遇到 Bug 或需要新能力欢迎直达 [GitHub Issues 提交反馈](https://github.com/ai-tricky-monkey/PeaceClaude/issues)。
- **安全与隐私边界**：详见 [诚实透明的安全边界](#诚实透明的安全边界零虚拟机设计) —— 纯本地 Go 守护进程，零云端中继与遥测。
- **支持项目**：欢迎点击右上角 [Star 收藏本仓库](https://github.com/ai-tricky-monkey/PeaceClaude)，第一时间追踪 macOS 与 iOS 后续发布。

---

## 致谢

- PeaceClaude 的防风控理念受开源社区 Fail-Closed 静态出口隔离实践（含 `Claude-Cage` 思路）启发，并以纯 Go 零外部依赖本地守护与 SwiftUI 架构独立实现。
- 浏览器环境风险评分检测参考公开诊断工具 [`fuck-claude.app`](https://fuck-claude.app/)。

---

## 开源协议（License）

本项目以 **GNU Affero General Public License v3.0 only（`AGPL-3.0-only`）** 开源，完整条款见 [`LICENSE`](LICENSE)，商标保留与 App Store 双许可说明见 [`NOTICE`](NOTICE)。
