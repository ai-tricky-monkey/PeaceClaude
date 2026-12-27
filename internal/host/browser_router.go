package host

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/policy"
)

const (
	PeaceClaudeBundleID = "com.peaceclaude.launcher.app"
	maxRouteHistory     = 40
)

type InstalledBrowser struct {
	BundleID         string `json:"bundle_id"`
	Name             string `json:"name"`
	AppPath          string `json:"app_path"`
	IsCurrentDefault bool   `json:"is_current_default,omitempty"`
}

type RouteDecision struct {
	URL            string `json:"url"`
	SanitizedURL   string `json:"sanitized_url"`
	Host           string `json:"host"`
	Target         string `json:"target"` // isolated_browser | fallback_browser | peaceclaude_ui | reject
	Reason         string `json:"reason"`
	Profile        string `json:"profile,omitempty"`
	FallbackBundle string `json:"fallback_bundle,omitempty"`
	FallbackName   string `json:"fallback_name,omitempty"`
	FallbackApp    string `json:"fallback_app,omitempty"`
}

type RouteRecord struct {
	Timestamp    time.Time `json:"timestamp"`
	SanitizedURL string    `json:"sanitized_url"`
	Host         string    `json:"host"`
	Target       string    `json:"target"`
	TargetLabel  string    `json:"target_label"`
	Reason       string    `json:"reason"`
	Profile      string    `json:"profile,omitempty"`
}

type BrowserRouterStatus struct {
	Supported              bool               `json:"supported"`
	IsSystemDefault        bool               `json:"is_system_default"`
	CurrentDefaultBundle   string             `json:"current_default_bundle,omitempty"`
	CurrentDefaultName     string             `json:"current_default_name,omitempty"`
	Fallback               InstalledBrowser   `json:"fallback"`
	InstalledBrowsers      []InstalledBrowser `json:"installed_browsers"`
	CLIAutoIsolatedBrowser bool               `json:"cli_auto_isolated_browser"`
	RouteAuthDomains       bool               `json:"route_auth_domains"`
	ExtraIsolatedDomains   []string           `json:"extra_isolated_domains,omitempty"`
	RecentRoutes           []RouteRecord      `json:"recent_routes"`
}

type RouteHistory struct {
	mu      sync.Mutex
	records []RouteRecord
}

func NewRouteHistory() *RouteHistory {
	return &RouteHistory{records: make([]RouteRecord, 0, maxRouteHistory)}
}

func (h *RouteHistory) Record(d RouteDecision) {
	if h == nil {
		return
	}
	label := "已拒绝"
	switch d.Target {
	case "isolated_browser":
		label = "隔离 Chrome"
		if d.Profile != "" {
			label += " (" + d.Profile + ")"
		}
	case "fallback_browser":
		if strings.TrimSpace(d.FallbackName) != "" {
			label = d.FallbackName
		} else {
			label = "日常浏览器"
		}
	case "peaceclaude_ui":
		label = "PeaceClaude 控制台"
	}
	rec := RouteRecord{
		Timestamp:    time.Now().UTC(),
		SanitizedURL: d.SanitizedURL,
		Host:         d.Host,
		Target:       d.Target,
		TargetLabel:  label,
		Reason:       d.Reason,
		Profile:      d.Profile,
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = append([]RouteRecord{rec}, h.records...)
	if len(h.records) > maxRouteHistory {
		h.records = h.records[:maxRouteHistory]
	}
}

func (h *RouteHistory) List() []RouteRecord {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]RouteRecord, len(h.records))
	copy(out, h.records)
	return out
}

// SanitizeRouteURL strips query parameters and fragments so OAuth codes, states,
// and tokens never land in routing logs or UI history.
func SanitizeRouteURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return strings.TrimSpace(raw)
	}
	out := &url.URL{
		Scheme: strings.ToLower(u.Scheme),
		Host:   u.Host,
		Path:   u.Path,
	}
	return out.String()
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func matchesExtraDomain(host string, extras []string) (string, bool) {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	for _, raw := range extras {
		d := strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(raw), "*."), "."))
		if d == "" {
			continue
		}
		if h == d || strings.HasSuffix(h, "."+d) {
			return d, true
		}
	}
	return "", false
}

var thirdPartyAuthHosts = map[string]bool{
	"accounts.google.com":         true,
	"appleid.apple.com":           true,
	"login.microsoftonline.com":   true,
	"auth0.com":                   true,
	"clerk.com":                   true,
	"accounts.youtube.com":        true,
}

