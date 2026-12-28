package host

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"peaceclaude/internal/config"
)

var (
	watchedRiskProxyPorts = map[int]string{
		7890:  "高危：Desktop 设备检查直接按端口 ^7890$ 打上 clash 代理标签",
		7891:  "常见代理软件默认 SOCKS 监听端口，建议改用高位自定义端口",
		1080:  "常见全局 SOCKS 代理默认端口",
		10808: "常见 v2ray / Xray 默认监听端口",
		2080:  "常见代理客户端默认监听端口",
	}
	watchedHostsSuffixes = []string{
		"anthropic.com",
		"claude.ai",
		"claude.com",
		"claudeusercontent.com",
		"cloudflare.com",
		"sentry.io",
		"datadoghq.com",
		"statsig.com",
		"statsigapi.net",
		"stripe.com",
	}
	mitmCAKeywords = []string{
		"charles",
		"proxyman",
		"mitmproxy",
		"fiddler",
		"burp",
		"portswigger",
		"surge",
		"reqable",
		"whistle",
		"clash",
	}
	lsofListenPortRe = regexp.MustCompile(`:(\d+)\s+\(LISTEN\)`)
)

// ListeningPortHit describes a local TCP listener on a proxy-associated port.
type ListeningPortHit struct {
	Port    int    `json:"port"`
	Process string `json:"process"`
	Risk    string `json:"risk"` // high | medium
	Reason  string `json:"reason"`
}

// HostsPollutionHit describes an /etc/hosts entry overriding a watched AI/telemetry domain.
type HostsPollutionHit struct {
	Domain string `json:"domain"`
	Target string `json:"target"`
}

// DesktopSignatureStatus reports official Anthropic code-signature integrity of Claude.app.
type DesktopSignatureStatus struct {
	AppPath    string `json:"app_path"`
	Exists     bool   `json:"exists"`
	Supported  bool   `json:"supported"`
	Verified   bool   `json:"verified"`
	Identifier string `json:"identifier,omitempty"`
	TeamID     string `json:"team_id,omitempty"`
	Detail     string `json:"detail"`
}

// ExposureItem is a plain-language audit row explaining what PeaceClaude protects or observes.
type ExposureItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"` // protected | warning | boundary
	Value    string `json:"value"`
	Detail   string `json:"detail"`
	Action   string `json:"action,omitempty"`
}

// ExposureReport aggregates empirical risk-surface checks inspired by public Desktop/CLI analyses
// without modifying or injecting into any official Anthropic binary.
type ExposureReport struct {
	CheckedAt             time.Time              `json:"checked_at"`
	Port7890Exposed       bool                   `json:"port_7890_exposed"`
	RiskProxyPorts        []ListeningPortHit     `json:"risk_proxy_ports,omitempty"`
	HostsPolluted         bool                   `json:"hosts_polluted"`
	HostsHits             []HostsPollutionHit    `json:"hosts_hits,omitempty"`
	CustomRootCAs         []string               `json:"custom_root_cas,omitempty"`
	DesktopSignature      DesktopSignatureStatus `json:"desktop_signature"`
	HostTimezone          string                 `json:"host_timezone"`
	HostLanguages         []string               `json:"host_languages,omitempty"`
	HostLocale            string                 `json:"host_locale,omitempty"`
	PeaceTimezone         string                 `json:"peace_timezone"`
	PeaceLanguage         string                 `json:"peace_language"`
	PrivacyEnabledCount   int                    `json:"privacy_enabled_count"`
	PrivacyTotalCount     int                    `json:"privacy_total_count"`
	StripHostFingerprints bool                   `json:"strip_host_fingerprints"`
	DenySensitiveFiles    bool                   `json:"deny_sensitive_files"`
	Items                 []ExposureItem         `json:"items"`
}

// ExposureOpts allows deterministic unit testing without probing host OS state.
type ExposureOpts struct {
	HostsPath          string
	LsofOutput         *string
	RootCertLabels     []string
	HasRootCertLabels  bool
	DesktopSigOverride *DesktopSignatureStatus
	HostTimezone       string
	HostLanguages      []string
	HostLocale         string
}

