package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestLoadSaveAndRedaction(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PEACECLAUDE_HOME", tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load default: %v", err)
	}
	if cfg.Listen.HTTPPort != 18897 || cfg.Listen.SOCKS5Port != 18898 || cfg.Listen.ControlPort != 18899 {
		t.Fatalf("unexpected default ports: %+v", cfg.Listen)
	}

	cfg.Upstream.Mode = "direct-socks5"
	cfg.Upstream.Address = "198.51.100.10:6331"
	cfg.Upstream.Username = "secret-user"
	cfg.Upstream.Password = "super-secret-pass-999"
	cfg.Egress.ExpectedIP = "198.51.100.10"

	if err := Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	fi, err := os.Stat(ConfigPath())
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("config file mode = %o, want 0600", fi.Mode().Perm())
	}

	reloaded, err := Load()
	if err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if reloaded.Upstream.Password != "super-secret-pass-999" {
		t.Fatalf("password did not persist")
	}

	red := reloaded.Redacted()
	raw, _ := json.Marshal(red)
	if strings.Contains(string(raw), "super-secret-pass-999") || strings.Contains(string(raw), "secret-user") {
		t.Fatalf("redacted config leaked credentials: %s", raw)
	}
	if !red.Upstream.HasCredentials {
		t.Fatalf("expected HasCredentials=true")
	}
}

func TestParseClashProxyNode(t *testing.T) {
	sample := `
mixed-port: 7897
proxies:
  - name: "Claude-US-1"
    type: socks5
    server: 198.51.100.10
    port: 6331
    username: "ws-user"
    password: "ws-secret-value"
  - { name: Claude-US-Chain, type: socks5, server: 198.51.100.10, port: 6331, username: 'u2', password: 'p2', dialer-proxy: Hop-1 }
proxy-groups:
  - name: Anthropic
    type: select
`
	n1, err := ParseClashProxyNode(sample, "Claude-US-1")
	if err != nil {
		t.Fatalf("parse block node: %v", err)
	}
	if n1.Type != "socks5" || n1.Server != "198.51.100.10" || n1.Port != "6331" || n1.Username != "ws-user" || n1.Password != "ws-secret-value" {
		t.Fatalf("unexpected block node: %+v", n1)
	}
	if strings.Contains(n1.Summary(), "ws-secret-value") {
		t.Fatalf("summary leaked password: %s", n1.Summary())
	}

	n2, err := ParseClashProxyNode(sample, "Claude-US-Chain")
	if err != nil {
		t.Fatalf("parse inline node: %v", err)
	}
	if n2.DialerProxy != "Hop-1" || n2.Password != "p2" {
		t.Fatalf("unexpected inline node: %+v", n2)
	}

	tmp := filepath.Join(t.TempDir(), "clash.yaml")
	if err := os.WriteFile(tmp, []byte(sample), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportClashNodeFromFile(tmp, "Claude-US-1"); err != nil {
		t.Fatalf("ImportClashNodeFromFile: %v", err)
	}

	// Regression test: zero-indented `- name:` list items directly under `proxies:` (Clash Verge runtime format).
	zeroIndent := `
proxies:
- name: Claude-US-1
  type: socks5
  server: 198.51.100.10
  port: 6331
  username: ws-u
  password: ws-p
  dialer-proxy: Hop-1
proxy-groups:
- name: Anthropic
`
	n3, err := ParseClashProxyNode(zeroIndent, "Claude-US-1")
	if err != nil {
		t.Fatalf("parse zero-indent node: %v", err)
	}
	if n3.Server != "198.51.100.10" || n3.Port != "6331" || n3.DialerProxy != "Hop-1" {
		t.Fatalf("unexpected zero-indent node: %+v", n3)
	}
}

func TestValidateRejectsInvalidConfig(t *testing.T) {
	c := Default()
	c.Upstream.Mode = "bogus"
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for invalid upstream mode")
	}
	c = Default()
	c.Listen.HTTPPort = c.Listen.SOCKS5Port
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for colliding ports")
	}
}

func TestNativeBrowserShieldDirForIgnoresGlobalEnv(t *testing.T) {
	globalDir := t.TempDir()
	customDir := t.TempDir()
	t.Setenv("PEACEGATE_HOME", globalDir)

	wantCustom := filepath.Join(customDir, "extensions", "native-browser-shield")
	if got := NativeBrowserShieldDirFor(customDir); got != wantCustom {
		t.Fatalf("NativeBrowserShieldDirFor(%q) = %q, want %q", customDir, got, wantCustom)
	}

	wantGlobal := filepath.Join(globalDir, "extensions", "native-browser-shield")
	if got := NativeBrowserShieldDir(); got != wantGlobal {
		t.Fatalf("NativeBrowserShieldDir() = %q, want %q", got, wantGlobal)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			base := filepath.Join(customDir, string(rune('a'+idx)))
			want := filepath.Join(base, "extensions", "native-browser-shield")
			if got := NativeBrowserShieldDirFor(base); got != want {
				t.Errorf("concurrent NativeBrowserShieldDirFor = %q, want %q", got, want)
			}
		}(i)
	}
	wg.Wait()
}

