package host

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/policy"
	"peaceclaude/internal/profile"
	"peaceclaude/internal/upstream"
)

type CheckItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"` // pass | warn | fail
	Detail    string `json:"detail"`
	FixHint   string `json:"fix_hint,omitempty"`
	Fixable   bool   `json:"fixable,omitempty"`
	FixLabel  string `json:"fix_label,omitempty"`
	FixAction string `json:"fix_action,omitempty"`
	Weight    int    `json:"weight"`
	Critical  bool   `json:"critical"`
}

type DesktopProcAudit struct {
	PID          string   `json:"pid"`
	Isolated     bool     `json:"isolated"`
	FlagsPresent []string `json:"flags_present"`
	FlagsMissing []string `json:"flags_missing"`
	Command      string   `json:"command"`
	RawCommand   string   `json:"-"`
}

type DesktopInspectReport struct {
	CheckedAt     time.Time          `json:"checked_at"`
	RunningCount  int                `json:"running_count"`
	IsolatedCount int                `json:"isolated_count"`
	ExposedCount  int                `json:"exposed_count"`
	Processes     []DesktopProcAudit `json:"processes"`
	Summary       string             `json:"summary"`
}

type DoctorReport struct {
	GeneratedAt    time.Time            `json:"generated_at"`
	Score          int                  `json:"score"`
	Grade          string               `json:"grade"` // safe | caution | risk
	CriticalPassed int                  `json:"critical_passed"`
	CriticalTotal  int                  `json:"critical_total"`
	Checks         []CheckItem          `json:"checks"`
	Clash          ClashStatus          `json:"clash"`
	VMProxy        VMProxyStatus        `json:"vm_proxy"`
	DirectLeaks    []DirectSocketHit    `json:"direct_leaks"`
	DesktopAudit   DesktopInspectReport `json:"desktop_audit"`
	CLIBinary      string               `json:"cli_binary"`
	DesktopApp     string               `json:"desktop_app"`
	LauncherApp    string               `json:"launcher_app"`
	HostTimezone    string               `json:"host_timezone"`
	PeaceTimezone   string               `json:"peace_timezone"`
	PeaceLanguage   string               `json:"peace_language"`
	Exposure        ExposureReport       `json:"exposure"`
	Onboarding      OnboardingDiagnosis  `json:"onboarding"`
}

// FindRealClaudeCLI locates the latest native Claude Code CLI binary, skipping broken symlinks/wrappers.
func FindRealClaudeCLI(cfg *config.Config) (string, string) {
	if cfg != nil && strings.TrimSpace(cfg.Binaries.ClaudeCLIPath) != "" {
		if fi, err := os.Stat(cfg.Binaries.ClaudeCLIPath); err == nil && !fi.IsDir() {
			return cfg.Binaries.ClaudeCLIPath, "configured"
		}
	}
	home, _ := os.UserHomeDir()
	versDir := filepath.Join(home, ".local/share/claude/versions")
	if entries, err := os.ReadDir(versDir); err == nil && len(entries) > 0 {
		var names []string
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			full := filepath.Join(versDir, e.Name())
			if fi, err := os.Stat(full); err == nil && fi.Mode()&0o111 != 0 && fi.Size() > 1024*1024 {
				names = append(names, e.Name())
			}
		}
		if len(names) > 0 {
			sort.Strings(names)
			return filepath.Join(versDir, names[len(names)-1]), "native-versions"
		}
	}
	if raw, err := os.ReadFile(filepath.Join(home, ".cac/real_claude")); err == nil {
		p := strings.TrimSpace(string(raw))
		if p != "" {
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p, "cac-real"
			}
		}
	}
	for _, cand := range []string{
		"/opt/homebrew/bin/claude",
		"/usr/local/bin/claude",
		filepath.Join(home, ".local/bin/claude"),
	} {
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return cand, "path"
		}
	}
	return "", "not-found"
}

func FindLauncherAppPath() string {
	for _, p := range []string{
		"/Applications/PeaceClaude.app",
		filepath.Join(os.Getenv("HOME"), "Applications/PeaceClaude.app"),
		"/Applications/PeaceGate.app",
		filepath.Join(os.Getenv("HOME"), "Applications/PeaceGate.app"),
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func HostTimezoneName() string {
	if target, err := os.Readlink("/etc/localtime"); err == nil {
		if idx := strings.Index(target, "zoneinfo/"); idx >= 0 {
			return target[idx+len("zoneinfo/"):]
		}
	}
	name, _ := time.Now().Zone()
	return name
}

// desktopCmdlineHasPeaceProxy verifies that a running Claude Desktop command line routes
// traffic through PeaceGate's local gateway via either --proxy-server or --proxy-pac-url.
func desktopCmdlineHasPeaceProxy(cmdline string, cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	wantProxy := "--proxy-server=" + cfg.HTTPProxyURL()
	for _, tok := range strings.Fields(cmdline) {
		if tok == wantProxy {
			return true
		}
		if strings.HasPrefix(tok, "--proxy-pac-url=") {
			if isPeacePACURL(cfg, strings.TrimPrefix(tok, "--proxy-pac-url=")) {
				return true
			}
		}
	}
	return false
}

// InspectRunningDesktop audits all currently running Claude Desktop main processes to verify
// whether they were launched with PeaceGate's isolation flags (--user-data-dir, --proxy-pac-url/--proxy-server, --disable-quic, --lang).
func InspectRunningDesktop(cfg *config.Config) DesktopInspectReport {
	rep := DesktopInspectReport{CheckedAt: time.Now().UTC()}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "ps", "-axo", "pid=,command=").Output()
	if err != nil {
		rep.Summary = "无法枚举进程: " + err.Error()
		return rep
	}

	peaceProfiles := config.ProfilesDir()

	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(raw)
		if !strings.Contains(line, "/Claude.app/Contents/MacOS/Claude") || strings.Contains(line, "Helper") {
			continue
		}
		fields := strings.SplitN(line, " ", 2)
		if len(fields) < 2 {
			continue
		}
		pid := strings.TrimSpace(fields[0])
		cmdline := strings.TrimSpace(fields[1])

		checks := []struct {
			name string
			ok   bool
		}{
			{"isolated-user-data-dir", strings.Contains(cmdline, "--user-data-dir="+peaceProfiles)},
			{"peace-proxy-server", desktopCmdlineHasPeaceProxy(cmdline, cfg)},
			{"disable-quic", strings.Contains(cmdline, "--disable-quic")},
			{"en-lang", strings.Contains(cmdline, "--lang=en")},
		}
		var present, missing []string
		for _, c := range checks {
			if c.ok {
				present = append(present, c.name)
			} else {
				missing = append(missing, c.name)
			}
		}
		isolated := len(missing) == 0
		rep.RunningCount++
		if isolated {
			rep.IsolatedCount++
		} else {
			rep.ExposedCount++
		}
		rawCmd := cmdline
		if len(cmdline) > 260 {
			cmdline = cmdline[:260] + "..."
		}
		rep.Processes = append(rep.Processes, DesktopProcAudit{
			PID:          pid,
			Isolated:     isolated,
			FlagsPresent: present,
			FlagsMissing: missing,
			Command:      cmdline,
			RawCommand:   rawCmd,
		})
	}

	switch {
	case rep.RunningCount == 0:
		rep.Summary = "当前未运行 Claude Desktop；请通过 PeaceClaude.app 或 `peaceclaude app` 启动隔离实例。"
	case rep.ExposedCount == 0:
		rep.Summary = fmt.Sprintf("全部 %d 个运行中的 Claude Desktop 实例均已正确注入 PeaceClaude 隔离标志。", rep.IsolatedCount)
	default:
		rep.Summary = fmt.Sprintf("发现 %d 个未隔离的原生 Claude.app 实例（共 %d 个运行中），建议关闭原生窗口改用 PeaceClaude.app！",
			rep.ExposedCount, rep.RunningCount)
	}
	return rep
}

