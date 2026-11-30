# PeaceClaude CLI & 控制台完整使用指南

> **仓库隐私与数据脱敏声明**：本仓库（`ai-tricky-monkey/PeaceClaude`）已公开。下文与 `docs/screenshots/` 中涉及的域名、账户邮箱（`*@example.com`）、设备 UUID 及静态出口 IP（RFC 5737 保留文档地址 `203.0.113.42`）均来自独立隔离沙盒的演示数据，不包含任何个人真实静态节点、代理账密或账户凭据。

`peaceclaude`（兼容别名 `pclaude` / `peacegate` / `pgate`，老用户命令无需修改）面向 macOS 提供零虚拟机的 Claude Desktop、Claude Code CLI 与隔离浏览器多账号管理与 Fail-Closed 静态 IP 防风控安全套件。

---

## 一、快速上手与日常核心指令

```bash
# 1. 验证本地安全网关、静态出口 IP 与各端就绪状态
peaceclaude status

# 2. 执行 11 项全链路安全体检（发现配置问题可自动修复）
peaceclaude doctor
peaceclaude doctor --fix

# 3. 启动隔离版 Claude Code CLI（默认使用当前激活档案）
peaceclaude cli
pclaude cli --continue                 # 透传任意原生参数给 claude CLI
peaceclaude cli --profile work-pro     # 指定特定隔离档案运行 CLI

# 4. 启动隔离版 Claude Desktop 或打开可编辑 Web 控制台
peaceclaude app --profile work-pro
peaceclaude ui

# 5. 开启多 AI 域包并一键接入 Orca / T3 Code（详见第三节 5、6 小节）
peaceclaude providers list
peaceclaude integrate status
```

---

## 二、安全前提必读：CLI 登录链路、PAC 与位置元数据

### 1. 用 `peaceclaude cli` 自动打开 Arc / Chrome / Safari 登录安全吗？
- **CLI 进程自身**：`peaceclaude cli` 会强制注入 `HTTP_PROXY` / `HTTPS_PROXY=127.0.0.1:18897`、`TZ` 与 `LANG=en_US.UTF-8`，并剥离宿主 `ANTHROPIC_BASE_URL` 等中转环境变量，因此 CLI 自身的全部 API 请求 **100% 经由静态 IP 代理出口**。
- **终端自动唤起系统浏览器（Arc 等）时**：终端环境变量**不会**继承给 macOS 已运行或新打开的 GUI 浏览器。系统浏览器访问 `claude.ai` 与 `platform.claude.com` 是否走静态出口，**完全取决于 macOS「系统浏览器 PAC」是否开启**：
  - **已开启 PeaceClaude PAC（守护进程默认自动开启）**：Arc / Chrome / Safari 访问 Claude 登录与授权域时自动走 `127.0.0.1:18897` 静态代理出口；同时不影响正常访问飞连内网、Google 等日常网站。
  - **手动关闭了 PAC 的情况**：若已手动关闭系统 PAC，切勿用默认普通浏览器完成登录（此时容易走当前宿主机网络导致 Split-IP）；请改用完全独立的隔离登录浏览器：
    ```bash
    peaceclaude login-browser --profile <ID>
    # 或直接在 Web 控制台点击账号卡上的「隔离浏览器登录」
    ```

### 2. Claude 账户 Privacy 中的 `Location metadata` 会暴露真实本地地址吗？
- Anthropic 的 `Location metadata`（结合服务侧风控判定）主要依据**出站请求的出口 IP 进行粗粒度城市/区域定位**，在静态代理出口下反映的是静态节点所在地信息，而不是本地城市。
- 为进一步杜绝网页端通过 HTML5 Geolocation API 探测宿主机 macOS CoreLocation，`peaceclaude login-browser` 在每次启动隔离 Chromium 前，都会在档案 `Default/Preferences` 中预写 `profile.default_content_setting_values.geolocation = 2`（全局禁止获取地理位置权限），同时禁用本地 `dns_prefetching`、`async_dns` 与 QUIC/UDP 直出。

