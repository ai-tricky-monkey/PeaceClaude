<p align="center">
  <img src="internal/ui/assets/peace-logo.png" alt="PeaceClaude Logo" width="88" />
</p>

<h1 align="center">PeaceClaude</h1>

<p align="center">
  <strong>Started for Claude, built for every AI — one Zero-VM static-IP gate for Claude, GPT·Codex, Antigravity, Cursor &amp; Gemini, with one-click Orca &amp; T3 Code integration.</strong><br/>
  A Zero-VM, Fail-Closed static-IP cockpit across macOS, Windows, Ubuntu, Web and iOS. Your AI clients run at native speed, locked to one verified static egress IP with synced timezone/locale and a verified <code>2 / 100 LOW RISK</code> browser posture — paired with the native <strong>PeaceSwitch</strong> iOS companion (desktop guards the egress door, iOS handles toggles and account switching).
</p>

<p align="center">
  <strong>English</strong> · <a href="README.zh-CN.md">简体中文</a> · <a href="docs/CLI_GUIDE.md">CLI Guide</a> · <a href="https://ai-tricky-monkey.github.io/PeaceClaude/">Landing Page</a> · <a href="ios/APP_STORE_GUIDE.md">iOS App (PeaceSwitch)</a> · <a href="docs/DEPLOYMENT_GUIDE.md">Site Hosting</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/version-v0.3.0-D97757?style=flat-square" alt="Version v0.3.0" />
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%7C%20iOS-18181B?style=flat-square" alt="macOS Windows Ubuntu iOS" />
  <img src="https://img.shields.io/badge/footprint-~18MB%20RAM%20%7C%200%20VM-10B981?style=flat-square" alt="Zero VM ~18MB RAM" />
  <img src="https://img.shields.io/badge/Go-100%25%20Stdlib%20Zero--Deps-00ADD8?style=flat-square&logo=go" alt="Zero Dependencies Go" />
  <img src="https://img.shields.io/badge/egress-Fail--Closed%20%2B%20pf-0D9488?style=flat-square" alt="Fail-Closed + pf" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-AGPL--3.0-2563EB?style=flat-square" alt="License AGPL-3.0" /></a>
</p>

---

<p align="center">
  <img src="docs/screenshots/accounts-overview.png" alt="PeaceClaude Multi-Account Workbench Overview" width="100%" />
</p>

## Why PeaceClaude?

Developers on macOS using a static US IP face an ugly trade-off: bare proxy setups leak real local sockets, host `Asia/Shanghai` timezones, and Chinese browser fingerprints — while running an 8 GB Linux desktop VM destroys battery life, breaks native macOS workflows, and adds display lag.

**PeaceClaude takes a third path:** a single zero-dependency Go binary (`~18 MB` RAM, `<0.2s` startup) paired with a native Swift/WKWebView app, kernel `pf` fail-safe anchors, and a surgical domain-scoped Chromium MV3 shield.

| Dimension | Naked System Proxy / TUN | Heavy Linux VM | **PeaceClaude (Zero-VM)** |
|---|---|---|---|
| **Memory & Disk Overhead** | `~50–200 MB`, easy to break | `4–8 GB RAM`, `15–30 GB` disk | **`~18 MB RAM`, `16 MB` bundle** |
| **Cold Start Time** | `< 1s` | `25–45s` VM boot | **`< 0.2s` instant launch** |
| **Native App Experience** | Native (but frequently leaks) | Remote framebuffer lag | **100% Native Claude Desktop, CLI & Arc/Chrome** |
| **Egress Fail-Closed** | Drops back to direct on proxy blip | Depends on guest firewall | **Instant `503` + active socket kill + `pfctl` anchor** |
| **Timezone / Locale / Font Alignment** | Exposes `Asia/Shanghai` & `zh-CN` | Requires full guest OS config | **Auto-synced to egress city (`TZ`, `LANG`, `Intl`, Canvas)** |
| **Native Browsers (Arc / Chrome)** | All sites or Split-IP leakage | Separate VM browser only | **PAC + Domain-Scoped MV3 Shield (`2/100 LOW RISK`)** |
| **Multi-Account Switching** | Manual token juggling | Multiple VMs or manual cleanup | **Physical profile isolation + Single-Active `claude://` routing** |
| **Enterprise VPN Coexistence** | TUN often breaks corporate VPN | Bridge conflicts | **Zero TUN · Coexists cleanly with corporate VPNs** |

