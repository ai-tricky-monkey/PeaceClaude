package policy

import (
	"strings"

	"peaceclaude/internal/config"
)

// ProviderPack is a built-in AI provider domain pack routed through the static-IP gate.
type ProviderPack struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Desc          string   `json:"desc"`
	Required      bool     `json:"required"`
	Domains       []string `json:"domains"`
	StreamDomains []string `json:"-"`
}

var providerPacks = []ProviderPack{
	{
		ID: "claude", Name: "Claude", Required: true,
		Desc:          "Claude Desktop / Claude Code / claude.ai（必选，始终走静态 IP）",
		Domains:       []string{"anthropic.com", "claude.ai", "claude.com", "claudeusercontent.com", "fuck-claude.app"},
		StreamDomains: []string{"anthropic.com", "claude.ai"},
	},
	{
		ID: "openai", Name: "GPT & Codex",
		Desc: "ChatGPT / Codex CLI / OpenAI API 登录与会话流量",
		Domains: []string{
			"openai.com", "chatgpt.com", "oaistatic.com", "oaiusercontent.com",
			"auth.openai.com", "auth0.openai.com", "api.openai.com", "chat.openai.com", "ab.chatgpt.com",
			"chatgpt.site", "chatgpt-team.site",
		},
		StreamDomains: []string{"api.openai.com", "chatgpt.com", "chat.openai.com"},
	},
	{
		ID: "antigravity", Name: "Antigravity",
		Desc: "Google Antigravity / agy 的 Cloud Code API 与 OAuth 令牌刷新（不含 accounts.google.com）",
		Domains: []string{
			"antigravity.google", "cloudcode-pa.googleapis.com", "daily-cloudcode-pa.googleapis.com",
			"autopush-cloudcode-pa.googleapis.com", "generativelanguage.googleapis.com",
			"oauth2.googleapis.com", "www.googleapis.com", "people.googleapis.com",
			"openidconnect.googleapis.com", "aicode.googleapis.com",
		},
		StreamDomains: []string{
			"cloudcode-pa.googleapis.com", "daily-cloudcode-pa.googleapis.com",
			"autopush-cloudcode-pa.googleapis.com", "generativelanguage.googleapis.com",
			"aicode.googleapis.com",
		},
	},
	{
		ID: "gemini", Name: "Gemini",
		Desc: "Gemini CLI / Gemini Web / AI Studio 模型与会话接口（不含 accounts.google.com）",
		Domains: []string{
			"gemini.google.com", "aistudio.google.com", "generativelanguage.googleapis.com",
			"cloudcode-pa.googleapis.com", "daily-cloudcode-pa.googleapis.com", "autopush-cloudcode-pa.googleapis.com",
		},
		StreamDomains: []string{
			"generativelanguage.googleapis.com",
			"cloudcode-pa.googleapis.com", "daily-cloudcode-pa.googleapis.com", "autopush-cloudcode-pa.googleapis.com",
		},
	},
	{
		ID: "cursor", Name: "Cursor",
		Desc:          "Cursor IDE / Cursor Agent 账号与模型接口",
		Domains:       []string{"cursor.com", "cursor.sh"},
		StreamDomains: []string{"api2.cursor.sh", "api.cursor.com"},
	},
}

// backendOnlyDomains are JSON API / static CDN hosts that must be proxied but must not be
// touched by the browser MV3 shield extension (they are never visited as pages).
var backendOnlyDomains = map[string]bool{
	"oauth2.googleapis.com": true, "www.googleapis.com": true, "people.googleapis.com": true,
	"openidconnect.googleapis.com": true, "aicode.googleapis.com": true,
	"cloudcode-pa.googleapis.com": true, "daily-cloudcode-pa.googleapis.com": true,
	"autopush-cloudcode-pa.googleapis.com": true, "generativelanguage.googleapis.com": true,
	"oaistatic.com": true, "oaiusercontent.com": true, "api.openai.com": true,
}

// ProviderPacks returns a defensive copy of the built-in provider pack registry.
func ProviderPacks() []ProviderPack {
	out := make([]ProviderPack, len(providerPacks))
	for i, p := range providerPacks {
		p.Domains = append([]string(nil), p.Domains...)
		p.StreamDomains = append([]string(nil), p.StreamDomains...)
		out[i] = p
	}
	return out
}

func claudePackDomains() []string {
	for _, p := range providerPacks {
		if p.ID == "claude" {
			return append([]string(nil), p.Domains...)
		}
	}
	return nil
}

