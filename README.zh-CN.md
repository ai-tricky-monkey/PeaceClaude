<p align="center">
  <img src="internal/ui/assets/peace-logo.png" alt="PeaceClaude Logo" width="88" />
</p>

<h1 align="center">PeaceClaude</h1>

<p align="center">
  <strong>始于守护 Claude，一站守护所有 AI —— 同时覆盖 Claude、GPT·Codex、Antigravity、Cursor 与 Gemini，并支持 Orca / T3 Code 一键安全接入</strong><br/>
  覆盖 macOS · Windows · Ubuntu · Web · iOS 的零虚拟机 Fail-Closed 静态 IP 安全工作台：AI 客户端在宿主机原生速度下运行，严格锁定已验证的静态出口 IP、同步时区语言、浏览器信号实测 <code>2 / 100 LOW RISK</code>，并配备纯原生 SwiftUI 伴侣应用 <strong>PeaceSwitch</strong>（桌面端管出口门禁与隔离，手机端管开关与切号）。
</p>

<p align="center">
  <a href="README.md">English</a> · <strong>简体中文</strong> · <a href="docs/CLI_GUIDE.md">CLI 完整指南</a> · <a href="https://ai-tricky-monkey.github.io/PeaceClaude/">独立介绍官网</a> · <a href="ios/APP_STORE_GUIDE.md">iOS 上架指南</a> · <a href="docs/DEPLOYMENT_GUIDE.md">官网托管指南</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/版本-v0.3.0-D97757?style=flat-square" alt="Version v0.3.0" />
  <img src="https://img.shields.io/badge/全平台-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%7C%20iOS-18181B?style=flat-square" alt="macOS Windows Ubuntu iOS" />
  <img src="https://img.shields.io/badge/资源占用-~18MB%20内存%20%7C%20零虚拟机-10B981?style=flat-square" alt="Zero VM ~18MB RAM" />
  <img src="https://img.shields.io/badge/Go-零第三方依赖标准库-00ADD8?style=flat-square&logo=go" alt="Zero Dependencies Go" />
  <img src="https://img.shields.io/badge/出站门禁-Fail--Closed%20%2B%20pf-0D9488?style=flat-square" alt="Fail-Closed + pf" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/开源协议-AGPL--3.0-2563EB?style=flat-square" alt="License AGPL-3.0" /></a>
</p>

---

<p align="center">
  <img src="docs/screenshots/accounts-overview.png" alt="PeaceClaude 多账号安心工作台全景" width="100%" />
</p>

## 为什么选择 PeaceClaude？

在 macOS 上用静态 IP 使用官方 Claude 长期面临两难：直接开系统代理极易因链路抖动、Split-IP、`Asia/Shanghai` 时区或中文浏览器字体暴露环境特征；而在本地跑一个完整的 Linux 桌面虚拟机，每次吃掉 4–8 GB 内存和几十 GB 磁盘，画面拖拽卡顿，还割裂了原本丝滑的 macOS 开发流。

**PeaceClaude 给出第三条路**：以纯 Go 零外部依赖的单二进制安全网关为核心（内存仅 `~18 MB`、启动 `<0.2s`），配合原生 Swift/WKWebView 桌面控制台、内核级 `pf` 防直连锚点与域名定向 MV3 护航扩展，让官方全入口在宿主机原生运行态下同时拥有确定性的安全门禁。

