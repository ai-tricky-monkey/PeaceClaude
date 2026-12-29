package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
	"peaceclaude/internal/profile"
)

func newRouterTestServer(t *testing.T) *Server {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("PEACEGATE_HOME", tmp)
	t.Setenv("PEACECLAUDE_HOME", tmp)
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_NO_SYS_PAC", "1")

	cfg := config.Default()
	cfg.ActiveProfile = "work"
	cfg.Normalize()
	if _, err := profile.Ensure(cfg, "work", "Test work profile"); err != nil {
		t.Fatalf("ensure profile: %v", err)
	}
	srv := New(cfg, "/bin/echo")
	srv.baseDir = tmp
	srv.cfgPath = filepath.Join(tmp, "config.json")
	srv.pidPath = filepath.Join(tmp, "run", "daemon.pid")
	srv.customHome = true
	if err := srv.saveConfig(cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	})
	return srv
}

func doJSONPost(handler http.Handler, path, origin string, body any) *httptest.ResponseRecorder {
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18899"+path, bytes.NewReader(raw))
	req.Host = "127.0.0.1:18899"
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	return rr
}

func TestRouterEndpointsCSRFAndSelfRecursionGuard(t *testing.T) {
	srv := newRouterTestServer(t)
	h := srv.controlHandler()

	// Cross-origin mutation must be rejected by withCSRF on all new POST endpoints.
	for _, ep := range []string{
		"/api/router/config",
		"/api/router/test",
		"/api/router/dispatch",
		"/api/router/default-browser",
		"/api/auth/desktop-relogin/start",
		"/api/auth/desktop-relogin/cancel",
		"/api/auth/open-clipboard-oauth",
	} {
		rr := doJSONPost(h, ep, "https://evil.example", map[string]any{})
		if rr.Code != http.StatusForbidden {
			t.Fatalf("%s cross-origin expected 403, got %d: %s", ep, rr.Code, rr.Body.String())
		}
	}

	// Self bundle ID as fallback must be rejected.
	rr := doJSONPost(h, "/api/router/config", "http://127.0.0.1:18899", map[string]any{
		"fallback_browser_bundle": host.PeaceClaudeBundleID,
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 rejecting self fallback, got %d: %s", rr.Code, rr.Body.String())
	}

	// Valid fallback update succeeds.
	falseVal := false
	rrOK := doJSONPost(h, "/api/router/config", "http://127.0.0.1:18899", map[string]any{
		"fallback_browser_bundle":   "company.thebrowser.dia",
		"cli_auto_isolated_browser": falseVal,
		"extra_isolated_domains":    []string{"my-ai.example.com"},
	})
	if rrOK.Code != http.StatusOK {
		t.Fatalf("expected 200 saving router config, got %d: %s", rrOK.Code, rrOK.Body.String())
	}
	if got := srv.configSnapshot().BrowserRouter.FallbackBrowserBundle; got != "company.thebrowser.dia" {
		t.Fatalf("unexpected fallback bundle: %q", got)
	}
	if srv.configSnapshot().BrowserRouter.ShouldCLIAutoIsolatedBrowser() {
		t.Fatalf("expected cli_auto_isolated_browser=false")
	}

	// Sandbox blocks changing real macOS default browser.
	rrDef := doJSONPost(h, "/api/router/default-browser", "http://127.0.0.1:18899", map[string]any{
		"action": "set_peaceclaude",
	})
	if rrDef.Code != http.StatusBadRequest {
		t.Fatalf("expected sandbox rejection on default-browser, got %d: %s", rrDef.Code, rrDef.Body.String())
	}
}

func TestRouterDispatchSanitizesSecretsAndRoutesCorrectly(t *testing.T) {
	srv := newRouterTestServer(t)
	h := srv.controlHandler()

	var (
		mu          sync.Mutex
		isoURLs     []string
		fallbackLog []string
	)
	srv.openIsolatedURLFn = func(_ context.Context, _ *config.Config, prof, targetURL string) (string, int, error) {
		mu.Lock()
		isoURLs = append(isoURLs, prof+"|"+targetURL)
		mu.Unlock()
		return "Chrome", 12345, nil
	}
	srv.openFallbackURLFn = func(target host.InstalledBrowser, rawURL string) error {
		mu.Lock()
		fallbackLog = append(fallbackLog, target.BundleID+"|"+rawURL)
		mu.Unlock()
		return nil
	}

	oauthURL := "https://claude.ai/oauth/authorize?code=SECRET_CODE_999&state=SECRET_STATE_888#frag"
	rrIso := doJSONPost(h, "/api/router/dispatch", "http://127.0.0.1:18899", map[string]any{
		"url": oauthURL,
	})
	if rrIso.Code != http.StatusOK {
		t.Fatalf("dispatch oauth expected 200, got %d: %s", rrIso.Code, rrIso.Body.String())
	}
	if strings.Contains(rrIso.Body.String(), "SECRET_CODE_999") || strings.Contains(rrIso.Body.String(), "SECRET_STATE_888") {
		t.Fatalf("response leaked OAuth secret query params: %s", rrIso.Body.String())
	}

	normalURL := "https://github.com/ai-tricky-monkey/PeaceClaude?token=SECRET_TOK_777"
	rrNorm := doJSONPost(h, "/api/router/dispatch", "http://127.0.0.1:18899", map[string]any{
		"url": normalURL,
	})
	if rrNorm.Code != http.StatusOK {
		t.Fatalf("dispatch normal expected 200, got %d: %s", rrNorm.Code, rrNorm.Body.String())
	}
	if strings.Contains(rrNorm.Body.String(), "SECRET_TOK_777") {
		t.Fatalf("response leaked token query param: %s", rrNorm.Body.String())
	}

	uiRR := doJSONPost(h, "/api/router/dispatch", "http://127.0.0.1:18899", map[string]any{
		"url": "http://127.0.0.1:18899/#accounts",
	})
	if uiRR.Code != http.StatusOK || !strings.Contains(uiRR.Body.String(), `"peaceclaude_ui"`) {
		t.Fatalf("dispatch ui unexpected: %d %s", uiRR.Code, uiRR.Body.String())
	}

	mu.Lock()
	if len(isoURLs) != 1 || isoURLs[0] != "work|"+oauthURL {
		t.Fatalf("expected isolated browser launch with full OAuth URL, got %v", isoURLs)
	}
	if len(fallbackLog) != 1 || !strings.HasSuffix(fallbackLog[0], "|"+normalURL) {
		t.Fatalf("expected fallback launch with normal URL, got %v", fallbackLog)
	}
	mu.Unlock()

	// GET /api/router/status exposes sanitized history only.
	reqSt := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18899/api/router/status", nil)
	rrSt := httptest.NewRecorder()
	h.ServeHTTP(rrSt, reqSt)
	if rrSt.Code != http.StatusOK {
		t.Fatalf("router status expected 200, got %d", rrSt.Code)
	}
	body := rrSt.Body.String()
	for _, secret := range []string{"SECRET_CODE_999", "SECRET_STATE_888", "SECRET_TOK_777"} {
		if strings.Contains(body, secret) {
			t.Fatalf("router status history leaked secret %q: %s", secret, body)
		}
	}
}

func TestOpenClipboardOAuthValidatesDomain(t *testing.T) {
	srv := newRouterTestServer(t)
	h := srv.controlHandler()

	var opened []string
	srv.openIsolatedURLFn = func(_ context.Context, _ *config.Config, prof, targetURL string) (string, int, error) {
		opened = append(opened, prof+"|"+targetURL)
		return "Chrome", 222, nil
	}

	// Non-AI URL in clipboard must be rejected.
	srv.readClipboardFn = func() (string, error) {
		return "https://github.com/ai-tricky-monkey/PeaceClaude\n", nil
	}
	rrBad := doJSONPost(h, "/api/auth/open-clipboard-oauth", "http://127.0.0.1:18899", map[string]any{})
	if rrBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-AI clipboard URL, got %d: %s", rrBad.Code, rrBad.Body.String())
	}
	if len(opened) != 0 {
		t.Fatalf("non-AI URL must not open isolated browser: %v", opened)
	}

	// AI OAuth URL in clipboard opens in isolated browser and returns sanitized URL.
	srv.readClipboardFn = func() (string, error) {
		return "https://claude.ai/login?code=CLIP_SECRET\n", nil
	}
	rrOK := doJSONPost(h, "/api/auth/open-clipboard-oauth", "http://127.0.0.1:18899", map[string]any{})
	if rrOK.Code != http.StatusOK {
		t.Fatalf("expected 200 for AI clipboard URL, got %d: %s", rrOK.Code, rrOK.Body.String())
	}
	if strings.Contains(rrOK.Body.String(), "CLIP_SECRET") {
		t.Fatalf("response leaked clipboard secret: %s", rrOK.Body.String())
	}
	if len(opened) != 1 || opened[0] != "work|https://claude.ai/login?code=CLIP_SECRET" {
		t.Fatalf("unexpected opened urls: %v", opened)
	}
}