func parseRiskProxyPorts(lsofOut string) []ListeningPortHit {
	seen := map[int]bool{}
	var hits []ListeningPortHit
	for _, line := range strings.Split(lsofOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		m := lsofListenPortRe.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		port, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		// PeaceClaude's own ports (18897-18899) are intentionally excluded.
		reason, watched := watchedRiskProxyPorts[port]
		if !watched || seen[port] {
			continue
		}
		seen[port] = true
		fields := strings.Fields(line)
		proc := "unknown"
		if len(fields) > 0 {
			proc = fields[0]
		}
		risk := "medium"
		if port == 7890 {
			risk = "high"
		}
		hits = append(hits, ListeningPortHit{
			Port:    port,
			Process: proc,
			Risk:    risk,
			Reason:  reason,
		})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].Port < hits[j].Port })
	return hits
}

func parseHostsPollution(content string) []HostsPollutionHit {
	var hits []HostsPollutionHit
	seen := map[string]bool{}
	for _, raw := range strings.Split(content, "\n") {
		line := raw
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			line = line[:idx]
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		target := fields[0]
		for _, hostName := range fields[1:] {
			hl := strings.ToLower(strings.TrimSuffix(hostName, "."))
			for _, suffix := range watchedHostsSuffixes {
				if hl == suffix || strings.HasSuffix(hl, "."+suffix) {
					key := target + "|" + hl
					if !seen[key] {
						seen[key] = true
						hits = append(hits, HostsPollutionHit{Domain: hl, Target: target})
					}
					break
				}
			}
		}
	}
	return hits
}

func filterMITMRootCAs(labels []string) []string {
	seen := map[string]bool{}
	var hits []string
	for _, raw := range labels {
		label := strings.TrimSpace(raw)
		if label == "" {
			continue
		}
		low := strings.ToLower(label)
		matched := false
		for _, kw := range mitmCAKeywords {
			if strings.Contains(low, kw) {
				matched = true
				break
			}
		}
		if matched && !seen[low] {
			seen[low] = true
			hits = append(hits, label)
		}
	}
	sort.Strings(hits)
	return hits
}

// InspectExposure runs read-only empirical exposure checks on the local machine.
func InspectExposure(cfg *config.Config) ExposureReport {
	return InspectExposureWithOpts(cfg, ExposureOpts{})
}