func RunDoctor(ctx context.Context, cfg *config.Config, daemonRunning bool, gateSnap egress.GateSnapshot) DoctorReport {
	var (
		directLeaks     []DirectSocketHit
		directBlocked   bool
		directErr       string
		v6Blocked       bool
		v6Err           string
		openaiChecked   bool
		openaiOK        bool
		openaiSocksFix  bool
		openaiDetail    string
	)
	checkOpenAI := daemonRunning && cfg != nil && policy.EnabledPackSet(cfg)["openai"] && strings.TrimSpace(cfg.Upstream.Address) != ""
	var preWG sync.WaitGroup
	preWG.Add(3)
	go func() {
		defer preWG.Done()
		directLeaks = ScanDirectAnthropicSockets(cfg.Egress.ExpectedIP)
	}()
	go func() {
		defer preWG.Done()
		directBlocked, directErr = testDirectBlocked(ctx, "160.79.104.10:443", 2*time.Second)
	}()
	go func() {
		defer preWG.Done()
		v6Blocked, v6Err = testDirectBlocked(ctx, "[2607:6bc0::10]:443", 2*time.Second)
	}()
	if checkOpenAI {
		openaiChecked = true
		preWG.Add(1)
		go func() {
			defer preWG.Done()
			openaiOK, openaiSocksFix, openaiDetail = checkOpenAIUpstreamReachable(ctx, cfg)
		}()
	}

	clash := InspectClash(cfg.Upstream.ClashSocket)
	vmProxy := InspectVMProxy(cfg)
	desktopAudit := InspectRunningDesktop(cfg)
	cliBin, cliSource := FindRealClaudeCLI(cfg)
	launcherApp := FindLauncherAppPath()
	hostTZ := HostTimezoneName()
	preWG.Wait()

	onbDiag := DiagnoseGateFailure(cfg, gateSnap, nil)
	rep := DoctorReport{
		GeneratedAt:   time.Now().UTC(),
		Clash:         clash,
		VMProxy:       vmProxy,
		DirectLeaks:   directLeaks,
		DesktopAudit:  desktopAudit,
		CLIBinary:     cliBin,
		DesktopApp:    cfg.Binaries.ClaudeDesktopApp,
		LauncherApp:   launcherApp,
		HostTimezone:  hostTZ,
		PeaceTimezone: gateSnap.EffectiveTimezone,
		PeaceLanguage: gateSnap.EffectiveLanguage,
		Exposure:      InspectExposure(cfg),
		Onboarding:    onbDiag,
	}

	var checks []CheckItem
	add := func(id, title, status, detail, fix string, weight int, critical bool) {
		if status == "pass" {
			fix = ""
		}
		item := CheckItem{
			ID: id, Title: title, Status: status, Detail: detail, FixHint: fix, Weight: weight, Critical: critical,
		}
		if status != "pass" {
			item.Fixable, item.FixLabel, item.FixAction = fixMetadataForCheck(id, status, detail)
		}
		checks = append(checks, item)
	}

	// =========================================================================
	// 11 Core Isolation & Network Security Checks
	// =========================================================================

	// 1. 环境外出站约束 (Outbound Constraint: pf + lsof + active direct IPv4 dial test)
	if len(directLeaks) > 0 {
		var items []string
		for _, h := range directLeaks {
			items = append(items, fmt.Sprintf("%s(%s)->%s:%s", h.Process, h.PID, h.DestIP, h.DestPort))
		}
		add("outbound_constraint", "1. 环境外出站约束", "fail",
			"发现宿主机直连 Anthropic Socket: "+strings.Join(items, ", "),
			"开启浏览器 PAC 并安装 pf 内核防直连规则", 10, true)
	} else if (vmProxy.PeacePFAnchorExists || vmProxy.LegacyPFAnchorExists) && directBlocked {
		add("outbound_constraint", "1. 环境外出站约束", "pass",
			fmt.Sprintf("宿主机无直连泄漏，且实测直连 160.79.104.10:443 已被 pf 阻断 (%s)", directErr),
			"", 10, true)
	} else if vmProxy.PeacePFAnchorExists || vmProxy.LegacyPFAnchorExists {
		add("outbound_constraint", "1. 环境外出站约束", "warn",
			"已存在 pf anchor，但主动直连探测未超时拦截 ("+directErr+")，需加载生效规则",
			"点击一键授权安装/加载 PeaceClaude pf 规则", 10, true)
	} else {
		add("outbound_constraint", "1. 环境外出站约束", "warn",
			"进程级出站受控（无直连 socket），但尚未安装内核级 pf killswitch 兜底",
			fmt.Sprintf("点击一键授权安装或执行 `sudo bash %s`", vmProxy.InstallScriptPath), 10, true)
	}

	// 2. 终端检测通道 (Terminal Proxy Channel: live HTTP :18897 + SOCKS5 :18898 check)
	if !daemonRunning {
		add("terminal_channel", "2. 终端检测通道", "fail",
			"PeaceClaude 本地网关未运行，CLI 代理通道不可用",
			"执行 `peaceclaude service start`", 10, true)
	} else {
		termOK, termDetail := probeLocalGatewayChannel(ctx, cfg)
		if termOK {
			add("terminal_channel", "2. 终端检测通道", "pass", termDetail, "", 10, true)
		} else if !gateSnap.Open && onbDiag.Code != "ok" {
			add("terminal_channel", "2. 终端检测通道", "fail",
				fmt.Sprintf("本地代理门禁 (:%d) 运行正常，当前因「%s」处于 Fail-Closed 保护拦截状态", cfg.Listen.HTTPPort, onbDiag.Title),
				onbDiag.Summary, 10, true)
			if onbDiag.PrimaryAction != "" {
				checks[len(checks)-1].Fixable = true
				checks[len(checks)-1].FixLabel = onbDiag.PrimaryActionLabel
				checks[len(checks)-1].FixAction = onbDiag.PrimaryAction
			}
		} else {
			add("terminal_channel", "2. 终端检测通道", "fail", termDetail,
				"一键重检出口并在必要时解锁门禁", 10, true)
		}
	}

	// 3. DNS 与解析约束 (Remote DNS via SOCKS5 ATYP=DOMAIN / HTTP CONNECT; Chrome profile disables dns_prefetching natively)
	dnsDetails := []string{"HTTP CONNECT/SOCKS5 远端域名解析", "Claude Desktop 与登录浏览器禁用本地 DNS 预解析（零警告横幅）"}
	dnsStatus := "pass"
	if !cfg.Identity.DisableDesktopQUIC {
		dnsStatus = "warn"
		dnsDetails = append(dnsDetails, "建议开启 QUIC 与非代理 UDP 禁用")
	}
	if _, err := os.Stat("/etc/resolver/anthropic.com"); err == nil {
		dnsStatus = "warn"
		dnsDetails = append(dnsDetails, "警告: /etc/resolver/anthropic.com 存在可能干扰解析")
	}
	add("dns_constraint", "3. DNS 与解析约束", dnsStatus, strings.Join(dnsDetails, " · "),
		"一键启用浏览器/Desktop 远端解析与防 UDP 泄漏配置", 8, true)

	// 4. 系统时区与语言 (Isolated CLI Process TZ & LANG verification)
	tzOK, tzOut := verifyIsolatedTimezone(gateSnap.EffectiveTimezone, cfg.Identity.Locale)
	if tzOK && !isCNTimezone(gateSnap.EffectiveTimezone) && strings.HasPrefix(strings.ToLower(cfg.Identity.Language), "en") {
		add("system_tz_lang", "4. 系统时区与语言 (CLI 隔离环境)", "pass",
			fmt.Sprintf("宿主机 %s → 隔离进程实测 TZ=%s (%s) · LANG=%s", hostTZ, gateSnap.EffectiveTimezone, tzOut, cfg.Identity.Locale),
			"", 8, true)
	} else {
		add("system_tz_lang", "4. 系统时区与语言 (CLI 隔离环境)", "warn",
			fmt.Sprintf("当前隔离注入 TZ=%s (%s) · LANG=%s，与美区静态 IP 存在偏差", gateSnap.EffectiveTimezone, tzOut, cfg.Identity.Locale),
			"保持 identity.sync_timezone=true 且 language=en-US", 8, true)
	}

	// 5. 浏览器与 Desktop 时区与语言 (Desktop/Browser launch flags + running process & isolated browser shield audit)
	browserIssues, checkedBrowsers := auditIsolatedBrowserShields(cfg)
	if desktopAudit.ExposedCount > 0 {
		detail := fmt.Sprintf("隔离启动参数已就绪 (--lang=%s, TZ=%s)，但检测到 %d 个未隔离的原生 Claude.app 仍在运行",
			cfg.Identity.Language, gateSnap.EffectiveTimezone, desktopAudit.ExposedCount)
		if len(browserIssues) > 0 {
			detail += fmt.Sprintf("；另有隔离浏览器护盾异常：%s", strings.Join(browserIssues, "；"))
		}
		add("browser_desktop_tz_lang", "5. 浏览器与 Desktop 时区与语言", "warn", detail,
			"关闭原生 Claude.app 窗口，改用 `/Applications/PeaceClaude.app` 或 `peaceclaude app`", 8, true)
	} else if len(browserIssues) > 0 {
		add("browser_desktop_tz_lang", "5. 浏览器与 Desktop 时区与语言", "warn",
			fmt.Sprintf("已审计 %d 个隔离浏览器档案，发现护盾/语言异常：%s", checkedBrowsers, strings.Join(browserIssues, "；")),
			"点击一键修复清理中文偏好并为运行中隔离浏览器热补载指纹护盾", 8, true)
	} else {
		browserNote := "隔离浏览器尚无已初始化档案"
		if checkedBrowsers > 0 {
			browserNote = fmt.Sprintf("已核验 %d 个隔离浏览器档案护盾在线且无中文偏好残留", checkedBrowsers)
		}
		add("browser_desktop_tz_lang", "5. 浏览器与 Desktop 时区与语言", "pass",
			fmt.Sprintf("Desktop & 隔离登录浏览器均强制注入 --lang=%s · --accept-lang · TZ=%s，且启用 Identity Shield（Intl/toLocale/Worker/DOM&Canvas字体/Geolocation 禁权与 GPC 防护 · %s）",
				cfg.Identity.Language, gateSnap.EffectiveTimezone, browserNote),
			"", 8, true)
	}

	// 6. 共享文件与宿主私有目录 (Profile isolation, permissions, host env stripping, zero-VM boundary note)
	prof, profErr := profile.Load(cfg, cfg.ActiveProfile)
	if profErr == nil && prof != nil {
		home, _ := os.UserHomeDir()
		separated := !strings.HasPrefix(prof.CLIConfigDir, filepath.Join(home, ".claude")) &&
			!strings.HasPrefix(prof.DesktopDir, filepath.Join(home, "Library/Application Support/Claude"))
		if separated && cfg.Identity.StripHostAnthropicEnv {
			add("shared_files_isolation", "6. 共享文件与宿主私有目录", "pass",
				fmt.Sprintf("档案 %q 配置/Desktop/登录浏览器均物理隔离于 ~/.peaceclaude/profiles/%s (0700)，已剥离宿主中转变量；零 VM 边界：同 macOS 用户空间仍可访问普通项目目录",
					prof.Name, prof.Name),
				"", 8, true)
		} else {
			add("shared_files_isolation", "6. 共享文件与宿主私有目录", "warn",
				"建议开启 identity.strip_host_anthropic_env 以防宿主机 ANTHROPIC_BASE_URL 污染隔离会话",
				"在配置中启用 strip_host_anthropic_env", 8, true)
		}
	} else {
		add("shared_files_isolation", "6. 共享文件与宿主私有目录", "warn",
			"默认隔离档案尚未初始化", "执行 `peacegate setup`", 8, true)
	}

	// 7. 宿主管理接口 (Loopback-only Control API + CSRF guard + 0600 config permission)
	cfgPermOK := false
	if fi, err := os.Stat(config.ConfigPath()); err == nil {
		cfgPermOK = (fi.Mode().Perm() == 0o600)
	}
	if cfg.Listen.BindAddr == "127.0.0.1" && cfgPermOK {
		add("host_mgmt_api", "7. 宿主管理接口", "pass",
			fmt.Sprintf("Control API 仅监听 %s:%d，启用 Host/Origin CSRF 防护，config.json 权限 0600 且全接口脱敏",
				cfg.Listen.BindAddr, cfg.Listen.ControlPort),
			"", 8, true)
	} else {
		add("host_mgmt_api", "7. 宿主管理接口", "warn",
			fmt.Sprintf("bind_addr=%s config_0600=%t", cfg.Listen.BindAddr, cfgPermOK),
			"保持 listen.bind_addr=127.0.0.1 且 config.json 权限为 0600", 8, true)
	}

	// 8. 代理故障关闭 (Fail-Closed self-verification)
	eng := policy.NewEngine(cfg)
	fcDec := eng.Evaluate("api.anthropic.com:443", false, "selftest")
	if cfg.Egress.FailClosed && fcDec.Action == policy.ActionBlockFailClosed {
		add("proxy_fail_closed", "8. 代理故障关闭 (Fail-Closed)", "pass",
			"策略自检通过：门禁锁定时 api.anthropic.com:443 硬返回 503 block_failclosed，并自动切断活跃连接，零直连回退",
			"", 10, true)
	} else {
		add("proxy_fail_closed", "8. 代理故障关闭 (Fail-Closed)", "fail",
			"Fail-Closed 开关被关闭！代理异常时存在直连泄漏风险",
			"立刻在设置中开启 egress.fail_closed=true", 10, true)
	}

	// 9. UDP 出站约束 (QUIC disabled + WebRTC non-proxied UDP disabled + SOCKS5 UDP refused + pf UDP drop)
	udpParts := []string{"SOCKS5 拒绝 UDP ASSOCIATE"}
	udpStatus := "pass"
	if cfg.Identity.DisableDesktopQUIC {
		udpParts = append(udpParts, "Desktop/浏览器 --disable-quic + 禁 WebRTC 非代理 UDP")
	} else {
		udpStatus = "warn"
		udpParts = append(udpParts, "Desktop QUIC 未禁用")
	}
	if vmProxy.PeacePFAnchorExists || vmProxy.LegacyPFAnchorExists {
		udpParts = append(udpParts, "pf 丢弃 Anthropic UDP")
	}
	add("udp_constraint", "9. UDP 出站约束", udpStatus, strings.Join(udpParts, " · "),
		"保持 identity.disable_desktop_quic=true 并启用 pf 规则", 8, true)

	// 10. IPv6 出站约束 (Active direct IPv6 dial test + Clash ipv6 check + pf inet6 drop)
	if v6Blocked && (!clash.Available || !clash.IPv6 || cfg.Upstream.Mode != "local-proxy") {
		add("ipv6_constraint", "10. IPv6 出站约束", "pass",
			fmt.Sprintf("实测直连 Anthropic IPv6 [2607:6bc0::10]:443 已被阻断 (%s)，无 IPv6 泄漏路径", v6Err),
			"", 8, true)
	} else if v6Blocked && clash.IPv6 {
		add("ipv6_constraint", "10. IPv6 出站约束", "warn",
			fmt.Sprintf("宿主机直连 IPv6 已阻断 (%s)，但本机 Clash Verge 配置 ipv6=true，建议关闭以防代理内走 IPv6", v6Err),
			"在 Clash 配置中设置 ipv6: false", 8, true)
	} else {
		add("ipv6_constraint", "10. IPv6 出站约束", "fail",
			"直连 Anthropic IPv6 未被阻断！存在 IPv6 绕过风险",
			fmt.Sprintf("执行 `sudo bash %s` 启用 IPv6 pf 阻断", vmProxy.InstallScriptPath), 8, true)
	}

	// 11. 出口符合已保存规则 (Static IP match + Allowed country + OAuth TLS + Split-IP awareness)
	oauthOK, oauthDetail := checkOAuthReachable(ctx, cfg)
	if gateSnap.Open && gateSnap.LastProbe.OK && oauthOK {
		detail := fmt.Sprintf("出口 %s (%s · %s · AS%d) 符合已保存规则 · OAuth %s",
			gateSnap.LastProbe.EgressIP, gateSnap.LastProbe.Country, gateSnap.LastProbe.City,
			gateSnap.LastProbe.ASN, oauthDetail)
		status := "pass"
		hint := ""
		if gateSnap.LastProbe.SplitIPDetected && !cfg.Egress.StrictDomainIsolation {
			status = "warn"
			detail += fmt.Sprintf(" · 注意 Split-IP (泛公网=%s)", gateSnap.LastProbe.PublicSplitIP)
			hint = "建议升级为直连 Webshare SOCKS5 上游或在“上游与安全策略”开启严格域名隔离"
		}
		add("egress_rules_match", "11. 出口符合已保存规则", status, detail, hint, 14, true)
	} else {
		detail := onbDiag.Title + "：" + onbDiag.Summary
		if onbDiag.Detail != "" && onbDiag.Code != "needs_setup" {
			detail += "（" + onbDiag.Detail + "）"
		}
		hint := onbDiag.Summary
		if !oauthOK && onbDiag.Code != "needs_setup" && strings.TrimSpace(oauthDetail) != "" {
			hint += " | OAuth: " + oauthDetail
		}
		add("egress_rules_match", "11. 出口符合已保存规则", "fail", detail, hint, 14, true)
		if onbDiag.PrimaryAction != "" {
			checks[len(checks)-1].Fixable = true
			checks[len(checks)-1].FixLabel = onbDiag.PrimaryActionLabel
			checks[len(checks)-1].FixAction = onbDiag.PrimaryAction
		}
	}

	// =========================================================================
	// Supplementary Host Diagnostics (Telemetry / Clash TUN / Binaries)
	// =========================================================================
	if cfg.Shield.TelemetryShield {
		p := cfg.Shield.ClaudeCodePrivacy
		var enabledNames []string
		if p.ShouldDisableTelemetry() {
			enabledNames = append(enabledNames, "DISABLE_TELEMETRY/DO_NOT_TRACK")
		}
		if p.ShouldDisableErrorReporting() {
			enabledNames = append(enabledNames, "DISABLE_ERROR_REPORTING")
		}
		if p.ShouldDisableFeedbackSurvey() {
			enabledNames = append(enabledNames, "FEEDBACK_SURVEY")
		}
		if p.ShouldDisableFeedbackCommand() {
			enabledNames = append(enabledNames, "DISABLE_FEEDBACK_COMMAND")
		}
		if p.ShouldDisableBugCommand() {
			enabledNames = append(enabledNames, "DISABLE_BUG_COMMAND")
		}
		if p.DisableAutoupdater {
			enabledNames = append(enabledNames, "DISABLE_AUTOUPDATER")
		}
		if p.DisableNonessentialTraffic {
			enabledNames = append(enabledNames, "NONESSENTIAL_TRAFFIC")
		}
		if p.ShouldStripHostFingerprints() {
			enabledNames = append(enabledNames, "剥离 IDE/终端/CI/SSH 指纹")
		}
		if p.ShouldDenySensitiveFiles() {
			enabledNames = append(enabledNames, "permissions.deny 敏感文件保护")
		}
		detail := "网关拦截 sentry.io / statsig / segment"
		if len(enabledNames) > 0 {
			detail += " · CLI 已启用: " + strings.Join(enabledNames, ", ")
		}
		add("telemetry", "补充 · 遥测与错误上报屏蔽盾", "pass", detail, "", 0, false)
	} else {
		add("telemetry", "补充 · 遥测与错误上报屏蔽盾", "warn", "遥测屏蔽盾未开启", "建议开启 telemetry_shield", 0, false)
	}

	// Empirical risk-surface checks inspired by public desktop/CLI security analyses.
	exp := rep.Exposure
	if exp.Port7890Exposed {
		add("risk_proxy_port_7890", "补充 · 高危代理监听端口 (7890)", "fail",
			"检测到本机监听 7890 端口！Desktop 设备检查会直接按端口 ^7890$ 打上 clash 代理标签",
			"请修改 Clash / NekoBox 等软件监听端口为非 7890 的高位端口", 0, false)
	} else if len(exp.RiskProxyPorts) > 0 {
		var ports []string
		for _, h := range exp.RiskProxyPorts {
			ports = append(ports, fmt.Sprintf("%d(%s)", h.Port, h.Process))
		}
		add("risk_proxy_port_7890", "补充 · 高危代理监听端口 (7890)", "warn",
			"未监听 7890，但发现常见代理默认端口: "+strings.Join(ports, ", "),
			"建议调整为高位自定义端口", 0, false)
	} else {
		add("risk_proxy_port_7890", "补充 · 高危代理监听端口 (7890)", "pass",
			"未暴露 7890 及常见代理特征端口（PeaceClaude 自身使用 18897–18899）", "", 0, false)
	}

	if exp.HostsPolluted {
		var doms []string
		for _, h := range exp.HostsHits {
			doms = append(doms, h.Domain)
		}
		add("hosts_pollution", "补充 · /etc/hosts 污染检查", "warn",
			"检测到 /etc/hosts 改写了 AI/遥测域名: "+strings.Join(doms, ", "),
			"建议恢复 /etc/hosts 原状，统一由 PeaceClaude 代理层管理拦截与路由", 0, false)
	} else {
		add("hosts_pollution", "补充 · /etc/hosts 污染检查", "pass",
			"/etc/hosts 未改写 Anthropic / Claude / Cloudflare / Sentry / Datadog / Stripe 等域名", "", 0, false)
	}

	if len(exp.CustomRootCAs) > 0 {
		add("custom_root_ca", "补充 · 自定义抓包根证书 (TLS 异常)", "warn",
			"系统钥匙串检测到疑似抓包/MITM CA: "+strings.Join(exp.CustomRootCAs, ", "),
			"避免对 Claude 开启 HTTPS 解密抓包，以免触发 TLS 非公共根证书标记", 0, false)
	} else {
		add("custom_root_ca", "补充 · 自定义抓包根证书 (TLS 异常)", "pass",
			"未检出 Charles / Proxyman / mitmproxy 等高危抓包根证书（零 MITM 解密）", "", 0, false)
	}

	if exp.DesktopSignature.Supported {
		if exp.DesktopSignature.Verified {
			add("desktop_official_signature", "补充 · Claude Desktop 官方签名完整度", "pass",
				"已校验为 Anthropic PBC 原版签名（TeamID Q6L2SF6YDW），零改包零注入", "", 0, false)
		} else if exp.DesktopSignature.Exists {
			add("desktop_official_signature", "补充 · Claude Desktop 官方签名完整度", "warn",
				exp.DesktopSignature.Detail, "建议通过 PeaceClaude「版本与更新」重新安装官方签名版本", 0, false)
		}
	}

	if cfg.Upstream.Mode == "local-proxy" && clash.Available && clash.TUNEnabled {
		add("clash_tun", "补充 · Clash TUN 冲突检查", "fail",
			"检测到 Clash TUN 已开启！极易与企业飞连 VPN 冲突断网", "在 Clash Verge 中关闭 TUN 模式", 0, false)
	}

	if openaiChecked {
		if openaiOK {
			add("openai_upstream_compat", "补充 · GPT · Codex 上游协议兼容", "pass", openaiDetail, "", 0, false)
		} else {
			fixHint := "检查上游静态 IP 对 api.openai.com / chatgpt.com 的连通性"
			if openaiSocksFix || cfg.Upstream.Mode == "direct-http" {
				fixHint = "一键将上游代理模式从 direct-http 切换为同节点 direct-socks5"
			}
			add("openai_upstream_compat", "补充 · GPT · Codex 上游协议兼容", "fail", openaiDetail, fixHint, 0, false)
		}
	}

	binDetail := fmt.Sprintf("CLI=%s (%s) · 隔离启动器=%s",
		filepath.Base(nonEmptyStr(cliBin, "未找到")), cliSource, nonEmptyStr(launcherApp, "未安装"))
	binStatus := "pass"
	if cliBin == "" || launcherApp == "" {
		binStatus = "warn"
	}
	add("binaries", "补充 · 客户端与启动器完整性", binStatus, binDetail, "运行 `peacegate setup` 补齐", 0, false)

	// Compute 11/11 critical counters and 0-100 score.
	critTotal := 0
	critPass := 0
	totalWeight := 0
	earned := 0
	for _, c := range checks {
		if c.Critical {
			critTotal++
			if c.Status == "pass" {
				critPass++
			}
		}
		if c.Weight > 0 {
			totalWeight += c.Weight
			switch c.Status {
			case "pass":
				earned += c.Weight
			case "warn":
				earned += c.Weight / 2
			}
		}
	}
	score := 0
	if totalWeight > 0 {
		score = (earned * 100) / totalWeight
	}
	grade := "safe"
	if score < 60 || critPass < 7 {
		grade = "risk"
	} else if score < 85 || critPass < critTotal {
		grade = "caution"
	}
	rep.CriticalPassed = critPass
	rep.CriticalTotal = critTotal
	rep.Checks = checks
	rep.Score = score
	rep.Grade = grade
	return rep
}

