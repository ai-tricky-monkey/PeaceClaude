package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"peaceclaude/internal/audit"
	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/integrations"
)

func TestProductsOverviewProfilesFiltersTextureAndArcSpacesAPI(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	pgHome := filepath.Join(home, ".peaceclaude")
	t.Setenv("PEACEGATE_HOME", pgHome)
	t.Setenv("PEACEGATE_TEST_HOME", home)
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	t.Setenv("PEACECLAUDE_DISABLE_OPEN", "1")

	if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o700); err != nil {
		t.Fatal(err)
	}

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	cfg.Egress.ExpectedIP = "198.51.100.10"

	srv := New(cfg, "/bin/echo")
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

	// Seed audit captures + leaks across products.
	srv.audit.SetCaptureEnabled(true)
	srv.audit.RecordCapture(audit.CaptureRecord{Protocol: "CONNECT", Host: "api.anthropic.com", Category: "anthropic", Action: "proxy"})
	srv.audit.RecordCapture(audit.CaptureRecord{Protocol: "CONNECT", Host: "chatgpt.com", Category: "anthropic", Action: "proxy"})
	srv.audit.RecordLeak(audit.LeakEvent{Kind: "blocked_failclosed", Host: "api.openai.com", Action: "block_failclosed", Reason: "locked"})
	srv.audit.RecordLeak(audit.LeakEvent{Kind: "blocked_telemetry", Host: "sentry.io", Action: "block_telemetry", Reason: "telemetry"})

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

	// 1. Products overview returns 5 products + traffic counts.
	code, body := get("/api/products/overview")
	if code != 200 {
		t.Fatalf("overview code=%d body=%s", code, body)
	}
	var ov struct {
		Products []ProductOverviewItem `json:"products"`
	}
	if err := json.Unmarshal([]byte(body), &ov); err != nil || len(ov.Products) != 5 {
		t.Fatalf("overview expected 5 products, got len=%d err=%v", len(ov.Products), err)
	}

	// 2. Create/Use/Delete isolated codex profile + open whitelist validation.
	if c, b := post("/api/products/profiles/create", map[string]any{"product": "codex", "name": "cx-work", "display_name": "Work Codex", "use_now": true}); c != 200 {
		t.Fatalf("create codex failed: %d %s", c, b)
	}
	isoPath := filepath.Join(pgHome, "product-profiles", "codex", "cx-work")
	if c, b := post("/api/products/profiles/open", map[string]any{"path": isoPath}); c != 200 {
		t.Fatalf("open allowed path failed: %d %s", c, b)
	}
	if c, _ := post("/api/products/profiles/open", map[string]any{"path": "/etc"}); c != 400 {
		t.Fatalf("open /etc must be rejected with 400, got %d", c)
	}
	// Cannot delete active profile
	if c, _ := post("/api/products/profiles/delete", map[string]any{"product": "codex", "name": "cx-work"}); c != 400 {
		t.Fatalf("deleting active codex profile must be 400, got %d", c)
	}
	if c, b := post("/api/products/profiles/use", map[string]any{"product": "codex", "name": "default"}); c != 200 {
		t.Fatalf("switch codex back to default failed: %d %s", c, b)
	}
	if c, b := post("/api/products/profiles/delete", map[string]any{"product": "codex", "name": "cx-work"}); c != 200 {
		t.Fatalf("delete codex profile failed: %d %s", c, b)
	}

	// 3. Leaks & Capture product filtering + get single leak by id.
	cCap, bCap := get("/api/capture?product=openai")
	var capResp struct {
		Product       string                `json:"product"`
		ProductCounts map[string]int        `json:"product_counts"`
		Records       []audit.CaptureRecord `json:"records"`
	}
	_ = json.Unmarshal([]byte(bCap), &capResp)
	if cCap != 200 || capResp.Product != "openai" || len(capResp.Records) != 1 || capResp.ProductCounts["all"] != 2 {
		t.Fatalf("capture filter failed: %d %s", cCap, bCap)
	}
	cLeak, bLeak := get("/api/leaks?product=openai")
	var leakResp struct {
		Product       string            `json:"product"`
		ProductCounts map[string]int    `json:"product_counts"`
		Events        []audit.LeakEvent `json:"events"`
	}
	_ = json.Unmarshal([]byte(bLeak), &leakResp)
	if cLeak != 200 || len(leakResp.Events) != 1 || leakResp.ProductCounts["all"] != 2 {
		t.Fatalf("leak filter failed: %d %s", cLeak, bLeak)
	}
	if cSingle, bSingle := get("/api/leaks?id=" + leakResp.Events[0].ID); cSingle != 200 {
		t.Fatalf("get leak by id failed: %d %s", cSingle, bSingle)
	}
	if cBad, _ := get("/api/capture?product=invalid_prod"); cBad != 400 {
		t.Fatalf("invalid product filter must be 400, got %d", cBad)
	}

	// 4. Appearance surface texture persistence & validation.
	if c, b := post("/api/appearance/update", map[string]any{
		"theme_mode": "dark", "preset_light": "paper", "preset_dark": "obsidian", "surface_texture": "droplets",
	}); c != 200 {
		t.Fatalf("appearance update failed: %d %s", c, b)
	}
	if srv.configSnapshot().Appearance.SurfaceTexture != "droplets" {
		t.Fatalf("SurfaceTexture not persisted: %+v", srv.configSnapshot().Appearance)
	}
	if c, _ := post("/api/appearance/update", map[string]any{
		"theme_mode": "dark", "preset_light": "paper", "preset_dark": "obsidian", "surface_texture": "bogus-tex",
	}); c != 200 {
		t.Fatalf("appearance update bogus should normalize: %d", c)
	}
	if srv.configSnapshot().Appearance.SurfaceTexture != "none" {
		t.Fatalf("bogus SurfaceTexture should normalize to none, got %q", srv.configSnapshot().Appearance.SurfaceTexture)
	}

	// 5. Native browsers protect persists arc_protected_profiles.
	if c, b := post("/api/native-browsers/protect", map[string]any{
		"browsers":               []string{"arc"},
		"arc_protected_profiles": []string{"Default", "Profile 3", "../bad"},
		"enable_pac":             false,
	}); c != 200 {
		t.Fatalf("native browsers protect failed: %d %s", c, b)
	}
	gotArc := srv.configSnapshot().Shield.ArcProtectedProfiles
	if len(gotArc) != 2 || gotArc[0] != "Default" || gotArc[1] != "Profile 3" {
		t.Fatalf("ArcProtectedProfiles = %v, want [Default Profile 3]", gotArc)
	}
}