| 对比维度 | 裸系统代理 / TUN 接管 | 重量级 Linux 桌面虚拟机 | **PeaceClaude（零虚拟机架构）** |
|---|---|---|---|
| **内存与磁盘开销** | `50–200 MB`，规则易漂移 | `4–8 GB` 内存 + `15–30 GB` 磁盘 | **`~18 MB` 内存 · `16 MB` 安装包** |
| **冷启动速度** | `< 1s` | `25–45s` 启动系统与桌面 | **`< 0.2s` 秒开工作台** |
| **原生客户端体验** | 原生（但经常裸奔或串号） | 远程桌面压缩延迟明显 | **100% 原生 Claude Desktop、CLI 与 Arc/Chrome** |
| **Fail-Closed 门禁** | 代理闪断直接回退本机出口 | 依赖 guest 内部防火墙 | **IP 漂移零容忍秒锁 `503` + 断流 + `pf` 丢包** |
| **时区 / 语言 / 字体对齐** | 暴露宿主机 `Asia/Shanghai` + `zh-CN` | 需全套配置虚拟机 locale | **随静态节点城市自动同步 `TZ` / `LANG` / `Intl` / Canvas** |
| **日常原生浏览器 (Arc/Chrome)** | 要么全站绕行、要么 Split-IP | 只能在虚拟机内置浏览器用 | **PAC + 域名定向 MV3 扩展 (`2/100 LOW RISK`)** |
| **多账号管理与防串号** | 手动清理凭据 | 多个虚拟机或手动换目录 | **物理隔离档案 + 单活 `claude://` 回调护航** |
| **企业 VPN（飞连）共存** | 开启 TUN 极易断网冲突 | 桥接网卡冲突 | **绝不开 TUN · 与飞连及公司内网完全无冲突** |

---

## 全局架构一览

所有已启用的 AI 入口（默认 Claude，按需扩展 GPT·Codex / Antigravity / Cursor / Gemini 与 Orca / T3 Code）经本地 Fail-Closed 安全网关统一校验出口；飞书、内部研发系统与日常网页保持本机直连零干扰。

```mermaid
flowchart LR
    U1["Claude Code CLI (peaceclaude cli)"] --> P1["进程级隔离 (TZ + en-US + 剥离宿主中转)"]
    U2["Claude Desktop (PeaceClaude)"] --> P2["独立 user-data-dir + 禁 QUIC"]
    U3["原生浏览器 (Arc / Chrome)"] --> P3["系统 PAC + 域名定向 MV3 扩展"]
    U4["隔离登录浏览器"] --> P4["首选项强覆 + 本地回环 CDP 护航"]
    U5["Codex / Antigravity / Cursor / Gemini / Orca / T3 Code"] --> P5["AI 域包 PAC + 工作台接入"]

    P1 --> GW["PeaceClaude 本地安全网关 (HTTP :18897 / SOCKS5 :18898)"]
    P2 --> GW
    P3 --> GW
    P4 --> GW
    P5 --> GW

    GW --> FG{"Fail-Closed 出口门禁"}
    FG -- "静态 IP 核验通过 (OPEN)" --> UP["静态美国 IP 上游 (Webshare SOCKS5/HTTP 或本地 Clash)"]
    FG -- "IP 漂移或手动锁屏" --> BLK["硬阻断 503 并切断活跃连接"]
    HOST["绕过代理的直连兜底"] -.-> PF["macOS pf 内核防泄漏锚点"]
    PF -.-> DROP["静默丢弃 Anthropic 直连 IPv4/IPv6/UDP"]
```

---

## 核心能力与工作台预览

### 1. 11 项全链路安全体检与零废话诊断
覆盖 IPv4/IPv6 内核 `pf` 阻断、SOCKS5 远端域名解析、隔离进程时区语言实测、Desktop 启动标志审计、Fail-Closed 策略自检、UDP/WebRTC 拦截与静态出口一致性校验；异常项右上角支持一键修复并同轮自动复检刷新总分，已通过项保持精简干练。

<p align="center">
  <img src="docs/screenshots/security-doctor.png" alt="11 项全链路安全检测与浏览器信号自检" width="92%" />
</p>