### 3. 隔离浏览器的全维度反中国环境指纹加固（`https://fuck-claude.app/` 实测低风险）
为避免浏览器侧暴露中文语言偏好、`Intl.DateTimeFormat().resolvedOptions().locale`（受 macOS 系统 `AppleLanguages` 影响）或 Canvas 中文字体列表：
- **启动首选项强覆盖**：`ensureBrowserPrivacyPrefs` 在每次启动前覆盖写入 `Default/Preferences`（`intl.accept_languages`/`selected_languages = en-US,en`、`enable_do_not_track = true`、`geolocation = 2`、`dns_prefetching = false`、`async_dns = false`）与 `Local State`（`intl.app_locale = en-US`），配合 `--accept-lang=en-US,en` 消除 `zh-CN` 残留；
- **Identity Shield MV3 扩展注入**：对 Chrome/Chromium/Brave/Edge，启动时通过仅绑定 `127.0.0.1` 的临时 CDP 端口执行 `Extensions.loadUnpacked` 加载本地 `peace-shield-ext`（随后立即 `Page.navigate` 并断开连接，绝不调用 `Runtime.enable`）：统一请求头 `Accept-Language`、`Sec-GPC: 1`、`DNT: 1`，补齐 `navigator.globalPrivacyControl = true`、`Intl` 默认区域为 `en-US`（`Intl.DateTimeFormat().resolvedOptions().locale`），并在 Canvas `2D` Context font setter 屏蔽常见简/繁中文字体枚举检测（不影响正常页面 DOM 文字渲染）；
- 可在控制台「安全检测 → 浏览器环境信号自检」右上角点击 **「隔离浏览器实测」**，或终端执行 `peaceclaude login-browser https://fuck-claude.app/` 验证 **LOW RISK（低风险）** 得分。

---

## 三、全量 CLI 子命令速查

### 1. 日常入口启动

| 命令 | 别名 | 参数说明 | 作用与行为 |
|---|---|---|---|
| `peaceclaude cli` | `pclaude` / `peacegate` / `pgate` | `--profile <ID>`、`--dry-run`、`-- <args...>` | 前置执行静态出口 Fail-Closed 门禁校验，注入静态代理与美区时区/语言后启动隔离版 Claude Code CLI |
| `peaceclaude app` | 同上 | 子命令 `run \| takeover \| reset \| install`、`--profile <ID>`、`--dir <PATH>`、`--yes`、`--dry-run` | 启动独立 `--user-data-dir` 与 `--disable-quic` 的 Claude Desktop；`takeover` 接管误开的原生实例；`install` 安装或导出 `PeaceClaude.app` |
| `peaceclaude login-browser` | `browser` | `--profile <ID>`、`--dry-run`、`[url]` | 拉起带独立 `browser-profile`、强制代理、禁用 WebRTC UDP/Geolocation 与时区对齐的隔离登录浏览器 |
| `peaceclaude browser-pac` | `pac` | `status \| on \| enable \| off \| disable`、`--dry-run`、`--json` | 管理 macOS 系统默认浏览器 PAC 分流（仅代理已启用 AI 域包，Google 登录页与日常网页直连） |
| `peaceclaude browser-shield` | `shield` | `status \| sync \| open [--browser arc]`、`--json` | 生成/热同步域名定向 MV3 护航扩展并检测 Arc / Chrome / Brave / Edge 等加载状态（仅护已启用 AI 域与检测站，不干扰日常网页） |
| `peaceclaude ui` | `dashboard` | `--no-open` | 在默认浏览器打开或聚焦本地 Web 工作台（默认 `http://127.0.0.1:18899`）；加 `--no-open` 仅输出 URL |

### 2. 多账号档案（Profile）与规则同步

| 命令 | 别名 | 参数说明 | 作用与行为 |
|---|---|---|---|
| `peaceclaude profile list` | `profiles`, `org` | `--json` | 列出所有隔离档案、账号邮箱/UUID、套餐等级（含 Desktop Free 自动识别）、CLI/Desktop 激活状态 |
| `peaceclaude profile create [--note '...'] [--use] <ID>` | `bind`, `add` | `--note '...'`、`--use`（需置于 `<ID>` 之前） | 在 `~/.peaceclaude/profiles/<ID>/` 下新建物理隔离目录与独立设备指纹 |
| `peaceclaude profile use <ID>` | — | `<ID>` | 将指定档案设为「当前使用」（同步通知运行中的守护进程） |
| `peaceclaude profile delete <ID>` | `rm` | `<ID>` | 彻底删除指定非 `default` 档案数据并清理对应隔离进程；若删的是当前使用档案自动回切 `default` |
| `peaceclaude rules` | — | `status \| on \| sync \| off`、`--json` | 跨所有隔离档案同步共享全局 `CLAUDE.md`、`skills/`、`agents/`、`hooks/` |
| `peaceclaude clean` | `fingerprint-clean` | `--profile <ID>`、`--dry-run`、`--yes`、`--json` | 安全可恢复清理设备 UUID 与缓存痕迹（自动归档备份且严格保护 `CLAUDE.md`/`skills`/`settings.json`） |

### 3. 后台守护服务、静态 IP 上游与门禁防护

