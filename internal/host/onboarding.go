package host

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
)

// DetectedLocalProxy represents an active local proxy listener found on loopback.
type DetectedLocalProxy struct {
	Port    int    `json:"port"`
	Address string `json:"address"`
	Mode    string `json:"mode"` // local-proxy
	Name    string `json:"name"`
	Process string `json:"process,omitempty"`
	Risk    string `json:"risk"` // safe | medium | high
	Note    string `json:"note"`
}

// ParsedUpstream holds structured fields extracted from a pasted proxy URI or host:port[:user:pass].
// Password is marked json:"-" so it is never accidentally serialized back in API responses.
type ParsedUpstream struct {
	Mode        string `json:"mode"`
	Address     string `json:"address"`
	Username    string `json:"username,omitempty"`
	Password    string `json:"-"`
	HasPassword bool   `json:"has_password"`
	ExpectedIP  string `json:"expected_ip,omitempty"`
}

// OnboardingDiagnosis translates raw egress/upstream errors into plain-language Chinese
// guidance plus actionable remediation identifiers for the UI & Doctor.
type OnboardingDiagnosis struct {
	Code                 string `json:"code"` // ok | needs_setup | manual_lock | local_proxy_offline | auth_failed | timeout_or_vpn | ip_drift | country_blocked | upstream_error
	NeedsSetup           bool   `json:"needs_setup"`
	Severity             string `json:"severity"` // ok | info | warn | error
	Title                string `json:"title"`
	Summary              string `json:"summary"`
	Detail               string `json:"detail,omitempty"`
	PrimaryAction        string `json:"primary_action,omitempty"`
	PrimaryActionLabel   string `json:"primary_action_label,omitempty"`
	SecondaryAction      string `json:"secondary_action,omitempty"`
	SecondaryActionLabel string `json:"secondary_action_label,omitempty"`
}

type localProxyCandidate struct {
	port int
	name string
	risk string
	note string
}

var commonLocalProxyCandidates = []localProxyCandidate{
	{port: 7897, name: "Clash Verge / Mihomo", risk: "safe", note: "混合 HTTP/SOCKS5 本地代理端口，避开了高危 7890"},
	{port: 6152, name: "Surge (HTTP)", risk: "safe", note: "Surge 本地 HTTP 代理端口"},
	{port: 6153, name: "Surge (SOCKS5)", risk: "safe", note: "Surge 本地 SOCKS5 代理端口"},
	{port: 10809, name: "V2Ray / Xray (HTTP)", risk: "safe", note: "常见本地 HTTP 代理端口"},
	{port: 10808, name: "V2Ray / Xray / NekoBox", risk: "medium", note: "常见代理软件默认端口，可用但建议后续改高位端口"},
	{port: 2080, name: "Sing-box / NekoBox", risk: "medium", note: "常见代理客户端默认端口"},
	{port: 7891, name: "Clash (SOCKS5)", risk: "medium", note: "Clash 默认 SOCKS 端口"},
	{port: 7890, name: "Clash / Mihomo (默认 7890)", risk: "high", note: "高危：官方 Desktop 会把 7890 直接标为 clash，接入后建议尽快在代理软件内改端口"},
}

// IsFreshDefaultUpstream reports whether cfg still holds the factory default
// unconfigured local-proxy 127.0.0.1:7897 placeholder without any static IP or credentials.
func IsFreshDefaultUpstream(cfg *config.Config) bool {
	if cfg == nil {
		return true
	}
	mode := strings.TrimSpace(cfg.Upstream.Mode)
	addr := strings.TrimSpace(cfg.Upstream.Address)
	return (mode == "" || mode == "local-proxy") &&
		(addr == "" || addr == "127.0.0.1:7897") &&
		strings.TrimSpace(cfg.Upstream.Username) == "" &&
		strings.TrimSpace(cfg.Upstream.Password) == "" &&
		strings.TrimSpace(cfg.Egress.ExpectedIP) == ""
}

// ScanLocalProxies probes common loopback proxy ports concurrently with a tight timeout.
// PeaceClaude's own ports (18897-18899) are never included.
func ScanLocalProxies(ctx context.Context) []DetectedLocalProxy {
	return scanLocalProxiesWithDialer(ctx, func(dctx context.Context, addr string) bool {
		d := net.Dialer{Timeout: 180 * time.Millisecond}
		c, err := d.DialContext(dctx, "tcp", addr)
		if err != nil {
			return false
		}
		_ = c.Close()
		return true
	})
}