// InspectExposureWithOpts runs exposure checks with optional test overrides.
func InspectExposureWithOpts(cfg *config.Config, opts ExposureOpts) ExposureReport {
	if cfg == nil {
		cfg = config.Default()
	}
	rep := ExposureReport{
		CheckedAt:     time.Now().UTC(),
		PeaceTimezone: cfg.Identity.Timezone,
		PeaceLanguage: cfg.Identity.Language,
	}
	if rep.PeaceLanguage == "" {
		rep.PeaceLanguage = "en-US"
	}

	// 1. High-risk local proxy port listeners (especially 7890).
	lsofText := ""
	if opts.LsofOutput != nil {
		lsofText = *opts.LsofOutput
	} else {
		lsofText = readListeningSocketsText()
	}
	rep.RiskProxyPorts = parseRiskProxyPorts(lsofText)
	for _, h := range rep.RiskProxyPorts {
		if h.Port == 7890 {
			rep.Port7890Exposed = true
			break
		}
	}

	// 2. /etc/hosts overrides for AI/telemetry domains.
	hostsPath := opts.HostsPath
	if hostsPath == "" {
		hostsPath = defaultHostsFilePath()
	}
	if rawHosts, err := os.ReadFile(hostsPath); err == nil {
		rep.HostsHits = parseHostsPollution(string(rawHosts))
		rep.HostsPolluted = len(rep.HostsHits) > 0
	}

	// 3. System Keychain / trust store MITM root CAs.
	var certLabels []string
	if opts.HasRootCertLabels {
		certLabels = opts.RootCertLabels
	} else {
		certLabels = listSystemRootCertLabels()
	}
	rep.CustomRootCAs = filterMITMRootCAs(certLabels)

	// 4. Official Claude.app signature integrity (zero app.asar modification).
	if opts.DesktopSigOverride != nil {
		rep.DesktopSignature = *opts.DesktopSigOverride
	} else {
		appPath := strings.TrimSpace(cfg.Binaries.ClaudeDesktopApp)
		if appPath == "" {
			appPath = "/Applications/Claude.app"
		}
		rep.DesktopSignature = inspectDesktopSignature(appPath)
	}

	// 5. Native OS locale/timezone vs process-level isolation boundary.
	if opts.HostTimezone != "" {
		rep.HostTimezone = opts.HostTimezone
	} else {
		rep.HostTimezone = HostTimezoneName()
	}
	if opts.HostLanguages != nil {
		rep.HostLanguages = append([]string(nil), opts.HostLanguages...)
	} else {
		rep.HostLanguages = readHostLanguages()
	}
	if opts.HostLocale != "" {
		rep.HostLocale = opts.HostLocale
	} else {
		rep.HostLocale = readHostLocale()
	}

	// 6. Claude Code privacy switches summary.
	p := cfg.Shield.ClaudeCodePrivacy
	rep.StripHostFingerprints = p.ShouldStripHostFingerprints()
	rep.DenySensitiveFiles = p.ShouldDenySensitiveFiles()
	switches := []bool{
		p.ShouldDisableTelemetry(),
		p.ShouldDisableErrorReporting(),
		p.ShouldDisableFeedbackSurvey(),
		p.ShouldDisableFeedbackCommand(),
		p.ShouldDisableBugCommand(),
		rep.StripHostFingerprints,
		rep.DenySensitiveFiles,
		p.DisableAutoupdater,
		p.DisableNonessentialTraffic,
	}
	rep.PrivacyTotalCount = len(switches)
	for _, on := range switches {
		if on {
			rep.PrivacyEnabledCount++
		}
	}

	// Build plain-language items for Guide & Security exposure cards.
	items := make([]ExposureItem, 0, 7)

	if rep.Port7890Exposed {
		items = append(items, ExposureItem{
			ID:     "port_7890",
			Title:  "高危代理端口 7890",
			Status: "warning",
			Value:  "检测到监听中",
			Detail: "桌面端设备检查会读取本机监听端口并对 7890 直接打上 clash 标记；建议把代理客户端端口改为非默认值（PeaceClaude 自身使用 18897–18899）。",
			Action: "修改本机 Clash / NekoBox 等软件监听端口",
		})
	} else if len(rep.RiskProxyPorts) > 0 {
		ports := make([]string, 0, len(rep.RiskProxyPorts))
		for _, h := range rep.RiskProxyPorts {
			ports = append(ports, fmt.Sprintf("%d(%s)", h.Port, h.Process))
		}
		items = append(items, ExposureItem{
			ID:     "port_7890",
			Title:  "代理监听端口扫描",
			Status: "warning",
			Value:  "未见 7890，发现 " + strings.Join(ports, ", "),
			Detail: "已避开最高危的 7890 端口，但仍检测到其他常见代理默认端口；建议按需调整为高位端口。",
		})
	} else {
		items = append(items, ExposureItem{
			ID:     "port_7890",
			Title:  "高危代理端口 7890",
			Status: "protected",
			Value:  "未暴露",
			Detail: "本机未监听 7890 等常见代理特征端口；PeaceClaude 网关使用自定义端口 18897–18899。",
		})
	}

	if rep.HostsPolluted {
		doms := make([]string, 0, len(rep.HostsHits))
		for _, h := range rep.HostsHits {
			doms = append(doms, h.Domain)
		}
		items = append(items, ExposureItem{
			ID:     "hosts_pollution",
			Title:  "系统 hosts 污染检查",
			Status: "warning",
			Value:  fmt.Sprintf("命中 %d 项", len(rep.HostsHits)),
			Detail: "检测到 /etc/hosts 改写了受关注域名：" + strings.Join(doms, ", ") + "。官方设备检查会核对这些改写，建议还原 hosts 并统一走 PeaceClaude 网关。",
		})
	} else {
		items = append(items, ExposureItem{
			ID:     "hosts_pollution",
			Title:  "系统 hosts 污染检查",
			Status: "protected",
			Value:  "干净无改写",
			Detail: fmt.Sprintf("%s 未改写 Anthropic / Claude / Cloudflare / Sentry / Datadog / Stripe 等域名。", hostsPath),
		})
	}

	if len(rep.CustomRootCAs) > 0 {
		items = append(items, ExposureItem{
			ID:     "custom_root_ca",
			Title:  "抓包 / MITM 自定义根证书",
			Status: "warning",
			Value:  fmt.Sprintf("检出 %d 个", len(rep.CustomRootCAs)),
			Detail: "系统钥匙串检测到可能触发 TLS 非公共根证书异常的抓包 CA：" + strings.Join(rep.CustomRootCAs, ", ") + "。请勿对 Claude 启用 HTTPS 解密抓包。",
		})
	} else {
		items = append(items, ExposureItem{
			ID:     "custom_root_ca",
			Title:  "抓包 / MITM 自定义根证书",
			Status: "protected",
			Value:  "未检出高危 CA",
			Detail: "PeaceClaude 坚持零 HTTPS MITM 解密抓包，系统钥匙串未检出常见抓包代理根证书。",
		})
	}

	if rep.DesktopSignature.Supported {
		if rep.DesktopSignature.Verified {
			items = append(items, ExposureItem{
				ID:     "desktop_signature",
				Title:  "Claude Desktop 官方签名",
				Status: "protected",
				Value:  "原版未篡改",
				Detail: "不修改 app.asar、不注入插件，完整保留 Anthropic 官方签名（TeamID Q6L2SF6YDW）。",
			})
		} else if !rep.DesktopSignature.Exists {
			items = append(items, ExposureItem{
				ID:     "desktop_signature",
				Title:  "Claude Desktop 官方签名",
				Status: "boundary",
				Value:  "未检测到安装",
				Detail: fmt.Sprintf("未在 %s 找到 Claude.app。", rep.DesktopSignature.AppPath),
			})
		} else {
			items = append(items, ExposureItem{
				ID:     "desktop_signature",
				Title:  "Claude Desktop 官方签名",
				Status: "warning",
				Value:  "签名异常",
				Detail: rep.DesktopSignature.Detail,
			})
		}
	}

	privacyVal := fmt.Sprintf("已启用 %d / %d 项", rep.PrivacyEnabledCount, rep.PrivacyTotalCount)
	privacyStatus := "protected"
	if !p.ShouldDisableTelemetry() || !p.ShouldDisableErrorReporting() {
		privacyStatus = "warning"
	}
	items = append(items, ExposureItem{
		ID:     "claude_code_privacy",
		Title:  "Claude Code 隐私开关与环境过滤",
		Status: privacyStatus,
		Value:  privacyVal,
		Detail: "同步写入各隔离档案 settings.json（关闭项删除键，绝不写 \"0\"），托管 permissions.deny 敏感文件黑名单，并在启动 CLI 时自动过滤 VSCODE_* / CURSOR_* / TERM_PROGRAM* / GITHUB_* / CI / SSH / SWE_BENCH 宿主指纹变量（保留 TERM）。",
	})

	langSummary := strings.Join(rep.HostLanguages, ", ")
	if langSummary == "" {
		langSummary = "未知"
	}
	tzDisplay := rep.PeaceTimezone
	if tzDisplay == "" {
		tzDisplay = "随出口 IP 自动对齐"
	}
	hostDiff := strings.Contains(strings.ToLower(rep.HostTimezone), "shanghai") ||
		strings.Contains(strings.ToLower(rep.HostTimezone), "beijing") ||
		strings.Contains(strings.ToLower(langSummary), "zh") ||
		strings.Contains(strings.ToLower(rep.HostLocale), "zh")
	if hostDiff {
		items = append(items, ExposureItem{
			ID:     "host_locale_boundary",
			Title:  "原生系统时区与语言（诚实边界）",
			Status: "boundary",
			Value:  fmt.Sprintf("宿主 %s / %s", rep.HostTimezone, filepath.Base(rep.HostLocale)),
			Detail: fmt.Sprintf("进程与浏览器层已对齐至 %s / %s，但 macOS 原生系统偏好仍为 %s（%s）；桌面端原生系统检查仍可读到此项。", tzDisplay, rep.PeaceLanguage, rep.HostTimezone, langSummary),
		})
	} else {
		items = append(items, ExposureItem{
			ID:     "host_locale_boundary",
			Title:  "原生系统时区与语言",
			Status: "protected",
			Value:  fmt.Sprintf("宿主 %s / %s", rep.HostTimezone, nonEmptyStr(rep.HostLocale, "—")),
			Detail: fmt.Sprintf("宿主机与隔离进程层（%s / %s）无明显地区反差。", tzDisplay, rep.PeaceLanguage),
		})
	}

	items = append(items, ExposureItem{
		ID:     "non_bypassable_boundary",
		Title:  "官方内置检查与线上统计边界",
		Status: "boundary",
		Value:  "已如实说明",
		Detail: "1p Desktop 的 device_check_token 与 Apple App Attest 属于官方安全链，PeaceClaude 不做拦截篡改；建议在 claude.ai 隐私设置里手动关闭第一方统计 Cookie。",
	})

	rep.Items = items
	return rep
}