func TestTempAuthGuardAutoRestoresPACOnCancelAndStaleClear(t *testing.T) {
	srv := newRouterTestServer(t)
	h := srv.controlHandler()

	cfg := srv.configSnapshot()
	prof, err := profile.Load(&cfg, "work")
	if err != nil {
		t.Fatalf("load profile: %v", err)
	}
	if err := os.MkdirAll(prof.DesktopDir, 0o700); err != nil {
		t.Fatalf("mkdir desktop: %v", err)
	}
	desktopCfgPath := filepath.Join(prof.DesktopDir, "config.json")
	writeLatch := func(present bool) {
		data := map[string]any{}
		if present {
			data["oauth:staleSessionLatch"] = "stale-value"
		}
		b, _ := json.Marshal(data)
		if err := os.WriteFile(desktopCfgPath, b, 0o600); err != nil {
			t.Fatalf("write desktop config: %v", err)
		}
	}
	writeLatch(true)

	var (
		mu       sync.Mutex
		pacState bool
		pacCalls []bool
		focused  bool
	)
	srv.inspectPACFn = func(_ *config.Config) host.BrowserPACStatus {
		mu.Lock()
		defer mu.Unlock()
		return host.BrowserPACStatus{SystemPACEnable: pacState}
	}
	srv.setPACFn = func(_ *config.Config, enabled bool) error {
		mu.Lock()
		defer mu.Unlock()
		pacState = enabled
		pacCalls = append(pacCalls, enabled)
		return nil
	}
	srv.focusDesktopFn = func(_ *config.Config, _ string) error {
		mu.Lock()
		focused = true
		mu.Unlock()
		return nil
	}

	// Start temporary PAC guard.
	rrStart := doJSONPost(h, "/api/auth/desktop-relogin/start", "http://127.0.0.1:18899", map[string]any{
		"profile":      "work",
		"duration_sec": 60,
	})
	if rrStart.Code != http.StatusOK {
		t.Fatalf("start expected 200, got %d: %s", rrStart.Code, rrStart.Body.String())
	}
	mu.Lock()
	if !pacState || !focused {
		t.Fatalf("expected pacState=true & focused=true, got pac=%t focused=%t", pacState, focused)
	}
	mu.Unlock()

	// Verify /api/status exposes active temp_auth_guard without mutating auto_enable_browser_pac.
	reqStatus := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18899/api/status", nil)
	rrStatus := httptest.NewRecorder()
	h.ServeHTTP(rrStatus, reqStatus)
	if !strings.Contains(rrStatus.Body.String(), `"temp_auth_guard":{"active":true`) {
		t.Fatalf("expected active temp_auth_guard in /api/status: %s", rrStatus.Body.String())
	}

	// Clear stale session latch and wait for auto-restore (~3s poll).
	writeLatch(false)
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if !srv.tempAuthGuardSnapshot().Active {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if srv.tempAuthGuardSnapshot().Active {
		t.Fatalf("expected temp auth guard to auto-finish after stale latch cleared")
	}
	mu.Lock()
	if pacState {
		t.Fatalf("expected PAC restored to OFF, calls=%v", pacCalls)
	}
	mu.Unlock()

	// Restart guard and cancel manually; PAC must turn OFF again.
	rrStart2 := doJSONPost(h, "/api/auth/desktop-relogin/start", "http://127.0.0.1:18899", map[string]any{
		"profile":      "work",
		"duration_sec": 60,
	})
	if rrStart2.Code != http.StatusOK {
		t.Fatalf("second start expected 200, got %d", rrStart2.Code)
	}
	rrCancel := doJSONPost(h, "/api/auth/desktop-relogin/cancel", "http://127.0.0.1:18899", map[string]any{})
	if rrCancel.Code != http.StatusOK {
		t.Fatalf("cancel expected 200, got %d: %s", rrCancel.Code, rrCancel.Body.String())
	}
	mu.Lock()
	if pacState {
		t.Fatalf("expected PAC restored to OFF after cancel, calls=%v", pacCalls)
	}
	mu.Unlock()
}

func TestComputeAccountSecurityDeductsStaleDesktopLatch(t *testing.T) {
	cfg := config.Default()
	cfg.Egress.FailClosed = true
	cfg.Shield.TelemetryShield = true
	cfg.Identity.StripHostAnthropicEnv = true
	gate := egress.GateSnapshot{Open: true}
	pac := host.BrowserPACStatus{MatchesPeace: true}
	vm := host.VMProxyStatus{PeacePFAnchorExists: true}
	baseProf := profile.Profile{
		Name:        "work",
		Fingerprint: profile.Fingerprint{DeviceUUID: "uuid-1"},
	}
	clean := computeAccountSecurity(cfg, baseProf, "123", gate, host.DesktopInspectReport{}, pac, vm, 0)
	staleProf := baseProf
	staleProf.AuthHealth.DesktopStaleLatch = true
	stale := computeAccountSecurity(cfg, staleProf, "123", gate, host.DesktopInspectReport{}, pac, vm, 0)
	if clean.Score-stale.Score != 10 {
		t.Fatalf("expected 10-point deduction for DesktopStaleLatch, clean=%d stale=%d", clean.Score, stale.Score)
	}
	joined := strings.Join(stale.Issues, "|")
	if !strings.Contains(joined, "会话过旧") {
		t.Fatalf("expected stale latch issue message, got %v", stale.Issues)
	}
}

func TestRouterSetDefaultAutoSavesFallbackAndInstallsApp(t *testing.T) {
	srv := newRouterTestServer(t)
	// Override customHome strictly in-memory with all OS hooks mocked so nothing touches host macOS.
	srv.customHome = false

	var (
		mu             sync.Mutex
		appEnsureCalls int
		setCalls       []string
	)
	srv.discoverBrowsersFn = func() []host.InstalledBrowser {
		return []host.InstalledBrowser{
			{BundleID: "company.thebrowser.dia", Name: "Dia", AppPath: "/Applications/Dia.app"},
			{BundleID: "com.google.Chrome", Name: "Google Chrome", AppPath: "/Applications/Google Chrome.app"},
		}
	}
	srv.detectDefaultBrowserFn = func() string { return "company.thebrowser.dia" }
	srv.ensureLauncherAppFn = func(_ string) (string, error) {
		mu.Lock()
		appEnsureCalls++
		mu.Unlock()
		return "/Applications/PeaceClaude.app", nil
	}
	srv.setDefaultBrowserFn = func(bundleID string) error {
		mu.Lock()
		setCalls = append(setCalls, bundleID)
		mu.Unlock()
		return nil
	}

	h := srv.controlHandler()

	// Negative guard: explicit self-fallback must be rejected with 400 and never invoke SetMacOSDefaultBrowser.
	rrBad := doJSONPost(h, "/api/router/default-browser", "http://127.0.0.1:18899", map[string]any{
		"action":                  "set_peaceclaude",
		"fallback_browser_bundle": host.PeaceClaudeBundleID,
	})
	if rrBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 rejecting self fallback, got %d: %s", rrBad.Code, rrBad.Body.String())
	}
	mu.Lock()
	if len(setCalls) != 0 {
		t.Fatalf("expected no default browser switch on invalid fallback, got %v", setCalls)
	}
	mu.Unlock()

	// Positive: auto-installs app, auto-saves current Dia browser as fallback, and calls SetMacOSDefaultBrowser.
	rrOK := doJSONPost(h, "/api/router/default-browser", "http://127.0.0.1:18899", map[string]any{
		"action": "set_peaceclaude",
	})
	if rrOK.Code != http.StatusOK {
		t.Fatalf("expected 200 on set_peaceclaude, got %d: %s", rrOK.Code, rrOK.Body.String())
	}
	var resp struct {
		OK             bool   `json:"ok"`
		AlreadyDefault bool   `json:"already_default"`
		AppInstalled   bool   `json:"app_installed"`
		FallbackName   string `json:"fallback_name"`
		Message        string `json:"message"`
	}
	if err := json.Unmarshal(rrOK.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.OK || resp.AlreadyDefault || !resp.AppInstalled || resp.FallbackName != "Dia" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if !strings.Contains(resp.Message, "Dia") {
		t.Fatalf("expected message mentioning Dia fallback, got %q", resp.Message)
	}
	if got := srv.configSnapshot().BrowserRouter.FallbackBrowserBundle; got != "company.thebrowser.dia" {
		t.Fatalf("expected Dia saved as fallback, got %q", got)
	}
	mu.Lock()
	if appEnsureCalls != 1 || len(setCalls) != 1 || setCalls[0] != host.PeaceClaudeBundleID {
		t.Fatalf("unexpected hook calls: ensure=%d set=%v", appEnsureCalls, setCalls)
	}
	mu.Unlock()
}