func scanLocalProxiesWithDialer(ctx context.Context, probe func(context.Context, string) bool) []DetectedLocalProxy {
	if ctx == nil {
		ctx = context.Background()
	}
	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		hits []DetectedLocalProxy
	)
	for _, cand := range commonLocalProxyCandidates {
		cand := cand
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr := fmt.Sprintf("127.0.0.1:%d", cand.port)
			if !probe(ctx, addr) {
				return
			}
			mu.Lock()
			hits = append(hits, DetectedLocalProxy{
				Port:    cand.port,
				Address: addr,
				Mode:    "local-proxy",
				Name:    cand.name,
				Risk:    cand.risk,
				Note:    cand.note,
			})
			mu.Unlock()
		}()
	}
	wg.Wait()
	riskRank := map[string]int{"safe": 0, "medium": 1, "high": 2}
	sort.Slice(hits, func(i, j int) bool {
		ri, rj := riskRank[hits[i].Risk], riskRank[hits[j].Risk]
		if ri != rj {
			return ri < rj
		}
		return hits[i].Port < hits[j].Port
	})
	return hits
}

// ParseUpstreamURI parses user-friendly single-line proxy strings:
//   - socks5://user:pass@host:port or socks5h://...
//   - http://user:pass@host:port or https://...
//   - host:port:user:pass (common Webshare / residential proxy export format)
//   - host:port (loopback defaults to local-proxy; remote defaults to direct-socks5)
func ParseUpstreamURI(raw string) (ParsedUpstream, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ParsedUpstream{}, errors.New("请输入代理链接或地址（例如 socks5://user:pass@host:port 或 ip:port:user:pass）")
	}

	var out ParsedUpstream

	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil {
			return ParsedUpstream{}, fmt.Errorf("代理链接格式无效: %w", err)
		}
		scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
		switch scheme {
		case "socks5", "socks5h", "socks":
			out.Mode = "direct-socks5"
		case "http", "https":
			out.Mode = "direct-http"
		default:
			return ParsedUpstream{}, fmt.Errorf("暂不支持的协议 %q，请使用 socks5:// 或 http://", scheme)
		}
		hostName := strings.TrimSpace(u.Hostname())
		portStr := strings.TrimSpace(u.Port())
		if hostName == "" || portStr == "" {
			return ParsedUpstream{}, errors.New("代理链接缺少主机或端口（需包含 host:port）")
		}
		if err := validatePort(portStr); err != nil {
			return ParsedUpstream{}, err
		}
		out.Address = net.JoinHostPort(hostName, portStr)
		if u.User != nil {
			out.Username = u.User.Username()
			if pw, ok := u.User.Password(); ok {
				out.Password = pw
				out.HasPassword = pw != ""
			}
		}
		if isLoopbackHost(hostName) && out.Username == "" && out.Password == "" && scheme == "http" {
			out.Mode = "local-proxy"
		}
		if ip := net.ParseIP(hostName); ip != nil && !ip.IsLoopback() && !ip.IsPrivate() {
			out.ExpectedIP = ip.String()
		}
		return out, nil
	}

	// Check 4-part colon format: host:port:user:pass (only when not IPv6 bracketed).
	if !strings.HasPrefix(s, "[") {
		parts := strings.SplitN(s, ":", 4)
		if len(parts) == 4 && validatePort(parts[1]) == nil && strings.TrimSpace(parts[0]) != "" {
			hostName := strings.TrimSpace(parts[0])
			portStr := strings.TrimSpace(parts[1])
			out.Mode = "direct-socks5"
			out.Address = net.JoinHostPort(hostName, portStr)
			out.Username = strings.TrimSpace(parts[2])
			out.Password = strings.TrimSpace(parts[3])
			out.HasPassword = out.Password != ""
			if ip := net.ParseIP(hostName); ip != nil && !ip.IsLoopback() && !ip.IsPrivate() {
				out.ExpectedIP = ip.String()
			}
			return out, nil
		}
	}

	// Plain host:port
	hostName, portStr, err := net.SplitHostPort(s)
	if err != nil {
		return ParsedUpstream{}, errors.New("地址格式需为 host:port、ip:port:user:pass 或 socks5://user:pass@host:port")
	}
	hostName = strings.TrimSpace(hostName)
	portStr = strings.TrimSpace(portStr)
	if hostName == "" {
		return ParsedUpstream{}, errors.New("代理主机不能为空")
	}
	if err := validatePort(portStr); err != nil {
		return ParsedUpstream{}, err
	}
	out.Address = net.JoinHostPort(hostName, portStr)
	if isLoopbackHost(hostName) {
		out.Mode = "local-proxy"
	} else {
		out.Mode = "direct-socks5"
		if ip := net.ParseIP(hostName); ip != nil && !ip.IsPrivate() {
			out.ExpectedIP = ip.String()
		}
	}
	return out, nil
}

