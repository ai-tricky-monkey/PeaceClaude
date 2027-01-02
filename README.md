<h1 align="center">
  <a href="https://ai-tricky-monkey.github.io/PeaceClaude/"><img src="internal/ui/assets/peace-logo.png" alt="PeaceClaude Logo" width="52" valign="middle" /></a> PeaceClaude
</h1>

<p align="center">
  <img src="https://img.shields.io/badge/version-v0.5.3-E57A54?style=flat-square" alt="Version v0.5.3" />
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%7C%20iOS-18181B?style=flat-square" alt="macOS Windows Ubuntu iOS" />
  <img src="https://img.shields.io/badge/footprint-~18MB%20RAM%20%7C%200%20VM-10B981?style=flat-square" alt="Zero VM ~18MB RAM" />
  <img src="https://img.shields.io/badge/browser%20risk-2%2F100%20LOW%20RISK-0D9488?style=flat-square" alt="2/100 Low Risk" />
  <img src="https://img.shields.io/badge/Go-Zero--Deps%20Stdlib-00ADD8?style=flat-square&logo=go" alt="Zero Dependencies Go" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-AGPL--3.0--only-2563EB?style=flat-square" alt="License AGPL-3.0" /></a>
</p>

<p align="center">
  <sub><strong>English</strong> · <a href="README.zh-CN.md">简体中文</a> · <a href="https://ai-tricky-monkey.github.io/PeaceClaude/">Website</a> · <a href="docs/CLI_GUIDE.md">CLI Guide</a> · <a href="ios/APP_STORE_GUIDE.md">PeaceClaude iOS</a> · <a href="docs/DEPLOYMENT_GUIDE.md">Site Hosting</a> · <a href="#community--support">Community &amp; Support</a></sub>
</p>

<h2 align="center">Started for Claude. One Fail-Closed static-IP gate for every AI — desktop to iPhone.</h2>

<p align="center">
  Run Claude Desktop, Claude Code CLI, GPT·Codex, Antigravity, Cursor, Gemini, Orca, and T3 Code at native speed on your Mac with zero 6 GB Linux VMs and **zero `app.asar` binary patching**. Locked to one verified residential IP, audited by an empirical exposure radar &amp; official Claude Code privacy switches (`2 / 100 LOW RISK`), and steered right from your iPhone via PeaceClaude iOS.
</p>

<h3 align="center">
  <a href="https://github.com/ai-tricky-monkey/PeaceClaude/releases/latest"><ins>Download PeaceClaude</ins></a> &nbsp;·&nbsp; <a href="https://ai-tricky-monkey.github.io/PeaceClaude/"><ins>Explore Website →</ins></a> &nbsp;·&nbsp; <a href="ios/APP_STORE_GUIDE.md"><ins>iOS Companion →</ins></a>
</h3>

<p align="center">
  <img src="docs/screenshots/hero-desktop-ios.png" alt="PeaceClaude macOS multi-account cockpit paired with PeaceClaude iOS direct Claude chat" width="960" />
</p>

## Features

<table>
<tr>
<td width="46%" valign="middle">

### Effortless UX Overhaul, Periodic Safe Auto-Heal &amp; Anti-Jitter Hedged Dialer (New in v0.5.3)

- **Plain-Language UX Overhaul &amp; Progressive Disclosure**: Single-line `● 他机活跃` status pill with `.local` stripping and accurate local `host_id` guard (never falsely flagging the current Mac); single-path **Claude Privacy Protection** card (`核心全开 7/7`) with optional host `~/.claude` checkbox and collapsed technical/Docker details; reassuring **Safe Protection Record** drawer (`1+2×2` symmetric grid, zero raw Go timeout stacks, collapsed raw JSON) with cumulative protection strip; **Auto Bidirectional Sync** pill + compact `Advanced ▾` menu (`Push only` / `Pull only`) + auto-saving dual-layer relay switches.
- **Periodic Safe Auto-Heal (Enabled by Default)**: Background `autoHealLoop` runs every 3 minutes (and debounced on gate recovery) to silently heal safe, non-privileged items (`recheck_egress`, `enable_hardening`, `repair_browser_shields`, `enable_pac`, `repair_binaries`) and keep the sidebar health badge live via `doctor_summary`. Strictly excludes privileged `pf` installs, manual emergency lock unlocks, and desktop restarts, with a 2-strike 15-minute cooldown circuit breaker and 1-click header toggle pill.
- **Anti-Jitter Upstream Dialer &amp; Diagnostics**: Adds **hedged concurrent dialing** for stalled upstream connections, reduces `IP_BOUND_IF` physical-interface bind timeout from `4.5s` to `1.8s` with exponential fallback cooldown (`30s → 2m → 5m → 10m`) and `5s` log throttling, and emits throttled structured `[upstream-dial]` failure diagnostics without ever falling back to direct host connections.