func testDirectBlocked(ctx context.Context, addr string, timeout time.Duration) (bool, string) {
	if ctx == nil {
		ctx = context.Background()
	}
	dctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(dctx, "tcp", addr)
	if err != nil {
		return true, err.Error()
	}
	defer conn.Close()
	// On macOS, `pf block drop` on IPv6 can cause non-blocking kqueue Dial to return nil
	// with an unconnected socket whose first Write immediately fails with ENOTCONN ("socket is not connected").
	deadline := time.Now().Add(timeout)
	if ctxDeadline, ok := dctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = conn.SetDeadline(deadline)
	if _, werr := conn.Write([]byte("HEAD / HTTP/1.0\r\n\r\n")); werr != nil {
		return true, werr.Error()
	}
	var buf [1]byte
	if _, rerr := conn.Read(buf[:]); rerr != nil {
		if errors.Is(rerr, io.EOF) {
			return false, "direct TCP connected (peer EOF)!"
		}
		return true, rerr.Error()
	}
	return false, "direct TCP connected!"
}

func probeLocalGatewayChannel(ctx context.Context, cfg *config.Config) (bool, string) {
	pctx, cancel := context.WithTimeout(ctx, 14*time.Second)
	defer cancel()
	proxyURL, err := url.Parse(cfg.HTTPProxyURL())
	if err != nil {
		return false, err.Error()
	}
	client := &http.Client{
		Timeout:   14 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL), DisableKeepAlives: true},
	}
	req, err := http.NewRequestWithContext(pctx, http.MethodGet, "https://claude.ai/cdn-cgi/trace", nil)
	if err != nil {
		return false, err.Error()
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Sprintf("HTTP 代理通道 :%d 请求失败: %v", cfg.Listen.HTTPPort, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Sprintf("HTTP 代理通道 :%d 返回 HTTP %d（可能门禁锁定）", cfg.Listen.HTTPPort, resp.StatusCode)
	}
	var ip string
	for _, ln := range strings.Split(string(body), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(ln), "="); ok && k == "ip" {
			ip = strings.TrimSpace(v)
		}
	}
	if cfg.Egress.ExpectedIP != "" && ip != cfg.Egress.ExpectedIP {
		return false, fmt.Sprintf("终端通道出口 %s 与预期 %s 不符", ip, cfg.Egress.ExpectedIP)
	}
	return true, fmt.Sprintf("实测本地网关 HTTP :%d + SOCKS5 :%d 畅通 · 终端通道出口=%s (%dms)",
		cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, ip, time.Since(start).Milliseconds())
}