func isAIThirdPartyAuthCallback(cfg *config.Config, u *url.URL) bool {
	if u == nil {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !thirdPartyAuthHosts[host] {
		return false
	}
	q := u.Query()
	for _, key := range []string{"redirect_uri", "continue", "return_to", "callback", "url", "next", "target"} {
		val := strings.TrimSpace(q.Get(key))
		if val == "" {
			continue
		}
		target, err := url.Parse(val)
		if err != nil || target.Hostname() == "" {
			continue
		}
		th := strings.ToLower(strings.TrimSuffix(target.Hostname(), "."))
		if _, ok := matchesProtectedBrowserHost(cfg, th); ok {
			return true
		}
	}
	return false
}

// matchesProtectedBrowserHost checks ONLY browser-navigable AI provider web domains
// (excluding non-AI domains when StrictDomainIsolation=false and excluding backend-only APIs).
func matchesProtectedBrowserHost(cfg *config.Config, host string) (string, bool) {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if h == "" {
		return "", false
	}
	if matched, ok := matchesExtraDomain(h, cfg.BrowserRouter.ExtraIsolatedDomains); ok {
		return matched, true
	}
	if matched, ok := matchesExtraDomain(h, cfg.Shield.ExtraClaudeDomains); ok {
		return matched, true
	}
	// Core Anthropic/Claude OAuth & web domains are always isolated, plus user-enabled packs.
	for _, d := range policy.EffectiveBrowserShieldDomains(cfg) {
		dl := strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(d), "*."), "."))
		if dl == "" {
			continue
		}
		if h == dl || strings.HasSuffix(h, "."+dl) {
			return dl, true
		}
	}
	return "", false
}

// IsIsolatedAIURL reports whether rawURL should be opened inside PeaceClaude's isolated browser.
func IsIsolatedAIURL(cfg *config.Config, rawURL string) (bool, string) {
	dec := DecideBrowserRoute(cfg, rawURL, InstalledBrowser{})
	if dec.Target == "isolated_browser" {
		return true, dec.Reason
	}
	return false, dec.Reason
}

