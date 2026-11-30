package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/integrations"
)

func TestProvidersAndIntegrationsAPI(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PEACEGATE_HOME", filepath.Join(root, "home", ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	cfg.Egress.ExpectedIP = "198.51.100.10"

	srv := New(cfg, "/bin/echo")
	home := filepath.Join(root, "home")
	_ = os.MkdirAll(filepath.Join(home, ".local", "bin"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".local", "bin", "claude"), []byte("#!/bin/sh\necho native\n"), 0o755)
	srv.integrationsEnv = integrations.EnvOptions{
		HomeDir: home, OrcaAppPath: filepath.Join(root, "none.app"), OrcaDBPath: filepath.Join(root, "none.db"),
		T3HomeDir: filepath.Join(root, "none-t3"), T3AppPaths: []string{filepath.Join(root, "none-t3.app")},
		SkipProcessControl: true,
	}
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Shutdown(context.Background())
	base := "http://" + srv.ControlAddr()

	get := func(path string) (int, string) {
		resp, err := http.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	post := func(path string, body any) (int, string) {
		b, _ := json.Marshal(body)
		resp, err := http.Post(base+path, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(out)
	}

	// /peacegate.pac is an alias of /peaceclaude.pac
	c1, pac1 := get("/peacegate.pac")
	c2, pac2 := get("/peaceclaude.pac")
	if c1 != 200 || c2 != 200 || pac1 != pac2 || !strings.Contains(pac1, "PeaceClaude PAC") {
		t.Fatalf("PAC alias mismatch: %d %d", c1, c2)
	}
	if strings.Contains(pac1, "chatgpt.com") {
		t.Fatalf("openai pack is off by default")
	}

	code, body := get("/api/providers")
	var pv struct {
		Packs []struct {
			ID       string `json:"id"`
			Enabled  bool   `json:"enabled"`
			Required bool   `json:"required"`
		} `json:"packs"`
	}
	_ = json.Unmarshal([]byte(body), &pv)
	if code != 200 || len(pv.Packs) != 5 || !pv.Packs[0].Enabled || !pv.Packs[0].Required || pv.Packs[1].Enabled {
		t.Fatalf("providers GET wrong: %d %s", code, body)
	}

	if code, _ := post("/api/providers/update", map[string]any{"enabled_provider_packs": []string{"nope"}}); code != 400 {
		t.Fatalf("unknown pack must be 400, got %d", code)
	}
	if code, body := post("/api/providers/update", map[string]any{"enabled_provider_packs": []string{"openai", "antigravity"}}); code != 200 {
		t.Fatalf("update failed: %d %s", code, body)
	}
	_, pac3 := get("/peacegate.pac")
	for _, want := range []string{`"chatgpt.com"`, `"oauth2.googleapis.com"`} {
		if !strings.Contains(pac3, want) {
			t.Fatalf("PAC must route %s after enabling packs", want)
		}
	}
	if strings.Contains(pac3, `"accounts.google.com"`) {
		t.Fatalf("accounts.google.com must never be proxied by packs")
	}
	// disabling again must stick (no legacy re-inference)
	post("/api/providers/update", map[string]any{"enabled_provider_packs": []string{}})
	_, pac4 := get("/peacegate.pac")
	if strings.Contains(pac4, "chatgpt.com") {
		t.Fatalf("packs must be disabled again")
	}

	// integrations: sandbox has only the claude CLI
	code, body = get("/api/integrations")
	var iv struct {
		Clients []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"clients"`
		AutoSync bool `json:"auto_sync"`
	}
	_ = json.Unmarshal([]byte(body), &iv)
	if code != 200 || len(iv.Clients) != 3 || !iv.AutoSync {
		t.Fatalf("integrations GET wrong: %d %s", code, body)
	}
	if iv.Clients[0].ID != "claude_cli" || iv.Clients[0].Status != "not_integrated" || iv.Clients[1].Status != "not_installed" {
		t.Fatalf("unexpected statuses: %s", body)
	}

	code, body = post("/api/integrations/apply", map[string]any{"client": "all", "providers": []string{"claude", "codex"}})
	if code != 200 || !strings.Contains(body, "已跳过") || !strings.Contains(body, `"integrated"`) {
		t.Fatalf("apply all failed: %d %s", code, body)
	}
	if !slices.Contains(srv.configSnapshot().Integrations.SyncedClients, "claude_cli") {
		t.Fatalf("expected SyncedClients to contain claude_cli after apply, got %v", srv.configSnapshot().Integrations.SyncedClients)
	}
	_, pac5 := get("/peacegate.pac")
	if !strings.Contains(pac5, "chatgpt.com") {
		t.Fatalf("applying with codex must auto-enable the openai pack")
	}
	if code, _ := post("/api/integrations/apply", map[string]any{"client": "bogus"}); code != 400 {
		t.Fatalf("bogus client must be 400")
	}
	if code, _ := post("/api/integrations/sync-profile", map[string]any{"client": "bogus"}); code != 400 {
		t.Fatalf("sync-profile bogus client must be 400")
	}
	if code, body := post("/api/integrations/rollback", map[string]any{"client": "claude_cli"}); code != 200 || !strings.Contains(body, `"not_integrated"`) {
		t.Fatalf("rollback failed: %d %s", code, body)
	}
	if slices.Contains(srv.configSnapshot().Integrations.SyncedClients, "claude_cli") {
		t.Fatalf("expected SyncedClients to remove claude_cli after rollback, got %v", srv.configSnapshot().Integrations.SyncedClients)
	}
	// Rollback "all" skips missing clients and succeeds cleanly.
	if code, body := post("/api/integrations/rollback", map[string]any{"client": "all"}); code != 200 || !strings.Contains(body, "已跳过") {
		t.Fatalf("rollback all failed: %d %s", code, body)
	}
	if code, _ := post("/api/integrations/settings", map[string]any{"auto_sync_on_profile_switch": false}); code != 200 {
		t.Fatalf("settings failed")
	}
	if _, body := get("/api/integrations"); !strings.Contains(body, `"auto_sync":false`) {
		t.Fatalf("auto_sync toggle not persisted: %s", body)
	}
}

func TestConfigUpdatePartialPreservesExpectedIPAndTimezone(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PEACEGATE_HOME", filepath.Join(root, "home", ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	cfg.Egress.ExpectedIP = "198.51.100.42"
	cfg.Identity.Timezone = "America/Denver"

	srv := New(cfg, "/bin/echo")
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.42", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Shutdown(context.Background())
	base := "http://" + srv.ControlAddr()

	post := func(body any) map[string]any {
		b, _ := json.Marshal(body)
		resp, err := http.Post(base+"/api/config/update", "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		var m map[string]any
		_ = json.Unmarshal(out, &m)
		return m
	}

	// Partial update omitting expected_ip / timezone must keep them intact.
	r1 := post(map[string]any{"extra_claude_domains": []string{"example.com"}})
	c1 := r1["config"].(map[string]any)
	if c1["egress"].(map[string]any)["expected_ip"] != "198.51.100.42" {
		t.Fatalf("expected_ip wiped on partial update: %v", c1["egress"])
	}
	if c1["identity"].(map[string]any)["timezone"] != "America/Denver" {
		t.Fatalf("timezone wiped on partial update: %v", c1["identity"])
	}

	// Explicit empty strings clear them as intended by form submissions.
	r2 := post(map[string]any{"expected_ip": "", "timezone": ""})
	c2 := r2["config"].(map[string]any)
	if ip, _ := c2["egress"].(map[string]any)["expected_ip"].(string); ip != "" {
		t.Fatalf("explicit empty expected_ip should clear it, got %q", ip)
	}
	if tz, _ := c2["identity"].(map[string]any)["timezone"].(string); tz != "" {
		t.Fatalf("explicit empty timezone should clear it, got %q", tz)
	}
}

func TestIntegrationsScopedSyncAndConcurrencyRace(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	cfg.Egress.ExpectedIP = "198.51.100.50"

	t3Home := filepath.Join(home, ".t3")
	_ = os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755)
	_ = os.WriteFile(filepath.Join(t3Home, "userdata", "settings.json"), []byte(`{}`), 0o644)
	_ = os.MkdirAll(filepath.Join(home, ".local", "bin"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".local", "bin", "claude"), []byte("#!/bin/sh\necho native\n"), 0o755)

	srv := New(cfg, "/bin/echo")
	srv.integrationsEnv = integrations.EnvOptions{
		HomeDir:            home,
		OrcaAppPath:        filepath.Join(root, "none.app"),
		OrcaDBPath:         filepath.Join(root, "none.db"),
		T3HomeDir:          t3Home,
		T3AppPaths:         []string{filepath.Join(root, "T3 Code.app")},
		SkipProcessControl: true,
	}
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.50", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Shutdown(context.Background())
	base := "http://" + srv.ControlAddr()

	post := func(path string, body any) (int, string) {
		b, _ := json.Marshal(body)
		resp, err := http.Post(base+path, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(out)
	}

	// 1. Apply t3code & verify SyncedClients
	if code, body := post("/api/integrations/apply", map[string]any{"client": "t3code", "providers": []string{"claude", "antigravity"}}); code != 200 || !strings.Contains(body, `"integrated"`) {
		t.Fatalf("apply t3code failed: %d %s", code, body)
	}

	// 2. Create profile with use_now=true -> sync_results returned synchronously and t3code synced
	if code, body := post("/api/profiles/create", map[string]any{"name": "work-2", "use_now": true}); code != 200 || !strings.Contains(body, `"sync_results"`) {
		t.Fatalf("create use_now must return sync_results: %d %s", code, body)
	}
	cfgSnap := srv.configSnapshot()
	if st := integrations.InspectT3Code(&cfgSnap, srv.integrationsEnv); st.BoundProfile != "work-2" {
		t.Fatalf("expected t3code synced to work-2, got %+v", st)
	}

	// 3. Scoped sync-profile with client="t3code" returns single client result
	code, body := post("/api/integrations/sync-profile", map[string]any{"client": "t3code", "restart_app": false})
	var syncResp struct {
		Results []integrations.ApplyResult `json:"results"`
	}
	_ = json.Unmarshal([]byte(body), &syncResp)
	if code != 200 || len(syncResp.Results) != 1 || syncResp.Results[0].Client != integrations.ClientT3Code {
		t.Fatalf("scoped sync-profile must return 1 t3code result: %d %s", code, body)
	}

	// 4. Concurrent apply + profile switch + scoped sync + rollback under -race & integMu
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		idx := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			if idx%2 == 0 {
				_, _ = post("/api/integrations/apply", map[string]any{"client": "t3code", "providers": []string{"claude"}})
			} else {
				_, _ = post("/api/profiles/use", map[string]any{"name": "default"})
				_, _ = post("/api/integrations/sync-profile", map[string]any{"client": "t3code"})
			}
		}()
	}
	wg.Wait()

	// Final rollback all removes t3code from SyncedClients cleanly
	if code, body := post("/api/integrations/rollback", map[string]any{"client": "all"}); code != 200 {
		t.Fatalf("final rollback all failed: %d %s", code, body)
	}
	if len(srv.configSnapshot().Integrations.SyncedClients) != 0 {
		t.Fatalf("expected SyncedClients empty after rollback all, got %v", srv.configSnapshot().Integrations.SyncedClients)
	}
}

func TestIntegrationsDecodeJSONErrorCodes(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PEACEGATE_HOME", filepath.Join(root, "home", ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]

	srv := New(cfg, "/bin/echo")
	srv.integrationsEnv = integrations.EnvOptions{
		HomeDir:            filepath.Join(root, "home"),
		OrcaAppPath:        filepath.Join(root, "none.app"),
		OrcaDBPath:         filepath.Join(root, "none.db"),
		T3HomeDir:          filepath.Join(root, "none-t3"),
		T3AppPaths:         []string{filepath.Join(root, "none-t3.app")},
		SkipProcessControl: true,
	}
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Shutdown(context.Background())
	base := "http://" + srv.ControlAddr()

	// 1. End-to-end HTTP requests with non-JSON Content-Type must return 415 Unsupported Media Type.
	endpoints := []struct {
		path    string
		handler http.HandlerFunc
		payload string
	}{
		{"/api/providers/update", srv.handleProvidersUpdate, `{"enabled_provider_packs":["claude"]}`},
		{"/api/integrations/apply", srv.handleIntegrationsApply, `{"client":"claude_cli"}`},
		{"/api/integrations/rollback", srv.handleIntegrationsRollback, `{"client":"claude_cli"}`},
		{"/api/integrations/sync-profile", srv.handleIntegrationsSyncProfile, `{"client":"claude_cli"}`},
		{"/api/integrations/settings", srv.handleIntegrationsSettings, `{"auto_sync_on_profile_switch":true}`},
	}

	for _, ep := range endpoints {
		resp, err := http.Post(base+ep.path, "text/plain", strings.NewReader(ep.payload))
		if err != nil {
			t.Fatalf("POST %s failed: %v", ep.path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnsupportedMediaType {
			t.Fatalf("HTTP %s non-JSON Content-Type expected 415, got %d body=%s", ep.path, resp.StatusCode, string(body))
		}
	}

	// 2. Direct handler calls (bypassing withCSRF) must also return 415 for non-JSON Content-Type
	// and 400 with real decode error on malformed JSON.
	for _, ep := range endpoints {
		req415 := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader(ep.payload))
		req415.Header.Set("Content-Type", "text/plain")
		rec415 := httptest.NewRecorder()
		ep.handler(rec415, req415)
		if rec415.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("direct %s non-JSON Content-Type expected 415, got %d body=%s", ep.path, rec415.Code, rec415.Body.String())
		}

		req400 := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader(`{bad-json`))
		req400.Header.Set("Content-Type", "application/json")
		rec400 := httptest.NewRecorder()
		ep.handler(rec400, req400)
		if rec400.Code != http.StatusBadRequest {
			t.Fatalf("direct %s malformed JSON expected 400, got %d body=%s", ep.path, rec400.Code, rec400.Body.String())
		}
		if ep.path == "/api/integrations/settings" && strings.Contains(rec400.Body.String(), "缺少 auto_sync_on_profile_switch") {
			t.Fatalf("handleIntegrationsSettings masked JSON syntax error with missing-field message: %s", rec400.Body.String())
		}
	}

	// 3. handleIntegrationsSettings with valid JSON missing auto_sync_on_profile_switch returns 400 with field error.
	reqMissing := httptest.NewRequest(http.MethodPost, "/api/integrations/settings", strings.NewReader(`{}`))
	reqMissing.Header.Set("Content-Type", "application/json")
	recMissing := httptest.NewRecorder()
	srv.handleIntegrationsSettings(recMissing, reqMissing)
	if recMissing.Code != http.StatusBadRequest || !strings.Contains(recMissing.Body.String(), "缺少 auto_sync_on_profile_switch") {
		t.Fatalf("expected 400 missing auto_sync_on_profile_switch, got %d body=%s", recMissing.Code, recMissing.Body.String())
	}
}

func TestDecodeJSONRejectsNullAndTrailingTokens(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_NO_LAUNCHD", "1")
	t.Setenv("PEACECLAUDE_NO_SYS_PAC", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	t3Home := filepath.Join(home, ".t3")
	if err := os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(t3Home, "userdata", "settings.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".local", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".local", "bin", "claude"), []byte("#!/bin/sh\necho native\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	cfg.Egress.ExpectedIP = "198.51.100.10"

	srv := New(cfg, "/bin/echo")
	srv.integrationsEnv = integrations.EnvOptions{
		HomeDir:            home,
		OrcaAppPath:        filepath.Join(root, "none.app"),
		OrcaDBPath:         filepath.Join(root, "none.db"),
		T3HomeDir:          t3Home,
		T3AppPaths:         []string{filepath.Join(root, "T3 Code.app")},
		SkipProcessControl: true,
	}
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Shutdown(context.Background())

	base := "http://" + srv.ControlAddr()
	postRaw := func(path, rawBody string) (int, string) {
		resp, err := http.Post(base+path, "application/json", strings.NewReader(rawBody))
		if err != nil {
			t.Fatalf("POST %s failed: %v", path, err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	// 1. POST /api/providers/update with null / whitespace-wrapped null / trailing garbage must return 400
	//    and keep EnabledProviderPacks intact.
	if code, body := postRaw("/api/providers/update", `{"enabled_provider_packs":["openai","antigravity"]}`); code != http.StatusOK {
		t.Fatalf("seed providers failed: %d %s", code, body)
	}
	wantPacks := slices.Clone(srv.configSnapshot().Shield.EnabledProviderPacks)
	if !slices.Contains(wantPacks, "openai") || !slices.Contains(wantPacks, "antigravity") {
		t.Fatalf("unexpected seeded EnabledProviderPacks: %v", wantPacks)
	}
	for _, bad := range []string{`null`, `  null  `, "\n\tnull\r\n", `{"enabled_provider_packs":["claude"]} trailing`, `{"enabled_provider_packs":["claude"]}{"extra":1}`, `{"enabled_provider_packs":["claude"]} null`} {
		code, body := postRaw("/api/providers/update", bad)
		if code != http.StatusBadRequest {
			t.Fatalf("POST /api/providers/update with %q expected 400, got %d body=%s", bad, code, body)
		}
		gotPacks := srv.configSnapshot().Shield.EnabledProviderPacks
		if !slices.Equal(gotPacks, wantPacks) {
			t.Fatalf("POST /api/providers/update with %q mutated EnabledProviderPacks from %v to %v", bad, wantPacks, gotPacks)
		}
	}

	// 2. POST /api/integrations/sync-profile with null must return 400 and NOT trigger sync.
	if code, body := postRaw("/api/integrations/apply", `{"client":"t3code","providers":["claude"]}`); code != http.StatusOK {
		t.Fatalf("seed t3code integration failed: %d %s", code, body)
	}
	// Disable auto_sync before switching active profile so t3code remains bound to "default" while ActiveProfile becomes "work-2".
	if code, body := postRaw("/api/integrations/settings", `{"auto_sync_on_profile_switch":false}`); code != http.StatusOK {
		t.Fatalf("disable auto_sync failed: %d %s", code, body)
	}
	if code, body := postRaw("/api/profiles/create", `{"name":"work-2","use_now":true}`); code != http.StatusOK {
		t.Fatalf("create work-2 failed: %d %s", code, body)
	}
	snapBeforeSync := srv.configSnapshot()
	if st := integrations.InspectT3Code(&snapBeforeSync, srv.integrationsEnv); st.BoundProfile != "default" || st.InSync {
		t.Fatalf("expected t3code still bound to default (out-of-sync with work-2), got %+v", st)
	}
	for _, bad := range []string{`null`, `  null  `, `{"client":"all"} trailing`} {
		code, body := postRaw("/api/integrations/sync-profile", bad)
		if code != http.StatusBadRequest {
			t.Fatalf("POST /api/integrations/sync-profile with %q expected 400, got %d body=%s", bad, code, body)
		}
		snapAfter := srv.configSnapshot()
		if st := integrations.InspectT3Code(&snapAfter, srv.integrationsEnv); st.BoundProfile != "default" || st.InSync {
			t.Fatalf("POST /api/integrations/sync-profile with %q unexpectedly triggered sync: %+v", bad, st)
		}
	}

	// 3. State-preservation checks on /api/lock and /api/appearance/update when receiving null.
	if code, body := postRaw("/api/lock", `{"locked":true,"reason":"r4-test"}`); code != http.StatusOK {
		t.Fatalf("seed lock failed: %d %s", code, body)
	}
	if code, body := postRaw("/api/lock", `null`); code != http.StatusBadRequest {
		t.Fatalf("POST /api/lock with null expected 400, got %d body=%s", code, body)
	}
	if open, _ := srv.Gate().AllowTraffic(); open {
		t.Fatal("POST /api/lock with null must not unlock gate")
	}

	if code, body := postRaw("/api/appearance/update", `{"theme_mode":"dark","preset_dark":"ayu"}`); code != http.StatusOK {
		t.Fatalf("seed appearance failed: %d %s", code, body)
	}
	if code, body := postRaw("/api/appearance/update", `  null  `); code != http.StatusBadRequest {
		t.Fatalf("POST /api/appearance/update with null expected 400, got %d body=%s", code, body)
	}
	if got := srv.configSnapshot().Appearance.ThemeMode; got != "dark" {
		t.Fatalf("POST /api/appearance/update with null wiped ThemeMode: got %q", got)
	}

	// 4. All key write endpoints using decodeJSON must return 400 for null, whitespace-wrapped null,
	//    and trailing garbage tokens (and must also return 400 on direct handler invocation).
	keyEndpoints := []struct {
		path    string
		handler http.HandlerFunc
	}{
		{"/api/providers/update", srv.handleProvidersUpdate},
		{"/api/integrations/apply", srv.handleIntegrationsApply},
		{"/api/integrations/rollback", srv.handleIntegrationsRollback},
		{"/api/integrations/sync-profile", srv.handleIntegrationsSyncProfile},
		{"/api/integrations/settings", srv.handleIntegrationsSettings},
		{"/api/lock", srv.handleLock},
		{"/api/capture/toggle", srv.handleCaptureToggle},
		{"/api/profiles/create", srv.handleProfileCreate},
		{"/api/profiles/use", srv.handleProfileUse},
		{"/api/profiles/clean", srv.handleProfileClean},
		{"/api/accounts/update", srv.handleAccountUpdate},
		{"/api/accounts/delete", srv.handleAccountDelete},
		{"/api/accounts/stop-desktop", srv.handleAccountStopDesktop},
		{"/api/rules/toggle", srv.handleRulesToggle},
		{"/api/doctor/fix", srv.handleDoctorFix},
		{"/api/launch/desktop", srv.handleLaunchDesktop},
		{"/api/launch/browser", srv.handleLaunchBrowser},
		{"/api/browser-pac", srv.handleBrowserPAC},
		{"/api/native-browsers/protect", srv.handleNativeBrowsersProtect},
		{"/api/native-browsers/guide", srv.handleNativeBrowserGuide},
		{"/api/config/update", srv.handleConfigUpdate},
		{"/api/service/autostart", srv.handleServiceAutostart},
		{"/api/workbench/lock", srv.handleWorkbenchLock},
		{"/api/appearance/update", srv.handleAppearanceUpdate},
		{"/api/remote/relay", srv.handleRemoteRelayUpdate},
		{"/mobile/api/redeem", srv.handleMobileRedeem},
	}

	for _, ep := range keyEndpoints {
		for _, payload := range []string{`null`, `  null  `, `{"k":1} trailing`} {
			code, body := postRaw(ep.path, payload)
			if code != http.StatusBadRequest {
				t.Fatalf("HTTP %s with %q expected 400, got %d body=%s", ep.path, payload, code, body)
			}

			req := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			ep.handler(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("direct %s with %q expected 400, got %d body=%s", ep.path, payload, rec.Code, rec.Body.String())
			}
		}
	}

	// Mobile authenticated action endpoint also uses decodeJSON and must reject null with 400.
	snapForPair := srv.configSnapshot()
	qr, err := srv.remoteMgr.CreatePairTicket(context.Background(), &snapForPair, "127.0.0.1")
	if err != nil {
		t.Fatalf("CreatePairTicket: %v", err)
	}
	mobTok, _, err := srv.remoteMgr.RedeemPair(qr.Code, "R4Phone", "iOS")
	if err != nil {
		t.Fatalf("RedeemPair: %v", err)
	}
	for _, payload := range []string{`null`, `  null  `, `{"action":"lock_ui"} trailing`} {
		reqMob, _ := http.NewRequest(http.MethodPost, base+"/mobile/api/action", strings.NewReader(payload))
		reqMob.Header.Set("Authorization", "Bearer "+mobTok)
		reqMob.Header.Set("Content-Type", "application/json")
		respMob, err := http.DefaultClient.Do(reqMob)
		if err != nil {
			t.Fatalf("POST /mobile/api/action failed: %v", err)
		}
		mobBody, _ := io.ReadAll(respMob.Body)
		_ = respMob.Body.Close()
		if respMob.StatusCode != http.StatusBadRequest {
			t.Fatalf("POST /mobile/api/action with %q expected 400, got %d body=%s", payload, respMob.StatusCode, string(mobBody))
		}
	}

	// 5. Empty and whitespace-only bodies remain compatible (return nil from decodeJSON and 200 on empty-body endpoints).
	for _, emptyBody := range []string{"", "   \n\t  "} {
		var dst struct {
			Host string `json:"host"`
		}
		req := httptest.NewRequest(http.MethodPost, "/api/remote/pair", strings.NewReader(emptyBody))
		req.Header.Set("Content-Type", "application/json")
		if err := decodeJSON(req, &dst); err != nil {
			t.Fatalf("decodeJSON expected nil for empty/whitespace body %q, got %v", emptyBody, err)
		}
	}
	// Empty body without Content-Type on /api/remote/pair and /api/check still succeeds (200 OK).
	for _, ep := range []string{"/api/remote/pair", "/api/check"} {
		req, _ := http.NewRequest(http.MethodPost, base+ep, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("empty POST %s failed: %v", ep, err)
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("empty POST %s expected 200, got %d body=%s", ep, resp.StatusCode, string(b))
		}
	}

	// 6. Oversized JSON body (>256KB) must be rejected with 400 rather than silently truncated.
	oversized := `{"note":"` + strings.Repeat("a", 256*1024+16) + `"}`
	if code, body := postRaw("/api/profiles/create", oversized); code != http.StatusBadRequest {
		t.Fatalf("oversized JSON expected 400, got %d body=%s", code, body)
	}
}
