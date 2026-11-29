package policy

import (
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"

	"peaceclaude/internal/config"
)

type Category string

const (
	CategoryLoopback  Category = "loopback"
	CategoryCorporate Category = "corporate"
	CategoryTelemetry Category = "telemetry"
	CategoryAnthropic Category = "anthropic"
	CategoryAuth      Category = "auth"
	CategoryPrivate   Category = "private"
	CategoryPublic    Category = "public"
)

type Action string

const (
	ActionProxy            Action = "proxy"
	ActionDirectLocal      Action = "direct_local"
	ActionDirectCorporate  Action = "direct_corporate"
	ActionBlockFailClosed  Action = "block_failclosed"
	ActionBlockTelemetry   Action = "block_telemetry"
	ActionBlockPrivate     Action = "block_private"
	ActionBlockStrictSplit Action = "block_strict_split"
)

type Decision struct {
	Host           string   `json:"host"`
	Port           string   `json:"port"`
	Category       Category `json:"category"`
	Action         Action   `json:"action"`
	Reason         string   `json:"reason"`
	SplitIPWarning bool     `json:"split_ip_warning"`
	IsClaudeStream bool     `json:"is_claude_stream"`
}

var (
	AnthropicV4CIDRs = []string{
		"160.79.104.0/23",
		"160.79.106.0/24",
		"38.46.212.0/24",
		"38.84.152.0/24",
		"209.249.57.0/24",
	}
	AnthropicV6CIDRs = []string{
		"2607:6bc0::/32",
	}

	defaultChallengeBillingDomains = []string{
		"hcaptcha.com",
		"challenges.cloudflare.com",
		"turnstile.cloudflare.com",
		"stripe.com",
		"js.stripe.com",
		"m.stripe.network",
		"stripe.network",
		"stytch.com",
	}

	defaultAuthDomains = append([]string{
		"accounts.google.com",
		"oauth2.googleapis.com",
		"oauthaccountmanager.googleapis.com",
		"apis.google.com",
		"www.googleapis.com",
		"people.googleapis.com",
		"openidconnect.googleapis.com",
		"www.gstatic.com",
		"ssl.gstatic.com",
		"fonts.gstatic.com",
		"encrypted-tbn0.gstatic.com",
		"lh3.googleusercontent.com",
		"appleid.apple.com",
		"idmsa.apple.com",
	}, defaultChallengeBillingDomains...)

	defaultTelemetryDomains = []string{
		"sentry.io",
		"statsigapi.net",
		"statsig.anthropic.com",
		"api.segment.io",
		"cdn.segment.com",
		"events.launchdarkly.com",
		"mobile.launchdarkly.com",
		"datadoghq.com",
		"browser-intake-datadoghq.com",
		"o1158394.ingest.us.sentry.io",
		"o1158394.ingest.sentry.io",
	}

	anthropicPrefixes []netip.Prefix
	reservedPrefixes  []netip.Prefix
)

// ClaudeDomains returns a defensive copy of built-in Claude/Anthropic domains.
func ClaudeDomains() []string {
	return claudePackDomains()
}

// AuthDomains returns a defensive copy of built-in OAuth/captcha/billing auth domains.
func AuthDomains() []string {
	return append([]string(nil), defaultAuthDomains...)
}

// ChallengeBillingDomains returns embedded captcha, billing, and session verification domains
// that share page context with Claude web/desktop flows and must share static-IP egress.
func ChallengeBillingDomains() []string {
	return append([]string(nil), defaultChallengeBillingDomains...)
}

// IsChallengeBillingDomain reports whether host belongs to built-in captcha/billing/session domains.
func IsChallengeBillingDomain(host string) bool {
	h := normalizeHost(host)
	for _, d := range defaultChallengeBillingDomains {
		if matchesDomain(h, d) {
			return true
		}
	}
	return false
}

// TelemetryDomains returns a defensive copy of built-in telemetry sink domains.
func TelemetryDomains() []string {
	return append([]string(nil), defaultTelemetryDomains...)
}

func init() {
	for _, s := range append(append([]string{}, AnthropicV4CIDRs...), AnthropicV6CIDRs...) {
		anthropicPrefixes = append(anthropicPrefixes, netip.MustParsePrefix(s))
	}
	for _, s := range []string{
		"0.0.0.0/8",
		"100.64.0.0/10",
		"192.0.0.0/24",
		"192.0.2.0/24",
		"198.18.0.0/15",
		"198.51.100.0/24",
		"203.0.113.0/24",
		"240.0.0.0/4",
		"::/96",
		"::ffff:0:0:0/96",
		"100::/64",
		"2001:db8::/32",
		"fec0::/10",
		"64:ff9b:1::/48",
	} {
		reservedPrefixes = append(reservedPrefixes, netip.MustParsePrefix(s))
	}
}

type Engine struct {
	mu  sync.RWMutex
	cfg *config.Config
}