---

## Architecture Overview

Every enabled AI surface (Claude by default, plus GPT·Codex / Antigravity / Cursor / Gemini and Orca / T3 Code) routes through PeaceClaude's local Fail-Closed Egress Gate, while everyday work, Slack/Lark, and domestic traffic stay completely untouched.

```mermaid
flowchart LR
    U1["Claude Code CLI (peaceclaude cli)"] --> P1["Local Isolation Env (TZ + en-US + Proxy)"]
    U2["Claude Desktop (PeaceClaude)"] --> P2["Isolated user-data-dir + QUIC Off"]
    U3["Native Browsers (Arc / Chrome)"] --> P3["System PAC + Domain MV3 Shield"]
    U4["Isolated Login Chrome"] --> P4["Prefs Override + Loopback CDP Shield"]
    U5["Codex / Antigravity / Cursor / Gemini / Orca / T3 Code"] --> P5["Provider Pack PAC + Workbench Integration"]

    P1 --> GW["PeaceClaude Local Gateway (HTTP :18897 / SOCKS5 :18898)"]
    P2 --> GW
    P3 --> GW
    P4 --> GW
    P5 --> GW

    GW --> FG{"Fail-Closed Egress Gate"}
    FG -- "IP Verified (OPEN)" --> UP["Static US IP Upstream (Webshare SOCKS5/HTTP or Local Proxy)"]
    FG -- "IP Drift or Lock" --> BLK["Hard HTTP 503 + Kill Active Streams"]
    HOST["Direct Anthropic Fallback"] -.-> PF["macOS pf Kernel Killswitch"]
    PF -.-> DROP["Drop Unproxied IPv4/IPv6/UDP"]
```

---

## Key Capabilities & Workbench Tour

### 1. 11-Point Security Doctor & Zero-Redundancy Triage
Verifies IPv4/IPv6 kernel `pf` blocks, remote DNS resolution (`SOCKS5 ATYP=DOMAIN`), CLI/Desktop timezone & language injection, physical profile isolation, Fail-Closed policy enforcement, QUIC/WebRTC UDP suppression, and static IP consistency in real time — with one-click remediation and instant score recalculation (`0–100`).

<p align="center">
  <img src="docs/screenshots/security-doctor.png" alt="PeaceClaude 11-Point Security Doctor" width="92%" />
</p>

### 2. Multi-Select Native Browser Shield (Arc / Chrome / Brave / Edge)
Enabling PAC alone routes IP traffic — but native browsers still broadcast `Asia/Shanghai`, `zh-CN`, and Chinese font lists. PeaceClaude combines **domain-scoped PAC routing** with a **Domain-Scoped MV3 Shield Extension** (`~/.peaceclaude/extensions/native-browser-shield/`):
- Only injects US timezone (`Date` prototype + `Intl` 8 constructors), `en-US` headers (`declarativeNetRequest`), GPC/DNT, Canvas CJK font scrubbing, and WebRTC UDP policy on `claude.ai`, `claude.com`, `anthropic.com`, `claudeusercontent.com`, `fuck-claude.app`, and any enabled AI Provider Pack web domains (excluding `accounts.google.com`). Once PAC is enabled, standalone browser launches route through the static gate automatically; for **Arc**, PeaceClaude parses `StorableSidebar.json` so you can protect only selected Space groups.
- **Zero interference** on everyday work tabs, corporate intranets, or other sites (native timezone/language preserved 100%).
- Tested on native `Asia/Shanghai` + `zh_CN` Chrome process with PAC + Shield Extension: achieves **`2 / 100 (LOW RISK)`** on `fuck-claude.app`.