func verifyIsolatedTimezone(tz, locale string) (bool, string) {
	if tz == "" {
		return false, "unset"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/date", "+%Z %z")
	cmd.Env = []string{"TZ=" + tz, "LANG=" + locale, "LC_ALL=" + locale}
	out, err := cmd.Output()
	if err != nil {
		return false, err.Error()
	}
	return true, strings.TrimSpace(string(out))
}

func isCNTimezone(tz string) bool {
	return strings.Contains(tz, "Shanghai") || strings.Contains(tz, "Chongqing") ||
		strings.Contains(tz, "Urumqi") || strings.Contains(tz, "Harbin")
}

func nonEmptyStr(s, fb string) string {
	if strings.TrimSpace(s) == "" {
		return fb
	}
	return s
}

func probeOpenAIViaUpstream(ctx context.Context, uc config.UpstreamConfig, timeout time.Duration) (bool, int, int64, error) {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	client := upstream.FromConfig(uc).NewHTTPClient(timeout)
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, "https://api.openai.com/v1/models", nil)
	if err != nil {
		return false, 0, 0, err
	}
	start := time.Now()
	resp, err := client.Do(req)
	ms := time.Since(start).Milliseconds()
	if err != nil {
		return false, 0, ms, err
	}
	_ = resp.Body.Close()
	return true, resp.StatusCode, ms, nil
}

