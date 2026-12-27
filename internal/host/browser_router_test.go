package host

import (
	"strings"
	"testing"

	"peaceclaude/internal/config"
)

func TestDecideBrowserRouteAndSanitization(t *testing.T) {
	cfg := config.Default()
	cfg.ActiveProfile = "hausheng"
	cfg.BrowserRouter.ExtraIsolatedDomains = []string{"custom-ai.example"}
	fallback := InstalledBrowser{BundleID: "company.thebrowser.dia", Name: "Dia", AppPath: "/Applications/Dia.app"}

	cases := []struct {
		name string
		url  string
		want string
	}{
		{"claude login", "https://claude.ai/login?redirect=foo", "isolated_browser"},
		{"claude oauth", "https://platform.claude.com/oauth/authorize?code=SECRET&state=XYZ", "isolated_browser"},
		{"custom isolated", "https://app.custom-ai.example/chat", "isolated_browser"},
		{"google oauth for claude", "https://accounts.google.com/o/oauth2/v2/auth?redirect_uri=https%3A%2F%2Fclaude.ai%2Fcallback", "isolated_browser"},
		{"plain google search", "https://www.google.com/search?q=golang", "fallback_browser"},
		{"github repo", "https://github.com/ai-tricky-monkey/PeaceClaude", "fallback_browser"},
		{"peaceclaude console", "http://127.0.0.1:18899/#accounts", "peaceclaude_ui"},
		{"reject javascript", "javascript:alert(1)", "reject"},
		{"reject file", "file:///etc/passwd", "reject"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dec := DecideBrowserRoute(cfg, tc.url, fallback)
			if dec.Target != tc.want {
				t.Fatalf("DecideBrowserRoute(%q) target=%q reason=%q, want %q", tc.url, dec.Target, dec.Reason, tc.want)
			}
			if strings.Contains(dec.SanitizedURL, "SECRET") || strings.Contains(dec.SanitizedURL, "XYZ") {
				t.Fatalf("SanitizedURL leaked query secrets: %q", dec.SanitizedURL)
			}
		})
	}
}

func TestResolveFallbackBrowserNeverReturnsPeaceClaude(t *testing.T) {
	cfg := config.Default()
	cfg.BrowserRouter.FallbackBrowserBundle = PeaceClaudeBundleID
	installed := []InstalledBrowser{
		{BundleID: PeaceClaudeBundleID, Name: "PeaceClaude", AppPath: "/Applications/PeaceClaude.app"},
		{BundleID: "company.thebrowser.dia", Name: "Dia", AppPath: "/Applications/Dia.app"},
		{BundleID: "com.apple.Safari", Name: "Safari", AppPath: "/System/Applications/Safari.app"},
	}
	fb := ResolveFallbackBrowser(cfg, installed, PeaceClaudeBundleID)
	if fb.BundleID == PeaceClaudeBundleID || fb.BundleID != "company.thebrowser.dia" {
		t.Fatalf("expected non-PeaceClaude fallback Dia, got %+v", fb)
	}
}

func TestSanitizeRouteURLStripsQueryAndFragment(t *testing.T) {
	got := SanitizeRouteURL("https://platform.claude.com/oauth/authorize?code=123&state=abc#frag")
	want := "https://platform.claude.com/oauth/authorize"
	if got != want {
		t.Fatalf("SanitizeRouteURL = %q, want %q", got, want)
	}
}