### Multi-Product Account Identity, 180-Day Cloud Auth &amp; Zero-Friction Dual-Mac Handoff (v0.5.2)

- **Multi-Product Account Center &amp; Local Read-Only Identity Parsing**: Click any matrix card (**Claude** / **GPT·Codex** / **Antigravity** / **Cursor** / **Gemini CLI**) to view its isolated account list and product details. Purely offline, zero-network read-only parsing extracts real display names, emails, subscription tiers (`Pro` / `Ultra` / `Google AI Ultra 5x`), auth methods, and Cursor privacy mode **without ever touching tokens, keys, or cookies**. Antigravity resolves across `app_storage.json`, `token_usage_archive_v2.json`, and `state.vscdb` strictly by recency and merges complementary fields only for the same email — eliminating stale cross-account leaks.
- **180-Day Rolling GitHub Auth &amp; Zero-Reprompt E2EE Vault**: Supports full GitHub Device Flow `refresh_token` rotation (proactive 30-minute renewal, transparent 401 retry, atomic `0600` persistence, no `client_secret`). Re-authenticating in-place — or selecting a specific local `gh` CLI account (`gh auth token --user &lt;login&gt;`, free from 8-hour OAuth expiry) or long-lived PAT — verifies the remote canary and preserves your persisted E2EE derived key so you never have to re-type your sync passphrase on the same account/repo.
- **Zero-Friction Dual-Mac Relay &amp; Auto-Yield**: Launching isolated Claude Desktop, isolated browser, or `peaceclaude cli` silently claims the profile lease in the background (zero blocking modals). A lightweight 60-second lease watcher gracefully yields forgotten duplicate Desktop windows on the previous Mac under 4 anti-ping-pong safety guards. Includes a 1-click **"Dual-Mac Independent CLI"** preset to avoid refresh-token collisions and a global top bar alert for cross-device egress IP drift.
- **Daily Cockpit Ergonomics**: Configured users open straight to **Accounts**, completed 4/4 onboarding checklists auto-collapse into a single compact bar, the **`⌘K` command palette** jumps to any account/product/page in keystrokes, and in-app release notes render clean rich Markdown.

### One-Stop AI Product Download &amp; Setup Center (v0.5.0)

- **Install &amp; configure Claude, GPT·Codex, Antigravity &amp; Cursor in one place**: No more hunting down installers across four vendor sites. Select the AI products you want, keep or uncheck individual steps, and watch live step-by-step progress with real-time download MB/%, elapsed time, and automatic skip for already-installed apps.
- **Official signed sources only (zero patching)**: Verifies HTTPS host/path whitelists, optional SHA-256 digests, and macOS Apple `TeamIdentifier` signatures (`Q6L2SF6YDW` / `2DC432GLL2` / `EQHXZ8M8AV` / `VDXQ22DGB9`) before moving `.app` bundles into `/Applications`. Automatically installs `claude` / `codex` CLIs to `~/.local`, enables provider packs, initializes isolation folders, applies recommended privacy switches, wires installed Orca/T3 Code workbenches, and sets up smart browser routing.
- **Dual entry points + smart browser router onboarding + two-state updater**: Launch from **Overview &amp; Guide**, the **30s Setup Wizard**, or any **AI Products** card. macOS onboarding now proactively sets up PeaceClaude as the default smart browser router (remembering your everyday browser automatically, with a pre-launch guard modal for unactivated Desktop profiles). In-app self-update now clearly distinguishes **`✓ Installed`** vs **`Install vX.Y.Z`** (CLI keeps `peaceclaude upgrade --force`).

### In-App Self-Update (New in v0.4.1)