<p align="center">
  <img src="docs/screenshots/native-browser-shield.png" alt="Multi-Select Native Browser Protection" width="92%" />
</p>

### 3. Original Workbench, Themes, Textures & LAN/Tailscale Remote Control
Built as a pure-Go embedded console (`http://127.0.0.1:18899`) and native Swift/WKWebView app:
- **Appearance Studio**: 6 bold light + 6 high-contrast dark palettes, 6 stackable surface textures (`none`, `glass`, `droplets`, `wood`, `marble`, `linen-weave`), custom color overrides, font scaling, and `⌘L` instant privacy lock.
- **Plain-Language Audit & Sanitized Capture**: Filter events/captures by AI product (`Claude`, `Antigravity`, `GPT·Codex`, `Gemini`, `Cursor`, `Telemetry`) and click any row to slide open a structured detail drawer.
- **Mobile Pairing Pass**: Generates ephemeral 120s ISO-18004 SVG QR tickets (`SHA-256` hashed Bearer tokens, strict zero-cloud-relay) for switching profiles or locking egress from your phone over LAN or Tailscale.
- **Built-in CLI Guide**: 5-category launcher with one-click copy inside the app.

| Appearance Studio | Mobile Pairing Pass | Built-in CLI Guide |
|---|---|---|
| ![Appearance Studio](docs/screenshots/appearance-studio.png) | ![Remote Pairing](docs/screenshots/remote-pair.png) | ![CLI Guide](docs/screenshots/cli-guide.png) |

---

## PeaceClaude + PeaceSwitch Family

- **PeaceClaude** — the desktop Go daemon, CLI (`peaceclaude`, aliases `pclaude` / `peacegate` / `pgate`) and local Web workbench. It manages the **egress gate**: Fail-Closed static-IP routing, PAC, shields, per-product profiles and integrations across Claude, GPT·Codex, Antigravity, Cursor and Gemini.
- **PeaceSwitch** — the native iOS companion. It manages **switches and account switching**: quota readout, profile switch and the emergency lock.

---

## Multi-AI Provider Packs & Per-Product Profiles

Started for Claude, built for every AI. Enable only the packs you actually use and isolate credentials per product:

```bash
peaceclaude providers list                 # show every pack and whether it is enabled
peaceclaude providers enable openai        # GPT · Codex (OpenAI)
peaceclaude providers enable gemini        # Gemini CLI / API
peaceclaude product-profile codex create work-2 --use
peaceclaude run codex --profile work-2     # launch Codex with isolated CODEX_HOME + static gate
```

| Pack / Product id | Covers | Profile Isolation |
|---|---|---|
| `claude` | Claude / Anthropic | `CLAUDE_CONFIG_DIR` + isolated Desktop/Browser dirs (required) |
| `antigravity` | Antigravity | Native default (non-disruptive) + isolated `HOME` sandboxes |
| `openai` / `codex` | GPT · Codex (OpenAI) | Isolated `CODEX_HOME` profiles |
| `gemini` | Gemini CLI / API | Isolated `GEMINI_CLI_HOME` parent dirs |
| `cursor` | Cursor | Native dir inspection + domain pack routing |

- Enabling or disabling a pack **hot-applies to the PAC, the gateway policy and the native-browser shield at the same time** — no daemon restart.
- Login pages such as `accounts.google.com` keep using your **local direct path**. Only pure API hostnames (for example Antigravity / Gemini API) go through the static IP.

---

## Workbench Integration (Orca · T3 Code · claude CLI)

The Web console **AI Products & Workbenches** page (`#integrations`) and CLI offer the same flow:

```bash
peaceclaude integrate status [--json]                       # detect Orca / T3 Code / claude CLI & CLI auth status
peaceclaude integrate <orca|t3code|claude-cli|all> [--providers claude,antigravity,cursor,codex] [--no-restart]
peaceclaude integrate sync [--force-restart]                # re-sync after switching Claude/Codex profiles
peaceclaude integrate rollback <orca|t3code|claude-cli|all> # restore the backed-up configuration
peaceclaude tools [status|check|upgrade <claude|codex|gemini|all>] # inspect & one-click upgrade local CLIs
```