func NewEngine(cfg *config.Config) *Engine {
	return &Engine{cfg: cfg}
}

func (e *Engine) UpdateConfig(cfg *config.Config) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg = cfg
}

func (e *Engine) configSnapshot() *config.Config {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg
}

func SplitHostPort(hostport string) (string, string) {
	h, p, err := net.SplitHostPort(hostport)
	if err == nil {
		return normalizeHost(h), p
	}
	return normalizeHost(hostport), ""
}

func normalizeHost(h string) string {
	h = strings.TrimSpace(strings.ToLower(h))
	h = strings.TrimPrefix(h, "[")
	h = strings.TrimSuffix(h, "]")
	h = strings.TrimRight(h, ".")
	return h
}

func matchesDomain(host, rule string) bool {
	rule = strings.TrimSpace(strings.ToLower(rule))
	rule = strings.TrimPrefix(rule, "*.")
	rule = strings.TrimPrefix(rule, ".")
	rule = strings.TrimRight(rule, ".")
	if rule == "" {
		return false
	}
	return host == rule || strings.HasSuffix(host, "."+rule)
}

func parseIPv4Component(part string) (uint64, bool) {
	if part == "" {
		return 0, false
	}
	if strings.HasPrefix(part, "0x") {
		if len(part) <= 2 {
			return 0, false
		}
		for i := 2; i < len(part); i++ {
			c := part[i]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				return 0, false
			}
		}
		v, err := strconv.ParseUint(part[2:], 16, 64)
		return v, err == nil
	}
	if len(part) > 1 && part[0] == '0' {
		for i := 1; i < len(part); i++ {
			if part[i] < '0' || part[i] > '7' {
				return 0, false
			}
		}
		v, err := strconv.ParseUint(part[1:], 8, 64)
		return v, err == nil
	}
	for i := 0; i < len(part); i++ {
		if part[i] < '0' || part[i] > '9' {
			return 0, false
		}
	}
	v, err := strconv.ParseUint(part, 10, 64)
	return v, err == nil
}

// parseFlexibleIPv4 parses non-canonical IPv4 literals (single integer, hex 0x...,
// octal 0..., or 2/3-part inet_aton forms) into canonical 4-byte netip.Addr.
func parseFlexibleIPv4(h string) (netip.Addr, bool) {
	if h == "" || strings.ContainsAny(h, ": \t\r\n/+-") {
		return netip.Addr{}, false
	}
	parts := strings.Split(h, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return netip.Addr{}, false
	}
	vals := make([]uint64, len(parts))
	for i, p := range parts {
		v, ok := parseIPv4Component(p)
		if !ok {
			return netip.Addr{}, false
		}
		if i < len(parts)-1 && v > 255 {
			return netip.Addr{}, false
		}
		vals[i] = v
	}
	last := vals[len(vals)-1]
	var b [4]byte
	switch len(vals) {
	case 1:
		if last > 0xffffffff {
			return netip.Addr{}, false
		}
		b = [4]byte{byte(last >> 24), byte(last >> 16), byte(last >> 8), byte(last)}
	case 2:
		if last > 0xffffff {
			return netip.Addr{}, false
		}
		b = [4]byte{byte(vals[0]), byte(last >> 16), byte(last >> 8), byte(last)}
	case 3:
		if last > 0xffff {
			return netip.Addr{}, false
		}
		b = [4]byte{byte(vals[0]), byte(vals[1]), byte(last >> 8), byte(last)}
	case 4:
		if last > 255 {
			return netip.Addr{}, false
		}
		b = [4]byte{byte(vals[0]), byte(vals[1]), byte(vals[2]), byte(last)}
	}
	return netip.AddrFrom4(b), true
}

func parseAddrOrFlexibleIPv4(raw string) (netip.Addr, bool) {
	h := normalizeHost(raw)
	if h == "" {
		return netip.Addr{}, false
	}
	if addr, err := netip.ParseAddr(h); err == nil {
		return addr, true
	}
	return parseFlexibleIPv4(h)
}