func TestSaveAndSaveToConcurrentAtomicNoLeftoverTmp(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PEACEGATE_HOME", home)
	customPath := filepath.Join(t.TempDir(), "nested", "custom-config.json")

	var wg sync.WaitGroup
	errCh := make(chan error, 64)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			c1 := Default()
			c1.Egress.ExpectedIP = "198.51.100.10"
			c1.Listen.HTTPPort = 18910 + idx
			if err := Save(c1); err != nil {
				errCh <- err
				return
			}
			c2 := Default()
			c2.Egress.ExpectedIP = "203.0.113.20"
			c2.Listen.HTTPPort = 19910 + idx
			if err := SaveTo(customPath, c2); err != nil {
				errCh <- err
				return
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent Save/SaveTo failed: %v", err)
	}

	if _, err := Load(); err != nil {
		t.Fatalf("Load after concurrent Save failed: %v", err)
	}
	fi, err := os.Stat(customPath)
	if err != nil {
		t.Fatalf("stat customPath: %v", err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("customPath perm = %o, want 0600", fi.Mode().Perm())
	}
	for _, dir := range []string{home, filepath.Dir(customPath)} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir(%s): %v", dir, err)
		}
		for _, e := range entries {
			if strings.Contains(e.Name(), ".tmp") {
				t.Fatalf("leftover temp file in %s: %s", dir, e.Name())
			}
		}
	}
}

func TestNormalizeAppearanceTextureArcSpacesAndProductProfiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PEACEGATE_HOME", home)

	cfg := Default()
	cfg.Appearance.SurfaceTexture = "  MARBLE "
	cfg.Shield.ArcProtectedProfiles = []string{"default", "Profile 2", "Profile 2", "../evil", "Profile 0", "Profile 8", "bad"}
	cfg.Shield.EnabledProviderPacks = []string{"claude", "gemini", "openai"}
	cfg.ActiveProductProfiles = map[string]string{
		"codex":       "work-codex",
		"gemini":      "default",
		"antigravity": "ag-team",
		"unknown":     "bad",
	}

	if err := Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Appearance.SurfaceTexture != "marble" {
		t.Fatalf("SurfaceTexture = %q, want marble", loaded.Appearance.SurfaceTexture)
	}
	wantArc := []string{"Default", "Profile 2", "Profile 8"}
	if len(loaded.Shield.ArcProtectedProfiles) != len(wantArc) {
		t.Fatalf("ArcProtectedProfiles = %v, want %v", loaded.Shield.ArcProtectedProfiles, wantArc)
	}
	for i, w := range wantArc {
		if loaded.Shield.ArcProtectedProfiles[i] != w {
			t.Fatalf("ArcProtectedProfiles[%d] = %q, want %q", i, loaded.Shield.ArcProtectedProfiles[i], w)
		}
	}
	if loaded.ActiveProductProfiles["codex"] != "work-codex" || loaded.ActiveProductProfiles["antigravity"] != "ag-team" {
		t.Fatalf("ActiveProductProfiles = %v", loaded.ActiveProductProfiles)
	}
	if _, ok := loaded.ActiveProductProfiles["gemini"]; ok {
		t.Fatalf("default active product profile should be pruned, got %v", loaded.ActiveProductProfiles)
	}
	if _, ok := loaded.ActiveProductProfiles["unknown"]; ok {
		t.Fatalf("unknown product should be pruned, got %v", loaded.ActiveProductProfiles)
	}
	red := loaded.Redacted()
	if red.ActiveProductProfiles["codex"] != "work-codex" {
		t.Fatalf("Redacted ActiveProductProfiles = %v", red.ActiveProductProfiles)
	}
	// Ensure Redacted returns a defensive clone.
	red.ActiveProductProfiles["codex"] = "mutated"
	if loaded.ActiveProductProfiles["codex"] != "work-codex" {
		t.Fatal("Redacted must clone ActiveProductProfiles")
	}

	loaded.Appearance.SurfaceTexture = "invalid-texture"
	loaded.Normalize()
	if loaded.Appearance.SurfaceTexture != "none" {
		t.Fatalf("invalid SurfaceTexture normalized to %q, want none", loaded.Appearance.SurfaceTexture)
	}
}

func TestNormalizeLoopbackProxyAddrAndValidation(t *testing.T) {
	validCases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"127.0.0.1:7897", "127.0.0.1:7897"},
		{"http://127.0.0.1:7897/", "127.0.0.1:7897"},
		{"https://LOCALHOST:7890", "localhost:7890"},
		{"[::1]:1080", "[::1]:1080"},
	}
	for _, tc := range validCases {
		got, err := NormalizeLoopbackProxyAddr(tc.in)
		if err != nil {
			t.Fatalf("NormalizeLoopbackProxyAddr(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("NormalizeLoopbackProxyAddr(%q) = %q, want %q", tc.in, got, tc.want)
		}
		cfg := Default()
		cfg.Shield.PACFallbackProxy = tc.in
		cfg.Normalize()
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate with valid PACFallbackProxy %q failed: %v", tc.in, err)
		}
		if cfg.Shield.PACFallbackProxy != tc.want {
			t.Fatalf("normalized cfg.Shield.PACFallbackProxy = %q, want %q", cfg.Shield.PACFallbackProxy, tc.want)
		}
	}

	invalidCases := []string{
		"192.168.1.2:7897",
		"8.8.8.8:7897",
		"evil.example:7897",
		`127.0.0.1:7897"; alert(1);//`,
		"socks5://127.0.0.1:7897",
		"127.0.0.1:0",
		"127.0.0.1:70000",
		"127.0.0.1:18897", // collides with PeaceClaude HTTP port
		"127.0.0.1:18898", // collides with PeaceClaude SOCKS5 port
		"127.0.0.1:18899", // collides with PeaceClaude Control port
	}
	for _, bad := range invalidCases {
		cfg := Default()
		cfg.Shield.PACFallbackProxy = bad
		cfg.Normalize()
		if err := cfg.Validate(); err == nil {
			t.Fatalf("Validate(%q) unexpectedly succeeded; want error", bad)
		}
	}
}