| 命令 | 别名 | 参数说明 | 作用与行为 |
|---|---|---|---|
| `peaceclaude service` | — | `start \| stop \| restart \| status \| install \| ensure-autostart [--if-enabled] \| run`、`--no-launchd`、`--json` | 管理 LaunchAgent 开机自启（幂等自检注册/修复，已注册则跳过）与本地 HTTP (`:18897`) / SOCKS5 (`:18898`) / 控制面 (`:18899`) |
| `peaceclaude remote` | — | `status \| enable [--mode lan\|custom] [--port 18900] [--relay-url URL] \| disable \| pair [--host H] [--json]` | 管理手机端 PeaceClaude 远程配对监听与 120 秒一次性 QR 凭证 |
| `peaceclaude config show` | — | 无 | 输出已自动脱敏的 `~/.peaceclaude/config.json` 当前配置 |
| `peaceclaude config set-upstream` | — | `--mode <local-proxy\|direct-socks5\|direct-http>`、`--addr HOST:PORT`、`--user`、`--pass`、`--expected-ip` | 切换直连 Webshare SOCKS5/HTTP（零 Split-IP）或接管本地 Clash |
| `peaceclaude config import-clash` | — | `--file PATH`、`--node NAME`、`--apply` | 安全预览 Clash 节点摘要并支持 `--apply` 一键导入为独立上游（绝不回显密码） |
| `peaceclaude config gateway` | — | 无 | 实时验证静态出口 IP、Split-IP 一致性与 `platform.claude.com` OAuth TLS 连通性 |
| `peaceclaude config set` | — | `<key> <value>` | 支持修改 `expected_ip`、`strict_split`、`telemetry_shield`、`auto_peace_desktop`、`auto_start_launch_agent`、`bypass_vpn`、`outbound_interface`、`cli_path`、`timezone`、`language` |
| `peaceclaude lock` / `unlock` | — | `[reason]` | 手动触发 Fail-Closed 紧急熔断（秒断全部 Anthropic 连接）/ 解锁并触发重检 |
| `peaceclaude vm-proxy` | `pf` | `status \| render \| on \| off \| install \| uninstall`、`--json` | 生成 `pfctl -n` 校验通过的 macOS `pf` 防直连 & IPv6 阻断规则与 Cowork VM 代理配置 |

### 4. 全链路体检、403 三分诊、审计与维护

| 命令 | 参数说明 | 作用与行为 |
|---|---|---|
| `peaceclaude status` | `--json`、`--check` | 汇总守护状态、出口 IP/城市/时区/语言、Split-IP 告警与 `pf` 状态 |
| `peaceclaude doctor` | `--json`、`--fix` | 运行 11 项隔离与网络体检（0-100 分），涵盖直连阻断、DNS、时区、Fail-Closed、UDP 与 IPv6 约束 |
| `peaceclaude diagnose` | `--json` | 遇到 HTTP 403 或连接异常时区分 `network` / `auth` / `unknown`，防止误操作退登伤及凭证 |
| `peaceclaude leaks` | `--since 24h`、`--clear`、`--json` | 结合网关拦截记录与宿主机 `lsof` 扫描定位直连 Anthropic CIDR 的泄露连接 |
| `peaceclaude capture` | `on \| off \| status \| list \| show <id> \| clear`（`--limit`、`--json`） | 本地脱敏请求抓包审计（`Authorization` / `Cookie` / Query Token 严格 `[REDACTED]`，30 天滚动清理） |
| `peaceclaude logs` | `-n 60` | 查看守护进程最近 N 行运行日志 |
| `peaceclaude setup` | `--no-launchd`、`--no-app` | 初始化目录与启动器 |
| `peaceclaude uninstall` | `--purge-data` | 卸载后台服务与 `.app` 启动器（默认保留隔离档案目录） |
| `peaceclaude version` | — | 打印构建版本号与 commit 摘要 |

### 5. 多 AI 安全域包（`providers`）与多产品隔离运行（`run` / `product-profile`）

