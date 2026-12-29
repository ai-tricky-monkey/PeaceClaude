(() => {
  const $ = (id) => document.getElementById(id);

  const I18N = {
    en: {
      skip_link: 'Skip to main content',
      nav_ios: 'iOS Chat',
      nav_arch: 'Risk Check',
      nav_inspect: 'Inspect',
      nav_multiai: 'Multi-AI',
      nav_guide: 'Quickstart',
      nav_faq: 'FAQ',
      nav_download: 'Download',
      cta_download_short: 'Download',
      hero_pill_tag: 'New · v0.5.0',
      hero_pill_text: 'One-Stop AI Setup Center (Claude / GPT / Antigravity / Cursor) & Smart Browser Router →',
      hero_title: 'Started for Claude.<br/>One gate for every AI.',
      hero_lead: 'Run Claude Desktop, Claude Code CLI, GPT·Codex, Antigravity, Cursor, Gemini, Orca, and T3 Code at native speed (~18 MB RAM, 0 VMs) behind one Fail-Closed static IP — and steer live Claude sessions right from your iPhone.',
      hero_dl_btn: 'Download for macOS',
      hero_github_btn: 'View on GitHub',
      hero_platform_sub: 'macOS Universal (Apple Silicon &amp; Intel) · Windows 10/11 · Ubuntu .deb · <a href="#mobile-pocket">PeaceClaude iOS</a>',
      hero_stage_title: 'PeaceClaude macOS Workbench + PeaceClaude iOS Direct Chat · Sanitized Live Capture',
      copy_label: 'Copy',
      metric_ram: 'Zero-VM Daemon',
      metric_boot: 'Cold Start',
      metric_risk: 'Browser Risk Score',
      metric_scope: 'Packs, Workbenches &amp; Chat',

      ios_kicker: 'PEACECLAUDE FOR IPHONE · SWIFTUI',
      ios_title: 'Keep your Claude sessions moving from your phone.',
      ios_desc: 'Pair over LAN or Tailscale with zero cloud relays. Browse isolated Mac Claude sessions, launch new tasks with model/effort/permission control, tunnel iPhone AI traffic via your static residential IP, and enforce Face ID out-of-band locks.',
      pk_chat_t: 'Direct Claude Chat &amp; Streaming',
      pk_chat_tag: 'NEW · SSE',
      pk_chat_d: 'Search Mac <code>CLAUDE_CONFIG_DIR</code> transcripts, pick Opus/Sonnet/Haiku, Low–Max effort, and Plan–Bypass permissions, watch SSE streams with Stop, and render Markdown tables, code blocks, Thinking/Tool cards &amp; authed PNG/video.',
      pk_sess_t: 'Repo Picker &amp; Workspace Sandbox',
      pk_sess_tag: 'WORKSPACE',
      pk_sess_d: 'Filter transcripts by repository, start a task in any aggregated workstation repo, the built-in <code>mobile-chat</code> sandbox, or a custom directory path — invoking official <code>claude -p</code> strictly behind Gate (503) &amp; Profile Fence (423).',
      pk_shd_t: 'On-Demand Mobile Static Shield (P0)',
      pk_shd_tag: 'TUNNEL',
      pk_shd_d: 'Native <code>NEPacketTunnelProvider</code> routes only enabled AI domains via your Mac\'s static IP with SOCKS5 <code>ATYP=0x03</code> remote DNS and Fail-Closed drop — while WeChat, Lark, and everyday apps stay direct.',
      pk_grd_t: 'Split-IP Fence &amp; Face ID Guard (P1)',
      pk_grd_tag: 'OOB GUARD',
      pk_grd_d: 'Detects the same account active across multiple workstations, fences conflicts in one tap (<code>FENCED</code>), and enforces biometric Face ID approval before unlocking egress or disabling browser PAC.',
      ios_mode_real: 'Real iOS Captures',
      ios_mode_sim: 'Interactive Cockpit',
      ios_real_cap_default: 'Sanitized iPhone 18 Pro capture · Markdown tables, code blocks, images, and model/effort/permission selectors.',
      ios_mock_title: 'PeaceClaude Cockpit',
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

      lab_kicker: 'WHY ACCOUNTS GET RESTRICTED',
      lab_title: 'See what triggers risk signals in real time.',
      lab_desc: 'Bare system proxies silently fall back on micro-drops and expose Asia/Shanghai, zh-CN, Chinese font tables, and UDP QUIC sockets alongside a US IP. Toggle the telemetry switch on the right to compare a naked host against PeaceClaude\'s Zero-VM isolation.',
      lab_p1: '<strong>No direct fallback:</strong> IP drift returns hard <code>HTTP 503</code>, severs active streams, and drops raw Anthropic packets via kernel <code>pfctl</code> anchors.',
      lab_p2: '<strong>Egress-synced identity:</strong> Every CLI, Desktop, and browser AI tab automatically inherits the static exit city\'s timezone, locale, and Canvas CJK shield.',
      lab_p3: '<strong>Verified locally:</strong> Native host browser with Chinese macOS achieves <code>2 / 100 LOW RISK</code> on <code>fuck-claude.app</code> while keeping Feishu/intranet untouched.',
      deck_title: 'PeaceClaude Telemetry',
      deck_sub: 'Toggle to compare naked host vs PeaceClaude posture',
      deck_score_label: 'Risk Score',
      dk_egress: 'Egress Route',
      dk_tz: 'Runtime Timezone',
      dk_locale: 'Locale &amp; Fonts',
      dk_kernel: 'Kernel / Drop Safety',

      ins_grid_kicker: 'END-TO-END ISOLATION SUITE',
      ins_grid_title: 'Fifteen engineered capabilities. Click any to inspect.',
      ins_grid_desc: 'Zero external frontend dependencies. Click any card below to inspect real sanitized captures and runnable commands across guided onboarding, exposure radar, smart browser routing, workbenches, and PeaceClaude iOS.',
      click_inspect: 'Click to inspect →',

      mai_kicker: 'MULTI-AI PROVIDER PACKS · WORKBENCH INTEGRATION',
      mai_title: 'One gate for every AI workbench.',
      mai_desc: 'Turn on only the AI services you actually use, wire Orca, T3 Code, and local CLIs in one command with automatic backups and rollback, and keep local CLI tools updated without breaking wrappers.',
      mai_c_orca: 'One-click integrate',
      mai_c_t3: 'One-click integrate',
      mai_c_claude: 'Required · CLI &amp; Desktop',
      mai_c_openai: 'Pack: openai',
      mai_c_antigravity: 'Pack: antigravity',
      mai_c_cursor: 'Packs: cursor / gemini',
      mai_p1: '<strong>Provider Packs.</strong> <code>peaceclaude providers enable &lt;id&gt;</code> hot-applies to the PAC, gateway policy and native-browser shield together. Login pages such as <code>accounts.google.com</code> stay on your local direct path; only pure API hosts use the static IP.',
      mai_p2: '<strong>Backed up, verified, reversible.</strong> Every rewrite is saved to <code>~/.peaceclaude/backups/integrations/</code> first and read back after writing. Running apps are only quit gracefully and relaunched — never force-killed. <code>integrate rollback</code> restores the previous state.',
      mai_p3: '<strong>CLI version alerts &amp; wrapper repair.</strong> Detects native/npm/Homebrew <code>claude</code>, <code>codex</code>, and <code>gemini</code> installs, upgrades in-place with spinners, restores PeaceClaude wrappers after native <code>claude update</code>, and never overwrites custom Codex wrappers.',
      mai_cmd_label: 'Enable packs &amp; integrate (Copy &amp; Run)',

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

      guide_kicker: 'INTERACTIVE QUICKSTART PLAYBOOK',
      guide_title: 'Up and guarded across 4 platforms in under 2 minutes.',
      guide_desc: 'Select your platform below for runnable one-line setup commands: install daemon, bind your static residential egress, shield your desktop/CLI/browser, and pair PeaceClaude iOS on iPhone.',

      faq_kicker: 'FREQUENTLY ASKED QUESTIONS',
      faq_title: 'Everything engineers ask before switching.',
      faq_q1: 'Will PeaceClaude slow down Slack, Lark, or normal browsing?',
      faq_a1: 'No. Our PAC file and domain-scoped MV3 Shield match only the hostnames of the AI packs you enable — by default just Claude/Anthropic (<code>claude.ai</code>, <code>claude.com</code>, <code>anthropic.com</code>, <code>claudeusercontent.com</code>, and <code>fuck-claude.app</code>; login pages like <code>accounts.google.com</code> stay direct). Corporate intranets, video calls, and general tabs bypass the proxy directly and retain your native timezone.',
      faq_q2: 'Can I run PeaceClaude alongside a corporate VPN?',
      faq_a2: 'Yes. Unlike TUN-based proxy apps that hijack the global routing table, PeaceClaude uses targeted loopback ports plus macOS <code>IP_BOUND_IF</code> physical interface binding so static upstream probes and protected AI sessions bypass corporate VPN interference cleanly.',
      faq_q3: 'What operating systems and browsers are supported?',
      faq_a3: 'Desktop/CLI runs natively on macOS Universal (<code>arm64</code> + <code>x86_64</code>), Windows 10/11 (<code>amd64</code> + <code>arm64</code>), and Ubuntu/Debian Linux (<code>.deb</code> &amp; <code>tar.gz</code>). Native browser shielding works with Arc, Google Chrome, Brave, and Microsoft Edge.',
      faq_q4: 'How can I test the PeaceClaude iOS app before setting up a server?',
      faq_a4: 'Launch PeaceClaude on iPhone and tap "Launch Interactive Demo Mode" on the pairing screen. You can test direct Claude Chat streaming, profile switching, Mobile Static Shield, Split-IP Fence, and Face ID approvals completely offline with zero server setup.',
      faq_q10: 'How does iOS Direct Claude Chat stay safe without risking account bans?',
      faq_a10: 'PeaceClaude iOS never scrapes <code>claude.ai</code> or stores Anthropic OAuth tokens on your phone. Every prompt travels over your LAN/Tailscale Bearer channel to your Mac daemon, passes both the Fail-Closed Egress Gate (<code>503</code>) and Split-IP Profile Fence (<code>423</code>), and launches your Mac\'s official <code>claude -p</code> CLI inside the isolated <code>CLAUDE_CONFIG_DIR</code> and static IP tunnel.',
      faq_q5: 'Can Claude Desktop open internal corporate SSO and intranet pages cleanly?',
      faq_a5: 'Yes. PeaceClaude defaults to smart desktop PAC mode (<code>desktop_proxy_mode: "pac"</code>), routing Claude, enabled AI packs, and telemetry through your static US node while keeping arbitrary intranet SSO pages, private CDNs, and private IPs <code>DIRECT</code>. You can customize routing rules anytime in the Network &amp; Policy console tab.',
      faq_q6: 'CLI command aliases &amp; v0.3.0 compatibility — how do peaceclaude and peacegate relate?',
      faq_a6: 'The unified brand is <strong>PeaceClaude</strong> (primary CLI command <code>peaceclaude</code>, with full drop-in compatibility aliases <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code>). Data directory <code>~/.peaceclaude/</code>, ports <code>18897</code> / <code>18898</code> / <code>18899</code>, LaunchAgent <code>com.peaceclaude.daemon</code> and PAC URLs <code>/peaceclaude.pac</code> + <code>/peacegate.pac</code> all work identically with zero migration.',
      faq_q7: 'If I enable OpenAI, Antigravity or Cursor packs, do login pages go through the static IP?',
      faq_a7: 'No. Packs are opt-in (<code>peaceclaude providers enable &lt;id&gt;</code>) and hot-apply to the PAC, gateway policy and native-browser shield together. Login pages such as <code>accounts.google.com</code> keep using your local direct path; only pure API hostnames — for example Antigravity OAuth token refresh — go through the static IP. The Claude pack is always on.',
      faq_q8: 'Is one-click Orca / T3 Code integration safe? Will it kill my running app?',
      faq_a8: 'PeaceClaude only rewrites application settings it has backed up first (<code>~/.peaceclaude/backups/integrations/</code>) and reads them back after writing. A running app is quit gracefully and relaunched — never force-killed (use <code>--no-restart</code> to skip the relaunch). <code>peaceclaude integrate rollback &lt;orca|t3code|claude-cli|all&gt;</code> restores the backup at any time.',
      faq_q9: 'Is wiring T3 Code / Orca safe? Could Claude or Antigravity ban my account?',
      faq_a9: 'PeaceClaude performs zero TLS MITM, never patches official binaries, never copies OAuth tokens across profiles, and keeps <code>accounts.google.com</code> direct — Orca and T3 Code simply invoke your authentic local CLI through the static-IP gate. Still, follow three rules: use a clean dedicated static IP, avoid unofficial clients that spoof IDs to scrape free quotas, and sync profiles instead of splitting one account across two IPs.',

      bnd_kicker: 'HONEST ENGINEERING',
      bnd_title: "Transparent about what Zero-VM covers — and doesn't.",
      bnd_1: '<strong>Network &amp; Fingerprint Guarantee:</strong> Fail-Closed static-IP routing, kernel <code>pf</code> IPv4/IPv6/UDP killswitch, isolated profile paths, host env scrubbing (<code>ANTHROPIC_BASE_URL</code>, <code>CI</code>, <code>SSH_CONNECTION</code>, <code>SWE_BENCH_*</code>), Claude Code privacy switches (keys deleted when off, never <code>"0"</code>), exposure auditing (<code>7890</code> / <code>hosts</code> / MITM CA / official <code>Q6L2SF6YDW</code> signature), and domain-scoped timezone/locale/CJK-font alignment.',
      bnd_2: '<strong>Same OS UID Boundary:</strong> Unlike a hardware hypervisor VM, processes run under your user account and share normal workspace file permissions — pair with OS permissions or containers if executing untrusted code.',
      bnd_3: '<strong>Native Checks &amp; Browser Opt-In:</strong> Official <code>device_check_token</code> and Apple App Attest stay untouched (zero <code>app.asar</code> patching). Modern Chromium/Arc blocks silent unsigned extension injection; PeaceClaude generates the auditable MV3 folder locally and guides a 10-second developer-mode load.',
      bnd_4: '<strong>No Compliance Bypass:</strong> PeaceClaude provides Fail-Closed static-IP consistency and fingerprint alignment. It does not bypass any service\'s terms and cannot guarantee an account will never be restricted — follow each provider\'s usage policy.',
      ins_kicker: '4-PLATFORM RELEASES · v0.5.0',
      ins_title: 'Deploy everywhere your AI workflow runs.',
      ins_compat: 'Zero-migration design: <code>~/.peaceclaude/</code>, ports 18897/18898/18899 and LaunchAgent <code>com.peaceclaude.daemon</code> stay unified. Recommended command <code>peaceclaude</code>; aliases <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code> are identical.',
      ins_dl_btn: 'Download',
      ins_copy: 'Copy Steps',
      ins_docs: 'All Releases',
      comm_kicker: 'COMMUNITY & SUPPORT',
      comm_title: 'Join the PeaceClaude community.',
      comm_lead: 'Follow daily ships on X or add Tricky Monkey on WeChat with note <code>PeaceClaude</code> for static-IP tips, ban-risk troubleshooting, and iOS TestFlight updates.',
      comm_item_x: '<strong>Twitter / X:</strong> Follow <a href="https://x.com/dreamflyer2026" target="_blank" rel="noopener">@dreamflyer2026</a> for release notes, anti-ban guides, and daily ships.',
      comm_item_wx: '<strong>WeChat Group:</strong> Scan to add <strong>Tricky Monkey</strong> (note <code>PeaceClaude</code>) to receive a community invite.',
      comm_item_fb: '<strong>Feedback &amp; Ideas:</strong> Missing a provider pack or workflow? <a href="https://github.com/ai-tricky-monkey/PeaceClaude/issues" target="_blank" rel="noopener">Request a new feature</a>.',
      comm_item_star: '<strong>Show Support:</strong> <a href="https://github.com/ai-tricky-monkey/PeaceClaude" target="_blank" rel="noopener">Star the repo on GitHub</a> to follow upcoming macOS &amp; iOS builds.',
      comm_btn_x: 'Follow @dreamflyer2026',
      comm_btn_copy: 'Copy Note: PeaceClaude',
      comm_btn_zoom: 'Enlarge QR',
      comm_qr_caption: 'Tricky Monkey · Note PeaceClaude',
      foot_community: 'WeChat Community',
      foot_note: 'Started for Claude · One Static-IP Gate for Every AI',
    },
    zh: {
      skip_link: '跳到正文内容',
      nav_ios: '手机对话',
      nav_arch: '防封透视',
      nav_inspect: '核心能力',
      nav_multiai: '多 AI 接入',
      nav_guide: '快速上手',
      nav_faq: '常见问答',
      nav_download: '多端下载',
      cta_download_short: '立即下载',
      hero_pill_tag: '新能力 · v0.5.0',
      hero_pill_text: '一站式 AI 下载与配置中心（Claude / GPT / Antigravity / Cursor）· 上手智能浏览器路由 →',
      hero_title: '始于守护 Claude，<br/>一站守护所有 AI。',
      hero_lead: '告别 6 GB 桌面虚拟机：以 ~18 MB 原生 Go Fail-Closed 静态 IP 门禁同时守护 Claude Desktop、Claude Code CLI、GPT·Codex、Antigravity、Cursor、Gemini、Orca 与 T3 Code，浏览器实测 2/100 LOW RISK，并在 iPhone 上直连操控本机 Claude 会话。',
      hero_dl_btn: '下载 macOS 通用版',
      hero_github_btn: '查看 GitHub 源码',
      hero_platform_sub: 'macOS 通用版 (Apple Silicon &amp; Intel) · Windows 10/11 · Ubuntu .deb · <a href="#mobile-pocket">PeaceClaude iOS</a>',
      hero_stage_title: 'PeaceClaude macOS 多账号安心工作台 + PeaceClaude iOS 对话中心 · 脱敏实景',
      copy_label: '复制',
      metric_ram: '零虚拟机常驻内存',
      metric_boot: '桌面冷启动速度',
      metric_risk: '浏览器指纹风险分',
      metric_scope: '五大 AI + 工作台 + iOS',

      ios_kicker: 'PEACECLAUDE 移动伴侣 · 原生 SWIFTUI',
      ios_title: '离开电脑，也能在手机上顺畅推进 Claude 任务。',
      ios_desc: '局域网或 Tailscale 直连工作站，零云端中转：掌上检索并续聊 Mac 隔离档案中的 Claude 会话、自由切换模型/推理深度/权限、开启随身静态 IP 隧道，并用 Face ID 完成多机隔离与敏感操作带外审批。',
      pk_chat_t: 'iOS 直连本机 Claude 对话与 SSE 流式',
      pk_chat_tag: '新上线 · SSE',
      pk_chat_d: '检索 Mac <code>CLAUDE_CONFIG_DIR</code> 历史会话、自选 Opus/Sonnet/Haiku、Low–Max 推理与 Plan–Bypass 权限，实时流式输出可随时停止，原生渲染表格、代码复制、Thinking 折叠与鉴权图片/视频。',
      pk_sess_t: '仓库筛选 · 自选目录发起新任务',
      pk_sess_tag: '工作区联动',
      pk_sess_d: '按 Git 仓库一键过滤会话，直接选历史项目、<code>mobile-chat</code> 随手沙盒或自定义路径发起新对话——经 Mac 门禁（503）与 Split-IP 围栏（423）双校验后调用官方 <code>claude -p</code>。',
      pk_shd_t: '按需开启手机静态 IP 随身护盾 (P0)',
      pk_shd_tag: '原生隧道',
      pk_shd_d: '内置 <code>NEPacketTunnelProvider</code> 仅将 Claude 等 AI 域名经 Mac 静态出口转发（含 SOCKS5 <code>ATYP=0x03</code> 远端 DNS 与断开黑洞 Fail-Closed），微信、飞书及国内 App 毫秒直连。',
      pk_grd_t: '跨机 Split-IP 隔离与 Face ID 审批 (P1)',
      pk_grd_tag: '带外安全守护',
      pk_grd_d: '实时侦测同一账号多电脑同时在线风险并一键隔离冲突主机（<code>FENCED</code>）；电脑端请求解除熔断或关闭浏览器 PAC 时自动挂起并等待手机 Face ID 放行。',
      ios_mode_real: '真机实测截图',
      ios_mode_sim: '可交互控制台',
      ios_real_cap_default: 'iPhone 18 Pro 实测截图 · 原生渲染 Markdown 表格、代码块、图片及底部模型/推理/权限选择器。',
      ios_mock_title: 'PeaceClaude 工作台',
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

      lab_kicker: '为什么裸连容易被风控封号',
      lab_title: '一眼看穿暴露真实身份的风控特征。',
      lab_desc: '普通系统代理或自建节点在网络抖动时极易回退直连，同时暴露 Asia/Shanghai 时区、zh-CN 语言与中文字体表。点击右侧开关，实时对比「裸奔宿主机」与「PeaceClaude 守护态」的指纹与链路指标。',
      lab_p1: '<strong>绝不静默回退：</strong>静态 IP 异常秒返 <code>HTTP 503</code> 并强拆活跃长连接，配合 macOS 内核 <code>pfctl</code> 锚点丢弃直连泄漏包。',
      lab_p2: '<strong>环境信号同源对齐：</strong>CLI、Desktop 与浏览器目标域名均实时对齐静态节点城市时区、语言与 Canvas 中文字体护盾。',
      lab_p3: '<strong>实测风险 2/100：</strong>中文系统下直接打开原生 Chrome / Arc 测试 <code>fuck-claude.app</code> 获评 <code>2 / 100 LOW RISK</code>，日常工作零打扰。',
      deck_title: 'PeaceClaude 链路透视舱',
      deck_sub: '点击开关实时对比「裸奔状态」与「PeaceClaude 守护态」',
      deck_score_label: '风险评估',
      dk_egress: '出口路由',
      dk_tz: '运行时区',
      dk_locale: '语言与字体',
      dk_kernel: '内核熔断防线',

      ins_grid_kicker: '全链路 15 项核心能力矩阵',
      ins_grid_title: '每一个细节都可点开实景核验。',
      ins_grid_desc: '纯原厂零构建依赖控制台与 SwiftUI 客户端。点击下方任意功能卡片，查看高清脱敏实景截图与可复制的终端命令（含 v0.4.0 引导总览、暴露面雷达与智能路由）。',
      click_inspect: '点击预览大图 →',

      mai_kicker: '多 AI 安全域包 · 工作台一键接入',
      mai_title: '不止 Claude，一道门禁接入所有 AI 工作台。',
      mai_desc: '按需开启正在使用的 AI 服务，一行命令无损接入 Orca、T3 Code 与全机 CLI，写前自动备份随时可回滚；并自动跟踪升级本地 CLI 工具。',
      mai_c_orca: '一键接入',
      mai_c_t3: '一键接入',
      mai_c_claude: '必选域包 · CLI 与 Desktop',
      mai_c_openai: '域包：openai',
      mai_c_antigravity: '域包：antigravity',
      mai_c_cursor: '域包：cursor / gemini',
      mai_p1: '<strong>多 AI 安全域包：</strong><code>peaceclaude providers enable &lt;id&gt;</code> 开启后，PAC、网关策略与浏览器扩展同时热生效；<code>accounts.google.com</code> 等登录页保持本机直连。',
      mai_p2: '<strong>先备份、写后校验、随时回滚：</strong>每次改写前备份至 <code>~/.peaceclaude/backups/integrations/</code> 并读回验证；运行中应用只做优雅重启，绝不强杀。',
      mai_p3: '<strong>CLI 新版监测与无损升级：</strong>自动发现本机 <code>claude</code>、<code>codex</code>、<code>gemini</code> 更新，升级期间带加载防抖动画，并在升级 Claude 后自动恢复静态 IP 包装器。',
      mai_cmd_label: '开启域包并一键接入（复制即用）',

      cmp_kicker: '零虚拟机系统工程',
      cmp_title: '18 MB 原生进程，取代 6 GB 桌面虚拟机。',
      cmp_desc: '无需虚拟硬件与笨重的 Linux 镜像，直接在宿主机用户态与内核防火墙边界完成确定性 Fail-Closed 熔断及域名指纹对齐，始终静音、省电且毫秒级启动。',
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

      guide_kicker: '交互式四端上手指南',
      guide_title: '选择您的设备，2 分钟跑通静态 IP 隔离闭环。',
      guide_desc: '点击下方任意系统标签，复制完整可运行命令即可部署静态网关、绑定出口节点、防护浏览器与扫码配对 PeaceClaude iOS。',

      faq_kicker: '常见问题与架构答疑',
      faq_title: '切换到 PeaceClaude 前，工程师最关心的几个问题。',
      faq_q1: '开启后会不会导致飞书、Slack 或公司内网变慢？',
      faq_a1: '完全不会。系统 PAC 与 MV3 护航扩展通过精确域名白名单，仅匹配你已启用的 AI 域包——默认只有 Claude/Anthropic（<code>claude.ai</code>、<code>claude.com</code>、<code>anthropic.com</code>、<code>claudeusercontent.com</code> 与 <code>fuck-claude.app</code>，<code>accounts.google.com</code> 保持直连）。日常办公、内网系统与常规网页一律本机直连并保留原生时区语言。',
      faq_q2: '公司强制开启企业办公 VPN 时，还能稳用静态美国 IP 吗？',
      faq_a2: '可以。PeaceClaude 绝不创建全局 TUN 虚拟网卡；在 macOS 上支持物理网卡直连绑定（<code>IP_BOUND_IF</code>，如直出 <code>en0</code>），静态节点与健康探测自动绕开企业 VPN 路由干扰，办公内网与 AI 护航互不抢路。',
      faq_q3: '目前支持哪些桌面操作系统和浏览器？',
      faq_a3: '桌面服务端支持 macOS Universal（Apple Silicon + Intel）、Windows 10/11（amd64 + arm64）以及 Ubuntu / Debian Linux（提供 <code>.deb</code> 安装包与 systemd --user 自启服务）。原生浏览器护航兼容 Arc、Chrome、Brave 与 Microsoft Edge。',
      faq_q4: '没有配置桌面网关之前，iOS 端 PeaceClaude 能否直接试用？',
      faq_a4: '可以。首次打开 iOS 端 PeaceClaude 点击底部的「进入互动演示模式 / Launch Interactive Demo Mode」，即可在离线拟真沙盒中完整体验直连对话流式回复、多账号切换、手机静态 IP 护盾、Split-IP 冲突演练与 Face ID 二次审批。',
      faq_q10: 'iOS 直连 Claude 对话中心会不会导致账号被封？它是如何执行的？',
      faq_a10: '安全可靠。iOS 端<strong>绝不逆向 <code>claude.ai</code> 网页版</strong>，手机也不保存 Anthropic OAuth 凭据。每一轮对话通过局域网/Tailscale 加密 Bearer 通道发送给 Mac 端 PeaceClaude 守护进程，依次经过 <strong>Fail-Closed 门禁（<code>503</code>）</strong>与 <strong>Split-IP 围栏（<code>423</code>）</strong>核验后，再在物理隔离的 <code>CLAUDE_CONFIG_DIR</code> 与静态住宅出口环境内拉起本机官方 <code>claude -p</code> CLI。',
      faq_q5: 'Claude Desktop 内置浏览器能顺畅打开公司内网和 SSO 登录页吗？',
      faq_a5: '可以。PeaceClaude 默认启用桌面端智能分流 PAC 模式（<code>desktop_proxy_mode: "pac"</code>），仅将 Claude、已启用的 AI 域包与遥测流量经静态节点转发，任意内网 SSO、私有 CDN 与私网 IP 均保持 <code>DIRECT</code> 直连，避免触发 Electron 内置浏览器的私网防探测拦截。',
      faq_q6: 'peaceclaude 与 peacegate 命令及 v0.3.0 安装包如何兼容？',
      faq_a6: '统一产品品牌为 <strong>PeaceClaude</strong>，推荐命令 <code>peaceclaude</code>，并与 <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code> 保持 100% 命令与数据兼容。数据目录 <code>~/.peaceclaude/</code>、端口 <code>18897</code>–<code>18899</code>、LaunchAgent <code>com.peaceclaude.daemon</code> 与 PAC 地址 <code>/peaceclaude.pac</code>（含 <code>/peacegate.pac</code>）全部保持一致，升级零迁移。',
      faq_q7: '开启 OpenAI / Antigravity / Cursor 域包后，登录页也会走静态 IP 吗？',
      faq_a7: '不会。域包按需开启（<code>peaceclaude providers enable &lt;id&gt;</code>），PAC、网关策略与浏览器护航同步热生效。<code>accounts.google.com</code> 等登录页保持本机直连；只有纯 API 域名才走静态 IP。Claude 域包默认必开。',
      faq_q8: 'Orca / T3 Code 一键接入安全吗？会强杀我正在运行的应用吗？',
      faq_a8: 'PeaceClaude 只改写先备份的配置（<code>~/.peaceclaude/backups/integrations/</code>）并写后读回校验；运行中的应用只做优雅重启，绝不强杀（<code>--no-restart</code> 可跳过重启），随时可通过 <code>peaceclaude integrate rollback</code> 还原。',
      faq_q9: '接入 T3 Code / Orca 安全吗？会不会被 Claude 或 Antigravity 官方判定违规封号？',
      faq_a9: 'PeaceClaude 开源可审计：零 HTTPS 解密（无 MITM）、不篡改官方二进制、不跨档案复制 OAuth Token，且 <code>accounts.google.com</code> 直连——工作台本质上仍是调用您本机原版 CLI 走静态出口。但请务必遵守三条底线：使用干净独享静态住宅 IP、勿用伪造 Client ID 刷额度的非官方工具、切号后同步工作台严防 Split-IP。',

      bnd_kicker: '诚实工程边界',
      bnd_title: '明确零虚拟机能保什么，以及边界在哪里。',
      bnd_1: '<strong>网络与指纹层保障：</strong>Fail-Closed 静态 IP 路由、内核防火墙防直连、独立档案目录、宿主变量剥离（含 <code>CI</code> / <code>SSH_CONNECTION</code> / <code>SWE_BENCH_*</code>）、Claude Code 隐私开关（关闭项删除键、绝不写 <code>"0"</code>）、只读暴露面自检（<code>7890</code> / <code>hosts</code> / MITM CA / 官方 <code>Q6L2SF6YDW</code> 签名），以及域名定向时区/语言/中文字体对齐。',
      bnd_2: '<strong>同操作系统用户权限边界：</strong>进程与您处于同一操作系统 UID 空间下；若运行不可信代码需文件系统强沙盒，请搭配系统用户/容器边界。',
      bnd_3: '<strong>官方安全链与原生浏览器机制：</strong>官方 <code>device_check_token</code> 与 Apple App Attest 保持零拦截零篡改（零改包 <code>app.asar</code>）；现代 Chromium/Arc 禁止静默注入未上架扩展，PeaceClaude 在本地生成可审计扩展并引导您 10 秒开启加载。',
      bnd_4: '<strong>不绕过任何服务条款：</strong>PeaceClaude 提供的是 Fail-Closed 的静态 IP 一致性与指纹对齐，不绕过任何服务的使用条款，也无法保证账号永不受限。',
      ins_kicker: '四端同步发布 · v0.5.0',
      ins_title: '覆盖您的每一台主力电脑与随身 iPhone。',
      ins_compat: '零迁移成本：<code>~/.peaceclaude/</code>、端口 18897/18898/18899 与 LaunchAgent <code>com.peaceclaude.daemon</code> 保持统一；推荐使用主命令 <code>peaceclaude</code>，别名 <code>pclaude</code> / <code>peacegate</code> / <code>pgate</code> 完全等效。',
      ins_dl_btn: '下载',
      ins_copy: '复制步骤',
      ins_docs: '全部 Releases',
      comm_kicker: '社群与支持',
      comm_title: '加入 PeaceClaude 用户交流社群。',
      comm_lead: '在 X 关注作者日常更新，或微信扫码添加 <strong>Tricky Monkey</strong>（备注 <code>PeaceClaude</code>），交流静态住宅 IP 配置、多账号防封排查并获取 iOS TestFlight 内测动态。',
      comm_item_x: '<strong>Twitter / X：</strong>关注 <a href="https://x.com/dreamflyer2026" target="_blank" rel="noopener">@dreamflyer2026</a>，第一时间了解新版本与实战指南。',
      comm_item_wx: '<strong>微信交流群：</strong>扫码添加作者 <strong>Tricky Monkey</strong>，发送备注 <code>PeaceClaude</code> 即可受邀进群。',
      comm_item_fb: '<strong>需求反馈与共建：</strong>缺少某个 AI 域包或工作台集成？欢迎直达 <a href="https://github.com/ai-tricky-monkey/PeaceClaude/issues" target="_blank" rel="noopener">GitHub Issues 提交需求</a>。',
      comm_item_star: '<strong>支持项目：</strong>点击 <a href="https://github.com/ai-tricky-monkey/PeaceClaude" target="_blank" rel="noopener">GitHub Star</a> 追踪 macOS 与 iOS 端最新进展。',
      comm_btn_x: '关注 @dreamflyer2026',
      comm_btn_copy: '复制备注：PeaceClaude',
      comm_btn_zoom: '放大二维码',
      comm_qr_caption: '微信：Tricky Monkey · 备注 PeaceClaude',
      foot_community: '微信交流群',
      foot_note: '始于守护 Claude · 一道静态 IP 门禁守护所有 AI',
    },
  };

  const INSPECT_ITEMS = [
    {
      id: 'guide-onboarding',
      num: '01',
      shot: 'guide-onboarding.png',
      cmd: 'peaceclaude open',
      en: {
        title: 'Guided Onboarding Overview',
        desc: 'Plain-language 4-step walkthrough of how PeaceClaude works, live protection status cards (gate, 7890, hosts, CA, official signature, privacy switches), and a 3-step quickstart.',
        tag: 'NEW v0.4.0 · ONBOARDING',
      },
      zh: {
        title: '开箱「总览与引导」起始页',
        desc: '用大白话 4 步讲清软件运作原理，实时卡片展示静态门禁、7890、hosts、根证书、官方签名与隐私开关状态，附 3 步快速上手引导。',
        tag: '新上线 v0.4.0 · 总览引导',
      },
    },
    {
      id: 'privacy-exposure',
      num: '02',
      shot: 'privacy-exposure-shield.png',
      cmd: 'peaceclaude doctor --fix',
      en: {
        title: 'Exposure Radar & Official Privacy Switches',
        desc: 'Zero-patch client risk radar (7890 ports, /etc/hosts, MITM CA, Claude.app Q6L2SF6YDW signature) plus Claude Code settings.json switches (keys deleted when off, never "0") and host env scrubbing.',
        tag: 'NEW v0.4.0 · ZERO PATCHING',
      },
      zh: {
        title: '暴露面体检雷达与官方隐私开关',
        desc: '零改包只读自检（7890 端口 / hosts / MITM CA / Claude.app 官方签名），同步隐私开关至全档案 settings.json（关闭删除键绝不写 "0"）并剥离宿主指纹变量。',
        tag: '新上线 v0.4.0 · 零改包护航',
      },
    },
    {
      id: 'browser-router',
      num: '03',
      shot: 'browser-router-shield.png',
      cmd: 'peaceclaude browser-pac on',
      en: {
        title: 'Smart Browser Router & URL Redaction',
        desc: 'Optional macOS default browser routing: AI/OAuth links enter isolated Chrome while everyday links hand off to your original browser (Dia/Arc/Chrome/Safari) with loop guards and stripped query logs.',
        tag: 'NEW v0.4.0 · SMART ROUTER',
      },
      zh: {
        title: '智能浏览器路由与脱敏记录',
        desc: '可选设为 macOS 默认智能路由浏览器：AI 与 OAuth 链接自动进隔离 Chrome，日常网页转交原浏览器，内置防死循环护卫并强制剥离 query 绝不存 code/token。',
        tag: '新上线 v0.4.0 · 智能路由',
      },
    },
    {
      id: 'cockpit',
      num: '04',
      shot: 'accounts-overview.png',
      cmd: 'peaceclaude status && peaceclaude cli',
      en: {
        title: 'Multi-Account Isolated Cockpit',
        desc: 'Separate CLAUDE_CONFIG_DIR, Desktop user-data-dir, cookies, and UUID per account with 3-surface auth micro-lamps, 5-min temporary PAC re-login guard, and 5-hour / Weekly quota telemetry.',
        tag: 'ISOLATION · AUTH HEALTH',
      },
      zh: {
        title: '多账号物理隔离工作台与三端状态',
        desc: '按账号独立划分配置、Desktop 目录、Cookie 与设备 UUID，实时同屏展示三端登录微状态灯、Desktop 过旧重登融合条与 5h/Weekly 配额。',
        tag: '多账号隔离 · 三端健康',
      },
    },
    {
      id: 'ios-chat',
      num: '05',
      shot: 'ios-chat-suite.png',
      cmd: 'peaceclaude remote enable --mode lan',
      en: {
        title: 'iOS Direct Claude Chat & Streaming',
        desc: 'Steer Mac isolated Claude sessions from iPhone with SSE streaming, Stop button, Thinking/Tool cards, tables, code copy, and authed PNG/video.',
        tag: 'IPHONE CHAT · SSE',
      },
      zh: {
        title: 'iOS 直连本机 Claude 对话中心',
        desc: '在 iPhone 上实时查看与续聊 Mac Claude 会话：SSE 流式输出与停止生成，原生渲染 Markdown 表格、代码块、思考过程与鉴权图/视频。',
        tag: '手机直连对话 · SSE',
      },
    },
    {
      id: 'ios-new',
      num: '06',
      shot: 'ios-chat-new.png',
      cmd: 'claude -p --output-format stream-json --permission-mode plan',
      en: {
        title: 'Workspace Picker & Safety Controls',
        desc: 'Launch new tasks in aggregated workstation repos, mobile-chat sandbox, or custom paths with Opus/Sonnet/Haiku, Low–Max effort, and double-confirmed Bypass.',
        tag: 'REPO · EFFORT · BYPASS',
      },
      zh: {
        title: '自选工作目录与精细权限控台',
        desc: '在聚合工作区、mobile-chat 沙盒或自定义目录发起新任务，细粒度指定模型、Low–Max 推理深度与执行权限（Bypass 触发弹窗确认）。',
        tag: '目录选择 · 权限围栏',
      },
    },
    {
      id: 'ios-shield',
      num: '07',
      shot: 'ios-mobile-shield.png',
      cmd: 'peaceclaude status --json',
      en: {
        title: 'Mobile AI Static-IP Shield (P0)',
        desc: 'On-demand iOS NEPacketTunnelProvider tunnels only AI domains through your Mac static residential node with SOCKS5 ATYP=0x03 remote DNS.',
        tag: 'IOS TUNNEL · ATYP 0x03',
      },
      zh: {
        title: 'iPhone 同源静态 IP 护盾 (P0)',
        desc: '原生隧道仅代理已启用 AI 域名与桌面同源静态 IP 出口（内置 SOCKS5 ATYP=0x03 防 DNS 泄漏），微信与飞书毫秒直连。',
        tag: '按需隧道 · 零卡顿',
      },
    },
    {
      id: 'ios-fleet',
      num: '08',
      shot: 'ios-fleet-conflict.png',
      cmd: 'peaceclaude integrate sync',
      en: {
        title: 'Cross-Host Split-IP Fence (P1-A)',
        desc: 'Monitors multiple Macs concurrently, detects Split-IP active sessions on the same account, and fences conflicts in one tap.',
        tag: 'MULTI-HOST · FENCED',
      },
      zh: {
        title: '多机 Split-IP 冲突侦测与隔离',
        desc: '在多台 Mac 之间实时巡检同一账号双活风险，一键独占交接并锁定其它主机档案（FENCED），防异地 IP 撞车。',
        tag: '多机中控 · 独占锁',
      },
    },
    {
      id: 'ios-guard',
      num: '09',
      shot: 'ios-guard-faceid.png',
      cmd: 'peaceclaude lock "maintenance"',
      en: {
        title: 'Face ID Out-of-Band Approval (P1-B)',
        desc: 'Holds sensitive desktop unlock or PAC-disable requests until approved via iOS biometric Face ID, paired with 88%+ quota warnings.',
        tag: 'BIOMETRIC · OOB',
      },
      zh: {
        title: 'Face ID 带外二次审批守护',
        desc: '当桌面端请求解锁出口熔断或关闭系统 PAC 时自动挂起并推送至 iPhone，需经过 Face ID 验证后放行。',
        tag: 'FaceID 鉴权 · 限额预警',
      },
    },
    {
      id: 'integrations',
      num: '10',
      shot: 'integrations-workbench.png',
      cmd: 'peaceclaude integrate all --providers claude,antigravity,cursor,codex',
      en: {
        title: '5 AI Packs, Workbenches & Desktop Updater',
        desc: 'Hot-toggle Claude, Codex, Antigravity, Cursor & Gemini packs; back up and wire Orca, T3 Code & CLI cleanly; upgrade Claude Desktop with official Q6L2SF6YDW signature verification.',
        tag: 'ORCA · T3 · DESKTOP UPDATE',
      },
      zh: {
        title: '五大 AI 域包、工作台与 Desktop 升级',
        desc: '免重启热启闭五款 AI 域包，无损接入 Orca、T3 Code 与全机 CLI；内置官方签名校验 Claude Desktop 一键直装升级。',
        tag: '工作台接入 · 官方直装',
      },
    },
    {
      id: 'browser-shield',
      num: '11',
      shot: 'native-browser-shield.png',
      cmd: 'peaceclaude browser-pac on && peaceclaude browser-shield open --browser arc',
      en: {
        title: 'Domain-Scoped Native Browser Shield',
        desc: 'Pairs system PAC with local MV3 extension across Arc (Space-aware), Chrome, Brave & Edge: aligned IANA TZ, en-US & CJK scrub -> 2/100 LOW RISK.',
        tag: 'ARC · CHROME · 2/100 RISK',
      },
      zh: {
        title: '原生浏览器多选与定向 MV3 护航',
        desc: '智能 PAC + 本地可审计 MV3 扩展协同：支持 Arc Space、Chrome、Brave、Edge，实测 fuck-claude.app 达到 2/100 低风险。',
        tag: 'Arc / Chrome · 2/100 低风险',
      },
    },
    {
      id: 'doctor',
      num: '12',
      shot: 'security-doctor.png',
      cmd: 'peaceclaude doctor --fix && peaceclaude diagnose',
      en: {
        title: '11-Point Security Doctor & 403 Triage',
        desc: 'Audits pf anchors, remote DNS, QUIC/WebRTC blocks, and Chrome Preferences live with 1-click repair and smart 3-way 403 diagnosis.',
        tag: 'DOCTOR 100 · DIAGNOSE',
      },
      zh: {
        title: '11 项全链路安全体检与 403 三分诊',
        desc: '实测 pf 防火墙、远端 DNS、禁 QUIC 与环境信号一致性，异常项支持一键自动修复；精准区分网络抖动与鉴权失效。',
        tag: '安全体检 · 三分诊',
      },
    },
    {
      id: 'appearance',
      num: '13',
      shot: 'appearance-studio.png',
      cmd: 'peaceclaude open',
      en: {
        title: 'Appearance Studio & ⌘L Instant Privacy Lock',
        desc: '12 curated light/dark palettes, 6 stackable surface textures (glass, wood, marble, linen), accent pickers, and hotkey privacy curtain.',
        tag: '12 THEMES · 6 TEXTURES',
      },
      zh: {
        title: '外观工坊与 ⌘L 一键隐私锁屏',
        desc: '内置 12 套浅深原厂调色板与 6 款质感背景纹理（毛玻璃/水珠/木纹/大理石/亚麻），支持自定义强调色与快捷键隐屏。',
        tag: '12 套配色 · 6 款纹理',
      },
    },
    {
      id: 'pairing',
      num: '14',
      shot: 'remote-pair.png',
      cmd: 'peaceclaude remote pair --host 127.0.0.1',
      en: {
        title: '120s Ephemeral LAN / Tailscale QR Pairing',
        desc: 'Zero cloud relay servers: mint single-use ISO-18004 SVG tickets hashed into SHA-256 Keychain bearer tokens with instant device revocation.',
        tag: 'ZERO RELAY · SHA-256',
      },
      zh: {
        title: '120 秒零中继局域网扫码配对',
        desc: '无需任何公网中转服务器：签发单次有效的 ISO-18004 二维码换取 SHA-256 令牌写入手机 Keychain，支持随时一键踢除设备。',
        tag: '零云中继 · 即时吊销',
      },
    },
    {
      id: 'cli-guide',
      num: '15',
      shot: 'cli-guide.png',
      cmd: 'peaceclaude help',
      en: {
        title: 'Zero-Migration CLI Matrix & Aliases',
        desc: 'Unified ~/.peaceclaude state and 18897–18899 ports shared across peaceclaude, pclaude, peacegate, and pgate with 5-category in-app copy cards.',
        tag: 'CLI GUIDE · ZERO MIGRATION',
      },
      zh: {
        title: '内置五大分类 CLI 速查与别名兼容',
        desc: 'peaceclaude 主命令与 pclaude / peacegate / pgate 完全等效，工作台内按 5 大场景归纳常用命令一键复制到终端运行。',
        tag: 'CLI 速查 · 零迁移别名',
      },
    },
  ];

  const POCKET_SCENARIOS = {
    chat: {
      shot: 'ios-chat-rich.png',
      en: 'Sanitized iPhone 18 Pro capture · Markdown tables, code blocks, images, and model/effort/permission selectors.',
      zh: 'iPhone 18 Pro 实测截图 · 原生渲染 Markdown 表格、代码块、图片及底部模型/推理/权限选择器。',
    },
    sessions: {
      shot: 'ios-chat-sessions.png',
      en: 'Sanitized iPhone 18 Pro capture · Repository filter pills, keyword search, and per-session model/branch badges.',
      zh: 'iPhone 18 Pro 实测截图 · 按仓库项目筛选、关键词检索与会话模型/分支标签列表。',
    },
    shield: {
      shot: 'ios-mobile-shield.png',
      en: 'Sanitized iPhone 18 Pro capture · On-demand P0 Mobile Static Shield with SOCKS5 remote DNS and zero lag on domestic apps.',
      zh: 'iPhone 18 Pro 实测截图 · P0 手机随身静态 IP 护盾（SOCKS5 远端 DNS 解析，微信/飞书保持本机直连）。',
    },
    guard: {
      shot: 'ios-guard-faceid.png',
      en: 'Sanitized iPhone 18 Pro capture · P1-B Face ID out-of-band approval queue & high-signal quota threshold warnings.',
      zh: 'iPhone 18 Pro 实测截图 · P1-B Face ID 带外二次审批队列与 88%+ 配额告警通知。',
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
          { num: 'STEP 04', title: 'Pair PeaceClaude iOS & Chat', desc: 'Open Console -> Remote Pairing for a 120s QR ticket. Scan via PeaceClaude iOS over LAN/Tailscale to steer Mac Claude chats and arm Face ID guard.' },
        ],
      },
      windows: {
        cmdLabel: 'Windows PowerShell Direct Setup (Copy & Run)',
        cmd: `Invoke-WebRequest -Uri "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.0/PeaceClaude-v0.5.0-windows-amd64.zip" -OutFile "$env:TEMP\\peaceclaude.zip"
Expand-Archive "$env:TEMP\\peaceclaude.zip" -DestinationPath "$HOME\\peaceclaude" -Force
$env:Path += ";$HOME\\peaceclaude\\peaceclaude-v0.5.0-windows-amd64"
peaceclaude.exe service install
peaceclaude.exe config set-upstream --mode direct-socks5 --addr <HOST>:<PORT> --expected-ip <STATIC_IP>
peaceclaude.exe status --check`,
        steps: [
          { num: 'STEP 01', title: 'Fetch & Extract Release Zip', desc: 'Downloads <code>PeaceClaude-v0.5.0-windows-amd64.zip</code> cleanly to temp, extracts to <code>$HOME\\peaceclaude</code>, and adds it to PATH.' },
          { num: 'STEP 02', title: 'Register HKCU Run Autostart', desc: 'Run <code>peaceclaude.exe service install</code> to write the HKCU Run entry cleanly without UAC admin elevation.' },
          { num: 'STEP 03', title: 'Configure System Scoped PAC', desc: 'Toggle Browser PAC in console or CLI: updates Windows <code>Internet Settings\\AutoConfigURL</code> strictly for Claude and enabled AI pack domains.' },
          { num: 'STEP 04', title: 'Verify Gate & Run CLI / App', desc: 'Confirm <code>OPEN</code> static IP with <code>peaceclaude.exe status --check</code>, then launch isolated Claude CLI or Desktop.' },
        ],
      },
      ubuntu: {
        cmdLabel: 'Ubuntu / Debian Direct Setup (Copy & Run)',
        cmd: `curl -fSL "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.0/PeaceClaude-v0.5.0-ubuntu-$(dpkg --print-architecture).deb" -o /tmp/peaceclaude.deb
sudo apt-get install -y /tmp/peaceclaude.deb && rm -f /tmp/peaceclaude.deb
peaceclaude service install
peaceclaude config set-upstream --mode direct-socks5 \\
  --addr <HOST>:<PORT> --user <USER> --pass <PASS> --expected-ip <STATIC_IP>
peaceclaude cli --profile work`,
        steps: [
          { num: 'STEP 01', title: 'Download & Install .deb', desc: 'Auto-detects <code>amd64</code> / <code>arm64</code> via <code>dpkg --print-architecture</code> and installs <code>/usr/bin/peaceclaude</code>.' },
          { num: 'STEP 02', title: 'Enable systemd --user Unit', desc: 'Run <code>peaceclaude service install</code> to enable and start <code>~/.config/systemd/user/peaceclaude.service</code>.' },
          { num: 'STEP 03', title: 'GNOME PAC & MV3 Shield', desc: 'Desktop environments apply <code>gsettings org.gnome.system.proxy autoconfig-url</code> automatically alongside Chromium MV3.' },
          { num: 'STEP 04', title: 'Open Web Workbench', desc: 'Visit <code>http://127.0.0.1:18899</code> in your Linux browser to inspect 11-point Doctor scores and pair your phone.' },
        ],
      },
      ios: {
        cmdLabel: 'Desktop Side Pairing Prep for PeaceClaude iOS',
        cmd: `# Enable mobile companion listener (LAN / Tailscale)
peaceclaude remote enable --mode lan
# Or open desktop Web Console -> Remote Pairing -> Generate 120s QR`,
        steps: [
          { num: 'STEP 01', title: 'Try Interactive Demo First', desc: 'Launch <strong>PeaceClaude iOS</strong> (build via Xcode in <code>ios/PeaceSwitch</code>) and tap <em>Launch Interactive Demo Mode</em> to test all 5 tabs offline.' },
          { num: 'STEP 02', title: 'Generate 120s QR on Mac/PC', desc: 'Ensure iPhone and Mac are on the same LAN or Tailscale, then issue a single-use 120s QR ticket in the desktop console.' },
          { num: 'STEP 03', title: 'Steer Live Mac Claude Chat', desc: 'Open the <strong>Chat</strong> tab to browse isolated transcripts, pick repo/effort/permissions, watch SSE streaming, and inspect PNG/video output.' },
          { num: 'STEP 04', title: 'Shield, Fence & Face ID Guard', desc: 'Enable the Mobile Static Shield on cellular, fence Split-IP conflicts across Macs, or approve sensitive desktop unlocks via Face ID.' },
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
          { num: 'STEP 04', title: '连接 PeaceClaude 手机端与对话', desc: '打开工作台「远程配对」签发 120 秒二维码，用 iPhone 扫码即可直连操控本机 Claude 对话与开启随身护盾。' },
        ],
      },
      windows: {
        cmdLabel: 'Windows PowerShell 一键复制部署命令',
        cmd: `Invoke-WebRequest -Uri "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.0/PeaceClaude-v0.5.0-windows-amd64.zip" -OutFile "$env:TEMP\\peaceclaude.zip"
Expand-Archive "$env:TEMP\\peaceclaude.zip" -DestinationPath "$HOME\\peaceclaude" -Force
$env:Path += ";$HOME\\peaceclaude\\peaceclaude-v0.5.0-windows-amd64"
peaceclaude.exe service install
peaceclaude.exe config set-upstream --mode direct-socks5 --addr <HOST>:<PORT> --expected-ip <STATIC_IP>
peaceclaude.exe status --check`,
        steps: [
          { num: 'STEP 01', title: '拉取并解压 Windows 发行包', desc: '自动下载 <code>PeaceClaude-v0.5.0-windows-amd64.zip</code> 到临时目录并解压至 <code>$HOME\\peaceclaude</code>，随即加入当前会话 PATH。' },
          { num: 'STEP 02', title: '免管理员权限开机自启动', desc: '运行 <code>peaceclaude.exe service install</code> 自动写入当前用户注册表 <code>HKCU\\...\\Run</code> 静默自启项。' },
          { num: 'STEP 03', title: '自动切换域内系统 PAC', desc: '开启 PAC 护航后自动写入 Windows <code>Internet Settings\\AutoConfigURL</code>，严格只接管 Claude 及已启用 AI 域包域名。' },
          { num: 'STEP 04', title: '门禁复检并启动 CLI / 桌面端', desc: '运行 <code>peaceclaude.exe status --check</code> 确认显示 <code>OPEN</code> 后，打开隔离版 CLI 或浏览器工作台。' },
        ],
      },
      ubuntu: {
        cmdLabel: 'Ubuntu / Debian 一键复制安装命令',
        cmd: `curl -fSL "https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.5.0/PeaceClaude-v0.5.0-ubuntu-$(dpkg --print-architecture).deb" -o /tmp/peaceclaude.deb
sudo apt-get install -y /tmp/peaceclaude.deb && rm -f /tmp/peaceclaude.deb
peaceclaude service install
peaceclaude config set-upstream --mode direct-socks5 \\
  --addr <HOST>:<PORT> --user <USER> --pass <PASS> --expected-ip <STATIC_IP>
peaceclaude cli --profile work`,
        steps: [
          { num: 'STEP 01', title: '自动识别架构并安装 .deb', desc: '通过 <code>dpkg --print-architecture</code> 自动拉取 <code>amd64</code> / <code>arm64</code> 安装包并部署至 <code>/usr/bin/peaceclaude</code>。' },
          { num: 'STEP 02', title: '注册 systemd --user 常驻服务', desc: '执行 <code>peaceclaude service install</code> 自动配置并启动 <code>~/.config/systemd/user/peaceclaude.service</code>。' },
          { num: 'STEP 03', title: 'GNOME PAC 与 Chrome 扩展协同', desc: '通过 <code>gsettings</code> 自动下发系统 PAC 地址，并结合 Chrome/Brave 开发者扩展完成域内指纹护盾。' },
          { num: 'STEP 04', title: '浏览器打开本地控制台', desc: '访问 <code>http://127.0.0.1:18899</code> 查看 11 项体检分数并与 iPhone 端 PeaceClaude 配对。' },
        ],
      },
      ios: {
        cmdLabel: '电脑端配对准备（供 iPhone 版 PeaceClaude 扫码）',
        cmd: `# 开启局域网 / Tailscale 手机伴侣监听
peaceclaude remote enable --mode lan
# 随后在电脑浏览器控制台进入「远程配对」生成 120 秒二维码`,
        steps: [
          { num: 'STEP 01', title: '支持零服务端互动演示', desc: '打开 iOS 版 <strong>PeaceClaude</strong>（可在 <code>ios/PeaceSwitch</code> 用 Xcode 直接编译），点「进入互动演示模式」即刻体验全部五大 Tab。' },
          { num: 'STEP 02', title: 'PC 控制台生成 120 秒二维码', desc: '确认电脑和 iPhone 位于同一局域网 Wi-Fi 或 Tailscale 内，在桌面工作台生成一次性配对二维码。' },
          { num: 'STEP 03', title: '直连本机 Claude 对话中心', desc: '进入「对话」Tab 检索隔离会话、选项目目录或沙盒发起 SSE 流式任务、自由指定模型与权限并预览富媒体结果。' },
          { num: 'STEP 04', title: '随身护盾 · 多机隔离 · Face ID', desc: '外出开启手机 AI 静态 IP 隧道，侦测跨机 Split-IP 并一键锁定，敏感操作需手机 Face ID 审批放行。' },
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

# After switching profiles / to undo / upgrade CLIs
peaceclaude integrate sync
peaceclaude integrate rollback all
peaceclaude tools check && peaceclaude tools upgrade claude`,
    zh: `# 开启 AI 安全域包（claude 必选）
peaceclaude providers list
peaceclaude providers enable openai
peaceclaude providers enable antigravity
peaceclaude providers enable cursor

# 一键接入 Orca、T3 Code 与全机 claude 命令
peaceclaude integrate status
peaceclaude integrate all --providers claude,antigravity,cursor,codex

# 切号后同步 / 随时回滚 / 升级本机 CLI
peaceclaude integrate sync
peaceclaude integrate rollback all
peaceclaude tools check && peaceclaude tools upgrade claude`,
  };

  let curLang = 'en';
  let curTheme = 'dark';
  let switchSafe = true;
  let guidePlatform = 'macos';
  let installMode = 'macos';
  let pocketScenario = 'chat';
  let iosStageMode = 'real'; // real | sim
  let iosLocked = false;
  let iosActiveAccount = 'alpha';
  let iosActiveTab = 'cockpit';
  let curInspectItem = null;
  let lastTriggerEl = null;

  const RELEASE_REPO = 'ai-tricky-monkey/PeaceClaude';
  const FALLBACK_VERSION = 'v0.5.0';
  const TRUSTED_RELEASE_PREFIX = `https://github.com/${RELEASE_REPO}/releases/download/`;
  const LATEST_RELEASE_API = `https://api.github.com/repos/${RELEASE_REPO}/releases/latest`;
  const LATEST_CACHE_KEY = 'peaceclaude_latest_release_v1';
  const LATEST_CACHE_TTL_MS = 5 * 60 * 1000;
  const releaseState = {
    version: FALLBACK_VERSION,
    assets: {},
  };

  function normalizeReleaseTag(raw) {
    const s = String(raw || '').trim();
    if (!s || s.startsWith('-') || s.includes('..')) return '';
    if (!/^[0-9A-Za-z._-]+$/.test(s)) return '';
    if (!/^v?[0-9]+(\.[0-9]+){1,3}([._-][0-9A-Za-z._-]+)?$/.test(s)) return '';
    return s.startsWith('v') ? s : `v${s}`;
  }

  function pickTrustedAsset(assets, exactName, suffixRegex) {
    if (!Array.isArray(assets)) return null;
    const isTrusted = (a) => a
      && typeof a.name === 'string'
      && typeof a.browser_download_url === 'string'
      && a.browser_download_url.startsWith(TRUSTED_RELEASE_PREFIX);
    const exact = assets.find((a) => isTrusted(a) && a.name === exactName);
    if (exact) return { url: exact.browser_download_url, name: exact.name };
    if (suffixRegex) {
      const matched = assets.find((a) => isTrusted(a) && suffixRegex.test(a.name));
      if (matched) return { url: matched.browser_download_url, name: matched.name };
    }
    return null;
  }

  function getReleaseDownloads() {
    const ver = releaseState.version || FALLBACK_VERSION;
    const fallbackMacName = `PeaceClaude-${ver}-macos-universal.dmg`;
    const fallbackWinName = `PeaceClaude-${ver}-windows-amd64.zip`;
    const fallbackDebName = `PeaceClaude-${ver}-ubuntu-amd64.deb`;
    const mac = releaseState.assets.macos || { url: `${TRUSTED_RELEASE_PREFIX}${ver}/${fallbackMacName}`, name: fallbackMacName };
    const win = releaseState.assets.windows || { url: `${TRUSTED_RELEASE_PREFIX}${ver}/${fallbackWinName}`, name: fallbackWinName };
    const deb = releaseState.assets.ubuntu || { url: `${TRUSTED_RELEASE_PREFIX}${ver}/${fallbackDebName}`, name: fallbackDebName };
    return {
      macos: {
        url: mac.url,
        title: mac.name,
        en: `Download .dmg (${ver})`,
        zh: `下载 macOS (.dmg · ${ver})`,
        heroEn: `Download for macOS (${ver})`,
        heroZh: `下载 macOS 通用版 (${ver})`,
      },
      windows: {
        url: win.url,
        title: win.name,
        en: `Download .zip (${ver})`,
        zh: `下载 Windows (.zip · ${ver})`,
        heroEn: `Download for Windows (${ver})`,
        heroZh: `下载 Windows 版 (${ver})`,
      },
      ubuntu: {
        url: deb.url,
        title: deb.name,
        en: `Download .deb (${ver})`,
        zh: `下载 Ubuntu (.deb · ${ver})`,
        heroEn: `Download for Linux (.deb · ${ver})`,
        heroZh: `下载 Ubuntu (.deb · ${ver})`,
      },
      ios: {
        url: 'https://github.com/ai-tricky-monkey/PeaceClaude/blob/main/ios/APP_STORE_GUIDE.md',
        title: 'PeaceClaude iOS Build & App Store Guide',
        en: 'iOS Guide',
        zh: 'iOS 指南',
      },
    };
  }

  function getInstallSnippet(lang, mode) {
    const ver = releaseState.version || FALLBACK_VERSION;
    const dl = getReleaseDownloads();
    const winUrl = dl.windows.url;
    const debUrl = `${TRUSTED_RELEASE_PREFIX}${ver}/PeaceClaude-${ver}-ubuntu-$(dpkg --print-architecture).deb`;
    if (lang === 'zh') {
      if (mode === 'windows') {
        return `# Windows 10 / 11 (amd64) PowerShell — 复制即装
Invoke-WebRequest -Uri "${winUrl}" -OutFile "$env:TEMP\\peaceclaude.zip"
Expand-Archive "$env:TEMP\\peaceclaude.zip" -DestinationPath "$HOME\\peaceclaude" -Force
$env:Path += ";$HOME\\peaceclaude\\peaceclaude-${ver}-windows-amd64"
peaceclaude.exe service install && peaceclaude.exe status --check`;
      }
      if (mode === 'ubuntu') {
        return `# Ubuntu / Debian（自动识别 amd64 / arm64）— 复制即装
curl -fSL "${debUrl}" -o /tmp/peaceclaude.deb
sudo apt-get install -y /tmp/peaceclaude.deb && rm -f /tmp/peaceclaude.deb
peaceclaude service install && peaceclaude status --check`;
      }
      if (mode === 'ios') {
        return `# iOS 应用（PeaceClaude iOS · Pure SwiftUI 原生）
git clone https://github.com/ai-tricky-monkey/PeaceClaude.git
cd PeaceClaude/ios/PeaceSwitch
xcodegen generate && open PeaceSwitch.xcodeproj`;
      }
      return `# macOS 通用版（Apple Silicon + Intel）— 复制即装（自动拉取最新 ${ver}）
curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
peaceclaude status --check`;
    }
    if (mode === 'windows') {
      return `# Windows 10 / 11 (amd64) PowerShell — Run directly
Invoke-WebRequest -Uri "${winUrl}" -OutFile "$env:TEMP\\peaceclaude.zip"
Expand-Archive "$env:TEMP\\peaceclaude.zip" -DestinationPath "$HOME\\peaceclaude" -Force
$env:Path += ";$HOME\\peaceclaude\\peaceclaude-${ver}-windows-amd64"
peaceclaude.exe service install && peaceclaude.exe status --check`;
    }
    if (mode === 'ubuntu') {
      return `# Ubuntu / Debian (auto amd64 / arm64) — Run directly
curl -fSL "${debUrl}" -o /tmp/peaceclaude.deb
sudo apt-get install -y /tmp/peaceclaude.deb && rm -f /tmp/peaceclaude.deb
peaceclaude service install && peaceclaude status --check`;
    }
    if (mode === 'ios') {
      return `# iOS App (PeaceClaude iOS · Pure SwiftUI)
git clone https://github.com/ai-tricky-monkey/PeaceClaude.git
cd PeaceClaude/ios/PeaceSwitch
xcodegen generate && open PeaceSwitch.xcodeproj`;
    }
    return `# macOS Universal — Run directly (latest ${ver})
curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
peaceclaude status --check`;
  }

  function getGuideData(lang, platform) {
    const base = (GUIDE_DATA[lang] && GUIDE_DATA[lang][platform]) || GUIDE_DATA.en.macos;
    const ver = releaseState.version || FALLBACK_VERSION;
    if (ver === FALLBACK_VERSION) return base;
    return {
      cmdLabel: base.cmdLabel,
      cmd: base.cmd.replaceAll(FALLBACK_VERSION, ver),
      steps: base.steps.map((s) => ({
        ...s,
        desc: s.desc.replaceAll(FALLBACK_VERSION, ver),
      })),
    };
  }

  function detectClientOS() {
    const ua = (navigator.userAgent || '').toLowerCase();
    if (ua.includes('windows')) return 'windows';
    if (ua.includes('linux') && !ua.includes('android')) return 'ubuntu';
    return 'macos';
  }

  function escapeHTML(str) {
    return String(str).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  }

  function currentInstallSnippet() {
    return getInstallSnippet(curLang, installMode);
  }

  function renderHeroPrimaryDL() {
    const osKey = detectClientOS();
    const downloads = getReleaseDownloads();
    const item = downloads[osKey] || downloads.macos;
    const heroBtn = $('btn-hero-primary-dl');
    if (!heroBtn) return;
    heroBtn.href = item.url;
    heroBtn.setAttribute('download', item.title);
    const labelEl = heroBtn.querySelector('[data-i18n="hero_dl_btn"]');
    if (labelEl) labelEl.textContent = curLang === 'zh' ? item.heroZh : item.heroEn;
  }

  function renderInstallAction() {
    const codeEl = $('install-code');
    if (codeEl) codeEl.innerHTML = '<code>' + escapeHTML(currentInstallSnippet()) + '</code>';
    const dl = $('btn-download-mac');
    if (!dl) return;
    const downloads = getReleaseDownloads();
    const item = downloads[installMode] || downloads.macos;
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

  function syncVersionUI() {
    const ver = releaseState.version || FALLBACK_VERSION;
    I18N.en.hero_pill_tag = `New · ${ver}`;
    I18N.zh.hero_pill_tag = `新能力 · ${ver}`;
    I18N.en.ins_kicker = `4-PLATFORM RELEASES · ${ver}`;
    I18N.zh.ins_kicker = `四端同步发布 · ${ver}`;
    if ($('brand-ver')) $('brand-ver').textContent = ver;
    if ($('footer-ver')) $('footer-ver').textContent = `PeaceClaude ${ver}`;
    document.querySelectorAll('[data-i18n="hero_pill_tag"]').forEach((el) => {
      el.textContent = I18N[curLang].hero_pill_tag;
    });
    document.querySelectorAll('[data-i18n="ins_kicker"]').forEach((el) => {
      el.textContent = I18N[curLang].ins_kicker;
    });
    renderHeroPrimaryDL();
    renderInstallAction();
    renderGuide();
  }

  function applyReleasePayload(data) {
    if (!data || typeof data !== 'object') return false;
    const ver = normalizeReleaseTag(data.tag_name);
    if (!ver) return false;
    const assets = Array.isArray(data.assets) ? data.assets : [];
    const nextAssets = {};
    const mac = pickTrustedAsset(assets, `PeaceClaude-${ver}-macos-universal.dmg`, /macos-universal\.dmg$/i);
    const win = pickTrustedAsset(assets, `PeaceClaude-${ver}-windows-amd64.zip`, /windows-amd64\.zip$/i);
    const deb = pickTrustedAsset(assets, `PeaceClaude-${ver}-ubuntu-amd64.deb`, /ubuntu-amd64\.deb$/i);
    if (mac) nextAssets.macos = mac;
    if (win) nextAssets.windows = win;
    if (deb) nextAssets.ubuntu = deb;
    releaseState.version = ver;
    releaseState.assets = nextAssets;
    syncVersionUI();
    return true;
  }

  async function hydrateLatestRelease() {
    let appliedLocal = false;
    try {
      const localResp = await fetch('./latest.json', { cache: 'no-store' });
      if (localResp.ok) {
        const localPayload = await localResp.json();
        appliedLocal = applyReleasePayload(localPayload);
      }
    } catch {}
    try {
      const cachedRaw = sessionStorage.getItem(LATEST_CACHE_KEY);
      if (cachedRaw) {
        const cached = JSON.parse(cachedRaw);
        if (cached && cached.savedAt && (Date.now() - cached.savedAt < LATEST_CACHE_TTL_MS) && cached.payload) {
          if (applyReleasePayload(cached.payload)) return;
        }
      }
    } catch {}
    try {
      const resp = await fetch(LATEST_RELEASE_API, {
        headers: { Accept: 'application/vnd.github+json' },
        cache: 'no-store',
      });
      if (!resp.ok) return;
      const payload = await resp.json();
      if (applyReleasePayload(payload)) {
        try {
          sessionStorage.setItem(LATEST_CACHE_KEY, JSON.stringify({
            savedAt: Date.now(),
            payload: {
              tag_name: payload.tag_name,
              assets: Array.isArray(payload.assets)
                ? payload.assets.map((a) => ({ name: a?.name, browser_download_url: a?.browser_download_url }))
                : [],
            },
          }));
        } catch {}
      }
    } catch {}
    if (!appliedLocal) syncVersionUI();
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

  function renderPocketStage() {
    const isReal = iosStageMode === 'real';
    $('btn-ios-mode-real')?.classList.toggle('active', isReal);
    $('btn-ios-mode-sim')?.classList.toggle('active', !isReal);
    $('ios-real-wrap')?.classList.toggle('hidden', !isReal);
    $('ios-subshots')?.classList.toggle('hidden', !isReal);
    $('ios-mockup')?.classList.toggle('hidden', isReal);

    const sc = POCKET_SCENARIOS[pocketScenario] || POCKET_SCENARIOS.chat;
    const realImg = $('ios-real-img');
    const activeShotBtn = document.querySelector('.subshot-dot.active');
    const chosenShot = activeShotBtn ? activeShotBtn.dataset.shot : sc.shot;
    if (realImg && chosenShot) {
      realImg.src = 'assets/' + chosenShot;
    }
    const capEl = $('ios-real-caption');
    if (capEl) {
      const matched = Object.values(POCKET_SCENARIOS).find((item) => item.shot === chosenShot) || sc;
      capEl.textContent = curLang === 'zh' ? matched.zh : matched.en;
    }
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
        tag.textContent = curLang === 'zh' ? (isAct ? '当前使用' : '待命') : (isAct ? 'ACTIVE' : 'STANDBY');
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

  function renderInspectGrid() {
    const wrap = $('inspect-cards');
    if (!wrap) return;
    const ctaText = I18N[curLang].click_inspect || 'Click to inspect →';
    wrap.innerHTML = INSPECT_ITEMS.map((item) => {
      const copy = item[curLang] || item.en;
      return `
        <button type="button" class="inspect-card" data-inspect-id="${escapeHTML(item.id)}">
          <div class="ic-top">
            <span class="ic-num">${escapeHTML(item.num)}</span>
            <span class="ic-cta">${escapeHTML(ctaText)}</span>
          </div>
          <h3>${escapeHTML(copy.title)}</h3>
          <p>${escapeHTML(copy.desc)}</p>
          <span class="ic-tag">${escapeHTML(copy.tag)}</span>
        </button>
      `;
    }).join('');
  }

  function openInspectModal(item, triggerEl) {
    if (!item) return;
    curInspectItem = item;
    lastTriggerEl = triggerEl || document.activeElement;
    const copy = item[curLang] || item.en;
    $('inspect-modal-badge').textContent = copy.tag;
    $('inspect-modal-title').textContent = copy.title;
    $('inspect-modal-desc').textContent = copy.desc;
    const img = $('inspect-modal-img');
    img.src = 'assets/' + item.shot;
    img.alt = copy.title;
    $('inspect-modal-cmd').textContent = item.cmd;
    $('inspect-modal-backdrop')?.classList.remove('hidden');
    document.body.classList.add('modal-open');
    $('btn-close-inspect')?.focus();
    announce(copy.title);
  }

  function closeInspectModal() {
    if (!curInspectItem) return;
    $('inspect-modal-backdrop')?.classList.add('hidden');
    document.body.classList.remove('modal-open');
    curInspectItem = null;
    if (lastTriggerEl && typeof lastTriggerEl.focus === 'function') {
      lastTriggerEl.focus();
    }
  }

  function renderGuide() {
    const grid = $('guide-steps-grid');
    if (!grid) return;
    const data = getGuideData(curLang, guidePlatform);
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
    if ($('mai-cmd-label')) $('mai-cmd-label').innerHTML = I18N[curLang].mai_cmd_label;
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
    renderHeroPrimaryDL();
    renderTelemetryDeck();
    renderPocketStage();
    renderIOSMockup();
    renderInspectGrid();
    renderGuide();
    renderMultiAi();
    renderInstallAction();
    if (curInspectItem) openInspectModal(curInspectItem, lastTriggerEl);
    try { localStorage.setItem('peaceclaude_site_lang', curLang); } catch {}
  }

  const SUN_SVG = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32 1.41-1.41"/></svg>';
  const MOON_SVG = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>';

  function applyTheme(theme) {
    curTheme = theme === 'light' ? 'light' : 'dark';
    document.documentElement.setAttribute('data-theme', curTheme);
    if ($('theme-icon')) $('theme-icon').innerHTML = curTheme === 'dark' ? SUN_SVG : MOON_SVG;
    const metaTheme = document.querySelector('meta[name="theme-color"]');
    if (metaTheme) metaTheme.setAttribute('content', curTheme === 'dark' ? '#08090A' : '#FAF7F2');
    try { localStorage.setItem('peaceclaude_site_theme', curTheme); } catch {}
  }

  function announce(msg) {
    const live = $('a11y-live');
    if (live && msg) live.textContent = msg;
  }

  // Event listeners
  $('peace-switch-btn')?.addEventListener('click', () => {
    switchSafe = !switchSafe;
    iosLocked = !switchSafe;
    renderTelemetryDeck();
    renderIOSMockup();
    announce(switchSafe ? (curLang === 'zh' ? '已切换至护航开启' : 'Peace Switch set to Guarded') : (curLang === 'zh' ? '已切换至暴露风险对比' : 'Peace Switch set to Exposed'));
  });

  $('pocket-tabs')?.addEventListener('click', (ev) => {
    const tab = ev.target.closest('.pocket-tab');
    if (!tab) return;
    pocketScenario = tab.dataset.pocket || 'chat';
    document.querySelectorAll('.pocket-tab').forEach((t) => {
      const active = t === tab;
      t.classList.toggle('active', active);
      t.setAttribute('aria-selected', String(active));
    });
    const sc = POCKET_SCENARIOS[pocketScenario];
    if (sc) {
      document.querySelectorAll('.subshot-dot').forEach((d) => {
        d.classList.toggle('active', d.dataset.shot === sc.shot);
      });
    }
    iosStageMode = 'real';
    renderPocketStage();
  });

  $('btn-ios-mode-real')?.addEventListener('click', () => {
    iosStageMode = 'real';
    renderPocketStage();
  });
  $('btn-ios-mode-sim')?.addEventListener('click', () => {
    iosStageMode = 'sim';
    renderPocketStage();
  });

  $('ios-subshots')?.addEventListener('click', (ev) => {
    const dot = ev.target.closest('.subshot-dot');
    if (!dot) return;
    document.querySelectorAll('.subshot-dot').forEach((d) => d.classList.toggle('active', d === dot));
    renderPocketStage();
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

  $('inspect-cards')?.addEventListener('click', (ev) => {
    const card = ev.target.closest('.inspect-card');
    if (!card) return;
    const item = INSPECT_ITEMS.find((x) => x.id === card.dataset.inspectId);
    if (item) openInspectModal(item, card);
  });

  $('btn-close-inspect')?.addEventListener('click', closeInspectModal);
  $('inspect-modal-backdrop')?.addEventListener('click', (ev) => {
    if (ev.target === $('inspect-modal-backdrop')) closeInspectModal();
  });
  document.addEventListener('keydown', (ev) => {
    if (ev.key === 'Escape' && curInspectItem) closeInspectModal();
  });

  $('btn-copy-inspect')?.addEventListener('click', async () => {
    const txt = $('inspect-modal-cmd')?.textContent || '';
    try { await navigator.clipboard.writeText(txt); } catch {}
    const btn = $('btn-copy-inspect');
    if (btn) {
      btn.textContent = curLang === 'zh' ? '已复制!' : 'Copied!';
      setTimeout(() => { btn.textContent = I18N[curLang].copy_label; }, 1600);
    }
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

  $('btn-lang-toggle')?.addEventListener('click', () => {
    applyLang(curLang === 'en' ? 'zh' : 'en');
  });

  $('btn-theme-toggle')?.addEventListener('click', () => {
    applyTheme(curTheme === 'dark' ? 'light' : 'dark');
  });

  $('btn-hero-copy')?.addEventListener('click', async () => {
    const cmd = ($('hero-copy-cmd')?.textContent || '').trim();
    try { await navigator.clipboard.writeText(cmd); } catch {}
    announce(curLang === 'zh' ? '安装命令已复制到剪贴板' : 'Install command copied to clipboard');
    const tag = $('hero-copy-tag');
    if (tag) {
      tag.textContent = curLang === 'zh' ? '已复制' : 'Copied!';
      setTimeout(() => { tag.textContent = I18N[curLang].copy_label; }, 1600);
    }
  });

  $('btn-copy-guide')?.addEventListener('click', async () => {
    const data = getGuideData(curLang, guidePlatform);
    try { await navigator.clipboard.writeText(data.cmd); } catch {}
    const btn = $('btn-copy-guide');
    if (btn) {
      btn.textContent = curLang === 'zh' ? '已复制!' : 'Copied!';
      setTimeout(() => { btn.textContent = I18N[curLang].ins_copy; }, 1600);
    }
  });

  $('btn-copy-mai')?.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText(MAI_CMD[curLang] || MAI_CMD.en); } catch {}
    const btn = $('btn-copy-mai');
    if (btn) {
      btn.textContent = curLang === 'zh' ? '已复制!' : 'Copied!';
      setTimeout(() => { btn.textContent = I18N[curLang].ins_copy; }, 1600);
    }
  });

  $('btn-copy-install')?.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText(currentInstallSnippet()); } catch {}
    const btn = $('btn-copy-install');
    if (btn) {
      btn.textContent = curLang === 'zh' ? '已复制!' : 'Copied!';
      setTimeout(() => { btn.textContent = I18N[curLang].ins_copy; }, 1600);
    }
  });

  const WECHAT_INSPECT_ITEM = {
    id: 'wechat-qr',
    shot: 'wechat-community-qr.png',
    cmd: 'PeaceClaude',
    en: {
      tag: 'WECHAT · COMMUNITY',
      title: 'PeaceClaude WeChat Community',
      desc: 'Scan with WeChat to add Tricky Monkey and send note "PeaceClaude" for a group invite, or follow @dreamflyer2026 on X.',
    },
    zh: {
      tag: '微信社群 · 扫码进群',
      title: 'PeaceClaude 微信交流群',
      desc: '使用微信扫描下方二维码添加作者 Tricky Monkey 并备注 "PeaceClaude" 受邀进群，也可在 X 关注 @dreamflyer2026。',
    },
  };

  $('btn-copy-wechat-note')?.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText('PeaceClaude'); } catch {}
    announce(curLang === 'zh' ? '已复制进群备注 PeaceClaude' : 'Copied group note: PeaceClaude');
    const btn = $('btn-copy-wechat-note');
    if (btn) {
      btn.textContent = curLang === 'zh' ? '已复制备注!' : 'Copied Note!';
      setTimeout(() => { btn.textContent = I18N[curLang].comm_btn_copy; }, 1600);
    }
  });

  $('btn-wechat-qr-card')?.addEventListener('click', (ev) => {
    openInspectModal(WECHAT_INSPECT_ITEM, ev.currentTarget);
  });

  $('btn-zoom-wechat')?.addEventListener('click', (ev) => {
    openInspectModal(WECHAT_INSPECT_ITEM, ev.currentTarget);
  });

  // Preload Inspect & Pocket images cleanly in background
  function preloadVisuals() {
    const paths = new Set([
      ...INSPECT_ITEMS.map((x) => x.shot),
      ...Object.values(POCKET_SCENARIOS).map((x) => x.shot),
      'ios-chat-new.png',
      'ios-fleet-conflict.png',
    ]);
    paths.forEach((shot) => {
      const img = new Image();
      img.src = 'assets/' + shot;
    });
  }

  let savedTheme = 'dark';
  let savedLang = 'en';
  try {
    savedTheme = localStorage.getItem('peaceclaude_site_theme') || 'dark';
    savedLang = localStorage.getItem('peaceclaude_site_lang') || 'en';
  } catch {}
  applyTheme(savedTheme);
  applyLang(savedLang);
  syncVersionUI();
  hydrateLatestRelease();
  preloadVisuals();
})();