- **Automatic detection + user confirmation**: Checks GitHub Releases in the background every 6 hours (direct first, static-proxy fallback). Shows a gentle top banner and sidebar dot; nothing downloads or restarts until you review the release notes and confirm (supports **Snooze 24h**, **Ignore version**, and on-demand check).
- **SHA-256 verified atomic upgrade**: Enforces official GitHub URL whitelists and `SHA256SUMS.txt` verification, smoke-tests the new binary (`peaceclaude version`), atomically swaps the executable with automatic rollback on failure, refreshes `PeaceClaude.app`, and restarts the daemon cleanly. Also available via `peaceclaude upgrade [--check] [--yes]`.
- **Cross-platform safe handling**: One-click replace & restart on macOS and writable Linux installs; verified archive download + open-folder guidance on Windows and read-only Linux directories.

### Guided Onboarding Overview &amp; 30-Second New-Device Wizard (New in v0.4.0)

Open PeaceClaude on a brand-new machine and get running in 30 seconds — no raw `connection refused` walls or dead-end retry buttons. The new **Overview &amp; Guide** home screen detects fresh unconfigured installs (`needs_setup`), explains the 4-step safety loop in plain language, displays live protection status cards (`7890` exposure, `/etc/hosts`, MITM CA, official `Claude.app` signature, privacy switches), and launches a **3-Path Setup Wizard**: paste a single `socks5://user:pass@ip:port` or `ip:port:user:pass` line (auto-parsed, tested, and locked), migrate encrypted settings from an old device via GitHub private repo, or auto-scan active local proxy software (flagging high-risk `7890`). Security Doctor translates gate errors into plain-language Chinese diagnoses paired with working fix actions (`open_setup_wizard` / `enable_bypass_vpn`).