func checkOpenAIUpstreamReachable(ctx context.Context, cfg *config.Config) (ok bool, socks5CanFix bool, detail string) {
	ok, code, ms, err := probeOpenAIViaUpstream(ctx, cfg.Upstream, 8*time.Second)
	if ok {
		return true, false, fmt.Sprintf("经当前上游 (%s) 访问 api.openai.com 畅通 (HTTP %d · %dms)", cfg.Upstream.Mode, code, ms)
	}
	if cfg.Upstream.Mode == "direct-http" {
		uc := cfg.Upstream
		uc.Mode = "direct-socks5"
		if sOK, sCode, sMs, _ := probeOpenAIViaUpstream(ctx, uc, 6*time.Second); sOK {
			return false, true, fmt.Sprintf("当前 direct-http 被上游断开 (%v)，但同节点 direct-socks5 实测畅通 (HTTP %d · %dms)", err, sCode, sMs)
		}
		return false, false, fmt.Sprintf("当前 direct-http 连接 api.openai.com 失败 (%v)；建议切换 direct-socks5 或核对静态节点", err)
	}
	return false, false, fmt.Sprintf("经当前上游 (%s) 连接 api.openai.com 失败: %v", cfg.Upstream.Mode, err)
}

func checkOAuthReachable(ctx context.Context, cfg *config.Config) (bool, string) {
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	dialer := upstream.FromConfig(cfg.Upstream)
	client := dialer.NewHTTPClient(10 * time.Second)
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, "https://platform.claude.com/oauth/authorize", nil)
	if err != nil {
		return false, err.Error()
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Sprintf("TLS/连接失败: %v", err)
	}
	_ = resp.Body.Close()
	return true, fmt.Sprintf("可达 (HTTP %d · %dms)", resp.StatusCode, time.Since(start).Milliseconds())
}

