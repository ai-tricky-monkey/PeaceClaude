package policy

import (
	"testing"

	"peaceclaude/internal/config"
)

func TestProviderPacksRegistryAndRequiredClaude(t *testing.T) {
	packs := ProviderPacks()
	want := []string{"claude", "openai", "antigravity", "gemini", "cursor"}
	if len(packs) != len(want) {
		t.Fatalf("packs=%d want %d", len(packs), len(want))
	}
	for i, id := range want {
		if packs[i].ID != id {
			t.Fatalf("pack[%d]=%s want %s", i, packs[i].ID, id)
		}
	}
	if !packs[0].Required {
		t.Fatalf("claude pack must be required")
	}
	// defensive copy
	packs[1].Domains[0] = "mutated.example"
	if ProviderPacks()[1].Domains[0] == "mutated.example" {
		t.Fatalf("ProviderPacks must return a defensive copy")
	}
}

func TestEffectiveProtectedDomainsFollowEnabledPacks(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.EnabledProviderPacks = []string{"claude"}
	eng := NewEngine(cfg)
	if got := eng.Classify("chatgpt.com"); got == CategoryAnthropic {
		t.Fatalf("openai pack disabled: chatgpt.com must not be protected, got %s", got)
	}
	cfg.Shield.EnabledProviderPacks = []string{"claude", "openai", "antigravity", "cursor"}
	eng.UpdateConfig(cfg)
	for _, h := range []string{"chatgpt.com", "api.openai.com", "oauth2.googleapis.com", "daily-cloudcode-pa.googleapis.com", "api2.cursor.sh", "claude.ai"} {
		if got := eng.Classify(h); got != CategoryAnthropic {
			t.Fatalf("%s should be protected when packs enabled, got %s", h, got)
		}
	}
	// accounts.google.com must stay in the auth category (DIRECT unless proxy_auth_domains).
	if got := eng.Classify("accounts.google.com"); got != CategoryAuth {
		t.Fatalf("accounts.google.com must stay CategoryAuth, got %s", got)
	}
	dec := eng.Evaluate("oauth2.googleapis.com:443", true, "")
	if dec.Action != ActionProxy {
		t.Fatalf("oauth2.googleapis.com must be proxied with antigravity pack, got %+v", dec)
	}
	dec = eng.Evaluate("accounts.google.com:443", true, "")
	if dec.Action != ActionDirectLocal {
		t.Fatalf("accounts.google.com must remain direct, got %+v", dec)
	}
}

func TestBrowserShieldExcludesBackendOnlyDomains(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.EnabledProviderPacks = []string{"claude", "openai", "antigravity", "cursor"}
	for _, d := range EffectiveBrowserShieldDomains(cfg) {
		if backendOnlyDomains[cleanDomain(d)] {
			t.Fatalf("backend-only domain %s must not be in browser shield list", d)
		}
	}
	found := false
	for _, d := range EffectiveBrowserShieldDomains(cfg) {
		if d == "chatgpt.com" {
			found = true
		}
	}
	if !found {
		t.Fatalf("chatgpt.com must be in browser shield list")
	}
}

func TestSingleSourceOfTruthAndStreamHosts(t *testing.T) {
	packs := ProviderPacks()
	claudeDomains := ClaudeDomains()
	if len(claudeDomains) != len(packs[0].Domains) {
		t.Fatalf("ClaudeDomains len=%d want %d", len(claudeDomains), len(packs[0].Domains))
	}
	for i, d := range packs[0].Domains {
		if claudeDomains[i] != d {
			t.Fatalf("ClaudeDomains[%d]=%q want %q", i, claudeDomains[i], d)
		}
	}
	claudeDomains[0] = "mutated.example"
	if ClaudeDomains()[0] == "mutated.example" {
		t.Fatal("ClaudeDomains must return a defensive copy")
	}

	cfg := config.Default()
	cfg.Shield.EnabledProviderPacks = []string{"claude", "openai", "antigravity", "cursor"}
	cfg.Shield.ExtraClaudeDomains = []string{"claude.ai", "custom-claude.example", "custom-claude.example", "oauth2.googleapis.com"}
	shield := EffectiveBrowserShieldDomains(cfg)
	counts := map[string]int{}
	for _, d := range shield {
		counts[cleanDomain(d)]++
		if d == "accounts.google.com" {
			t.Fatal("accounts.google.com must not enter EffectiveBrowserShieldDomains")
		}
		if backendOnlyDomains[cleanDomain(d)] {
			t.Fatalf("backend-only host %q leaked into EffectiveBrowserShieldDomains", d)
		}
	}
	if counts["claude.ai"] != 1 || counts["custom-claude.example"] != 1 {
		t.Fatalf("expected deduplicated EffectiveBrowserShieldDomains, got counts=%v", counts)
	}

	for _, streamHost := range []string{
		"api.anthropic.com",
		"a-api.anthropic.com",
		"claude.ai",
		"api.openai.com",
		"chatgpt.com",
		"chat.openai.com",
		"cloudcode-pa.googleapis.com",
		"daily-cloudcode-pa.googleapis.com",
		"autopush-cloudcode-pa.googleapis.com",
		"generativelanguage.googleapis.com",
		"aicode.googleapis.com",
		"api2.cursor.sh",
		"api.cursor.com",
	} {
		if !IsClaudeStreamHost(streamHost) {
			t.Fatalf("expected IsClaudeStreamHost(%q)=true", streamHost)
		}
	}
	if IsClaudeStreamHost("accounts.google.com") || IsClaudeStreamHost("example.com") {
		t.Fatal("non-stream host must not match IsClaudeStreamHost")
	}
}