[Zero-VM Comparison →](#supported-ai-surfaces--zero-vm-comparison) · [Install →](#install)

</td>
<td width="54%">
  <img src="docs/screenshots/guide-onboarding.png" alt="PeaceClaude v0.4.0 Guided Onboarding Overview home screen with live protection cards and 3-step quickstart" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### Exposure Radar &amp; Full CLI Privacy Matrix (Enhanced in v0.4.2)

Informed by public client-risk research — **without ever patching `app.asar` or re-signing plugins**. Security Doctor runs a read-only **Device &amp; Privacy Exposure Radar** checking risky proxy ports (`7890`, while PeaceClaude uses `18897–18899`), `/etc/hosts` rewrites, custom MITM root CAs, and `Claude.app` official signature integrity (`TeamID Q6L2SF6YDW`). Pair it with the **9-item Claude Code Privacy Switch Matrix**: syncs `DISABLE_TELEMETRY`, `DISABLE_ERROR_REPORTING`, feedback survey/command disables, `DISABLE_BUG_COMMAND`, optional `DISABLE_AUTOUPDATER` / `DISABLE_NONESSENTIAL_TRAFFIC`, and **11 managed `permissions.deny` secret-file rules** (`.env`, `**/*.pem`, `**/*.key`, `**/*secret*`, `~/.ssh/**`, `~/.aws/**`, `~/.gnupg/**`, `~/.kube/**`) to every profile's `settings.json` (**deleting keys when off, never writing `"0"`**, preserving custom rules). Launching the CLI automatically scrubs `VSCODE_*`, `CURSOR_*`, `GITHUB_*`, `JETBRAINS_*`, `ZED_*`, `ITERM_*`, `TERM_PROGRAM*`, `CI`, `SSH_*`, and `SWE_BENCH_*` host fingerprint variables while keeping `TERM` intact. Includes `peaceclaude privacy [status|sync --include-host|docker-cmd]`, explicit one-click diff sync to host `~/.claude/settings.json`, and a copy-ready Docker isolation command for high-sensitivity repos.

[Honest Boundaries →](#honest-security-boundaries-zero-vm-design) · [CLI Guide →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/privacy-exposure-shield.png" alt="PeaceClaude Claude Code privacy switch matrix and read-only risk exposure radar" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### Multi-Account Isolated Cockpit &amp; Unified Auth Health

Keep multiple Pro, Max, and Free accounts cleanly separated without logging out. Each profile gets its own physical `CLAUDE_CONFIG_DIR`, Desktop `user-data-dir`, browser profile, and device UUID, with **3-surface auth micro-lamps** (`Desktop` incl. `oauth:staleSessionLatch` detection, `CLI` expiry, `Isolated Web`), 5-minute temporary PAC guard for clean re-login, clipboard OAuth URL launcher, Desktop update banner, and live 5-hour / Weekly quota meters.

[CLI Guide](docs/CLI_GUIDE.md) · [Multi-Account Docs →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/accounts-overview.png" alt="PeaceClaude multi-account overview with 3-surface auth health, stale Desktop session alert, and Pro 5h/Weekly telemetry bars" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### Direct Claude Chat &amp; Streaming on iOS

Browse your Mac's isolated `CLAUDE_CONFIG_DIR` sessions right from iPhone, filter by project repository, or launch a fresh task in an aggregated project directory, the `mobile-chat` sandbox, or any custom path. Pick your model (`Opus` / `Sonnet` / `Haiku`), effort (`Low`–`Max`), and permission boundary (including double-confirmed `Bypass`), watch real-time SSE streaming with instant Stop/Cancel, and inspect Markdown tables, code blocks, Thinking/Tool traces, web links, and Bearer-authenticated local images &amp; video. **Zero `claude.ai` web scraping** — every turn invokes official `claude -p` on your Mac behind both the Fail-Closed Egress Gate (`503`) and Split-IP Profile Fence (`423`).

[iOS Companion Guide →](ios/APP_STORE_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/ios-chat-suite.png" alt="PeaceClaude iOS direct Claude session list, rich Markdown/image conversation, and new task sheet" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### Mobile Static Shield, Split-IP Fence &amp; Face ID Guard

Take the same static IP on the road. **PeaceClaude iOS** activates an on-demand `NEPacketTunnelProvider` shield that tunnels only enabled AI domains via your Mac's static residential upstream (built-in SOCKS5 `ATYP=0x03` remote DNS, black-hole Fail-Closed drop on tunnel down, zero delay on WeChat/Lark/Slack). **Fleet Console** detects the same account active across two hosts and fences the conflict in one tap (`FENCED`), while **Security Guard** enforces biometric **Face ID** out-of-band approval before unlocking egress or disabling browser PAC.

[Architecture →](#zero-vm-architecture) · [iOS App Guide →](ios/APP_STORE_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/ios-shield-fleet-guard.png" alt="PeaceClaude iOS mobile static shield, multi-host Split-IP conflict detection, and Face ID out-of-band approval" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 5 AI Provider Packs, Workbench Integration &amp; Official Desktop Updater

Started for Claude, built for every AI. Toggle packs for **Claude**, **GPT·Codex**, **Antigravity**, **Cursor**, and **Gemini** hot without restarting the daemon (`accounts.google.com` stays direct). Wire **Orca**, **T3 Code**, and whole-machine `claude` CLI in one click — backed up under `~/.peaceclaude/backups/integrations/`, read-back verified, and cleanly reversible. Now includes **1-click Claude Desktop upgrades** (fetches directly, verifies Anthropic `Q6L2SF6YDW` signature, swaps atomically, and relaunches your isolated window) alongside `claude` / `codex` / `gemini` CLI upgrades.

[Workbench Safety →](#t3-code--orca--ios-safety-boundaries) · [CLI Reference →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/integrations-workbench.png" alt="PeaceClaude 5-AI provider packs, isolated per-product profiles, and Orca/T3 Code integration panel" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### Smart Browser Router &amp; Domain-Scoped Native Shield

Stop accidentally opening AI OAuth links in your naked default browser. Optionally register `PeaceClaude.app` as your macOS URL router: AI &amp; OAuth callbacks (plus third-party SSO flows carrying AI `redirect_uri`) launch straight into the active isolated Chrome, while everyday links hand off explicitly to your original browser (Dia / Arc / Chrome / Safari) with loop-prevention and automatic restore on uninstall. CLI launches inject matching `BROWSER` / `open` shims, and every route log strips query/fragment strings so OAuth `code` / `state` / tokens are never stored. Pairs seamlessly with our domain-scoped **MV3 Shield Extension** (`2 / 100 LOW RISK` on `fuck-claude.app`).

[Doctor &amp; Shield Details →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/browser-router-shield.png" alt="PeaceClaude macOS smart browser router with URL redaction tester and domain-scoped native shield" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### 11-Point Security Doctor &amp; 3-Way 403 Triage

Continuously audits IPv4/IPv6 kernel `pf` killswitch anchors, remote SOCKS5 DNS, CLI/Desktop timezone &amp; locale injection, `--disable-quic`, WebRTC UDP lock, profile separation, and static IP stability — offering 1-click fixes with live score recalculation (`0–100`). Hit a 403 or drop? `peaceclaude diagnose` separates upstream network issues from genuine auth expiration cleanly.

[Command Reference →](docs/CLI_GUIDE.md)

</td>
<td width="54%">
  <img src="docs/screenshots/security-doctor.png" alt="PeaceClaude 11-point Security Doctor scorecard and browser fingerprint verification" width="100%" />
</td>
</tr>
<tr>
<td width="46%" valign="middle">

### Appearance Studio, Redacted Capture &amp; Built-In CLI Guide

Zero-dependency embedded Go Web UI (`http://127.0.0.1:18899`) + native macOS app: 6 crisp light + 6 high-contrast dark palettes, 6 stackable surface textures (`none`, `glass`, `droplets`, `wood`, `marble`, `linen-weave`), custom accent pickers, `⌘L` instant privacy lock, product-filtered plain-language leak &amp; redacted packet inspector drawers (`0600`, 30-day rolling purge), 120-second LAN/Tailscale QR pairing (`SHA-256` tokens, zero cloud relay), and a 5-category CLI quick-copy sheet.

[Website Showcase →](https://ai-tricky-monkey.github.io/PeaceClaude/#inspect-grid)

</td>
<td width="54%">
  <img src="docs/screenshots/appearance-studio.png" alt="PeaceClaude Appearance Studio with 12 palettes, 6 textures, and live console preview" width="100%" />
</td>
</tr>
</table>

**Also in the box:**

- **~18 MB RAM &amp; &lt; 0.2s Cold Launch**: single zero-dependency Go daemon + native SwiftUI macOS/iOS apps — 340× lighter than a 6 GB Linux VM.
- **Zero-Backend GitHub Private-Repo E2EE Sync (`#cloud`)**: sync isolated profile metadata, application-layer IDs, and multi-device environment radar to your own **private** GitHub repository (public repos hard-rejected) with **180-day rolling `refresh_token` auto-renewal**, multi-account `gh` import, in-place re-auth that preserves your E2EE derived key, and **zero-friction dual-Mac auto-handoff / auto-yield**. Upstream credentials and optional CLI OAuth secrets are encrypted locally with `PBKDF2-SHA256 (600,000)` + `AES-256-GCM`; Desktop/browser Cookies never leave the device.
- **Enterprise VPN Coexistence (`IP_BOUND_IF`)**: zero TUN hijacking; static egress probes and protected AI streams bind directly to your physical interface alongside corporate VPNs (e.g., CorpLink).
- **Zero Patching, Original Signatures Intact**: never modifies `app.asar`, never injects plugins, and never installs MITM root certificates — preserving Anthropic's official `Q6L2SF6YDW` code signature end-to-end.
- **Smart Desktop PAC (`desktop_proxy_mode: "pac"`)**: Claude Desktop opens internal corporate SSO, private CDNs, and `localhost` `DIRECT` while keeping AI APIs and telemetry strictly inside your static gate.
- **Hardened Local CLI Upgrades**: detects native, npm, and Homebrew installs of `claude`, `codex`, and `gemini`, restores the PeaceClaude static-IP wrapper after `claude update`, and preserves Codex wrappers.
- **Fail-Closed + Kernel `pf` Anchors**: IP drift or manual lock returns instant `HTTP 503`, severs active long-lived SSE sockets, and drops direct Anthropic IPv4/IPv6/UDP fallback packets.
- **Zero-Migration Aliases**: primary command `peaceclaude` shares unified `~/.peaceclaude/`, ports `18897`/`18898`/`18899`, LaunchAgent `com.peaceclaude.daemon`, and drop-in aliases `pclaude` / `peacegate` / `pgate`.

---

## Supported AI Surfaces &amp; Zero-VM Comparison

Works across native clients, coding agent workbenches, and Chromium browsers without touching unrelated work traffic:

> **AI Packs:** `Claude Desktop & Code CLI` · `GPT · Codex` · `Antigravity` · `Cursor` · `Gemini CLI`  
> **Workbenches:** `Orca` · `T3 Code` · `Standalone claude / codex / agy / gemini CLI`  
> **Browsers:** `Arc (Space-aware)` · `Google Chrome` · `Brave` · `Microsoft Edge` · `Isolated Login Chrome`  
> **OS Platforms:** `macOS Universal (arm64 + x86_64)` · `Windows 10/11 (amd64 + arm64)` · `Ubuntu / Debian (.deb & tar.gz)` · `iOS 17+ (PeaceClaude)`

| Dimension | Naked System Proxy / TUN | Heavy Linux VM | **PeaceClaude (Zero-VM)** |
|---|---|---|---|
| **Memory &amp; Disk Footprint** | `50–200 MB`, rule drift prone | `4–8 GB RAM`, `15–30 GB` disk | **`~18 MB` RAM · `16 MB` bundle** |
| **Cold Launch** | `< 1s` | `25–45s` VM &amp; desktop boot | **`< 0.2s` instant workbench** |
| **Native Experience** | Native (frequent Split-IP/TZ leaks) | Framebuffer lag, broken clipboard | **100% Native Desktop, CLI, Arc &amp; iPhone** |
| **Egress Fail-Closed** | Silently falls back to direct IP | Depends on guest firewall | **Instant `503` + active socket kill + `pf` drop** |
| **Timezone / Locale / Fonts** | Exposes `Asia/Shanghai` &amp; `zh-CN` | Full guest OS setup required | **Auto-synced (`TZ`, `LANG`, `Intl`, Canvas)** |
| **Zero-Patch Signature Safety** | Often paired with `app.asar` / plugin mods | Full guest OS setup required | **100% official signature (`Q6L2SF6YDW`) · 0 MITM** |
| **Corporate VPN Coexistence** | TUN collides with routing tables | Virtual bridge conflicts | **Zero TUN · Clean `IP_BOUND_IF` coexistence** |

---

## Zero-VM Architecture

```mermaid
flowchart LR
    U1["Claude Code CLI &amp; Remote iOS Chat"] --> P1["Isolated Env (CLAUDE_CONFIG_DIR + TZ + en-US)"]
    U2["Claude Desktop (PeaceClaude)"] --> P2["Isolated user-data-dir + QUIC Off + Smart PAC"]
    U3["Arc / Chrome / Brave / Edge"] --> P3["System PAC + Domain-Scoped MV3 Shield"]
    U4["Codex / Antigravity / Cursor / Gemini / Orca / T3"] --> P4["Provider Pack PAC + Backed-Up Integration"]
    U5["PeaceClaude iOS (LAN / Tailscale)"] --> M["Mobile API :18900 (Bearer Auth + SSE + Gate Check)"]

    M --> P1
    P1 --> GW["PeaceClaude Local Gateway (HTTP :18897 / SOCKS5 :18898)"]
    P2 --> GW
    P3 --> GW
    P4 --> GW

    GW --> FG{"Fail-Closed Egress Gate"}
    FG -- "IP Verified (OPEN)" --> UP["Static Residential IP Upstream (SOCKS5 / HTTP / Local Proxy)"]
    FG -- "IP Drift or Lock" --> BLK["Hard HTTP 503 + Sever Active Streams"]
    HOST["Direct Anthropic Fallback"] -.-> PF["macOS pf Kernel Killswitch"]
    PF -.-> DROP["Drop Unproxied IPv4 / IPv6 / UDP"]
```

---

## Install

### Desktop — macOS, Windows, Ubuntu Linux

Grab builds from [**GitHub Releases (`v0.5.3`)**](https://github.com/ai-tricky-monkey/PeaceClaude/releases/latest) or run our offline-friendly installers:

- **macOS Universal (Apple Silicon &amp; Intel — Zero Go Required)**:
  - **DMG ([`PeaceClaude-v0.5.3-macos-universal.dmg`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.3/PeaceClaude-v0.5.3-macos-universal.dmg))**: drag **`PeaceClaude.app`** to `Applications`, then double-click **`Install-PeaceClaude-CLI.command`** to install `peaceclaude` (aliases `pclaude` / `peacegate` / `pgate`) and arm the LaunchAgent.
  - **One-liner (auto-resolves latest official release)**:
    ```bash
    curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
    ```
  - *First launch prompt on ad-hoc signed open-source binary?* Run once:
    ```bash
    xattr -dr com.apple.quarantine /Applications/PeaceClaude.app ~/.local/bin/peaceclaude
    ```
- **Windows 10 / 11 (`amd64` / `arm64`)**: download [`PeaceClaude-v0.5.3-windows-amd64.zip`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.3/PeaceClaude-v0.5.3-windows-amd64.zip) and run `peaceclaude.exe service install`.
- **Ubuntu / Debian Linux (`amd64` / `arm64`)**: install [`PeaceClaude-v0.5.3-ubuntu-amd64.deb`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.3/PeaceClaude-v0.5.3-ubuntu-amd64.deb) via `sudo apt-get install -y` and run `peaceclaude service install`.
- **Build from Source (Go 1.25+)**:
  ```bash
  chmod +x ./install.sh && ./install.sh
  ```

### Mobile App — PeaceClaude iOS (Pure SwiftUI)

Open `ios/PeaceSwitch` with [XcodeGen](https://github.com/yonaskolb/XcodeGen) or test offline right away via **Interactive Demo Mode** ([App Store &amp; TestFlight Guide →](ios/APP_STORE_GUIDE.md)):

```bash
cd ios/PeaceSwitch && xcodegen generate && open PeaceSwitch.xcodeproj
```

### Essential Commands

```bash
# Daily isolated launchers
peaceclaude cli                                   # Launch isolated Claude Code CLI
peaceclaude cli --profile atlas-work              # Launch a specific isolated profile
peaceclaude app                                   # Launch isolated Claude Desktop
peaceclaude login-browser                         # Open 2/100 LOW RISK isolated login Chrome

# Multi-AI packs, workbenches & CLI upgrades
peaceclaude providers enable openai               # Enable GPT·Codex pack (hot-updates PAC & shield)
peaceclaude integrate status                      # Detect Orca / T3 Code / claude CLI & auth
peaceclaude integrate all --providers claude,antigravity,cursor,codex
peaceclaude integrate rollback all                # Restore pre-integration backups
peaceclaude tools check && peaceclaude tools upgrade claude

# Native browser, upstream & diagnostics
peaceclaude browser-pac on                        # Enable domain-scoped system PAC
peaceclaude browser-shield open --browser arc     # Reveal MV3 shield folder for Arc
peaceclaude config set-upstream --mode direct-socks5 --addr <IP>:<PORT> --user <U> --pass <P> --expected-ip <IP>
peaceclaude status                                # Live gate, static IP, city/timezone overview
peaceclaude doctor --fix                          # 11-point security audit & auto-remediation
peaceclaude diagnose                              # Triage 403 / drops (network vs auth vs unknown)
peaceclaude lock "maintenance"                    # Trigger Fail-Closed killswitch immediately
```

Full CLI reference: [docs/CLI_GUIDE.md](docs/CLI_GUIDE.md).

---

## Honest Security Boundaries (Zero-VM Design)

PeaceClaude optimizes for **zero-friction native speed and deterministic network/fingerprint isolation**, without claiming hardware hypervisor virtualization:

1. **What it guarantees**: Fail-Closed static-IP gating (`no direct fallback`), active socket severance on IP drift/lock, kernel `pf` IPv4/IPv6/UDP anchor blocking, physical `~/.peaceclaude/profiles/<id>/` config/Desktop/browser separation, host env scrubbing (`ANTHROPIC_BASE_URL`, `CI`, `SSH_CONNECTION`, `SWE_BENCH_*`), Claude Code privacy switches (keys deleted when off, never `"0"`), read-only exposure auditing (`7890` / `/etc/hosts` / MITM CA / official `Q6L2SF6YDW` signature), telemetry blocking, and aligned timezone/locale/CJK font surfaces.
2. **Where a VM still differs**: All processes run under your macOS UID — arbitrary shell commands executed by an agent still access normal user-space files unless isolated via OS permissions, containers, or a dedicated VM.
3. **Platform checks &amp; first-party analytics**: Native `device_check_token` and Apple App Attest belong to official client security chains; PeaceClaude never patches, hooks, or suppresses them. Please toggle off first-party analytics cookies directly in `claude.ai` privacy settings if desired.
4. **Host browser extension safety**: Modern Chromium/Arc blocks silent unsigned extension injection; PeaceClaude generates the auditable MV3 bundle locally, guides a 10-second developer-mode load per chosen browser, and reads `Preferences` directly to confirm active status.
5. **No compliance bypass**: PeaceClaude provides Fail-Closed static-IP consistency and fingerprint alignment. It does not bypass any provider's Terms of Service and cannot guarantee an account will never be restricted.
6. **Workbench &amp; iOS integration safety**: Writes to Orca (SQLite optimistic revision lock) and T3 Code (`settings.json`) are backed up to `~/.peaceclaude/backups/integrations/` first, read-back verified, and cleanly reversible; running apps are only quit gracefully.

### T3 Code / Orca / iOS Safety Boundaries

- **Verified guarantees inside PeaceClaude source**:
  1. **Zero TLS MITM / Zero Binary Patching**: HTTPS traffic uses standard `CONNECT` tunneling without root certificates or TLS fingerprint tampering; official `claude` / `agy` binaries run unmodified (`exec`) with clean env isolation.
  2. **No Cross-Profile Token Copying**: `CLAUDE_CONFIG_DIR` / `CODEX_HOME` / `GEMINI_CLI_HOME` stay physically isolated; `~/.claude` credentials are never copied across profiles.
  3. **Direct `accounts.google.com` Logins**: Google interactive login pages stay direct while backend API endpoints route through your static IP.
  4. **Phone-to-Mac Safe Chat Bridge**: **PeaceClaude iOS** never scrapes `claude.ai` or stores Anthropic OAuth credentials on the phone — it drives your Mac's official `claude` CLI over SHA-256 Bearer auth behind both the Egress Gate (`503`) and Split-IP Profile Fence (`423`).
- **Four real-world operational rules you must still keep**:
  1. Follow each provider's OAuth subscription terms — use official API keys for unattended heavy automation, and never use unofficial quota-scraping clients.
  2. Back the gate with a clean dedicated residential/ISP static IP rather than flagged shared datacenter ranges.
  3. Run `peaceclaude integrate sync` (or Sync Current Profile) after switching accounts, and fence concurrent machines (`FENCED`) before moving hosts to prevent Split-IP logins.
  4. Always invoke `claude` / `agy` via integrated workbenches or `peaceclaude cli` so unproxied binaries never leak `Asia/Shanghai` or your local IP.

---

## Community & Support

- **Twitter / X**: Follow [`@dreamflyer2026`](https://x.com/dreamflyer2026) for release announcements, multi-AI tips, and daily ships.
- **WeChat**: Scan to add **Tricky Monkey** (note **`PeaceClaude`**) to join the PeaceClaude user community.

  <p><img src="docs/screenshots/wechat-community-qr.png" alt="PeaceClaude WeChat Community QR Code" width="180" /></p>

- **Feedback & Ideas**: We ship fast. Missing something or hit a bug? [Request a new feature or open an issue](https://github.com/ai-tricky-monkey/PeaceClaude/issues).
- **Privacy & Security**: See [Honest Security Boundaries](#honest-security-boundaries-zero-vm-design) for what Zero-VM isolates locally — 100% local Go daemon, zero cloud telemetry or relay.
- **Show Support**: [Star this repo](https://github.com/ai-tricky-monkey/PeaceClaude) to follow along with upcoming macOS & iOS ships.

---

## Acknowledgements

- PeaceClaude's Zero-VM Fail-Closed architecture was inspired by open-source community isolation research (including concepts popularized by `Claude-Cage`), engineered independently here in zero-dependency Go and native SwiftUI.
- Public browser posture diagnostics powered by [`fuck-claude.app`](https://fuck-claude.app/).

---

## License

PeaceClaude is open source under the **GNU Affero General Public License v3.0 only (`AGPL-3.0-only`)**. See [`LICENSE`](LICENSE) for full terms and [`NOTICE`](NOTICE) for trademark reservations (`PeaceClaude`, historical `PeaceGate` / `PeaceSwitch`), Apple App Store distribution, and contributor terms.