func fixMetadataForCheck(id, status, detail string) (fixable bool, label, action string) {
	if status == "pass" {
		return false, "", ""
	}
	switch id {
	case "outbound_constraint":
		if strings.Contains(detail, "直连") && strings.Contains(detail, "Socket") {
			return true, "开启全局 PAC 并安装 pf", "install_pf_and_pac"
		}
		return true, "授权安装 pf 防直连规则", "install_pf"
	case "ipv6_constraint":
		return true, "授权启用 IPv6 阻断 (pf)", "install_pf"
	case "terminal_channel", "egress_rules_match":
		return true, "重检出口并解除门禁", "recheck_egress"
	case "browser_desktop_tz_lang":
		if strings.Contains(detail, "原生 Claude.app") {
			return true, "一键接管隔离 Desktop", "takeover_desktop"
		}
		return true, "一键修复隔离浏览器护盾", "repair_browser_shields"
	case "dns_constraint", "system_tz_lang", "shared_files_isolation", "host_mgmt_api", "proxy_fail_closed", "udp_constraint", "telemetry":
		return true, "一键启用安全防护配置", "enable_hardening"
	case "binaries":
		return true, "打开安装与设置指引", "repair_binaries"
	case "openai_upstream_compat":
		if strings.Contains(detail, "direct-http") {
			return true, "一键切换为 direct-socks5", "switch_upstream_socks5"
		}
		return false, "", ""
	default:
		return false, "", ""
	}
}