| 命令 | 参数说明 | 作用与行为 |
|---|---|---|
| `peaceclaude providers list`（别名 `provider` / `status`） | `--json` | 列出全部 5 个域包（`claude` 必选 / `openai` GPT·Codex / `antigravity` / `gemini` / `cursor`）及开启状态 |
| `peaceclaude providers enable [--json] <id>` | `claude\|openai\|antigravity\|gemini\|cursor`、`--json`（需置于 `<id>` 之前） | 开启指定域包；**PAC、网关策略与原生浏览器护航同时热生效**，无需重启守护进程 |
| `peaceclaude providers disable [--json] <id>` | 同上（`claude` 不可关闭）、`--json`（需置于 `<id>` 之前） | 关闭指定域包并同步收回对应域名的静态 IP 路由 |
| `peaceclaude run <product> [--profile P] [--dry-run] -- ...` | `claude\|codex\|gemini\|antigravity` | 按指定产品与隔离档案注入代理环境及隔离目录变量（`CODEX_HOME` / `GEMINI_CLI_HOME` 等）启动对应 CLI |
| `peaceclaude product-profile <product> list\|create\|use\|delete [name]` | `--display-name`、`--note`、`--use`、`--json` | 管理各 AI 产品独立隔离 Profile（`default` Antigravity 保持原生目录防误伤，新建隔离档启用独立 `HOME` 沙盒） |

```bash
peaceclaude providers list
peaceclaude providers enable openai
peaceclaude providers enable gemini
peaceclaude product-profile codex create work-2 --use
peaceclaude run codex --profile work-2
```

> `accounts.google.com` 等登录页仍走**本机直连**；只有纯 API 域名（例如 Antigravity / Gemini API）才走静态 IP。

### 6. 工作台一键接入（`integrate`，别名 `integrations`）

| 命令 | 参数说明 | 作用与行为 |
|---|---|---|
| `peaceclaude integrate status` | `--json`（支持 `list` 别名） | 只读检测 Orca / T3 Code / 全机 `claude` 命令的接入状态、`CODEX_HOME` 与隔离档案 Claude CLI 登录态 |
| `peaceclaude integrate <orca\|t3code\|claude-cli\|all>` | 支持 `apply <target>` 与 `t3`/`claude_cli`/`claude` 别名；`--providers claude,antigravity,cursor,codex`（亦兼容 `openai`/`gpt` 别名）、`--no-restart`、`--json`、`--local` | **严格幂等**接入目标工作台；配置未变时短路跳过、不新建冗余备份且不重启；运行中的应用仅优雅退出再重启（`--no-restart` 跳过） |
| `peaceclaude integrate sync` | `--force-restart`、`--json`、`--local` | 切换账号档案后，同步已接入的 Orca / T3 Code（联动 Claude 与 Codex 隔离档案） |
| `peaceclaude integrate rollback <orca\|t3code\|claude-cli\|all>` | `--no-restart`、`--json` | 回滚到接入前备份的原配置 |
| `peaceclaude tools [status\|check]` | `--check`、`--local`、`--json` | 检测本机 `claude` / `codex` / `gemini` CLI 安装方式、当前版本与远端更新 |
| `peaceclaude tools upgrade <claude\|codex\|gemini\|all>` | `--local`、`--json` | 安全一键升级对应或全部本机 CLI（升级原生 Claude 后自动恢复静态 IP 包装器） |

```bash
peaceclaude integrate status --json
peaceclaude integrate all --providers claude,antigravity,cursor,codex
peaceclaude integrate sync
peaceclaude integrate rollback orca
peaceclaude tools status --check
peaceclaude tools upgrade all
```

- **严格幂等 + 先备份后校验**：配置未变时直接返回 `changed=false`，不创建冗余备份目录、也不重启应用；确有改动时先备份到 `~/.peaceclaude/backups/integrations/` 并写后读回校验。
- **隔离档案登录态不串号**：若所绑隔离档案的 Claude CLI 尚未登录，仅在界面高亮提示并给出 `peaceclaude cli [--profile <ID>] auth login`，绝不跨目录复制宿主机 `~/.claude` 凭据。
- **绝不强杀**：运行中的应用只会被优雅退出再重启。
- **全机 `claude` 命令**经 PeaceClaude 门禁，并停用 cac 劫持；切换 Claude / Codex 档案时可自动同步已接入的 Orca / T3 Code。
- **本机 CLI 版本与升级**：`peaceclaude tools [status|check|upgrade <claude|codex|gemini|all>]`（支持 `--local` / `--json`），升级原生 Claude 后自动恢复 PeaceClaude 包装器，升级 npm 版 Codex 不破坏本地 wrapper。
- Web 控制台「**AI 产品与工作台**」页提供完整的产品矩阵、隔离 Profile 管理、CLI 升级与工作台接入能力。

---

## 四、Web 工作台核心页面说明（脱敏沙盒演示截图）

> 工作台默认由 `/Applications/PeaceClaude.app` 或 `http://127.0.0.1:18899` 打开，按极简高密度仪器风格设计；同样已将本指南内建进左侧 **「系统与连接 → CLI 使用指南」** 中支持一键复制。