func matchesStreamHost(host string) bool {
	if host == "" {
		return false
	}
	for _, p := range providerPacks {
		for _, d := range p.StreamDomains {
			if matchesDomain(host, d) {
				return true
			}
		}
	}
	return false
}

func IsValidProviderPack(id string) bool {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, p := range providerPacks {
		if p.ID == id {
			return true
		}
	}
	return false
}

// EnabledPackSet returns the set of enabled pack IDs ("claude" is always enabled).
func EnabledPackSet(cfg *config.Config) map[string]bool {
	set := map[string]bool{"claude": true}
	if cfg == nil {
		return set
	}
	for _, id := range cfg.Shield.EnabledProviderPacks {
		id = strings.ToLower(strings.TrimSpace(id))
		if IsValidProviderPack(id) {
			set[id] = true
		}
	}
	return set
}

func cleanDomain(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimPrefix(s, "*.")
	s = strings.TrimPrefix(s, ".")
	return strings.TrimRight(s, ".")
}

// EffectiveProtectedDomains merges enabled pack domains with extra_claude_domains (deduplicated).
func EffectiveProtectedDomains(cfg *config.Config) []string {
	enabled := EnabledPackSet(cfg)
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		if c := cleanDomain(raw); c != "" && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	for _, p := range providerPacks {
		if !enabled[p.ID] {
			continue
		}
		for _, d := range p.Domains {
			add(d)
		}
	}
	if cfg != nil {
		for _, d := range cfg.Shield.ExtraClaudeDomains {
			add(d)
		}
	}
	return out
}

// EffectiveBrowserShieldDomains is EffectiveProtectedDomains minus backend-only API/CDN hosts.
// Extra domains are returned raw so callers can keep their URL-sanitising logic.
func EffectiveBrowserShieldDomains(cfg *config.Config) []string {
	enabled := EnabledPackSet(cfg)
	seen := make(map[string]bool)
	var out []string
	add := func(raw string) {
		c := cleanDomain(raw)
		if c == "" || backendOnlyDomains[c] || seen[c] {
			return
		}
		seen[c] = true
		out = append(out, raw)
	}
	for _, p := range providerPacks {
		if !enabled[p.ID] {
			continue
		}
		for _, d := range p.Domains {
			add(d)
		}
	}
	if cfg != nil {
		for _, d := range cfg.Shield.ExtraClaudeDomains {
			add(d)
		}
	}
	return out
}

func packDomainsByID(id string) []string {
	for _, p := range providerPacks {
		if p.ID == id {
			return p.Domains
		}
	}
	return nil
}

// ProductForHost classifies a raw host or host:port into one of:
// claude | openai | gemini | antigravity | cursor | telemetry | other.
func ProductForHost(host string) string {
	h, _ := SplitHostPort(host)
	if h == "" {
		return "other"
	}
	for _, d := range defaultTelemetryDomains {
		if matchesDomain(h, d) {
			return "telemetry"
		}
	}
	for _, d := range packDomainsByID("claude") {
		if matchesDomain(h, d) {
			return "claude"
		}
	}
	if IsAnthropicIP(h) {
		return "claude"
	}
	for _, d := range packDomainsByID("openai") {
		if matchesDomain(h, d) {
			return "openai"
		}
	}
	for _, d := range []string{"gemini.google.com", "aistudio.google.com", "generativelanguage.googleapis.com"} {
		if matchesDomain(h, d) {
			return "gemini"
		}
	}
	for _, d := range packDomainsByID("antigravity") {
		if matchesDomain(h, d) {
			return "antigravity"
		}
	}
	for _, d := range packDomainsByID("cursor") {
		if matchesDomain(h, d) {
			return "cursor"
		}
	}
	return "other"
}

// ProductForEvent derives the product label for an audit/capture entry using host, category, and kind.
func ProductForEvent(host, category, kind string) string {
	k := strings.ToLower(strings.TrimSpace(kind))
	c := strings.ToLower(strings.TrimSpace(category))
	if k == "blocked_telemetry" || c == string(CategoryTelemetry) {
		return "telemetry"
	}
	p := ProductForHost(host)
	if p == "other" && c == string(CategoryAnthropic) {
		return "claude"
	}
	return p
}

// IsValidAuditProduct reports whether p is a valid audit/capture product filter key.
func IsValidAuditProduct(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "", "all", "claude", "openai", "antigravity", "gemini", "cursor", "telemetry", "other":
		return true
	default:
		return false
	}
}