func validatePort(portStr string) error {
	p, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil || p <= 0 || p > 65535 {
		return fmt.Errorf("无效端口号 %q（需为 1–65535）", portStr)
	}
	return nil
}

// DiagnoseGateFailure converts the current config + gate snapshot into plain-language
// Chinese diagnostics and exact UI/Doctor remediation actions.
func DiagnoseGateFailure(cfg *config.Config, snap egress.GateSnapshot, localProxies []DetectedLocalProxy) OnboardingDiagnosis {
	if snap.Open {
		return OnboardingDiagnosis{
			Code:     "ok",
			Severity: "ok",
			Title:    "静态出口门禁已放行",
			Summary:  fmt.Sprintf("已锁定静态出口 %s，所有受护 AI 流量均走隔离通道。", nonEmptyStr(snap.LastGood.EgressIP, snap.LastProbe.EgressIP)),
		}
	}

	rawReason := strings.TrimSpace(snap.LockReason)
	if rawReason == "" {
		rawReason = strings.TrimSpace(snap.LastProbe.FailureReason)
	}
	low := strings.ToLower(rawReason)

	if snap.ManualLock {
		return OnboardingDiagnosis{
			Code:               "manual_lock",
			Severity:           "warn",
			Title:              "已开启手动紧急熔断",
			Summary:            "你手动锁定了出站门禁，所有受护 AI 请求已被拦截以保护本机 IP。",
			Detail:             rawReason,
			PrimaryAction:      "unlock_gate",
			PrimaryActionLabel: "解除熔断并重检",
		}
	}

	fresh := IsFreshDefaultUpstream(cfg)
	if fresh && snap.LastGood.EgressIP == "" && (low == "" || strings.Contains(low, "initializing") || strings.Contains(low, "connection refused") || strings.Contains(low, "dial tcp 127.0.0.1:7897")) {
		summary := "当前是全新设备默认状态（尚未配置静态 IP，且本机未运行默认代理 127.0.0.1:7897），并非软件故障。点击下方按钮，30 秒即可完成接入。"
		if len(localProxies) > 0 {
			summary = fmt.Sprintf("当前是全新设备默认状态（尚未配置静态 IP）。已在本机侦测到 %d 个可用代理端口（如 %s %s），也可直连静态住宅 IP 或从老设备云同步恢复。", len(localProxies), localProxies[0].Name, localProxies[0].Address)
		}
		return OnboardingDiagnosis{
			Code:                 "needs_setup",
			NeedsSetup:           true,
			Severity:             "info",
			Title:                "新设备待配置静态出口",
			Summary:              summary,
			Detail:               rawReason,
			PrimaryAction:        "open_setup_wizard",
			PrimaryActionLabel:   "打开 30 秒接入向导",
			SecondaryAction:      "open_cloud_sync",
			SecondaryActionLabel: "老设备云同步恢复",
		}
	}

	// Authentication error on upstream SOCKS5/HTTP proxy.
	if strings.Contains(low, "407") || strings.Contains(low, "proxy authentication") || strings.Contains(low, "auth failed") || strings.Contains(low, "username/password") || strings.Contains(low, "credentials") {
		return OnboardingDiagnosis{
			Code:                 "auth_failed",
			Severity:             "error",
			Title:                "静态代理账号或密码校验失败",
			Summary:              fmt.Sprintf("连接上游代理 %s 时被拒绝鉴权，请核对代理用户名、密码或粘贴最新代理链接。", cfg.Upstream.Address),
			Detail:               rawReason,
			PrimaryAction:        "open_setup_wizard",
			PrimaryActionLabel:   "修改静态代理账密",
			SecondaryAction:      "open_cloud_sync",
			SecondaryActionLabel: "从云同步拉取配置",
		}
	}

	// Local proxy refused connection.
	if cfg != nil && cfg.Upstream.Mode == "local-proxy" && strings.Contains(low, "connection refused") {
		summary := fmt.Sprintf("当前配置为接管本机代理 %s，但该端口未在运行。请先启动本机代理软件，或在向导中切换为直连静态住宅 IP。", cfg.Upstream.Address)
		if len(localProxies) > 0 {
			summary = fmt.Sprintf("配置的本机代理 %s 未在运行，但本机侦测到 %s (%s) 正在监听，可在向导中一键切换或改用直连静态 IP。", cfg.Upstream.Address, localProxies[0].Name, localProxies[0].Address)
		}
		return OnboardingDiagnosis{
			Code:                 "local_proxy_offline",
			Severity:             "warn",
			Title:                "本机上游代理未启动",
			Summary:              summary,
			Detail:               rawReason,
			PrimaryAction:        "open_setup_wizard",
			PrimaryActionLabel:   "切换代理或直连静态 IP",
			SecondaryAction:      "recheck_egress",
			SecondaryActionLabel: "启动代理后重检",
		}
	}

	// Expected IP drift / mismatch.
	if strings.Contains(low, "expected") || strings.Contains(low, "mismatch") || strings.Contains(low, "drift") || (cfg != nil && cfg.Egress.ExpectedIP != "" && snap.LastProbe.EgressIP != "" && snap.LastProbe.EgressIP != cfg.Egress.ExpectedIP) {
		gotIP := nonEmptyStr(snap.LastProbe.EgressIP, "未知")
		return OnboardingDiagnosis{
			Code:                 "ip_drift",
			Severity:             "error",
			Title:                "出口 IP 与预期静态 IP 不一致",
			Summary:              fmt.Sprintf("实测出口为 %s，与锁定的预期 IP (%s) 不符，Fail-Closed 已拦截防串 IP。请确认是否更换了静态节点。", gotIP, cfg.Egress.ExpectedIP),
			Detail:               rawReason,
			PrimaryAction:        "open_setup_wizard",
			PrimaryActionLabel:   "核对或更新静态出口",
			SecondaryAction:      "recheck_egress",
			SecondaryActionLabel: "重新校验出口",
		}
	}

	// Country not allowed.
	if strings.Contains(low, "country") || strings.Contains(low, "allowed") {
		return OnboardingDiagnosis{
			Code:                 "country_blocked",
			Severity:             "error",
			Title:                "出口地区不在允许列表中",
			Summary:              fmt.Sprintf("实测出口地区为 %s，不在允许地区 %v 内。若这是你的合规独享静态 IP，可在接入向导中勾选放行该地区，或更换美区节点。", nonEmptyStr(snap.LastProbe.Country, "未知"), cfg.Egress.AllowedCountries),
			Detail:               rawReason,
			PrimaryAction:        "open_setup_wizard",
			PrimaryActionLabel:   "调整地区或更换节点",
			SecondaryAction:      "open_network_upstream",
			SecondaryActionLabel: "打开网络与策略",
		}
	}

	// Timeout / reset / possible corporate VPN interference.
	if strings.Contains(low, "timeout") || strings.Contains(low, "deadline exceeded") || strings.Contains(low, "connection reset") || strings.Contains(low, "eof") || strings.Contains(low, "no route") || strings.Contains(low, "network is unreachable") {
		if cfg != nil && cfg.Upstream.Mode != "local-proxy" && !cfg.Upstream.ShouldBypassVPN() {
			return OnboardingDiagnosis{
				Code:                 "timeout_or_vpn",
				Severity:             "error",
				Title:                "静态代理连接超时（疑似企业 VPN 干扰）",
				Summary:              fmt.Sprintf("连接 %s 超时或被重置。若你正开着飞连等企业 VPN，建议一键开启「物理网卡直出」绕开 VPN 路由干扰。", cfg.Upstream.Address),
				Detail:               rawReason,
				PrimaryAction:        "enable_bypass_vpn",
				PrimaryActionLabel:   "开启物理网卡绕过 VPN",
				SecondaryAction:      "open_setup_wizard",
				SecondaryActionLabel: "检查静态代理配置",
			}
		}
		return OnboardingDiagnosis{
			Code:                 "timeout_or_vpn",
			Severity:             "error",
			Title:                "连接上游静态代理超时或被断开",
			Summary:              fmt.Sprintf("连接 %s 超时或断开。请确认静态节点是否在线、端口协议（SOCKS5 vs HTTP）是否正确，以及当前网络是否能访问该节点。", cfg.Upstream.Address),
			Detail:               rawReason,
			PrimaryAction:        "open_setup_wizard",
			PrimaryActionLabel:   "重新测试并修改出口",
			SecondaryAction:      "recheck_egress",
			SecondaryActionLabel: "重试出口检测",
		}
	}

	return OnboardingDiagnosis{
		Code:                 "upstream_error",
		Severity:             "error",
		Title:                "静态出口校验未通过",
		Summary:              fmt.Sprintf("上游代理 (%s) 暂不可用，Fail-Closed 门禁已阻断所有受护 AI 流量以防暴露本机 IP。", cfg.Upstream.Address),
		Detail:               rawReason,
		PrimaryAction:        "open_setup_wizard",
		PrimaryActionLabel:   "打开接入向导排查",
		SecondaryAction:      "recheck_egress",
		SecondaryActionLabel: "重试检测",
	}
}