// DecideBrowserRoute deterministically decides whether rawURL opens in the isolated Chrome profile,
// PeaceClaude's local dashboard, or the user's non-PeaceClaude fallback browser.
func DecideBrowserRoute(cfg *config.Config, rawURL string, fallback InstalledBrowser) RouteDecision {
	if cfg == nil {
		cfg = config.Default()
	}
	trimmed := strings.TrimSpace(rawURL)
	dec := RouteDecision{
		URL:          trimmed,
		SanitizedURL: SanitizeRouteURL(trimmed),
		Profile:      cfg.ActiveProfile,
	}
	// Never return PeaceClaude itself as a fallback target (hard anti-recursion guard).
	if !strings.EqualFold(strings.TrimSpace(fallback.BundleID), PeaceClaudeBundleID) {
		dec.FallbackBundle = strings.TrimSpace(fallback.BundleID)
		dec.FallbackName = strings.TrimSpace(fallback.Name)
		dec.FallbackApp = strings.TrimSpace(fallback.AppPath)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		dec.Target = "reject"
		dec.Reason = "无效的 URL 地址"
		return dec
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		dec.Target = "reject"
		dec.Reason = fmt.Sprintf("出于安全策略仅路由 http/https 链接（拒绝 %s://）", scheme)
		return dec
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	dec.Host = host

	if isLoopbackHost(host) {
		port := u.Port()
		if port == strconv.Itoa(cfg.Listen.ControlPort) {
			dec.Target = "peaceclaude_ui"
			dec.Reason = "PeaceClaude 本地控制台地址"
			return dec
		}
		dec.Target = "fallback_browser"
		dec.Reason = "本地回环开发地址，转交日常浏览器"
		return dec
	}

	// Check browser-navigable protected AI provider domains (Claude/OAuth + enabled packs + custom domains).
	// NOTE: We intentionally do NOT call eng.Evaluate() here because with StrictDomainIsolation=false,
	// eng.Evaluate() proxies all general web traffic (Google, GitHub, etc.), which would hijack normal browsing.
	if matched, ok := matchesProtectedBrowserHost(cfg, host); ok {
		dec.Target = "isolated_browser"
		if _, isCustom := matchesExtraDomain(host, cfg.BrowserRouter.ExtraIsolatedDomains); isCustom {
			dec.Reason = fmt.Sprintf("命中自定义隔离域名（%s）", matched)
		} else {
			dec.Reason = fmt.Sprintf("命中受护 AI 安全域（%s）", matched)
		}
		return dec
	}

	if cfg.BrowserRouter.ShouldRouteAuthDomains() && isAIThirdPartyAuthCallback(cfg, u) {
		dec.Target = "isolated_browser"
		dec.Reason = "AI 第三方 OAuth 登录回调"
		return dec
	}

	dec.Target = "fallback_browser"
	dec.Reason = "日常网页，转交原浏览器"
	return dec
}

// ResolveFallbackBrowser picks the safest non-PeaceClaude browser for forwarding everyday links.
func ResolveFallbackBrowser(cfg *config.Config, installed []InstalledBrowser, currentDefault string) InstalledBrowser {
	cleanInstalled := make([]InstalledBrowser, 0, len(installed))
	byBundle := map[string]InstalledBrowser{}
	for _, b := range installed {
		if strings.EqualFold(strings.TrimSpace(b.BundleID), PeaceClaudeBundleID) {
			continue
		}
		if strings.TrimSpace(b.BundleID) == "" && strings.TrimSpace(b.AppPath) == "" {
			continue
		}
		cleanInstalled = append(cleanInstalled, b)
		byBundle[strings.ToLower(b.BundleID)] = b
	}
	if cfg != nil {
		want := strings.ToLower(strings.TrimSpace(cfg.BrowserRouter.FallbackBrowserBundle))
		if want != "" && want != strings.ToLower(PeaceClaudeBundleID) {
			if b, ok := byBundle[want]; ok {
				return b
			}
			return InstalledBrowser{
				BundleID: strings.TrimSpace(cfg.BrowserRouter.FallbackBrowserBundle),
				Name:     strings.TrimSpace(cfg.BrowserRouter.FallbackBrowserName),
				AppPath:  strings.TrimSpace(cfg.BrowserRouter.FallbackBrowserApp),
			}
		}
	}
	cur := strings.ToLower(strings.TrimSpace(currentDefault))
	if cur != "" && cur != strings.ToLower(PeaceClaudeBundleID) {
		if b, ok := byBundle[cur]; ok {
			return b
		}
	}
	for _, pref := range []string{
		"company.thebrowser.dia",
		"company.thebrowser.Browser",
		"com.google.Chrome",
		"com.brave.Browser",
		"com.microsoft.edgemac",
		"org.mozilla.firefox",
		"com.apple.Safari",
	} {
		if b, ok := byBundle[strings.ToLower(pref)]; ok {
			return b
		}
	}
	if len(cleanInstalled) > 0 {
		return cleanInstalled[0]
	}
	return InstalledBrowser{}
}

// InspectBrowserRouterStatus summarizes current macOS default browser, fallback browser,
// installed browsers, and recent sanitized routing history.
func InspectBrowserRouterStatus(cfg *config.Config, hist *RouteHistory) BrowserRouterStatus {
	if cfg == nil {
		cfg = config.Default()
	}
	installed := DiscoverInstalledBrowsers()
	curDefault := DetectSystemDefaultBrowser()
	fallback := ResolveFallbackBrowser(cfg, installed, curDefault)
	curName := ""
	for i := range installed {
		if strings.EqualFold(installed[i].BundleID, curDefault) {
			installed[i].IsCurrentDefault = true
			curName = installed[i].Name
		}
	}
	if strings.EqualFold(curDefault, PeaceClaudeBundleID) {
		curName = "PeaceClaude"
	}
	return BrowserRouterStatus{
		Supported:              browserRouterSupported(),
		IsSystemDefault:        strings.EqualFold(curDefault, PeaceClaudeBundleID),
		CurrentDefaultBundle:   curDefault,
		CurrentDefaultName:     curName,
		Fallback:               fallback,
		InstalledBrowsers:      installed,
		CLIAutoIsolatedBrowser: cfg.BrowserRouter.ShouldCLIAutoIsolatedBrowser(),
		RouteAuthDomains:       cfg.BrowserRouter.ShouldRouteAuthDomains(),
		ExtraIsolatedDomains:   append([]string(nil), cfg.BrowserRouter.ExtraIsolatedDomains...),
		RecentRoutes:           hist.List(),
	}
}