func IsAnthropicIP(ipStr string) bool {
	addr, ok := parseAddrOrFlexibleIPv4(ipStr)
	if !ok {
		return false
	}
	addr = addr.Unmap().WithZone("")
	for _, p := range anthropicPrefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

func IsLoopbackHost(host string) bool {
	h := normalizeHost(host)
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	addr, ok := parseAddrOrFlexibleIPv4(h)
	if !ok {
		return false
	}
	return addr.Unmap().WithZone("").IsLoopback()
}

func IsPrivateNonLoopbackIP(host string) bool {
	addr, ok := parseAddrOrFlexibleIPv4(host)
	if !ok {
		return false
	}
	addr = addr.Unmap().WithZone("")
	if addr.IsLoopback() {
		return false
	}
	if addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, r := range reservedPrefixes {
		if r.Contains(addr) {
			return true
		}
	}
	return false
}

func IsClaudeStreamHost(host string) bool {
	return matchesStreamHost(normalizeHost(host))
}

func (e *Engine) Classify(host string) Category {
	return classifyWithConfig(e.configSnapshot(), host)
}

func classifyWithConfig(cfg *config.Config, host string) Category {
	h := normalizeHost(host)
	if IsLoopbackHost(h) {
		return CategoryLoopback
	}
	if cfg != nil {
		for _, d := range cfg.Shield.ExtraBlockedDomains {
			if matchesDomain(h, d) {
				return CategoryTelemetry
			}
		}
	}
	for _, d := range defaultTelemetryDomains {
		if matchesDomain(h, d) {
			return CategoryTelemetry
		}
	}
	if IsAnthropicIP(h) {
		return CategoryAnthropic
	}
	for _, d := range EffectiveProtectedDomains(cfg) {
		if matchesDomain(h, d) {
			return CategoryAnthropic
		}
	}
	for _, d := range defaultAuthDomains {
		if matchesDomain(h, d) {
			return CategoryAuth
		}
	}
	for _, r := range safeCorporateRulesRaw(cfg) {
		if r.IsSuffix {
			if matchesDomain(h, r.Domain) {
				return CategoryCorporate
			}
		} else if h == r.Domain {
			return CategoryCorporate
		}
	}
	if IsPrivateNonLoopbackIP(h) {
		return CategoryPrivate
	}
	return CategoryPublic
}

// Evaluate determines how the gateway handles a connection given current Egress Gate state.
func (e *Engine) Evaluate(hostport string, gateOpen bool, gateReason string) Decision {
	return e.EvaluateWithGate(hostport, gateOpen, false, gateReason)
}

// EvaluateWithGate determines how the gateway handles a connection given current Egress Gate state
// and whether an explicit administrator manual lock is active.
func (e *Engine) EvaluateWithGate(hostport string, gateOpen bool, manualLock bool, gateReason string) Decision {
	cfg := e.configSnapshot()
	host, port := SplitHostPort(hostport)
	cat := classifyWithConfig(cfg, host)
	dec := Decision{
		Host:           host,
		Port:           port,
		Category:       cat,
		IsClaudeStream: cat == CategoryAnthropic && IsClaudeStreamHost(host),
	}

	switch cat {
	case CategoryLoopback:
		dec.Action = ActionDirectLocal
		dec.Reason = "loopback/local service"
		return dec

	case CategoryCorporate:
		if cfg != nil && cfg.Shield.AllowCorporateDirect {
			dec.Action = ActionDirectCorporate
			dec.Reason = "corporate allowlist direct"
			return dec
		}

	case CategoryTelemetry:
		if cfg != nil && cfg.Shield.TelemetryShield {
			dec.Action = ActionBlockTelemetry
			dec.Reason = "blocked by telemetry shield"
			return dec
		}

	case CategoryPrivate:
		if cfg != nil && cfg.Shield.BlockPrivateTargets {
			dec.Action = ActionBlockPrivate
			dec.Reason = "blocked private/internal IP target"
			return dec
		}
		dec.Action = ActionDirectLocal
		dec.Reason = "private LAN direct"
		return dec

	case CategoryAuth:
		// Keep interactive OAuth (Google/Apple) direct unless ProxyAuthDomains=true, while
		// embedded captcha/billing/session flows (Turnstile/hCaptcha/Stripe/Stytch) that reach
		// the gateway must stay on the static residential egress IP to avoid split-IP flags.
		if !IsChallengeBillingDomain(host) && (cfg == nil || !cfg.Shield.ProxyAuthDomains) {
			dec.Action = ActionDirectLocal
			dec.Reason = "direct via normal host network (strict Claude-only proxy mode)"
			return dec
		}
	}

	// Protected or public egress traffic.
	// An explicit administrator ManualLock MUST always fail-closed (503) even when FailClosed=false.
	failClosed := cfg == nil || cfg.Egress.FailClosed
	if manualLock || (!gateOpen && failClosed) {
		if gateReason == "" {
			if manualLock {
				gateReason = "manual fail-closed lock active"
			} else {
				gateReason = "egress gate locked"
			}
		}
		dec.Action = ActionBlockFailClosed
		dec.Reason = "fail-closed: " + gateReason
		return dec
	}

	// Detect split-IP risk when riding on a rule-based local proxy (e.g. Clash Verge).
	if cat == CategoryPublic && cfg != nil && cfg.Upstream.Mode == "local-proxy" {
		dec.SplitIPWarning = true
		if cfg.Egress.StrictDomainIsolation {
			dec.Action = ActionBlockStrictSplit
			dec.Reason = "blocked non-Claude public host under local-proxy strict mode (prevents split-IP)"
			return dec
		}
		dec.Action = ActionProxy
		dec.Reason = "forwarded via local-proxy (split-IP risk: verify upstream routes this domain via static IP)"
		return dec
	}

	dec.Action = ActionProxy
	dec.Reason = "forwarded via verified static-IP upstream"
	return dec
}