- **Strict idempotency + Backup first, verify after.** Re-applying unchanged configs short-circuits cleanly without creating redundant backup folders or restarting running apps. Actual rewrites back up to `~/.peaceclaude/backups/integrations/` and read back to verify; `rollback` restores them.
- **Auth awareness without cross-profile leakage.** Reports whether the bound isolated profile's `claude` CLI is logged in and provides the exact `peaceclaude cli [--profile <ID>] auth login` command without ever copying credentials from `~/.claude`.
- **Provider aliases & Codex binding.** `--providers` uses `codex` (matching Orca / T3 Code), also accepts `openai` / `gpt`, and wires `CODEX_HOME` automatically.
- **Never force-killed.** A running app is only quit gracefully and then relaunched (`--no-restart` skips the relaunch).
- **Local CLI version alerts & upgrades.** Detects native, npm, and Homebrew installs of `claude`, `codex`, and `gemini`, notifies in the console when updates exist, and restores the PeaceClaude wrapper automatically after native `claude update`.

<p align="center">
  <img src="docs/screenshots/integrations-workbench.png" alt="PeaceClaude Workbench Integration & Multi-AI Provider Packs" width="92%" />
</p>

---

## CLI Compatibility & Unified Layout

Zero migration, zero downtime — `peaceclaude` and `peacegate` share identical config, ports, and data:

| Item | Status |
|---|---|
| Brand & Command | Primary **`peaceclaude`** (`PeaceClaude`); compatibility aliases `pclaude` / `peacegate` / `pgate` |
| Data directory | `~/.peaceclaude/` — unified |
| Ports | `18897` / `18898` / `18899` — unified |
| LaunchAgent | `com.peaceclaude.daemon` — unified |
| PAC URL | `/peaceclaude.pac` (and `/peacegate.pac` alias) |
| Release installers | `v0.3.0` assets keep existing filenames `PeaceGate-v0.3.0-*` / `peacegate-v0.3.0-*` so download links stay stable |

---

## 30-Second Quick Start

### Option A: Universal macOS Release Package (No Go Required · Apple Silicon & Intel)

