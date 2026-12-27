package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
)

func TestOnboardingEndpointsFreshStateParseAndTestSave(t *testing.T) {
	srv := newRouterTestServer(t)
	// Force fresh default upstream config with closed gate.
	srv.mu.Lock()
	fresh := config.Default()
	fresh.Egress.ExpectedIP = ""
	fresh.Listen = srv.cfg.Listen
	fresh.ActiveProfile = srv.cfg.ActiveProfile
	_ = srv.saveConfig(fresh)
	srv.swapConfigLocked(*fresh)
	srv.mu.Unlock()
	srv.gate.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{
			OK:            false,
			FailureReason: "connect upstream 127.0.0.1:7897: dial tcp 127.0.0.1:7897: connect: connection refused",
		}
	})
	_ = srv.gate.Check(context.Background(), false)
	srv.scanLocalProxiesFn = func(_ context.Context) []host.DetectedLocalProxy {
		return []host.DetectedLocalProxy{
			{Port: 6152, Address: "127.0.0.1:6152", Mode: "local-proxy", Name: "Surge (HTTP)", Risk: "safe"},
		}
	}

	h := srv.controlHandler()

	// 1. GET /api/onboarding/state reports needs_setup with detected local proxy.
	reqSt := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18899/api/onboarding/state?refresh=1", nil)
	rrSt := httptest.NewRecorder()
	h.ServeHTTP(rrSt, reqSt)
	if rrSt.Code != http.StatusOK {
		t.Fatalf("GET onboarding/state status=%d body=%s", rrSt.Code, rrSt.Body.String())
	}
	var st onboardingStateView
	if err := json.Unmarshal(rrSt.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if !st.NeedsSetup || st.Diagnosis.Code != "needs_setup" || st.Diagnosis.PrimaryAction != "open_setup_wizard" {
		t.Fatalf("unexpected onboarding state: %+v", st)
	}
	if len(st.LocalProxies) != 1 || st.LocalProxies[0].Port != 6152 {
		t.Fatalf("expected detected local proxy 6152, got %+v", st.LocalProxies)
	}

	// 2. CSRF checks on test-upstream and parse-uri.
	rrCross := doJSONPost(h, "/api/onboarding/test-upstream", "https://evil.example", map[string]any{
		"raw_uri": "socks5://u:p@198.51.100.42:1080",
	})
	if rrCross.Code != http.StatusForbidden {
		t.Fatalf("expected 403 cross-origin, got %d", rrCross.Code)
	}

	// 3. Parse URI MUST NOT echo password.
	rrParse := doJSONPost(h, "/api/onboarding/parse-uri", "http://127.0.0.1:18899", map[string]any{
		"raw_uri": "socks5://alice:SuperSecret999@198.51.100.42:1080",
	})
	if rrParse.Code != http.StatusOK {
		t.Fatalf("parse-uri status=%d body=%s", rrParse.Code, rrParse.Body.String())
	}
	if strings.Contains(rrParse.Body.String(), "SuperSecret999") {
		t.Fatalf("parse-uri leaked password: %s", rrParse.Body.String())
	}

	// 4. Test upstream with country mismatch returns country_mismatch=true without saving.
	srv.testProbeFn = func(_ context.Context, cfg *config.Config) egress.ProbeResult {
		return egress.ProbeResult{
			OK:            false,
			EgressIP:      "203.0.113.77",
			Country:       "JP",
			City:          "Tokyo",
			FailureReason: "country JP not allowed [US]",
		}
	}
	rrMismatch := doJSONPost(h, "/api/onboarding/test-upstream", "http://127.0.0.1:18899", map[string]any{
		"raw_uri":          "203.0.113.77:1080:alice:SuperSecret999",
		"auto_expected_ip": true,
		"save_if_ok":       true,
	})
	if rrMismatch.Code != http.StatusOK {
		t.Fatalf("test-upstream mismatch status=%d body=%s", rrMismatch.Code, rrMismatch.Body.String())
	}
	if strings.Contains(rrMismatch.Body.String(), "SuperSecret999") {
		t.Fatalf("test-upstream leaked password: %s", rrMismatch.Body.String())
	}
	var misResp struct {
		OK              bool   `json:"ok"`
		Saved           bool   `json:"saved"`
		CountryMismatch bool   `json:"country_mismatch"`
		DetectedCountry string `json:"detected_country"`
	}
	_ = json.Unmarshal(rrMismatch.Body.Bytes(), &misResp)
	if misResp.OK || misResp.Saved || !misResp.CountryMismatch || misResp.DetectedCountry != "JP" {
		t.Fatalf("unexpected mismatch response: %+v", misResp)
	}

	// 5. Save when probe passes & auto-locks expected IP and country.
	srv.testProbeFn = func(_ context.Context, cfg *config.Config) egress.ProbeResult {
		if cfg.Upstream.Password != "SuperSecret999" || cfg.Upstream.Mode != "direct-socks5" {
			t.Fatalf("expected parsed credentials passed to probe, got mode=%s addr=%s", cfg.Upstream.Mode, cfg.Upstream.Address)
		}
		return egress.ProbeResult{
			OK:        true,
			EgressIP:  "203.0.113.77",
			Country:   "JP",
			City:      "Tokyo",
			Timezone:  "Asia/Tokyo",
			LatencyMs: 65,
		}
	}
	srv.gate.SetProbeFunc(func(_ context.Context, cfg *config.Config) egress.ProbeResult {
		return egress.ProbeResult{
			OK:        true,
			EgressIP:  cfg.Egress.ExpectedIP,
			Country:   "JP",
			City:      "Tokyo",
			Timezone:  "Asia/Tokyo",
			LatencyMs: 65,
		}
	})
	rrSave := doJSONPost(h, "/api/onboarding/test-upstream", "http://127.0.0.1:18899", map[string]any{
		"raw_uri":                "203.0.113.77:1080:alice:SuperSecret999",
		"auto_expected_ip":       true,
		"allow_detected_country": true,
		"save_if_ok":             true,
	})
	if rrSave.Code != http.StatusOK {
		t.Fatalf("test-upstream save status=%d body=%s", rrSave.Code, rrSave.Body.String())
	}
	if strings.Contains(rrSave.Body.String(), "SuperSecret999") {
		t.Fatalf("test-upstream save leaked password: %s", rrSave.Body.String())
	}
	after := srv.configSnapshot()
	if after.Upstream.Mode != "direct-socks5" || after.Upstream.Address != "203.0.113.77:1080" || after.Egress.ExpectedIP != "203.0.113.77" {
		t.Fatalf("expected saved upstream and expected IP, got %+v / %+v", after.Upstream, after.Egress)
	}
}