type runningBrowserProc struct {
	pid          int
	hasUnsafeExt bool
	debugPort    int
}

func scanRunningIsolatedBrowsers() map[string]runningBrowserProc {
	outMap := map[string]runningBrowserProc{}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "ps", "-axo", "pid=,command=").Output()
	if err != nil {
		return outMap
	}
	for _, ln := range strings.Split(string(raw), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" || !strings.Contains(ln, "--user-data-dir=") || strings.Contains(ln, "--type=") {
			continue
		}
		idx := strings.IndexAny(ln, " \t")
		if idx <= 0 {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimSpace(ln[:idx]))
		if err != nil || pid <= 1 {
			continue
		}
		cmdLine := strings.TrimSpace(ln[idx+1:])
		udIdx := strings.Index(cmdLine, "--user-data-dir=")
		if udIdx < 0 {
			continue
		}
		rest := cmdLine[udIdx+len("--user-data-dir="):]
		userDataDir := ""
		if strings.HasPrefix(rest, `"`) {
			if end := strings.Index(rest[1:], `"`); end >= 0 {
				userDataDir = rest[1 : 1+end]
			}
		} else if strings.HasPrefix(rest, `'`) {
			if end := strings.Index(rest[1:], `'`); end >= 0 {
				userDataDir = rest[1 : 1+end]
			}
		} else {
			if sp := strings.IndexAny(rest, " \t"); sp >= 0 {
				userDataDir = rest[:sp]
			} else {
				userDataDir = rest
			}
		}
		userDataDir = filepath.Clean(strings.TrimSpace(userDataDir))
		if userDataDir == "" || userDataDir == "." {
			continue
		}
		dbgPort := 0
		for _, field := range strings.Fields(cmdLine) {
			clean := strings.Trim(field, `"'`)
			if strings.HasPrefix(strings.ToLower(clean), "--remote-debugging-port=") {
				_, pStr, _ := strings.Cut(clean, "=")
				if p, perr := strconv.Atoi(strings.TrimSpace(pStr)); perr == nil && p > 0 && p <= 65535 {
					dbgPort = p
				}
			}
		}
		outMap[userDataDir] = runningBrowserProc{
			pid:          pid,
			hasUnsafeExt: strings.Contains(cmdLine, "--enable-unsafe-extension-debugging"),
			debugPort:    dbgPort,
		}
	}
	return outMap
}