### 2. 原生浏览器多选护航（Arc / Chrome / Brave / Edge）
仅开启系统 PAC 只能保证 IP 走静态代理，原生浏览器访问网页仍会携带宿主机 `Asia/Shanghai` 时区、`zh-CN` 语言及中文字体表。PeaceClaude 提供 **PAC + 域名定向 MV3 护航扩展** 组合方案：
- **仅护航目标域**：通过 `content_scripts.matches` 与 `declarativeNetRequest.requestDomains` 严格限定仅作用于 `claude.ai`、`claude.com`、`anthropic.com`、`claudeusercontent.com`、`fuck-claude.app` 及已按需启用的 AI 安全域包前端域名（不含 `accounts.google.com`）；**飞书、微信网页版与一切日常网站 100% 保留宿主机原生态零干预**。开启 PAC 后，独立打开原生浏览器即自动走静态出口；对于 **Arc 浏览器**，还会读取 Space 分组支持按需仅护航指定 Space 所属 Profile。
- **全维身份同步**：精确计算 IANA 夏/冬令时偏移、对齐 `Intl` 8 大构造器默认时区区域、剥离 Canvas CJK 字体枚举探测并锁定 WebRTC 防 UDP 泄漏，同时保持原生连接 API 零副作用。
- **实测效果**：在保留宿主机 `TZ=Asia/Shanghai LANG=zh_CN.UTF-8` 环境下，通过系统 PAC + 本扩展在 `fuck-claude.app` 实测达成 **`2 / 100 LOW RISK`**。

<p align="center">
  <img src="docs/screenshots/native-browser-shield.png" alt="原生浏览器多选护航与引导" width="92%" />
</p>

### 3. 原创工作台、外观工坊纹理与局域网手机遥控
工作台内置零外部构建依赖的 Web 控制面（`http://127.0.0.1:18899`）与原生 Swift/WKWebView 应用：
- **Unslop 实时外观工坊**：内置 6 套大胆鲜明浅色 + 6 套高对比深色原创配色、6 款可叠加表面材质纹理（纯净素面 / 炫彩毛玻璃 / 微晶水珠 / 温润木质 / 天然大理石 / 亚麻经纬）、自定义前景与主色微调、字体缩放与 `⌘L` 一键锁屏。
- **大白话泄漏审计与脱敏抓包**：支持按 Claude / Antigravity / GPT·Codex / Gemini / Cursor / 隐私遥测筛选查看，点击任意行从右侧滑出结构化详情抽屉。
- **手机扫码远程配对**：120 秒一次性 ISO-18004 SVG 二维码与限权 Bearer Token（绝不依赖公网云端中继），支持局域网 / Tailscale 手机端查看配额、切号与一键熔断。
- **工作台内置 CLI 速查**：5 大分类常用命令一键复制到剪贴板。

| 外观工坊实时预览 | 手机扫码远程配对 | 内置 CLI 使用指南 |
|---|---|---|
| ![外观工坊](docs/screenshots/appearance-studio.png) | ![远程配对台](docs/screenshots/remote-pair.png) | ![CLI 使用指南](docs/screenshots/cli-guide.png) |

---

## PeaceClaude + PeaceSwitch 家族

- **PeaceClaude**：桌面端 Go 守护进程、CLI（`peaceclaude`，兼容别名 `pclaude` / `peacegate` / `pgate`）与本机 Web 工作台，管**出口门禁与多 AI 隔离**——Fail-Closed 静态 IP 路由、PAC、护航扩展、Claude / GPT·Codex / Antigravity / Cursor / Gemini 多产品 Profile 与工作台接入。
- **PeaceSwitch**：原生 iOS 伴侣应用，管**开关与切号**——配额查看、账号切换与紧急熔断。

---

## 多 AI 安全域包与独立 Profile 体系

始于守护 Claude，但不止于 Claude——一道门禁覆盖多个 AI 服务，只开启你真正在用的域包，并支持按产品独立管理隔离档案：

```bash
peaceclaude providers list                 # 查看全部 5 个域包及开关状态
peaceclaude providers enable openai        # GPT · Codex (OpenAI)
peaceclaude providers enable gemini        # Gemini CLI / API
peaceclaude product-profile codex create work-2 --use
peaceclaude run codex --profile work-2     # 以隔离 CODEX_HOME + 静态门禁运行 Codex
```

