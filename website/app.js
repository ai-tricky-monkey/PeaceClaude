(() => {
  const $ = (id) => document.getElementById(id);

  const I18N = {
    en: {
      skip_link: 'Skip to main content',
      nav_arch: 'Cockpit',
      nav_guide: 'Quickstart',
      nav_ecosystem: '3-Platform',
      nav_multiai: 'Multi-AI',
      nav_surfaces: 'Shields',
      nav_preview: 'Showcase',
      nav_faq: 'FAQ',
      nav_download: 'Install',
      cta_download_short: 'Quickstart',
      hero_eyebrow: 'Claude · GPT·Codex · Antigravity · Cursor · Gemini · Orca & T3 Code · ~18 MB Zero-VM',
      hero_title: 'Started for Claude.<br/>One gate for every AI.',
      hero_lead: 'PeaceClaude started to protect Claude and now keeps Claude, GPT·Codex, Antigravity, Cursor and Gemini behind one Fail-Closed static-IP gate on your native OS — no 6 GB Linux VM — and wires up Orca and T3 Code in one command. Paired with PeaceSwitch on iOS: desktop guards the egress door, iOS handles toggles and account switching.',
      hero_cta_primary: 'Read 4-Platform Guide',
      copy_label: 'Copy',
      metric_ram: 'Daemon RAM',
      metric_boot: 'Cold Launch',
      metric_risk: 'Scanner Risk Score',
      metric_deps: 'Pure Go Stdlib',
      deck_title: 'Peace Switch Telemetry',
      deck_sub: 'Toggle to compare naked host vs PeaceClaude posture',
      deck_score_label: 'Risk Score',
      dk_egress: 'Egress Route',
      dk_tz: 'Runtime Timezone',
      dk_locale: 'Locale &amp; Fonts',
      dk_kernel: 'Kernel / Drop Safety',
      guide_kicker: 'INTERACTIVE QUICKSTART PLAYBOOK',
      guide_title: 'Up and guarded across 4 platforms in under 2 minutes.',
      guide_desc: 'Select your platform below for runnable one-line setup commands: install daemon, bind your static residential egress, shield your desktop/CLI/browser, and pair PeaceSwitch on iPhone.',
      eco_kicker: '3-PLATFORM ECOSYSTEM',
      eco_title: 'One static-IP brain. Every screen in sync.',
      eco_desc: 'Manage accounts and fail-closed locks wherever you are — native SwiftUI on iOS, local browser console on desktop, and cross-platform Go CLI/daemon across macOS, Windows, and Ubuntu.',
      eco_pc_t: 'macOS · Windows · Ubuntu Linux',
      eco_pc_d: 'Unified single-binary Go daemon (<code>peaceclaude</code>, aliases <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code>), OS-native autostart (LaunchAgent / Registry Run / systemd --user), smart desktop/browser PAC, and macOS physical interface VPN bypass (<code>IP_BOUND_IF</code>).',
      eco_ios_t: 'PeaceSwitch for iPhone (Pure SwiftUI)',
      eco_ios_d: '100% native SwiftUI with AVFoundation QR pairing, iOS Keychain tokens, haptic Fail-Closed Kill Switch, live Pro/Max vs Free quota readout, and zero-server Interactive Demo Mode.',
      eco_web_t: 'Embedded Local Workbench (<code>:18899</code>)',
      eco_web_d: 'Runs seamlessly offline inside your loopback interface with 11-point Security Doctor, configurable domain routing policy, Provider Packs, the Workbench Integration page, Appearance Studio themes, 403 triage, and one-click MV3 setup.',
      ios_mock_title: 'PeaceSwitch Cockpit',
      ios_mock_ip_lbl: 'Verified Static Egress',
      ios_mock_acc_lbl: 'Isolated Accounts (Tap to Switch)',
      ios_acc_view_title: 'All Isolated Profiles (Tap to Switch)',
      ios_acc_alpha_sub: '5h 38% · Weekly 54% · uuid-0a91',
      ios_acc_beta_sub: '5h 12% · Weekly 29% · uuid-4f20',
      ios_mock_q1: '5h 38% · Weekly 54%',
      ios_mock_q2: 'Free tier · no 5h/Weekly bucket',
      ios_mock_lock_btn: 'Trigger Emergency Lock',
      ios_mock_active: 'ACTIVE',
      ios_mock_standby: 'STANDBY',
      ios_sec_head: '11-Point Security Doctor',
      ios_sec_sub: 'Zero host leaks · SOCKS5 remote DNS',
      ios_sec_pac: 'Desktop Routing',
      ios_sec_pf: 'Kernel Anchor (pf)',
      ios_sec_dns: 'WebRTC &amp; QUIC',
      ios_sec_gate: 'Fail-Closed Gate',
      ios_tab_cockpit: 'Cockpit',
      ios_tab_accounts: 'Accounts',
      ios_tab_security: 'Security',
      cmp_kicker: 'ZERO-VM ENGINEERING',
      cmp_title: '18 MB native daemon. No 6 GB VM required.',
      cmp_desc: 'PeaceClaude enforces deterministic Fail-Closed routing and domain-scoped fingerprint alignment directly on your host OS + kernel firewall — keeping your workstation instant, silent, and battery-friendly.',
      b_ram_title: 'Resident Memory',
      b_ram_delta: '340× lighter',
      b_boot_title: 'Ready-to-Code Startup',
      b_boot_delta: '150× faster',
      b_disk_title: 'Disk Footprint',
      b_disk_delta: '1,000× smaller',
      b_vpn_title: 'Corporate VPN Coexistence',
      b_vpn_delta: 'Zero conflict',
      lbl_vm: 'Linux Desktop VM',
      lbl_tun: 'System TUN / VM Bridge',
      val_no_tun: 'No TUN · Coexists',
      val_conflict: 'Route Clash',
      bento_kicker: 'FULL-SURFACE ARCHITECTURE',
      bento_title: 'Six engineered defense layers in one cohesive app.',
      bento_desc: 'From kernel packet anchors to browser MV3 Content Scripts, every surface stays aligned with your active profile.',
      f1_t: 'Fail-Closed Egress Gate + Firewall',
      f1_d: '4-source parallel IP probe verifies your static node. On any IP drift or manual lock, the gateway returns hard 503, severs active streams, and drops direct leaks.',
      f2_t: 'Smart Desktop PAC &amp; Browser Shield',
      f2_d: 'Smart desktop PAC plus domain-scoped MV3 shielding across Arc, Chrome, Brave, and Edge — keeping Slack, Lark, and corporate SSO direct while locking Claude and your enabled AI packs to your static egress.',
      f3_t: 'Isolated Multi-Account Cockpit',
      f3_d: 'Separate config, Desktop user-data-dir, cookies, and UUID per account. Detects Free vs Pro/Max automatically and routes claude:// OAuth callbacks strictly to the active window.',
      f4_t: '11-Point Doctor &amp; 403 Triage',
      f4_d: 'Verifies remote SOCKS5 DNS, --disable-quic, WebRTC UDP suppression, and host socket scans. Smart 3-way diagnose separates transient network drops from real auth expiration.',
      f5_t: 'LAN &amp; Tailscale PeaceSwitch iOS',
      f5_d: 'Issue 120-second ISO-18004 SVG QR pairing passes backed by SHA-256 Bearer tokens to check quotas, swap active profiles, or lock egress from PeaceSwitch on iPhone.',
      f6_t: '30-Day Redacted Observability',
      f6_d: 'Local packet capture and Split-IP leak logs strip Authorization headers, Cookies, and OAuth tokens before hitting 0600 disk files, auto-pruned on a rolling 30-day schedule.',
      show_kicker: 'LIVE WORKBENCH TOUR',
      show_title: 'Crafted as a quiet precision instrument.',
      show_desc: 'Built with zero external frontend frameworks. Click any tab below to inspect real sanitized captures taken on PeaceClaude v0.3.0.',
      faq_kicker: 'FREQUENTLY ASKED QUESTIONS',
      faq_title: 'Everything engineers ask before switching.',
      faq_q1: 'Will PeaceClaude slow down Slack, Lark, or normal browsing?',
      faq_a1: 'No. Our PAC file and domain-scoped MV3 Shield match only the hostnames of the AI packs you enable — by default just Claude/Anthropic (<code>claude.ai</code>, <code>claude.com</code>, <code>anthropic.com</code>, <code>claudeusercontent.com</code>, and <code>fuck-claude.app</code>; login pages like <code>accounts.google.com</code> stay direct). Corporate intranets, video calls, and general tabs bypass the proxy directly and retain your native timezone.',
      faq_q2: 'Can I run PeaceClaude alongside a corporate VPN?',
      faq_a2: 'Yes. Unlike TUN-based proxy apps that hijack the global routing table, PeaceClaude uses targeted loopback ports plus macOS <code>IP_BOUND_IF</code> physical interface binding so static upstream probes and protected AI sessions bypass corporate VPN interference cleanly.',
      faq_q3: 'What operating systems and browsers are supported?',
      faq_a3: 'Desktop/CLI runs natively on macOS Universal (<code>arm64</code> + <code>x86_64</code>), Windows 10/11 (<code>amd64</code> + <code>arm64</code>), and Ubuntu/Debian Linux (<code>.deb</code> &amp; <code>tar.gz</code>). Native browser shielding works with Arc, Google Chrome, Brave, and Microsoft Edge.',
      faq_q4: 'How can I test the PeaceSwitch iOS app before setting up a server?',
      faq_a4: 'Launch PeaceSwitch on iPhone and tap "Launch Interactive Demo Mode" on the pairing screen. You can test profile switching, Pro/Max vs Free quota display, emergency fail-closed gate locks, and PAC toggles completely offline with zero server setup.',
      faq_q5: 'Can Claude Desktop open internal corporate SSO and intranet pages cleanly?',
      faq_a5: 'Yes. PeaceClaude defaults to smart desktop PAC mode (<code>desktop_proxy_mode: "pac"</code>), routing Claude, enabled AI packs, and telemetry through your static US node while keeping arbitrary intranet SSO pages, private CDNs, and private IPs <code>DIRECT</code>. You can customize routing rules anytime in the Network &amp; Policy console tab.',
      bnd_kicker: 'HONEST ENGINEERING',
      bnd_title: "Transparent about what Zero-VM covers — and doesn't.",
      bnd_1: '<strong>Network &amp; Fingerprint Guarantee:</strong> Fail-Closed static-IP routing, kernel <code>pf</code> IPv4/IPv6/UDP killswitch, isolated profile paths, host env scrubbing, and domain-scoped timezone/locale/CJK-font alignment.',
      bnd_2: '<strong>Same OS UID Boundary:</strong> Unlike a hardware hypervisor VM, processes run under your user account and share normal workspace file permissions — pair with OS permissions or containers if executing untrusted code.',
      bnd_3: '<strong>Native Browser Opt-In:</strong> Modern Chromium/Arc blocks silent unsigned extension injection; PeaceClaude generates the auditable MV3 folder locally and guides a 10-second developer-mode load.',
      ins_kicker: '4-PLATFORM RELEASES · v0.3.0',
      ins_title: 'Deploy everywhere your AI workflow runs.',
      ins_dl_btn: 'Download',
      ins_copy: 'Copy Steps',
      ins_docs: 'All Releases',
      foot_note: 'Started for Claude · One Static-IP Gate for Every AI',
      tab_acc: 'Multi-Account',
      tab_int: 'Workbench Integration',
      tab_sec: 'Security Doctor',
      tab_nb: 'Native Browser Shield',
      tab_app: 'Appearance Studio',
      tab_rem: 'Mobile Pairing',
      tab_cli: 'CLI Guide',
      mai_kicker: 'MULTI-AI PROVIDER PACKS · WORKBENCH INTEGRATION',
      mai_title: 'One gate for every AI workbench.',
      mai_desc: 'Turn on the AI services you actually use, then wire your workbenches to the same Fail-Closed static-IP gate with a single command — every rewrite backed up and reversible.',
      mai_c_orca: 'One-click integrate',
      mai_c_t3: 'One-click integrate',
      mai_c_claude: 'Required pack · CLI &amp; Desktop',
      mai_c_openai: 'Pack: openai',
      mai_c_antigravity: 'Pack: antigravity',
      mai_c_cursor: 'Pack: cursor',
      mai_p1: '<strong>Provider Packs.</strong> <code>peaceclaude providers enable &lt;id&gt;</code> hot-applies to the PAC, gateway policy and native-browser shield together. Login pages such as <code>accounts.google.com</code> stay on your local direct path; only pure API hosts (for example Antigravity OAuth token refresh) use the static IP.',
      mai_p2: '<strong>Backed up, verified, reversible.</strong> Every rewrite is saved to <code>~/.peaceclaude/backups/integrations/</code> first and read back after writing. Running apps are only quit gracefully and relaunched — never force-killed. <code>integrate rollback</code> restores the previous state.',
      mai_p3: '<strong>Whole-machine <code>claude</code>.</strong> The <code>claude</code> command is routed through the PeaceClaude gate (cac hijack disabled), and switching profiles can auto-sync integrated Orca / T3 Code.',
      mai_cmd_label: 'Enable packs & integrate (Copy & Run)',
      ins_compat: 'Zero-migration design: <code>~/.peaceclaude/</code>, ports 18897/18898/18899 and LaunchAgent <code>com.peaceclaude.daemon</code> stay unified. Recommended command <code>peaceclaude</code>; aliases <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code> are identical.',
      faq_q6: 'CLI command aliases & v0.3.0 compatibility — how do peaceclaude and peacegate relate?',
      faq_a6: 'The unified brand is <strong>PeaceClaude</strong> (primary CLI command <code>peaceclaude</code>, with full drop-in compatibility aliases <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code>). Data directory <code>~/.peaceclaude/</code>, ports <code>18897</code> / <code>18898</code> / <code>18899</code>, LaunchAgent <code>com.peaceclaude.daemon</code> and PAC URLs <code>/peaceclaude.pac</code> + <code>/peacegate.pac</code> all work identically with zero migration.',
      faq_q7: 'If I enable OpenAI, Antigravity or Cursor packs, do login pages go through the static IP?',
      faq_a7: 'No. Packs are opt-in (<code>peaceclaude providers enable &lt;id&gt;</code>) and hot-apply to the PAC, gateway policy and native-browser shield together. Login pages such as <code>accounts.google.com</code> keep using your local direct path; only pure API hostnames — for example Antigravity OAuth token refresh — go through the static IP. The Claude pack is always on.',
      faq_q8: 'Is one-click Orca / T3 Code integration safe? Will it kill my running app?',
      faq_a8: 'PeaceClaude only rewrites application settings it has backed up first (<code>~/.peaceclaude/backups/integrations/</code>) and reads them back after writing. A running app is quit gracefully and relaunched — never force-killed (use <code>--no-restart</code> to skip the relaunch). <code>peaceclaude integrate rollback &lt;orca|t3code|claude-cli|all&gt;</code> restores the backup at any time.',
      faq_q9: 'Is wiring T3 Code / Orca safe? Could Claude or Antigravity ban my account?',
      faq_a9: 'PeaceClaude performs zero TLS MITM, never patches official binaries, never copies OAuth tokens across profiles, and keeps <code>accounts.google.com</code> direct — Orca and T3 Code simply invoke your authentic local CLI through the static-IP gate. Still, follow three rules: use a clean dedicated static IP, avoid unofficial clients that spoof IDs to scrape free quotas, and sync profiles instead of splitting one account across two IPs.',
      bnd_4: '<strong>No Compliance Bypass:</strong> PeaceClaude provides Fail-Closed static-IP consistency and fingerprint alignment. It does not bypass any service\'s terms and cannot guarantee an account will never be restricted — follow each provider\'s usage policy.',
    },
    zh: {
      skip_link: '跳到正文内容',
      nav_arch: '安全透视',
      nav_guide: '使用教程',
      nav_ecosystem: '三端生态',
      nav_multiai: '多 AI 接入',
      nav_surfaces: '六层防御',
      nav_preview: '界面画廊',
      nav_faq: '常见问答',
      nav_download: '多端下载',
      cta_download_short: '快速上手',
      hero_eyebrow: 'Claude · GPT·Codex · Antigravity · Cursor · Gemini · Orca & T3 Code · ~18 MB 零虚拟机',
      hero_title: '始于守护 Claude，<br/>一站守护所有 AI。',
      hero_lead: 'PeaceClaude 起步于守护 Claude，现通过同一道 Fail-Closed 静态 IP 出口门禁同时守护 Claude、GPT·Codex、Antigravity、Cursor 与 Gemini，原生宿主机运行、无需 6 GB 桌面虚拟机，并支持一键幂等接入 Orca 与 T3 Code。配套原生 iOS 应用 PeaceSwitch：桌面端管门禁与隔离，手机端管开关与切号。',
      hero_cta_primary: '查看四端上手指南',
      copy_label: '复制',
      metric_ram: '网关内存占用',
      metric_boot: '冷启动速度',
      metric_risk: '指纹检测得分',
      metric_deps: 'Go 纯标准库依赖',
      deck_title: 'Peace Switch 链路透视舱',
      deck_sub: '点击开关实时对比「裸奔状态」与「PeaceClaude 守护态」',
      deck_score_label: '风险评估',
      dk_egress: '出口路由',
      dk_tz: '运行时区',
      dk_locale: '语言与字体',
      dk_kernel: '内核熔断防线',
      guide_kicker: '交互式四端上手指南',
      guide_title: '选择您的设备，2 分钟跑通静态 IP 隔离闭环。',
      guide_desc: '点击下方任意系统标签，直接复制完整可运行脚本，按 4 步即可完成网关安装、静态节点绑定、原生客户端防护与手机扫码配对。',
      eco_kicker: 'PC · iOS · WEB 三端协同架构',
      eco_title: '同一套本地安全核心，三端状态实时同步。',
      eco_desc: '电脑前用命令行或 Web 工作台高效编码；起身离开电脑后，打开 iPhone 上的 PeaceSwitch 即可查看配额、切换账号或瞬间掐断出口门禁。',
      eco_pc_t: 'PC 桌面与命令行（macOS / Windows / Ubuntu）',
      eco_pc_d: '单文件零依赖 Go 网关守护（主命令 <code>peaceclaude</code>，兼容别名 <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code>），支持 LaunchAgent / Windows 注册表 / Linux systemd --user 自启动、桌面端智能 PAC 与 macOS 物理网卡 VPN 旁路直连（<code>IP_BOUND_IF</code>）。',
      eco_ios_t: 'PeaceSwitch 原生 iOS 应用（Pure SwiftUI）',
      eco_ios_d: '零 WebView 封装、零第三方追踪 SDK：支持 AVFoundation 扫码 120s 配对、系统 Keychain 存储令牌、震动反馈紧急熔断、多账号实时余量及无服务端互动演示模式。',
      eco_web_t: '零依赖本机 Web 控制台 (<code>:18899</code>)',
      eco_web_d: '内置于本地守护进程：提供 11 项全链路安全体检、可视化域名路由策略、多 AI 安全域包、「工作台接入」页、12 套外观工坊主题、403 三分诊定位与 Arc/Chrome MV3 扩展多选引导。',
      ios_mock_title: 'PeaceSwitch 工作台',
      ios_mock_ip_lbl: '已验证静态出口 IP',
      ios_mock_acc_lbl: '隔离多账号（点击体验切换）',
      ios_acc_view_title: '全部隔离账号档案（点击切换）',
      ios_acc_alpha_sub: '5h 已用 38% · 本周 54% · uuid-0a91',
      ios_acc_beta_sub: '5h 已用 12% · 本周 29% · uuid-4f20',
      ios_mock_q1: '5h 已用 38% · 本周 54%',
      ios_mock_q2: '免费账号 · 无 5h / Weekly 配额',
      ios_mock_lock_btn: '触发紧急熔断',
      ios_mock_active: '当前使用',
      ios_mock_standby: '待命',
      ios_sec_head: '11 项全链路安全体检',
      ios_sec_sub: '零宿主机直连 · SOCKS5 远端解析',
      ios_sec_pac: '桌面端路由模式',
      ios_sec_pf: '内核 pf 防泄漏规则',
      ios_sec_dns: 'WebRTC 与 QUIC 防护',
      ios_sec_gate: 'Fail-Closed 熔断门禁',
      ios_tab_cockpit: '工作台',
      ios_tab_accounts: '多账号',
      ios_tab_security: '安全设置',
      cmp_kicker: '零虚拟机系统工程',
      cmp_title: '18 MB 原生进程，取代 6 GB 桌面虚拟机。',
      cmp_desc: '无需虚拟硬件与笨重的 Linux 镜像，直接在宿主机用户态与内核防火墙边界完成确定性 Fail-Closed 熔断及域名指纹对齐，始终保持静音、省电与毫秒级响应。',
      b_ram_title: '常驻内存开销',
      b_ram_delta: '内存省 340 倍',
      b_boot_title: '即开即用速度',
      b_boot_delta: '快 150 倍',
      b_disk_title: '磁盘占用空间',
      b_disk_delta: '体积小 1000 倍',
      b_vpn_title: '企业 VPN 共存兼容',
      b_vpn_delta: '零路由冲突',
      lbl_vm: '传统 Linux 桌面虚拟机',
      lbl_tun: '全局 TUN / 桥接网卡',
      val_no_tun: '绝不开 TUN · 零冲突',
      val_conflict: '路由冲突断网',
      bento_kicker: '全入口统一架构',
      bento_title: '六层精密安全防线，统一收口于一处工作台。',
      bento_desc: '从防泄漏网关到底层浏览器 MV3 扩展，每个客户端始终严格跟随当前激活档案。',
      f1_t: 'Fail-Closed 门禁 + 防直连护盾',
      f1_d: '四源并发探测静态出口，IP 漂移或手动锁屏秒返 503、主动掐断活跃长连接并拦截非代理直连泄漏。',
      f2_t: '桌面智能 PAC + 原生浏览器护航',
      f2_d: '默认桌面端智能 PAC 分流 + 域名定向 MV3 扩展：支持 Arc / Chrome / Brave / Edge，使公司内网、SSO 与日常网页保持直连零干扰，同时把 Claude 及已启用的 AI 域包锁定在静态出口。',
      f3_t: '多账号物理隔离与单活切号',
      f3_d: '独立配置、Desktop 目录与设备 UUID；自动区分 Free 与 Pro/Max 套餐，深度链接精准路由到活跃窗口。',
      f4_t: '11 项安全体检与 403 三分诊',
      f4_d: '实测 SOCKS5 远端 DNS、禁 QUIC、WebRTC UDP 阻断与直连审计；智能区分网络瞬断与真实鉴权失效。',
      f5_t: 'PeaceSwitch iOS 扫码随身控',
      f5_d: '签发 120 秒一次性 QR 二维码与 SHA-256 限权令牌，手机上直接看用量、切换激活账号或一键熔断锁网。',
      f6_t: '30 天全脱敏可审计观测',
      f6_d: '请求抓包与 Split-IP 审计自动遮蔽 Authorization、Cookie 与 OAuth Code，以 0600 权限落盘滚动清理。',
      show_kicker: '实景界面画廊',
      show_title: '零外部依赖的内嵌控制台，如精密仪表盘般克制直观。',
      show_desc: '全部界面直接编译内嵌于本地网关，点击下方标签切换查看 PeaceClaude v0.3.0 真实脱敏实景截图。',
      faq_kicker: '常见问题与架构答疑',
      faq_title: '切换到 PeaceClaude 前，工程师最关心的几个问题。',
      faq_q1: '开启后会不会导致飞书、Slack 或公司内网变慢？',
      faq_a1: '完全不会。系统 PAC 与 MV3 护航扩展通过精确域名白名单，仅匹配你已启用的 AI 域包——默认只有 Claude/Anthropic：<code>claude.ai</code>、<code>claude.com</code>、<code>anthropic.com</code>、<code>claudeusercontent.com</code> 与 <code>fuck-claude.app</code>（<code>accounts.google.com</code> 等登录页保持直连）。日常办公工具、内网系统与常规网页一律直连，且保留您本机原生时区与语言。',
      faq_q2: '公司强制开启企业办公 VPN 时，还能稳用静态美国 IP 吗？',
      faq_a2: '可以。PeaceClaude 绝不创建全局 TUN 虚拟网卡；在 macOS 上支持物理网卡直连绑定（<code>IP_BOUND_IF</code>，如直出 <code>en0</code>），静态节点与健康探测自动绕开企业 VPN 路由干扰，办公内网与 AI 护航互不抢路。',
      faq_q3: '目前支持哪些桌面操作系统和浏览器？',
      faq_a3: '桌面服务端支持 macOS Universal（Apple Silicon + Intel）、Windows 10/11（amd64 + arm64）以及 Ubuntu / Debian Linux（提供 <code>.deb</code> 安装包与 systemd --user 自启服务）。原生浏览器护航兼容 Arc、Chrome、Brave 与 Microsoft Edge。',
      faq_q4: '没有配置桌面网关之前，iOS 端 PeaceSwitch 能否直接试用？',
      faq_a4: '可以。首次打开 PeaceSwitch 点击底部的「进入互动演示模式 / Launch Interactive Demo Mode」，即可在离线拟真沙盒中完整操作多账号切换、Free/Pro 配额查看、Fail-Closed 紧急锁网与 PAC 开关。',
      faq_q5: 'Claude Desktop 内置浏览器能顺畅打开公司内网和 SSO 登录页吗？',
      faq_a5: '可以。PeaceClaude 默认启用桌面端智能分流 PAC 模式（<code>desktop_proxy_mode: "pac"</code>），仅将 Claude、已启用的 AI 域包与遥测流量经静态节点转发，任意内网 SSO、私有 CDN 与私网 IP 均保持 <code>DIRECT</code> 直连，避免触发 Electron 内置浏览器的私网防探测拦截。所有域名路由策略均可在控制台「网络与策略」中实时定制。',
      bnd_kicker: '诚实工程边界',
      bnd_title: '明确零虚拟机能保什么，以及边界在哪里。',
      bnd_1: '<strong>网络与指纹层保障：</strong>Fail-Closed 静态 IP 路由、防火墙防直连、独立档案目录、宿主中转变量剥离，以及域名定向时区/语言/中文字体对齐。',
      bnd_2: '<strong>同操作系统用户权限边界：</strong>进程与您处于同一操作系统 UID 空间下；若运行不可信第三方脚本需文件系统强隔离，建议额外叠加系统权限或容器边界。',
      bnd_3: '<strong>原生浏览器扩展机制：</strong>现代 Chromium/Arc 禁止静默植入未上架商店扩展；PeaceClaude 在本地生成可审计扩展源码并引导您 10 秒开启加载。',
      ins_kicker: '四端同步发布 · v0.3.0',
      ins_title: '覆盖您的每一台主力电脑与随身 iPhone。',
      ins_dl_btn: '下载',
      ins_copy: '复制步骤',
      ins_docs: '全部 Releases',
      foot_note: '始于守护 Claude · 一道静态 IP 门禁守护所有 AI',
      tab_acc: '多账号工作台',
      tab_int: '工作台接入中心',
      tab_sec: '11 项安全体检',
      tab_nb: '原生浏览器护航',
      tab_app: '外观工坊',
      tab_rem: '手机扫码配对',
      tab_cli: 'CLI 速查',
      mai_kicker: '多 AI 安全域包 · 工作台一键接入',
      mai_title: '不止 Claude，一道门禁接入所有 AI 工作台。',
      mai_desc: '只开启你真正在用的 AI 服务，再用一条命令把工作台接到同一道 Fail-Closed 静态 IP 门禁上——每次改写都有备份、可随时回滚。',
      mai_c_orca: '一键接入',
      mai_c_t3: '一键接入',
      mai_c_claude: '必选域包 · CLI 与 Desktop',
      mai_c_openai: '域包：openai',
      mai_c_antigravity: '域包：antigravity',
      mai_c_cursor: '域包：cursor',
      mai_p1: '<strong>多 AI 安全域包：</strong><code>peaceclaude providers enable &lt;id&gt;</code> 开启后，PAC、网关策略与原生浏览器护航同时热生效。<code>accounts.google.com</code> 等登录页仍走本机直连；只有纯 API 域名（例如 Antigravity 的 OAuth 令牌刷新）才走静态 IP。',
      mai_p2: '<strong>先备份、读回校验、可回滚：</strong>每次改写前先备份到 <code>~/.peaceclaude/backups/integrations/</code>，写后读回校验；运行中的应用只会被优雅退出再重启，绝不强杀。<code>integrate rollback</code> 一键恢复原状态。',
      mai_p3: '<strong>全机 <code>claude</code> 命令：</strong>经 PeaceClaude 门禁并停用 cac 劫持；切换账号档案时可自动同步已接入的 Orca / T3 Code。',
      mai_cmd_label: '开启域包并一键接入（复制即用）',
      ins_compat: '零迁移成本：<code>~/.peaceclaude/</code>、端口 18897/18898/18899 与 LaunchAgent <code>com.peaceclaude.daemon</code> 保持统一；推荐使用主命令 <code>peaceclaude</code>，别名 <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code> 完全等效。',
      faq_q6: 'peaceclaude 与 peacegate 命令及 v0.3.0 安装包如何兼容？',
      faq_a6: '统一产品品牌为 <strong>PeaceClaude</strong>，推荐命令 <code>peaceclaude</code>，并与 <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code> 保持 100% 命令与数据兼容。数据目录 <code>~/.peaceclaude/</code>、端口 <code>18897</code> / <code>18898</code> / <code>18899</code>、LaunchAgent <code>com.peaceclaude.daemon</code> 与 PAC 地址 <code>/peaceclaude.pac</code>（含 <code>/peacegate.pac</code>）全部保持一致，升级零迁移。',
      faq_q7: '开启 OpenAI / Antigravity / Cursor 域包后，登录页也会走静态 IP 吗？',
      faq_a7: '不会。域包需要手动开启（<code>peaceclaude providers enable &lt;id&gt;</code>），开启后 PAC、网关策略与原生浏览器护航同时热生效。<code>accounts.google.com</code> 等登录页仍走本机直连；只有纯 API 域名（例如 Antigravity 的 OAuth 令牌刷新）才走静态 IP。Claude 域包始终开启。',
      faq_q8: 'Orca / T3 Code 一键接入安全吗？会强杀我正在运行的应用吗？',
      faq_a8: 'PeaceClaude 只改写已先备份的应用配置（<code>~/.peaceclaude/backups/integrations/</code>），写后读回校验。运行中的应用只会被优雅退出再重启，绝不强杀（加 <code>--no-restart</code> 可跳过重启）。随时可用 <code>peaceclaude integrate rollback &lt;orca|t3code|claude-cli|all&gt;</code> 恢复备份。',
      faq_q9: '接入 T3 Code / Orca 安全吗？会不会被 Claude 或 Antigravity 官方判定违规封号？',
      faq_a9: 'PeaceClaude 开源可审计：不做 HTTPS 抓包解密（零 MITM）、不篡改官方二进制、不跨档案复制 OAuth Token，且保持 <code>accounts.google.com</code> 登录页直连——工作台本质上仍是调用你本机原版官方 CLI 经静态出口访问。但请遵守三条底线：选用干净独享静态 IP、勿用伪造 Client ID 刷额度的非官方工具，并在切号后同步工作台，避免同号 Split-IP。',
      bnd_4: '<strong>不绕过任何服务条款：</strong>PeaceClaude 提供的是 Fail-Closed 的静态 IP 一致性与指纹对齐，并不绕过任何服务的使用条款，也无法保证账号永不受限——请遵守各 AI 服务商的使用政策。',
    },
  };

  const GUIDE_DATA = {
    en: {
      macos: {
        cmdLabel: 'macOS Direct One-Line Setup (Copy & Run)',
        cmd: `curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
peaceclaude config set-upstream --mode direct-socks5 \\
  --addr <HOST>:<PORT> --user <USER> --pass <PASS> --expected-ip <STATIC_IP>
peaceclaude browser-pac on && peaceclaude doctor --fix
peaceclaude cli
peaceclaude providers list   # optional: enable openai / antigravity / cursor packs
peaceclaude integrate status  # optional: then peaceclaude integrate all for Orca / T3 Code`,
        steps: [
          { num: 'STEP 01', title: 'Run Direct Installer', desc: 'Paste the <code>curl ... | bash</code> command below (or mount the DMG). Installs <code>~/.local/bin/peaceclaude</code> (aliases <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code>) and LaunchAgent autostart.' },
          { num: 'STEP 02', title: 'Bind Static IP & Bypass VPN', desc: 'Set your SOCKS5/HTTP static residential IP. macOS automatically binds physical interface <code>en0</code> to bypass corporate VPN clashes.' },
          { num: 'STEP 03', title: 'Launch Guarded Surfaces', desc: 'Run <code>peaceclaude cli</code>, launch isolated Desktop (smart PAC mode), toggle MV3 Shield for Arc/Chrome (2/100 LOW RISK), or run <code>peaceclaude integrate all</code> to wire up Orca / T3 Code.' },
          { num: 'STEP 04', title: 'Pair PeaceSwitch on iPhone', desc: 'Open Console -> Remote Pairing for a 120s QR ticket. Scan via PeaceSwitch on iPhone over LAN or Tailscale.' },
        ],
      },
      windows: {
        cmdLabel: 'Windows PowerShell Direct Setup (Copy & Run)',
        cmd: `Invoke-WebRequest -Uri "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-windows-amd64.zip" -OutFile "$env:TEMP\\peacegate.zip"
Expand-Archive "$env:TEMP\\peacegate.zip" -DestinationPath "$HOME\\peacegate" -Force
$env:Path += ";$HOME\\peacegate\\peacegate-v0.3.0-windows-amd64"
peacegate.exe service install
peacegate.exe config set-upstream --mode direct-socks5 --addr <HOST>:<PORT> --expected-ip <STATIC_IP>
peacegate.exe status --check`,
        steps: [
          { num: 'STEP 01', title: 'Fetch & Extract Release Zip', desc: 'Downloads <code>PeaceGate-v0.3.0-windows-amd64.zip</code> cleanly to temp, extracts to <code>$HOME\\peacegate</code>, and adds it to PATH.' },
          { num: 'STEP 02', title: 'Register HKCU Run Autostart', desc: 'Run <code>peacegate.exe service install</code> to write the HKCU Run entry cleanly without UAC admin elevation.' },
          { num: 'STEP 03', title: 'Configure System Scoped PAC', desc: 'Toggle Browser PAC in console or CLI: updates Windows <code>Internet Settings\\AutoConfigURL</code> strictly for Claude and enabled AI pack domains (excluding <code>accounts.google.com</code>).' },
          { num: 'STEP 04', title: 'Verify Gate & Run CLI / App', desc: 'Confirm <code>OPEN</code> static IP with <code>peacegate.exe status --check</code>, then launch isolated Claude CLI or Desktop.' },
        ],
      },
      ubuntu: {
        cmdLabel: 'Ubuntu / Debian Direct Setup (Copy & Run)',
        cmd: `curl -fSL "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-ubuntu-$(dpkg --print-architecture).deb" -o /tmp/peacegate.deb
sudo apt-get install -y /tmp/peacegate.deb && rm -f /tmp/peacegate.deb
peaceclaude service install
peaceclaude config set-upstream --mode direct-socks5 \\
  --addr <HOST>:<PORT> --user <USER> --pass <PASS> --expected-ip <STATIC_IP>
peaceclaude cli --profile work`,
        steps: [
          { num: 'STEP 01', title: 'Download & Install .deb', desc: 'Auto-detects <code>amd64</code> / <code>arm64</code> via <code>dpkg --print-architecture</code> and installs <code>/usr/bin/peaceclaude</code> (alias <code>peacegate</code>).' },
          { num: 'STEP 02', title: 'Enable systemd --user Unit', desc: 'Run <code>peaceclaude service install</code> to enable and start <code>~/.config/systemd/user/peaceclaude.service</code>.' },
          { num: 'STEP 03', title: 'GNOME PAC & MV3 Shield', desc: 'Desktop environments apply <code>gsettings org.gnome.system.proxy autoconfig-url</code> automatically alongside Chromium MV3.' },
          { num: 'STEP 04', title: 'Open Web Workbench', desc: 'Visit <code>http://127.0.0.1:18899</code> in your Linux browser to inspect 11-point Doctor scores and pair your phone.' },
        ],
      },
      ios: {
        cmdLabel: 'Desktop Side Pairing Prep for PeaceSwitch iOS',
        cmd: `# Enable mobile companion listener (LAN / Tailscale)
peaceclaude remote enable --mode lan
# Or open desktop Web Console -> Remote Pairing -> Generate 120s QR`,
        steps: [
          { num: 'STEP 01', title: 'Try Interactive Demo First', desc: 'Download <strong>PeaceSwitch</strong> (or build via Xcode in <code>ios/PeaceSwitch</code>) and tap <em>Launch Interactive Demo Mode</em> to test zero-server.' },
          { num: 'STEP 02', title: 'Generate 120s QR on PC', desc: 'Ensure your iPhone is on the same Wi-Fi or Tailscale network, then open Remote Pairing on your Mac/PC console.' },
          { num: 'STEP 03', title: 'Scan & Store Token in Keychain', desc: 'Tap <em>Scan QR Code</em> in PeaceSwitch. The redeemable single-use code issues a SHA-256 backed bearer token into iOS Keychain.' },
          { num: 'STEP 04', title: 'One-Tap Lock & Quota Check', desc: 'Check Pro/Max 5h/Weekly limits, switch isolated accounts, toggle Browser PAC, or engage Fail-Closed Emergency Lock anytime.' },
        ],
      },
    },
    zh: {
      macos: {
        cmdLabel: 'macOS 一键复制直装与启动命令（无需提前下载）',
        cmd: `curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
peaceclaude config set-upstream --mode direct-socks5 \\
  --addr <HOST>:<PORT> --user <USER> --pass <PASS> --expected-ip <STATIC_IP>
peaceclaude browser-pac on && peaceclaude doctor --fix
peaceclaude cli
peaceclaude providers list   # 可选：开启 openai / antigravity / cursor 安全域包
peaceclaude integrate status  # 可选：随后执行 peaceclaude integrate all 接入 Orca / T3 Code`,
        steps: [
          { num: 'STEP 01', title: '一条命令直装 Universal 套件', desc: '直接复制下方 <code>curl ... | bash</code> 运行（或挂载 DMG），自动部署 <code>peaceclaude</code> CLI（兼容别名 <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code>）与 LaunchAgent 自启守护。' },
          { num: 'STEP 02', title: '绑定静态 IP 并绕过企业 VPN', desc: '填入你的静态住宅 SOCKS5/HTTP 出口。macOS 自动绑定物理网卡 <code>en0</code>（<code>IP_BOUND_IF</code>）避开企业办公 VPN 抢路。' },
          { num: 'STEP 03', title: '启动全入口护航', desc: '直接运行 <code>peaceclaude cli</code>、隔离 Desktop（内置智能 PAC），在工作台多选 Arc/Chrome 加载定向 MV3 扩展，或运行 <code>peaceclaude integrate all</code> 一键接入 Orca / T3 Code。' },
          { num: 'STEP 04', title: '连接 PeaceSwitch 手机端', desc: '打开工作台「远程配对」签发 120 秒一次性二维码，用 iPhone PeaceSwitch 扫码接入。' },
        ],
      },
      windows: {
        cmdLabel: 'Windows PowerShell 一键复制部署命令',
        cmd: `Invoke-WebRequest -Uri "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-windows-amd64.zip" -OutFile "$env:TEMP\\peacegate.zip"
Expand-Archive "$env:TEMP\\peacegate.zip" -DestinationPath "$HOME\\peacegate" -Force
$env:Path += ";$HOME\\peacegate\\peacegate-v0.3.0-windows-amd64"
peacegate.exe service install
peacegate.exe config set-upstream --mode direct-socks5 --addr <HOST>:<PORT> --expected-ip <STATIC_IP>
peacegate.exe status --check`,
        steps: [
          { num: 'STEP 01', title: '拉取并解压 Windows 发行包', desc: '自动下载 <code>PeaceGate-v0.3.0-windows-amd64.zip</code> 到临时目录并解压至 <code>$HOME\\peacegate</code>，随即加入当前会话 PATH。' },
          { num: 'STEP 02', title: '免管理员权限开机自启动', desc: '运行 <code>peacegate.exe service install</code> 自动写入当前用户注册表 <code>HKCU\\...\\Run</code> 静默自启项。' },
          { num: 'STEP 03', title: '自动切换域内系统 PAC', desc: '开启 PAC 护航后自动写入 Windows <code>Internet Settings\\AutoConfigURL</code>，严格只接管 Claude 及已启用 AI 域包域名（不含 <code>accounts.google.com</code> 等登录页）。' },
          { num: 'STEP 04', title: '门禁复检并启动 CLI / 桌面端', desc: '运行 <code>peacegate.exe status --check</code> 确认显示 <code>OPEN</code> 后，打开隔离版 CLI 或浏览器工作台。' },
        ],
      },
      ubuntu: {
        cmdLabel: 'Ubuntu / Debian 一键复制安装命令',
        cmd: `curl -fSL "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-ubuntu-$(dpkg --print-architecture).deb" -o /tmp/peacegate.deb
sudo apt-get install -y /tmp/peacegate.deb && rm -f /tmp/peacegate.deb
peaceclaude service install
peaceclaude config set-upstream --mode direct-socks5 \\
  --addr <HOST>:<PORT> --user <USER> --pass <PASS> --expected-ip <STATIC_IP>
peaceclaude cli --profile work`,
        steps: [
          { num: 'STEP 01', title: '自动识别架构并安装 .deb', desc: '通过 <code>dpkg --print-architecture</code> 自动拉取 <code>amd64</code> / <code>arm64</code> 安装包并部署至 <code>/usr/bin/peaceclaude</code>（别名 <code>peacegate</code>）。' },
          { num: 'STEP 02', title: '注册 systemd --user 常驻服务', desc: '执行 <code>peaceclaude service install</code> 自动配置并启动 <code>~/.config/systemd/user/peaceclaude.service</code>。' },
          { num: 'STEP 03', title: 'GNOME PAC 与 Chrome 扩展协同', desc: '通过 <code>gsettings</code> 自动下发系统 PAC 地址，并结合 Chrome/Brave 开发者扩展完成域内指纹护盾。' },
          { num: 'STEP 04', title: '浏览器打开本地控制台', desc: '访问 <code>http://127.0.0.1:18899</code> 查看 11 项体检分数并向 PeaceSwitch iPhone 端配对。' },
        ],
      },
      ios: {
        cmdLabel: '电脑端配对准备（供 iPhone PeaceSwitch 扫码）',
        cmd: `# 开启局域网 / Tailscale 手机伴侣监听
peaceclaude remote enable --mode lan
# 随后在电脑浏览器控制台进入「远程配对」生成 120 秒二维码`,
        steps: [
          { num: 'STEP 01', title: '支持零服务端互动演示', desc: '安装并打开 <strong>PeaceSwitch</strong>（可在 <code>ios/PeaceSwitch</code> 用 Xcode 直接真机构建），点「进入互动演示模式」即刻体验全部控制逻辑。' },
          { num: 'STEP 02', title: 'PC 控制台生成 120 秒二维码', desc: '确认电脑和 iPhone 位于同一局域网 Wi-Fi 或已连通 Tailscale，在桌面工作台生成一次性配对二维码。' },
          { num: 'STEP 03', title: '扫码安全入库 iOS Keychain', desc: '用 PeaceSwitch 点击「立即扫码配对」，一次性验证码换取可随时撤回的 SHA-256 令牌并加密存入 Keychain。' },
          { num: 'STEP 04', title: '掌上监控、切号与一键熔断', desc: '随时查看 Pro/Max 5h 与 Weekly 余量进度、唤醒电脑端账号，或在离桌时触发紧急 Fail-Closed 熔断。' },
        ],
      },
    },
  };

  const MAI_CMD = {
    en: `# Enable provider packs (claude is always on)
peaceclaude providers list
peaceclaude providers enable openai
peaceclaude providers enable antigravity
peaceclaude providers enable cursor

# Wire Orca, T3 Code and the claude CLI in one go
peaceclaude integrate status
peaceclaude integrate all --providers claude,antigravity,cursor,codex

# After switching profiles / to undo
peaceclaude integrate sync
peaceclaude integrate rollback all`,
    zh: `# 开启 AI 安全域包（claude 必选）
peaceclaude providers list
peaceclaude providers enable openai
peaceclaude providers enable antigravity
peaceclaude providers enable cursor

# 一键接入 Orca、T3 Code 与全机 claude 命令
peaceclaude integrate status
peaceclaude integrate all --providers claude,antigravity,cursor,codex

# 切号后同步 / 随时回滚
peaceclaude integrate sync
peaceclaude integrate rollback all`,
  };

  let curLang = 'en';
  let switchSafe = true;
  let guidePlatform = 'macos';
  let installMode = 'macos';
  let iosLocked = false;
  let iosActiveAccount = 'alpha';
  let iosActiveTab = 'cockpit';
  let curShotTab = document.querySelector('.sc-tab.active');

  const INSTALL_SNIPPETS = {
    en: {
      macos: `# macOS Universal (Apple Silicon + Intel) — Run directly
curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
peaceclaude status --check`,
      windows: `# Windows 10 / 11 (amd64) PowerShell — Run directly
Invoke-WebRequest -Uri "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-windows-amd64.zip" -OutFile "$env:TEMP\\peacegate.zip"
Expand-Archive "$env:TEMP\\peacegate.zip" -DestinationPath "$HOME\\peacegate" -Force
$env:Path += ";$HOME\\peacegate\\peacegate-v0.3.0-windows-amd64"
peacegate.exe service install && peacegate.exe status --check`,
      ubuntu: `# Ubuntu / Debian (auto amd64 / arm64) — Run directly
curl -fSL "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-ubuntu-$(dpkg --print-architecture).deb" -o /tmp/peacegate.deb
sudo apt-get install -y /tmp/peacegate.deb && rm -f /tmp/peacegate.deb
peaceclaude service install && peaceclaude status --check`,
      ios: `# iOS Companion App (PeaceSwitch · Pure SwiftUI)
git clone https://github.com/ai-tricky-monkey/PeaceClaude.git
cd PeaceClaude/ios/PeaceSwitch
xcodegen generate && open PeaceSwitch.xcodeproj`,
    },
    zh: {
      macos: `# macOS 通用版（Apple Silicon + Intel）— 复制即装
curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
peaceclaude status --check`,
      windows: `# Windows 10 / 11 (amd64) PowerShell — 复制即装
Invoke-WebRequest -Uri "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-windows-amd64.zip" -OutFile "$env:TEMP\\peacegate.zip"
Expand-Archive "$env:TEMP\\peacegate.zip" -DestinationPath "$HOME\\peacegate" -Force
$env:Path += ";$HOME\\peacegate\\peacegate-v0.3.0-windows-amd64"
peacegate.exe service install && peacegate.exe status --check`,
      ubuntu: `# Ubuntu / Debian（自动识别 amd64 / arm64）— 复制即装
curl -fSL "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-ubuntu-$(dpkg --print-architecture).deb" -o /tmp/peacegate.deb
sudo apt-get install -y /tmp/peacegate.deb && rm -f /tmp/peacegate.deb
peaceclaude service install && peaceclaude status --check`,
      ios: `# iOS 伴侣应用（PeaceSwitch · Pure SwiftUI 原生）
git clone https://github.com/ai-tricky-monkey/PeaceClaude.git
cd PeaceClaude/ios/PeaceSwitch
xcodegen generate && open PeaceSwitch.xcodeproj`,
    },
  };

  function currentInstallSnippet() {
    const table = INSTALL_SNIPPETS[curLang] || INSTALL_SNIPPETS.en;
    return table[installMode] || table.macos || '';
  }

  const RELEASE_DOWNLOADS = {
    macos: {
      url: 'https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-macos-universal.dmg',
      title: 'PeaceGate-v0.3.0-macos-universal.dmg',
      en: 'Download .dmg',
      zh: '下载 macOS (.dmg)',
    },
    windows: {
      url: 'https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-windows-amd64.zip',
      title: 'PeaceGate-v0.3.0-windows-amd64.zip',
      en: 'Download .zip',
      zh: '下载 Windows (.zip)',
    },
    ubuntu: {
      url: 'https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.3.0/PeaceGate-v0.3.0-ubuntu-amd64.deb',
      title: 'PeaceGate-v0.3.0-ubuntu-amd64.deb',
      en: 'Download .deb',
      zh: '下载 Ubuntu (.deb)',
    },
    ios: {
      url: 'https://github.com/ai-tricky-monkey/PeaceClaude/blob/main/ios/APP_STORE_GUIDE.md',
      title: 'PeaceSwitch iOS Build & App Store Guide',
      en: 'iOS Guide',
      zh: 'iOS 指南',
    },
  };

  function renderInstallAction() {
    const codeEl = $('install-code');
    if (codeEl) codeEl.innerHTML = '<code>' + escapeHTML(currentInstallSnippet()) + '</code>';
    const dl = $('btn-download-mac');
    if (!dl) return;
    const item = RELEASE_DOWNLOADS[installMode] || RELEASE_DOWNLOADS.macos;
    dl.href = item.url;
    dl.title = item.title;
    dl.textContent = curLang === 'zh' ? item.zh : item.en;
    if (installMode === 'ios') {
      dl.setAttribute('target', '_blank');
      dl.setAttribute('rel', 'noopener');
      dl.removeAttribute('download');
    } else {
      dl.removeAttribute('target');
      dl.removeAttribute('rel');
      dl.setAttribute('download', item.title);
    }
  }

  function escapeHTML(str) {
    return String(str).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  }

  function renderTelemetryDeck() {
    const deck = $('telemetry-deck');
    if (!deck) return;
    deck.dataset.state = switchSafe ? 'safe' : 'risk';
    const btn = $('peace-switch-btn');
    if (btn) btn.setAttribute('aria-checked', String(switchSafe));

    if (curLang === 'zh') {
      $('switch-state-text').textContent = switchSafe ? '护航开启' : '裸奔暴露';
      $('deck-verdict-badge').textContent = switchSafe ? 'OPEN · FAIL-CLOSED' : 'ALERT · 暴露直连风险';
      $('deck-verdict-headline').textContent = switchSafe ? '静态美国出口已锁 · 零泄漏' : '检测到中国区指纹 + Split-IP 偏差';
      $('deck-risk-score').textContent = switchSafe ? '2 / 100' : '78 / 100';
      $('dv-egress').textContent = switchSafe ? '203.0.113.42 · 美国夏延 (全链路同 IP)' : '代理闪断回退 / Split-IP 双出口';
      $('dv-tz').textContent = switchSafe ? 'America/Denver (UTC-7)' : 'Asia/Shanghai (UTC+8 · 高权重命中)';
      $('dv-locale').textContent = switchSafe ? 'en-US · Canvas 中文字体护盾已启' : 'zh-CN · 暴露简体中文字体列表';
      $('dv-kernel').textContent = switchSafe ? '503 硬拦截 + 防直连护盾激活' : '无 Fail-Closed · IPv6/UDP 可直连';
      $('sc-cli-note').textContent = switchSafe ? 'TZ 对齐 + 剥离宿主变量' : '沿用 Asia/Shanghai';
      $('sc-desktop-note').textContent = switchSafe ? '智能 PAC + 禁 QUIC' : '暴露系统 locale / UDP';
      $('sc-browser-note').textContent = switchSafe ? 'PAC + 定向 MV3 扩展' : '漏出国区时区与语言';
    } else {
      $('switch-state-text').textContent = switchSafe ? 'GUARDED' : 'EXPOSED';
      $('deck-verdict-badge').textContent = switchSafe ? 'OPEN · FAIL-CLOSED' : 'ALERT · LEAK RISK';
      $('deck-verdict-headline').textContent = switchSafe ? 'Static US IP Verified · Zero Host Leaks' : 'China Fingerprint + Split-IP Drift';
      $('deck-risk-score').textContent = switchSafe ? '2 / 100' : '78 / 100';
      $('dv-egress').textContent = switchSafe ? '203.0.113.42 · Cheyenne, US (Single-IP)' : 'Direct Fallback / Split-IP Egress';
      $('dv-tz').textContent = switchSafe ? 'America/Denver (UTC-7)' : 'Asia/Shanghai (UTC+8 · Flagged)';
      $('dv-locale').textContent = switchSafe ? 'en-US · Canvas CJK Scrubber ON' : 'zh-CN · Chinese Font List Exposed';
      $('dv-kernel').textContent = switchSafe ? 'HTTP 503 Guard + Kernel Anchor Armed' : 'No Fail-Closed · Raw IPv6/UDP Open';
      $('sc-cli-note').textContent = switchSafe ? 'TZ + Env Stripped' : 'Host TZ Exposed';
      $('sc-desktop-note').textContent = switchSafe ? 'Smart PAC & QUIC Off' : 'Host Locale / QUIC';
      $('sc-browser-note').textContent = switchSafe ? 'PAC + MV3 Shield' : 'Direct / Fingerprint Leak';
    }
  }

  function renderGuide() {
    const grid = $('guide-steps-grid');
    if (!grid) return;
    const data = (GUIDE_DATA[curLang] && GUIDE_DATA[curLang][guidePlatform]) || GUIDE_DATA.en.macos;
    grid.innerHTML = data.steps.map((s) => `
      <article class="guide-step-card">
        <span class="step-num">${escapeHTML(s.num)}</span>
        <h3>${escapeHTML(s.title)}</h3>
        <p>${s.desc}</p>
      </article>
    `).join('');
    if ($('guide-cmd-label')) $('guide-cmd-label').textContent = data.cmdLabel;
    if ($('guide-cmd-code')) $('guide-cmd-code').innerHTML = '<code>' + escapeHTML(data.cmd) + '</code>';
  }

  function renderMultiAi() {
    const code = $('mai-cmd-code');
    if (code) code.innerHTML = '<code>' + escapeHTML(MAI_CMD[curLang] || MAI_CMD.en) + '</code>';
    if ($('mai-cmd-label')) $('mai-cmd-label').textContent = I18N[curLang].mai_cmd_label;
  }

  function renderIOSMockup() {
    const chassis = $('ios-mockup');
    if (!chassis) return;
    chassis.dataset.locked = String(iosLocked);
    const pill = $('ios-gate-pill');
    const meta = $('ios-egress-meta');
    const lockBtn = $('btn-ios-lock');
    const pacVal = $('ios-sec-pac-val');
    const pfVal = $('ios-sec-pf-val');
    const dnsVal = $('ios-sec-dns-val');
    const gateVal = $('ios-sec-gate-val');
    const secScore = $('ios-sec-score');

    if (curLang === 'zh') {
      if (pill) pill.textContent = iosLocked ? '已熔断' : '已放行';
      if (meta) meta.textContent = iosLocked ? 'Fail-Closed 硬截断 · 等待解锁' : 'Cheyenne, US · en0 物理直连 · 84 ms';
      if (lockBtn) lockBtn.textContent = iosLocked ? '恢复静默放行' : '触发紧急熔断';
      if (pacVal) pacVal.textContent = 'PAC 智能分流';
      if (pfVal) pfVal.textContent = '已启用 (pf)';
      if (dnsVal) dnsVal.textContent = '已锁定';
      if (gateVal) gateVal.textContent = iosLocked ? '已熔断 (503)' : '已放行';
    } else {
      if (pill) pill.textContent = iosLocked ? 'LOCKED' : 'OPEN';
      if (meta) meta.textContent = iosLocked ? 'Fail-Closed Armed · Traffic Halted' : 'Cheyenne, US · en0 Bypass · 84 ms';
      if (lockBtn) lockBtn.textContent = iosLocked ? 'Unlock Egress Gate' : 'Trigger Emergency Lock';
      if (pacVal) pacVal.textContent = 'PAC DIRECT';
      if (pfVal) pfVal.textContent = 'ARMED';
      if (dnsVal) dnsVal.textContent = 'LOCKED';
      if (gateVal) gateVal.textContent = iosLocked ? 'LOCKED (503)' : 'OPEN';
    }
    if (secScore) secScore.textContent = '100';

    document.querySelectorAll('.ios-acc-row').forEach((row) => {
      const isAct = row.dataset.iosAcc === iosActiveAccount;
      row.classList.toggle('active', isAct);
      const tag = row.querySelector('.ios-active-tag');
      if (tag) {
        tag.classList.toggle('muted', !isAct);
        tag.textContent = curLang === 'zh'
          ? (isAct ? '当前使用' : '待命')
          : (isAct ? 'ACTIVE' : 'STANDBY');
      }
    });

    const viewMap = {
      cockpit: $('ios-view-cockpit'),
      accounts: $('ios-view-accounts'),
      security: $('ios-view-security'),
    };
    Object.entries(viewMap).forEach(([key, el]) => {
      if (el) el.classList.toggle('hidden', key !== iosActiveTab);
    });
    document.querySelectorAll('.ios-tab-btn').forEach((btn) => {
      const active = btn.dataset.iosTab === iosActiveTab;
      btn.classList.toggle('active', active);
      btn.setAttribute('aria-selected', String(active));
    });
  }

  function updateShowcaseMeta(btn) {
    if (!btn) return;
    const caption = curLang === 'zh' ? btn.dataset.captionZh : btn.dataset.captionEn;
    const winTitle = curLang === 'zh' ? btn.dataset.titleZh : btn.dataset.titleEn;
    if ($('showcase-caption') && caption) $('showcase-caption').textContent = caption;
    if ($('showcase-win-title') && winTitle) $('showcase-win-title').textContent = winTitle;
  }

  function selectShowcaseTab(btn) {
    if (!btn) return;
    document.querySelectorAll('.sc-tab').forEach((b) => {
      b.classList.remove('active');
      b.setAttribute('aria-selected', 'false');
    });
    btn.classList.add('active');
    btn.setAttribute('aria-selected', 'true');
    curShotTab = btn;
    updateShowcaseMeta(btn);

    const img = $('showcase-img');
    const shot = btn.dataset.shot;
    if (!img || !shot) return;
    const nextSrc = 'assets/' + shot;
    if (!img.getAttribute('src')?.endsWith(shot)) {
      img.classList.add('is-loading');
      img.onload = () => img.classList.remove('is-loading');
      img.onerror = () => img.classList.remove('is-loading');
      img.src = nextSrc;
      img.alt = btn.textContent?.trim() || 'PeaceClaude Workbench Screenshot';
      if (img.complete) img.classList.remove('is-loading');
    }
    announce(btn.textContent?.trim() || '');
  }

  function applyLang(lang) {
    curLang = lang === 'zh' ? 'zh' : 'en';
    document.documentElement.lang = curLang === 'zh' ? 'zh-CN' : 'en';
    const dict = I18N[curLang];
    document.querySelectorAll('[data-i18n]').forEach((el) => {
      const k = el.dataset.i18n;
      if (dict[k]) el.innerHTML = dict[k];
    });
    if ($('lang-label')) $('lang-label').textContent = curLang === 'zh' ? 'EN' : '中文';
    if (curShotTab) updateShowcaseMeta(curShotTab);
    renderTelemetryDeck();
    renderGuide();
    renderMultiAi();
    renderIOSMockup();
    renderInstallAction();
    try { localStorage.setItem('peaceclaude_site_lang', curLang); } catch {}
  }

  function applyTheme(theme) {
    const t = theme === 'dark' ? 'dark' : 'light';
    document.documentElement.setAttribute('data-theme', t);
    if ($('theme-icon')) $('theme-icon').textContent = t === 'dark' ? '☀' : '◐';
    const metaTheme = document.querySelector('meta[name="theme-color"]');
    if (metaTheme) metaTheme.setAttribute('content', t === 'dark' ? '#0F1317' : '#FAF7F2');
    try { localStorage.setItem('peaceclaude_site_theme', t); } catch {}
  }

  function announce(msg) {
    const live = $('a11y-live');
    if (live && msg) live.textContent = msg;
  }

  $('peace-switch-btn')?.addEventListener('click', () => {
    switchSafe = !switchSafe;
    // Sync interactive iPhone mockup when switching Hero telemetry unless explicitly overridden later
    iosLocked = !switchSafe;
    renderTelemetryDeck();
    renderIOSMockup();
    announce(switchSafe ? (curLang === 'zh' ? '已切换至护航开启' : 'Peace Switch set to Guarded') : (curLang === 'zh' ? '已切换至暴露风险对比' : 'Peace Switch set to Exposed'));
  });

  $('guide-tabs')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('.guide-tab');
    if (!btn) return;
    document.querySelectorAll('.guide-tab').forEach((b) => {
      b.classList.remove('active');
      b.setAttribute('aria-selected', 'false');
    });
    btn.classList.add('active');
    btn.setAttribute('aria-selected', 'true');
    guidePlatform = btn.dataset.platform || 'macos';
    renderGuide();
  });

  $('btn-ios-lock')?.addEventListener('click', () => {
    iosLocked = !iosLocked;
    renderIOSMockup();
  });

  document.querySelectorAll('.ios-acc-row').forEach((row) => {
    row.addEventListener('click', () => {
      iosActiveAccount = row.dataset.iosAcc || 'alpha';
      renderIOSMockup();
    });
  });

  document.querySelectorAll('.ios-tab-btn').forEach((btn) => {
    btn.addEventListener('click', () => {
      iosActiveTab = btn.dataset.iosTab || 'cockpit';
      renderIOSMockup();
      announce(btn.textContent?.trim() || '');
    });
  });

  $('btn-lang-toggle')?.addEventListener('click', () => {
    applyLang(curLang === 'en' ? 'zh' : 'en');
  });

  $('btn-theme-toggle')?.addEventListener('click', () => {
    const cur = document.documentElement.getAttribute('data-theme') || 'light';
    applyTheme(cur === 'light' ? 'dark' : 'light');
  });

  const showcaseTabs = Array.from(document.querySelectorAll('.sc-tab'));
  showcaseTabs.forEach((btn, idx) => {
    btn.addEventListener('click', () => selectShowcaseTab(btn));
    btn.addEventListener('keydown', (ev) => {
      if (ev.key !== 'ArrowRight' && ev.key !== 'ArrowLeft') return;
      ev.preventDefault();
      const nextIdx = (idx + (ev.key === 'ArrowRight' ? 1 : -1) + showcaseTabs.length) % showcaseTabs.length;
      const target = showcaseTabs[nextIdx];
      target.focus();
      selectShowcaseTab(target);
    });
  });

  $('install-tabs')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('.ins-tab');
    if (!btn) return;
    document.querySelectorAll('.ins-tab').forEach((b) => {
      b.classList.remove('active');
      b.setAttribute('aria-selected', 'false');
    });
    btn.classList.add('active');
    btn.setAttribute('aria-selected', 'true');
    installMode = btn.dataset.mode || 'macos';
    renderInstallAction();
  });

  $('btn-hero-copy')?.addEventListener('click', async () => {
    const cmd = ($('hero-copy-cmd')?.textContent || 'curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash').trim();
    try { await navigator.clipboard.writeText(cmd); } catch {}
    announce(curLang === 'zh' ? '安装命令已复制到剪贴板' : 'Install command copied to clipboard');
    const tag = $('hero-copy-tag');
    if (tag) {
      tag.textContent = curLang === 'zh' ? '已复制' : 'Copied!';
      setTimeout(() => { tag.textContent = I18N[curLang].copy_label; }, 1600);
    }
  });

  $('btn-copy-guide')?.addEventListener('click', async () => {
    const data = (GUIDE_DATA[curLang] && GUIDE_DATA[curLang][guidePlatform]) || GUIDE_DATA.en.macos;
    try { await navigator.clipboard.writeText(data.cmd); } catch {}
    announce(curLang === 'zh' ? '平台教程命令已复制到剪贴板' : 'Platform quickstart steps copied');
    const btn = $('btn-copy-guide');
    if (btn) {
      btn.textContent = curLang === 'zh' ? '已复制!' : 'Copied!';
      setTimeout(() => { btn.textContent = I18N[curLang].ins_copy; }, 1600);
    }
  });

  $('btn-copy-mai')?.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText(MAI_CMD[curLang] || MAI_CMD.en); } catch {}
    announce(curLang === 'zh' ? '多 AI 接入命令已复制到剪贴板' : 'Multi-AI integration commands copied');
    const btn = $('btn-copy-mai');
    if (btn) {
      btn.textContent = curLang === 'zh' ? '已复制!' : 'Copied!';
      setTimeout(() => { btn.textContent = I18N[curLang].ins_copy; }, 1600);
    }
  });

  $('btn-copy-install')?.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText(currentInstallSnippet()); } catch {}
    announce(curLang === 'zh' ? '安装步骤已复制到剪贴板' : 'Release install steps copied');
    const btn = $('btn-copy-install');
    if (btn) {
      btn.textContent = curLang === 'zh' ? '已复制!' : 'Copied!';
      setTimeout(() => { btn.textContent = I18N[curLang].ins_copy; }, 1600);
    }
  });

  // Preload all showcase screenshots in the background for instant tab switching
  function preloadShowcaseImages() {
    showcaseTabs.forEach((btn) => {
      const shot = btn.dataset.shot;
      if (!shot) return;
      const pre = new Image();
      pre.src = 'assets/' + shot;
    });
  }

  // Boot
  let savedTheme = 'light';
  let savedLang = 'en';
  try {
    savedTheme = localStorage.getItem('peaceclaude_site_theme') || 'light';
    savedLang = localStorage.getItem('peaceclaude_site_lang') || 'en';
  } catch {}
  applyTheme(savedTheme);
  applyLang(savedLang);
  preloadShowcaseImages();
})();