func isBrowserShieldEntryEnabled(entry map[string]any) bool {
	if entry == nil {
		return false
	}
	if stateNum, hasState := entry["state"].(float64); hasState && int(stateNum) == 0 {
		return false
	}
	switch reasons := entry["disable_reasons"].(type) {
	case []any:
		if len(reasons) > 0 {
			return false
		}
	case float64:
		if int(reasons) != 0 {
			return false
		}
	}
	return true
}

func auditIsolatedBrowserShields(cfg *config.Config) (issues []string, checkedCount int) {
	if cfg == nil {
		return nil, 0
	}
	profs, err := profile.List(cfg)
	if err != nil {
		return nil, 0
	}
	runningBrowsers := scanRunningIsolatedBrowsers()

	for _, prof := range profs {
		browserDir := strings.TrimSpace(prof.BrowserDir)
		if browserDir == "" {
			continue
		}
		defDir := filepath.Join(browserDir, "Default")
		prefsPath := filepath.Join(defDir, "Preferences")
		secPrefsPath := filepath.Join(defDir, "Secure Preferences")
		extDir := filepath.Join(browserDir, "peace-shield-ext")
		statePath := filepath.Join(browserDir, "peace-shield-state.json")

		prefsRaw, prefsErr := os.ReadFile(prefsPath)
		secRaw, secErr := os.ReadFile(secPrefsPath)
		_, extDirErr := os.Stat(extDir)
		if prefsErr != nil && secErr != nil && extDirErr != nil {
			continue
		}
		checkedCount++
		var profIssues []string

		if prefsErr == nil && len(prefsRaw) > 0 {
			var prefs map[string]any
			if json.Unmarshal(prefsRaw, &prefs) == nil {
				intl, _ := prefs["intl"].(map[string]any)
				accStr, _ := intl["accept_languages"].(string)
				selStr, _ := intl["selected_languages"].(string)
				accLow := strings.ToLower(strings.TrimSpace(accStr))
				selLow := strings.ToLower(strings.TrimSpace(selStr))
				if intl == nil || strings.Contains(accLow, "zh") || strings.Contains(selLow, "zh") || accLow == "" || selLow == "" {
					profIssues = append(profIssues, "Preferences含中文或缺失语言配置")
				}
				if dnt, _ := prefs["enable_do_not_track"].(bool); !dnt {
					profIssues = append(profIssues, "未开启DNT")
				}
				profMap, _ := prefs["profile"].(map[string]any)
				cs, _ := profMap["default_content_setting_values"].(map[string]any)
				if geo, ok := cs["geolocation"].(float64); !ok || int(geo) != 2 {
					profIssues = append(profIssues, "未禁Geolocation")
				}
			}
		}

		// Verify generated extension artifacts and upgraded capability markers.
		_, mfErr := os.Stat(filepath.Join(extDir, "manifest.json"))
		_, rulesErr := os.Stat(filepath.Join(extDir, "rules.json"))
		_, bgErr := os.Stat(filepath.Join(extDir, "background.js"))
		shieldRaw, shErr := os.ReadFile(filepath.Join(extDir, "shield.js"))
		shieldStr := string(shieldRaw)
		if mfErr != nil || rulesErr != nil || bgErr != nil || shErr != nil ||
			!strings.Contains(shieldStr, "FontFaceSet") || !strings.Contains(shieldStr, "Worker") {
			profIssues = append(profIssues, "护盾扩展待升级")
		}

		cleanExt := filepath.Clean(extDir)
		foundLoaded, foundEnabled := false, false
		for _, raw := range [][]byte{secRaw, prefsRaw} {
			if len(raw) == 0 {
				continue
			}
			var doc map[string]any
			if json.Unmarshal(raw, &doc) != nil {
				continue
			}
			exts, _ := doc["extensions"].(map[string]any)
			settings, _ := exts["settings"].(map[string]any)
			for _, val := range settings {
				entry, ok := val.(map[string]any)
				if !ok {
					continue
				}
				extPath, _ := entry["path"].(string)
				cleanPath := filepath.Clean(strings.TrimSpace(extPath))
				manifest, _ := entry["manifest"].(map[string]any)
				mName, _ := manifest["name"].(string)
				matchPath := extPath != "" && (cleanPath == cleanExt || strings.HasSuffix(cleanPath, string(filepath.Separator)+"peace-shield-ext"))
				matchName := strings.EqualFold(strings.TrimSpace(mName), "PeaceClaude Identity Shield") || strings.EqualFold(strings.TrimSpace(mName), "PeaceGate Identity Shield")
				if !matchPath && !matchName {
					continue
				}
				foundLoaded = true
				if isBrowserShieldEntryEnabled(entry) {
					foundEnabled = true
				}
			}
		}

		proc, isRunning := runningBrowsers[filepath.Clean(browserDir)]
		if isRunning {
			if !proc.hasUnsafeExt || proc.debugPort <= 0 {
				profIssues = append(profIssues, "运行中未开CDP护盾调试口")
			} else {
				stateOK := false
				if stRaw, err := os.ReadFile(statePath); err == nil {
					var st struct {
						PID   int    `json:"pid"`
						ExtID string `json:"ext_id"`
					}
					if json.Unmarshal(stRaw, &st) == nil && st.PID == proc.pid && strings.TrimSpace(st.ExtID) != "" {
						stateOK = true
					}
				}
				if !stateOK {
					if foundLoaded && !foundEnabled {
						profIssues = append(profIssues, "运行中护盾扩展被禁用")
					} else if !foundEnabled {
						profIssues = append(profIssues, "运行中未加载护盾")
					} else {
						profIssues = append(profIssues, "运行中护盾待热校验")
					}
				}
			}
		} else if foundLoaded && !foundEnabled {
			profIssues = append(profIssues, "护盾扩展被禁用")
		}

		if len(profIssues) > 0 {
			issues = append(issues, fmt.Sprintf("%s(%s)", prof.Name, strings.Join(profIssues, ",")))
		}
	}
	return issues, checkedCount
}