| 域包 / 产品 id | 覆盖范围 | 隔离档案机制 |
|---|---|---|
| `claude` | Claude Desktop / Code CLI | `CLAUDE_CONFIG_DIR` + 独立 Desktop/Browser 目录（必选） |
| `antigravity` | Antigravity | 默认保留原生目录不干扰，新建隔离档独立 `HOME` 沙盒 |
| `openai` / `codex` | GPT · Codex (OpenAI) | `CODEX_HOME` 独立隔离档案 |
| `gemini` | Gemini CLI / API | `GEMINI_CLI_HOME` 父目录独立隔离 |
| `cursor` | Cursor | 原生目录直通展示 + 域包路由 |

- 开启 / 关闭域包后，**PAC、网关策略与原生浏览器护航同时热生效**，无需重启守护进程。
- `accounts.google.com` 等登录页仍走**本机直连**；只有纯 API 域名（例如 Antigravity / Gemini API）才走静态 IP。

---

## 工作台一键接入（Orca · T3 Code · claude CLI）

Web 控制台「**AI 产品与工作台**」页（`#integrations`）与 CLI 提供同等能力：

```bash
peaceclaude integrate status [--json]                       # 检测 Orca / T3 Code / claude CLI 接入与登录态
peaceclaude integrate <orca|t3code|claude-cli|all> [--providers claude,antigravity,cursor,codex] [--no-restart]
peaceclaude integrate sync [--force-restart]                # 切换 Claude/Codex 账号档案后同步
peaceclaude integrate rollback <orca|t3code|claude-cli|all> # 回滚到备份的原配置
peaceclaude tools [status|check|upgrade <claude|codex|gemini|all>] # 检测本机 Claude/Codex/Gemini 版本并一键升级
```

- **严格幂等与先备份后校验**：配置无变化时重复点击直接跳过、不新建冗余备份目录也不重启应用；确有变更先备份至 `~/.peaceclaude/backups/integrations/` 并写后读回校验，支持随时 `rollback`。
- **登录态感知与防串号**：实时监测所绑隔离档案的 Claude CLI 登录状态，未登录时高亮给出 `peaceclaude cli [--profile <ID>] auth login` 命令提示，绝不跨目录复制本机 `~/.claude` 凭据。
- **域包别名兼容**：`--providers` 参数使用 `codex`（与 Orca / T3 Code 内部标识一致），同时兼容 `openai` / `gpt` 别名，并同步写入隔离 `CODEX_HOME`。
- **绝不强杀**：运行中的应用只会被**优雅退出再重启**（`--no-restart` 可跳过重启）。
- **本机 CLI 版本监测与一键升级**：自动穿透 nvm/LaunchAgent 路径与本地 wrapper 检测 `claude`、`codex`、`gemini` 版本并提示更新，升级 Claude 后自动恢复静态 IP 包装，升级 Codex 不覆盖本地 wrapper。

<p align="center">
  <img src="docs/screenshots/integrations-workbench.png" alt="PeaceClaude 多 AI 安全域包与工作台一键接入" width="92%" />
</p>

---

## 命令兼容与统一结构

零迁移、零中断——`peaceclaude` 与 `peacegate` 共用同一份配置、端口与数据目录：

| 项目 | 状态 |
|---|---|
| 品牌与命令 | 主名 **`PeaceClaude`**（推荐命令 `peaceclaude`）；兼容别名 `pclaude` / `peacegate` / `pgate` |
| 数据目录 | `~/.peaceclaude/`，统一共用 |
| 端口 | `18897` / `18898` / `18899`，保持不变 |
| LaunchAgent | `com.peaceclaude.daemon`，保持不变 |
| PAC 地址 | `/peaceclaude.pac`（含 `/peacegate.pac` 别名） |
| 发布产物 | 现有 `v0.3.0` 安装包保留原文件名为 `PeaceGate-v0.3.0-*` / `peacegate-v0.3.0-*`，确保下载链接长期有效 |