func TestFuckClaudeAppInSingleSourceOfTruth(t *testing.T) {
	cfg := config.Default()
	var inClaude, inProtected, inShield bool
	for _, d := range ClaudeDomains() {
		if d == "fuck-claude.app" {
			inClaude = true
		}
	}
	for _, d := range EffectiveProtectedDomains(cfg) {
		if d == "fuck-claude.app" {
			inProtected = true
		}
	}
	for _, d := range EffectiveBrowserShieldDomains(cfg) {
		if d == "fuck-claude.app" {
			inShield = true
		}
	}
	if !inClaude || !inProtected || !inShield {
		t.Fatalf("fuck-claude.app must be in single source of truth: claude=%t protected=%t shield=%t", inClaude, inProtected, inShield)
	}

	eng := NewEngine(cfg)
	if got := eng.Classify("fuck-claude.app"); got != CategoryAnthropic {
		t.Fatalf("expected fuck-claude.app CategoryAnthropic, got %s", got)
	}
	if dec := eng.Evaluate("fuck-claude.app:443", true, ""); dec.Action != ActionProxy || dec.IsClaudeStream {
		t.Fatalf("expected fuck-claude.app ActionProxy & IsClaudeStream=false, got %+v", dec)
	}
	if dec := eng.Evaluate("fuck-claude.app:443", false, "locked"); dec.Action != ActionBlockFailClosed {
		t.Fatalf("expected fuck-claude.app fail-closed when locked, got %+v", dec)
	}
}

func TestProductForHostAndEvent(t *testing.T) {
	cases := []struct {
		host string
		want string
	}{
		{"api.anthropic.com:443", "claude"},
		{"CLAUDE.AI.", "claude"},
		{"160.79.104.10:443", "claude"},
		{"chatgpt.com:443", "openai"},
		{"api.openai.com", "openai"},
		{"gemini.google.com:443", "gemini"},
		{"aistudio.google.com", "gemini"},
		{"generativelanguage.googleapis.com:443", "gemini"},
		{"daily-cloudcode-pa.googleapis.com:443", "antigravity"},
		{"antigravity.google", "antigravity"},
		{"api2.cursor.sh:443", "cursor"},
		{"sentry.io:443", "telemetry"},
		{"example.com:443", "other"},
	}
	for _, tc := range cases {
		if got := ProductForHost(tc.host); got != tc.want {
			t.Fatalf("ProductForHost(%q) = %q, want %q", tc.host, got, tc.want)
		}
	}
	if got := ProductForEvent("custom-telemetry.example:443", "telemetry", "blocked_telemetry"); got != "telemetry" {
		t.Fatalf("ProductForEvent telemetry = %q, want telemetry", got)
	}
	if got := ProductForEvent("127.0.0.1:443", "anthropic", ""); got != "claude" {
		t.Fatalf("ProductForEvent anthropic fallback = %q, want claude", got)
	}
	for _, valid := range []string{"", "all", "claude", "openai", "antigravity", "gemini", "cursor", "telemetry", "other"} {
		if !IsValidAuditProduct(valid) {
			t.Fatalf("IsValidAuditProduct(%q) = false", valid)
		}
	}
	if IsValidAuditProduct("evil") {
		t.Fatal("IsValidAuditProduct(evil) must be false")
	}
}