Download from [**GitHub Releases (`v0.3.0`)**](https://github.com/ai-tricky-monkey/PeaceClaude/releases/latest):

- **DMG Installer ([`PeaceGate-v0.3.0-macos-universal.dmg`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-macos-universal.dmg))**:
  1. Drag **`PeaceGate.app`** into **`Applications`** (self-contained: embeds universal CLI inside `Contents/Resources/bin/peacegate`).
  2. Double-click **`Install-PeaceGate-CLI.command`** in the DMG to install `peacegate` CLI (aliases `pgate` / `peaceclaude` / `pclaude`) and start the LaunchAgent gateway.
- **Offline Archive ([`peacegate-v0.3.0-macos-universal.tar.gz`](https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/peacegate-v0.3.0-macos-universal.tar.gz))**:
  ```bash
  tar -xzf peacegate-v0.3.0-macos-universal.tar.gz
  cd peacegate-v0.3.0-macos-universal
  ./install.sh
  ```

> If macOS displays an unverified developer prompt on first launch (ad-hoc signed open-source build), run once:
> `xattr -dr com.apple.quarantine /Applications/PeaceGate.app ~/.local/bin/peacegate`

### Option B: Build from Source (Requires Go 1.25+)

```bash
chmod +x ./install.sh
./install.sh
```

### Option C: 3-Platform Ecosystem Matrix

| Surface | Platform Coverage | Packaging & Key Capability | Guide |
|---|---|---|---|
| **Desktop / CLI Daemon** | macOS (`arm64`+`amd64`), Windows 10/11 (`amd64`+`arm64`), Ubuntu Linux (`amd64`+`arm64`) | `./scripts/package-all-platforms.sh` emits `.zip`, `.tar.gz`, `.deb`; native LaunchAgent / Registry Run / `systemd --user` autostart + scoped PAC | [CLI Guide](docs/CLI_GUIDE.md) |
| **iOS Mobile Companion** | iOS 17+ Native SwiftUI (**PeaceSwitch**) | AVFoundation QR pairing, iOS Keychain, haptic Fail-Closed Lock, Pro/Max vs Free quota meters, Interactive Demo Mode | [App Store Guide](ios/APP_STORE_GUIDE.md) |
| **Standalone Website** | Static HTML/CSS/JS (`website/`) | Warm Swiss Atelier showcase, 4-platform interactive quickstart, FAQ, Vercel & GitHub Pages deploy (`peace-claude.app`) | [Deployment Guide](docs/DEPLOYMENT_GUIDE.md) |

Installed layout (all existing user accounts & `~/.claude` remain strictly untouched):
- **CLI**: `~/.local/bin/peaceclaude` (aliases `pclaude` / `peacegate` / `pgate`)
- **Desktop App**: `/Applications/PeaceGate.app` (or `/Applications/PeaceClaude.app`, native Swift/WKWebView + bundled CLI)
- **LaunchAgent**: `com.peaceclaude.daemon` (`127.0.0.1` loopback only)
- **State Directory**: `~/.peaceclaude/` (`0700`/`0600` strict permissions, 30-day rolling log/capture retention with automatic secret redaction)

---

## Essential Commands

```bash
# Daily isolated launchers
peaceclaude cli                           # Launch isolated Claude Code CLI
peaceclaude cli --profile atlas-work      # Launch a specific isolated profile
peaceclaude app                           # Launch isolated Claude Desktop
peaceclaude login-browser                 # Open isolated Chrome with 2/100 LOW RISK shield

# Multi-AI packs & workbench integration
peaceclaude providers list                # claude (required) / openai / antigravity / cursor / gemini
peaceclaude providers enable openai       # hot-applies to PAC + gateway policy + browser shield
peaceclaude integrate status              # detect Orca / T3 Code / claude CLI
peaceclaude integrate all --providers claude,antigravity,cursor,codex
peaceclaude integrate rollback all        # restore the backed-up configs

# Native browser & network defense
peaceclaude browser-pac on                # Route Claude & enabled AI packs via static IP in Arc/Chrome/Safari
peaceclaude browser-shield status         # Inspect MV3 shield loading across Arc/Chrome/Brave/Edge
peaceclaude browser-shield open --browser arc  # Reveal extension folder & open guide for Arc

# Upstream & diagnostics
peaceclaude config set-upstream --mode direct-socks5 --addr <IP>:<PORT> --user <U> --pass <P> --expected-ip <IP>
peaceclaude status                        # Live egress gate, IP, city/timezone, and defense overview
peaceclaude doctor --fix                  # Run 11-point security audit & auto-remediate issues
peaceclaude diagnose                      # Triage 403/drops cleanly (network vs auth vs unknown)
peaceclaude lock "maintenance"            # Emergency Fail-Closed cut-off
```

Full command reference & safety walkthrough: [docs/CLI_GUIDE.md](docs/CLI_GUIDE.md).

---

## Honest Security Boundaries (Zero-VM Design)

PeaceClaude optimizes for **zero-friction native speed and deterministic network/fingerprint isolation**, without claiming VM kernel virtualization:
1. **What it guarantees**: Fail-Closed static-IP gating (`no direct fallback`), active socket severance on IP drift/lock, kernel `pf` IPv4/IPv6/UDP anchor blocking, physical `~/.peaceclaude/profiles/<id>/` config/Desktop/browser separation, host env stripping (`ANTHROPIC_BASE_URL`), telemetry blocking, and aligned timezone/locale/CJK font surfaces.
2. **Where a VM still differs**: All processes run under the same macOS UID — malicious code executed inside a Claude Code session still has access to normal user-space files unless further constrained by directory permissions or a separate macOS user/VM.
3. **Host browser extension safety**: Chromium browsers on macOS block silent force-installation of unsigned extensions; PeaceClaude generates the domain-scoped MV3 bundle locally, guides a 10-second developer-mode load per chosen browser, and verifies active status directly from browser `Preferences`.
4. **No compliance bypass**: PeaceClaude provides Fail-Closed static-IP consistency and fingerprint alignment. It does not bypass any service's terms and cannot guarantee that an account will never be restricted — follow each provider's usage policy.
5. **Workbench integration safety**: integration only rewrites application configuration that has been backed up and can be rolled back; running apps are only restarted gracefully, never force-killed.

### T3 Code / Orca Integration Safety & Official ToS Boundaries

Users frequently ask whether wiring **Orca** or **T3 Code** into PeaceClaude will trigger **Claude / Anthropic** or **Google Antigravity** abuse detection or account bans:

- **What PeaceClaude itself guarantees (verified in local Go source)**:
  1. **Zero TLS MITM / Zero Binary Patching**: HTTPS connections pass through standard `CONNECT` tunnels without installing root certificates, decrypting traffic, or spoofing TLS/User-Agent signatures. The launcher (`peaceclaude cli`) strips polluting host relay env vars (`ANTHROPIC_BASE_URL`, `ANTHROPIC_API_KEY`, `NODE_EXTRA_CA_CERTS`) and `exec`s your authentic upstream `claude` / `agy` binary.
  2. **No Cross-Account Token Copying**: PeaceClaude isolates `CLAUDE_CONFIG_DIR` / `CODEX_HOME` / `GEMINI_CLI_HOME` per profile and never copies `~/.claude` OAuth credentials across profiles.
  3. **Direct Google Login Pages**: The Antigravity and Gemini packs explicitly exclude `accounts.google.com` so interactive Google Sign-In traffic stays direct while only backend API endpoints (`cloudcode-pa.googleapis.com`, `oauth2.googleapis.com`, etc.) use your static IP.
  4. **Backed-Up & Reversible Writes**: Settings updates in Orca (optimistic revision lock on SQLite) and T3 Code (`settings.json`) are backed up under `~/.peaceclaude/backups/integrations/`, verified by read-back, and reversible via `peaceclaude integrate rollback`.
- **Four Real Ban Boundaries Users Must Keep in Mind**:
  1. **Official Subscription OAuth Policies**: Launching your local official `claude` / `agy` CLI from Orca or T3 Code is far safer than extracting OAuth tokens into third-party relays, yet consumer subscriptions still remain subject to each vendor's Terms of Service — for heavy unattended automation, prefer official API keys, and **never** use unofficial tools that spoof client IDs or scrape free quotas (no static IP can protect against server-side behavior detection).
  2. **Upstream Static IP Reputation**: PeaceClaude locks whichever upstream static IP you configure; shared or flagged datacenter IPs can still be rejected by providers (use a clean dedicated residential/ISP IP).
  3. **No Split-IP Logins**: Always click **Sync Current Profile** (`peaceclaude integrate sync`) after switching PeaceClaude profiles, and avoid signing in with the same account concurrently from an unshielded device on another IP.
  4. **Never Bypass the Gate Wrapper**: Always invoke `claude` / `agy` through PeaceClaude rather than running a bare unproxied binary that leaks `Asia/Shanghai` or local IPs.

---

## Acknowledgements

- PeaceClaude's security architecture was inspired by open-source community research into Fail-Closed static-IP isolation (including concepts popularized by `Claude-Cage`), implemented here from scratch as an independent zero-VM pure-Go native daemon and SwiftUI companion.
- Browser posture verification relies on the public diagnostics hosted at [`fuck-claude.app`](https://fuck-claude.app/).

---

## License

PeaceClaude is open source under the **GNU Affero General Public License v3.0 only (`AGPL-3.0-only`)**. See [`LICENSE`](LICENSE) for the full terms and [`NOTICE`](NOTICE) for copyright, trademark reservation (`PeaceClaude`, `PeaceGate`, `PeaceSwitch`), Apple App Store dual-licensing, and external Pull Request terms.

In short: anyone who distributes modified versions or runs a modified version as a network service must release the corresponding source code under `AGPL-3.0-only`, while preserving attribution notices and without claiming official brand endorsement.