---

## 30 秒极速安装

### 方式 A：下载 Release 通用离线包（免 Go 环境 · 支持 Apple Silicon 与 Intel）

前往 [**GitHub Releases (`v0.3.0`)**](https://github.com/ai-tricky-monkey/PeaceClaude/releases/latest) 下载对应包（支持 `shasum -a 256 -c SHA256SUMS.txt` 校验）：

- **图形化 DMG 镜像 ([`PeaceGate-v0.3.0-macos-universal.dmg`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-macos-universal.dmg))**：
  1. 将镜像中的 **`PeaceGate.app`** 拖入 **`Applications`**（包内 `Contents/Resources/bin/peacegate` 已内嵌通用双架构二进制，拖入即可直接双击初始化运行）；
  2. 双击镜像内的 **`Install-PeaceGate-CLI.command`** 一键安装 `peacegate` 命令行（别名 `pgate` / `peaceclaude` / `pclaude`）并启动开机自启服务（完整保留现有 `~/.peaceclaude` 数据）。
- **命令行离线包 ([`peacegate-v0.3.0-macos-universal.tar.gz`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/peacegate-v0.3.0-macos-universal.tar.gz))**：
  ```bash
  tar -xzf peacegate-v0.3.0-macos-universal.tar.gz
  cd peacegate-v0.3.0-macos-universal
  ./install.sh
  ```

> 开源工具采用本地 ad-hoc 签名，首次运行如遇 macOS 未认证提示，在终端执行一次即可：
> `xattr -dr com.apple.quarantine /Applications/PeaceGate.app ~/.local/bin/peacegate`

### 方式 B：从源码编译安装（需 Go 1.25+）

```bash
chmod +x ./install.sh
./install.sh
```

### 方式 C：三端协同生态一览（PC / iOS / 独立官网）

| 端别 | 平台覆盖 | 产物与核心能力 | 说明文档 |
|---|---|---|---|
| **PC 桌面与命令行** | macOS (`arm64`+`amd64`)、Windows 10/11 (`amd64`+`arm64`)、Ubuntu Linux (`amd64`+`arm64`) | `./scripts/package-all-platforms.sh` 自动构建 `.zip` / `.tar.gz` / `.deb`；各系统原生开机自启 + 域内 PAC + 物理网卡旁路 | [CLI 指南](docs/CLI_GUIDE.md) |
| **iOS 伴侣应用** | iOS 17+ 原生 SwiftUI（**PeaceSwitch**） | AVFoundation QR 扫码、iOS Keychain 凭证、震动紧急熔断、多账号余量监控与零服务端 Demo Mode | [iOS 上架指南](ios/APP_STORE_GUIDE.md) |
| **独立介绍官网** | 纯静态零构建 HTML/CSS/JS（`website/`） | 四端交互式安装教程、三端协同与可交互 iPhone 原型、FAQ 问答，支持 `peace-claude.app` Vercel / GitHub Pages 部署 | [官网部署指南](docs/DEPLOYMENT_GUIDE.md) |

安装产物与目录权限说明（**绝不修改宿主机既有 `~/.claude` 与原生 Desktop 数据**）：
- **命令行入口**：`~/.local/bin/peaceclaude`（兼容别名 `pclaude` / `peacegate` / `pgate`）
- **桌面启动器**：`/Applications/PeaceGate.app`（原生 Swift/WKWebView + 内嵌 CLI）
- **后台守护**：macOS LaunchAgent `com.peaceclaude.daemon`（严格绑定 `127.0.0.1`）
- **隔离数据目录**：`~/.peaceclaude/`（`0700`/`0600` 权限，30 天滚动清理日志与脱敏抓包，绝不落盘 Token/Cookie/密码）

---

## 常用高频命令

```bash
# 日常安全入口
peaceclaude cli                           # 启动隔离版 Claude Code CLI
peaceclaude cli --profile atlas-work      # 指定特定账号档案运行 CLI
peaceclaude app                           # 启动隔离版 Claude Desktop
peaceclaude login-browser                 # 打开完全隔离的登录浏览器（2/100 LOW RISK）

# 多 AI 域包与工作台接入
peaceclaude providers list                # claude（必选）/ openai / antigravity / cursor / gemini
peaceclaude providers enable openai       # PAC + 网关策略 + 浏览器护航同时热生效
peaceclaude integrate status              # 检测 Orca / T3 Code / claude CLI
peaceclaude integrate all --providers claude,antigravity,cursor,codex
peaceclaude integrate rollback all        # 回滚到备份的原配置

# 原生浏览器多选护航与 PAC 分流
peaceclaude browser-pac on                # 开启系统 PAC（仅 Claude 及已启用 AI 域包走静态 IP，日常网页直连）
peaceclaude browser-shield status         # 扫描 Arc / Chrome / Brave / Edge 的定向扩展状态
peaceclaude browser-shield open --browser arc  # 在 Finder 选中扩展目录并输出 Arc 加载指引

# 上游配置与排障
peaceclaude config set-upstream --mode direct-socks5 --addr <IP>:<PORT> --user <USER> --pass <PASS> --expected-ip <IP>
peaceclaude status                        # 查看门禁状态、静态出口 IP、城市时区与各端防御概况
peaceclaude doctor --fix                  # 运行 11 项全链路体检并自动修复安全配置
peaceclaude diagnose                      # 遇到 403/断流先分诊 (network / auth / unknown)
peaceclaude lock "maintenance"            # 触发 Fail-Closed 紧急锁网并切断活跃连接
```

完整命令参考与防风控细节请查阅：[docs/CLI_GUIDE.md](docs/CLI_GUIDE.md)。

---

## 诚实透明的安全边界（零虚拟机说明）

1. **PeaceClaude 提供什么隔离保护**：
   - 网络层面：强制 Fail-Closed 本地网关、IP 漂移秒锁、主动切断活跃长连接、以及 `pf` 内核级 IPv4/IPv6/UDP 丢包防线；
   - 身份与指纹层面：独立的 CLI/Desktop/浏览器数据目录与设备 UUID、宿主机 `ANTHROPIC_BASE_URL` 剥离、遥测域名拦截、以及与静态 IP 城市一致的 `TZ` / `LANG` / `Intl` / Canvas CJK 字体护盾。
2. **与完整硬件虚拟机的边界差异**：
   - 进程仍在当前 macOS 用户空间下运行，本机项目目录仍可与宿主机共用；若需内核级或文件系统强沙盒来运行不可信代码，仍建议配合独立的容器/虚拟机边界。
3. **原生浏览器扩展载入机制**：
   - macOS 现代 Chromium/Arc 禁止第三方软件向用户日常配置文件静默植入未上架商店的本地扩展，因此 PeaceClaude 在本地生成源码公开的 MV3 扩展并引导您在 `arc://extensions` / `chrome://extensions` 一键加载，随后直接只读校验各 Profile `Preferences` 显示实时护航状态。
4. **不绕过任何服务条款**：
   - PeaceClaude 提供的是 Fail-Closed 的静态 IP 一致性与指纹对齐，并不绕过任何服务的使用条款，也无法保证账号永不受限——请遵守各 AI 服务商的使用政策。
5. **工作台接入安全边界**：
   - 接入只改写已备份且可回滚的应用配置；运行中的应用只会被优雅重启，绝不强杀。

### T3 Code / Orca 接入安全与官方风控边界

很多用户在启用 **Orca** 或 **T3 Code** 一键接入前最关心：「这样接是否安全？会不会被 **Claude** 或 **Google Antigravity** 官方判定违规封号？」

- **PeaceClaude 自身做到的安全保证（可直接在源码中审计）**：
  1. **零 TLS 解密（无 MITM）、不篡改官方客户端**：本地代理仅走标准 HTTPS `CONNECT` 透传，不安装自签根证书、不解密会话内容、不伪造 TLS 或 User-Agent；启动器剥离宿主机残留的 `ANTHROPIC_BASE_URL`、`ANTHROPIC_API_KEY`、`NODE_EXTRA_CA_CERTS` 后，直接 `exec` 拉起你本机安装的**官方原版 `claude` / `agy` 二进制**。
  2. **绝不跨目录窃取或复制凭据**：各档案严格隔离 `CLAUDE_CONFIG_DIR` / `CODEX_HOME` / `GEMINI_CLI_HOME`，绝不从 `~/.claude` 复制 OAuth 凭据，并主动关闭 Orca 的独立用量裸探测避免绕过门禁。
  3. **排除 `accounts.google.com` 登录页**：Antigravity 与 Gemini 域包仅让纯 API 域名走静态出口，Google 登录页面仍走本机直连，减少多因素认证和登录异常风控。
  4. **写前备份、写后读回校验、随时回滚**：Orca 采用 SQLite `revision` 乐观锁写入，T3 Code 原子写入 `settings.json`，所有改写先备份至 `~/.peaceclaude/backups/integrations/`，随时可执行 `peaceclaude integrate rollback` 恢复。
- **真正可能引发官方封号的 4 条现实边界（务必遵守）**：
  1. **官方订阅 OAuth 用于第三方外壳的条款边界**：T3 Code / Orca 在本地拉起官方原版 CLI，远比“抽取 OAuth Token 给三方中转服务端”稳妥；但消费级订阅仍受限于厂商服务条款——高并发自动化场景建议使用官方 API Key，**切勿**使用逆向伪造 Client ID 或多号刷免费额度的非官方客户端（这类服务端行为识别，任何静态 IP 工具都无法替你免责）。
  2. **上游静态 IP 质量**：PeaceClaude 负责锁死你配置的静态 IP 不漂移不回退直连；若上游 IP 本身属于万人骑共享机房或已被风控拉黑，仍会被限流或封号，请使用独享干净的静态住宅 / ISP IP。
  3. **同一账号避免 Split-IP 并发**：在 PeaceClaude 切换账号档案后请及时点击「同步当前档案」（`peaceclaude integrate sync`），避免同一账号同时在未受护航的设备或不同出口 IP 上并发登录。
  4. **不要绕过包装器裸跑**：请始终通过接入后的工作台或 `peaceclaude cli` / `peaceclaude run` 启动，避免手动跑裸二进制泄漏宿主机真实 IP 与 `Asia/Shanghai` 时区。

---

## 致谢

- PeaceClaude 的防风控理念受到开源社区 Fail-Closed 静态出口隔离实践（包括 `Claude-Cage` 普及的隔离校验思路）的启发，并在本项目中以零虚拟机、零第三方依赖的纯 Go 本地守护与原生 SwiftUI 架构独立原创实现。
- 浏览器环境信号公开检测能力致谢 [`fuck-claude.app`](https://fuck-claude.app/)。

---

## 开源协议（License）

本项目采用 **GNU Affero General Public License v3.0 only（`AGPL-3.0-only`）** 开源，完整条款见 [`LICENSE`](LICENSE)，版权、商标保留与 App Store 分发说明见 [`NOTICE`](NOTICE)。

简明说明：任何修改并分发本软件（或将修改版本作为网络服务对外提供）的衍生作品，均须在 `AGPL-3.0-only` 下同步公开相应源码并保留原始署名；代码开源协议不授予 `PeaceClaude` / `PeaceGate` / `安门` / `PeaceSwitch` 商标的冒名使用权，版权持有人保留官方 App Store 分发及商业双许可权利。