### 1. 多账号中心与多 AI 护航矩阵
- **多 AI 安心护航矩阵带**：顶部卡片直观展示 Claude、Antigravity、GPT·Codex、Gemini CLI、Cursor 的域包护航状态、当前使用档案与放行/拦截流量，点击即可直达配置。
- **当前使用突出显示**：焦点卡带主题主色高亮边框与 **「● 当前使用」** 胶囊标签，跟随主题切换自动联动变色。
- **Free 免费号清晰标识**：自动识别仅通过 Claude Desktop 激活的 `Free` 档案，在配额区明确说明「免费账号（Free）无 5h / Weekly 付费配额」，不显示令人误解的 `0%` 空白进度条；长账号名自动省略号截断且鼠标悬停可看全称。
- **安全得分直达与直接删除**：每张卡片均直接展示当前隔离安全得分（如 `安全 100分`），点击即跳「安全检测」；非 `default` 档案在列表即可二次点击直接删除。

![多账号中心脱敏截图](screenshots/accounts-overview.png)

### 2. AI 产品与工作台（`#integrations`：多 AI 产品矩阵 + Orca / T3 Code / Claude CLI）
- **受护 AI 产品矩阵**：集中管理 `claude`（必选不可关闭）、`antigravity`、`openai`（GPT·Codex）、`gemini`（Gemini CLI）与 `cursor` 的域包开关、受护域名、实时放行/拦截/泄漏统计、隔离 Profile 路径管理与一键直达抓包/审计。
- **幂等一键接入与 CLI 登录感知**：支持 **Claude Code CLI**、**Orca** 与 **T3 Code** 的只读状态检测、无变更短路幂等、自动提示未登录的隔离 Claude CLI 命令、自动联动 `CODEX_HOME`，支持随时「回滚到接入前」。
- **切号自动同步**：可独立开启「切换账号档案时自动同步 Orca / T3 Code」，或点击「同步当前档案」绑定至当前激活档案。

### 3. 大白话泄漏审计与脱敏抓包（右侧滑出详情抽屉）
- **#leaks / #capture** 按 AI 产品筛选（全部 / Claude / Antigravity / GPT·Codex / Gemini / Cursor / 隐私遥测），并以通俗中文解释拦截与放行原因，点击任意行从右侧滑出结构化详情抽屉查看脱敏请求头与说明。

### 4. 安全检测与分诊（右上角一键修复 + 即时刷新 + 11 项验证）
- 覆盖 IPv4/IPv6 出站拦截、SOCKS5 远端 DNS、美区时区语言、Desktop 防暴露、`Fail-Closed`、UDP 禁 QUIC 等 **11 项**；
- 检测项存在问题时，修复按钮统一对齐在**检查卡标题行右上角**；点击单项修复或顶部「一键修复全部」后自动触发复检并同步刷新条目状态、总分和所有账号安全徽章。

![安全检测与分诊脱敏截图](screenshots/security-doctor.png)

### 5. 原生浏览器多选护航与 Arc Space 分组选择
- 开启系统 PAC 后，独立打开浏览器访问 AI 网站即可自动获得静态出口保护；对 Arc 支持读取 `StorableSidebar.json` 按 Space 所属 Profile 分组多选护航，仅校验用户勾选的 Space 组；
- 点击 **「打开目录并引导载入」** 即可在 Finder 中高亮选中 `~/.peaceclaude/extensions/native-browser-shield/` 并复制对应扩展管理页地址，完成后在原生 `Asia/Shanghai` 浏览器上同样可达成 `fuck-claude.app` `2/100 LOW RISK`。

![原生浏览器多选护航截图](screenshots/native-browser-shield.png)

### 6. CLI 使用指南与外观工坊纹理
- **CLI 使用指南**：集中呈现 5 大分类常用终端命令（含 `peaceclaude run` 与 `product-profile`），支持一键复制。
- **7:5 外观工坊**：提供鲜明大胆的 **6 套浅色 + 6 套深色配色** 与 **6 款可叠加表面材质纹理**（纯净素面 / 炫彩毛玻璃 / 微晶水珠 / 温润木质 / 天然大理石 / 亚麻经纬），搭配实时微缩画布预览与字体缩放。
- **7:5 远程配对台**：签发 120 秒有效一次性配对二维码，支持手机端扫码接入限权 `/mobile` 页面快速切换当前使用档案、查看额度与控制网关。

| 外观工坊脱敏截图 | 远程配对台脱敏截图 | CLI使用指南脱敏截图 |
|---|---|---|
| ![外观工坊脱敏截图](screenshots/appearance-studio.png) | ![远程配对台脱敏截图](screenshots/remote-pair.png) | ![CLI使用指南脱敏截图](screenshots/cli-guide.png) |
