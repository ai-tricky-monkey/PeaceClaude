package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
)

func TestAutoHealDefaultsAndWhitelist(t *testing.T) {
	cfg := config.Default()
	if !cfg.ShouldAutoHeal() {
		t.Fatal("expected config.Default().ShouldAutoHeal() to be true")
	}
	var nilCfg *config.Config
	if !nilCfg.ShouldAutoHeal() {
		t.Fatal("expected nil config ShouldAutoHeal() default true")
	}
	off := false
	cfg.Shield.AutoHeal = &off
	if cfg.ShouldAutoHeal() {
		t.Fatal("expected explicit false AutoHeal to disable")
	}

	for _, allowed := range []string{"recheck_egress", "enable_hardening", "repair_browser_shields", "enable_pac", "repair_binaries"} {
		if !isSafeAutoHealAction(allowed) {
			t.Fatalf("expected %q to be in safe auto-heal whitelist", allowed)
		}
	}
	for _, blocked := range []string{"install_pf", "install_pf_and_pac", "unlock_gate", "takeover_desktop", "open_setup_wizard", "open_cloud_sync", "open_network_upstream", "switch_upstream_socks5", "enable_bypass_vpn"} {
		if isSafeAutoHealAction(blocked) {
			t.Fatalf("security boundary violation: %q must NOT be auto-healed", blocked)
		}
	}
}

func TestAutoHealHealsSafeIssuesAndRespectsSafetyBoundaries(t *testing.T) {
	s := newRouterTestServer(t)
	healed := []string{}
	fixed := false

	s.runDoctorFn = func(ctx context.Context, cfg *config.Config, gateSnap egress.GateSnapshot) host.DoctorReport {
		if fixed {
			return host.DoctorReport{
				Score:          100,
				Grade:          "safe",
				CriticalPassed: 11,
				CriticalTotal:  11,
				Checks: []host.CheckItem{
					{ID: "terminal_channel", Status: "pass", Fixable: true, FixAction: "recheck_egress"},
					{ID: "outbound_constraint", Status: "warn", Fixable: true, FixAction: "install_pf"},
				},
			}
		}
		return host.DoctorReport{
			Score:          76,
			Grade:          "caution",
			CriticalPassed: 9,
			CriticalTotal:  11,
			Checks: []host.CheckItem{
				{ID: "terminal_channel", Status: "fail", Fixable: true, FixAction: "recheck_egress"},
				{ID: "browser_desktop_tz_lang", Status: "warn", Fixable: true, FixAction: "repair_browser_shields"},
				{ID: "outbound_constraint", Status: "fail", Fixable: true, FixAction: "install_pf"},
				{ID: "egress_rules_match", Status: "fail", Fixable: true, FixAction: "install_pf_and_pac"},
				{ID: "gate_lock", Status: "fail", Fixable: true, FixAction: "unlock_gate"},
			},
		}
	}
	s.safeHealActionFn = func(ctx context.Context, cfg *config.Config, act string) (string, error) {
		healed = append(healed, act)
		fixed = true
		return "fixed:" + act, nil
	}

	s.runAutoHealPass(context.Background(), "test")

	if len(healed) != 2 || healed[0] != "recheck_egress" || healed[1] != "repair_browser_shields" {
		t.Fatalf("unexpected auto-healed actions: %+v", healed)
	}
	snap := s.autoHealSnapshot(s.cfg)
	if snap.HealedTotal != 2 || len(snap.LastHealActions) != 2 || snap.ConsecutiveFails != 0 {
		t.Fatalf("unexpected auto-heal snapshot: %+v", snap)
	}
	docSum := s.doctorSummarySnapshot()
	if docSum == nil || docSum.Score != 100 || docSum.FailCount != 0 {
		t.Fatalf("expected refreshed doctor summary score=100, got %+v", docSum)
	}
}

func TestAutoHealSkipsRecheckWhenManualLocked(t *testing.T) {
	s := newRouterTestServer(t)
	s.gate.SetManualLock(true, "user emergency lock")
	called := false
	s.runDoctorFn = func(ctx context.Context, cfg *config.Config, gateSnap egress.GateSnapshot) host.DoctorReport {
		return host.DoctorReport{
			Score: 60,
			Grade: "risk",
			Checks: []host.CheckItem{
				{ID: "terminal_channel", Status: "fail", Fixable: true, FixAction: "recheck_egress"},
			},
		}
	}
	s.safeHealActionFn = func(ctx context.Context, cfg *config.Config, act string) (string, error) {
		called = true
		return "", nil
	}
	s.runAutoHealPass(context.Background(), "test")
	if called {
		t.Fatal("auto-heal must never call recheck_egress when manual lock is active")
	}
}

func TestAutoHealCircuitBreakerAndConfigToggle(t *testing.T) {
	s := newRouterTestServer(t)
	attempts := 0
	s.runDoctorFn = func(ctx context.Context, cfg *config.Config, gateSnap egress.GateSnapshot) host.DoctorReport {
		return host.DoctorReport{
			Score: 70,
			Grade: "caution",
			Checks: []host.CheckItem{
				{ID: "terminal_channel", Status: "fail", Fixable: true, FixAction: "recheck_egress"},
			},
		}
	}
	s.safeHealActionFn = func(ctx context.Context, cfg *config.Config, act string) (string, error) {
		attempts++
		return "", errors.New("upstream still flaky")
	}

	s.runAutoHealPass(context.Background(), "t1")
	s.runAutoHealPass(context.Background(), "t2")
	snap := s.autoHealSnapshot(s.cfg)
	if attempts != 2 || snap.ConsecutiveFails != 2 || !time.Now().Before(snap.PausedUntil) {
		t.Fatalf("expected circuit breaker after 2 fails, attempts=%d snap=%+v", attempts, snap)
	}
	// Third pass during cooldown must be skipped
	s.runAutoHealPass(context.Background(), "t3")
	if attempts != 2 {
		t.Fatalf("expected 3rd pass skipped during cooldown, got attempts=%d", attempts)
	}

	// Toggle off via /api/config/update
	h := s.controlHandler()
	req := httptest.NewRequest(http.MethodPost, "/api/config/update", strings.NewReader(`{"auto_heal":false}`))
	req.Host = "127.0.0.1:18899"
	req.Header.Set("Origin", "http://127.0.0.1:18899")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("config update auto_heal=false failed: %d %s", rr.Code, rr.Body.String())
	}
	s.resetAutoHealBackoff()
	s.runAutoHealPass(context.Background(), "disabled")
	if attempts != 2 {
		t.Fatalf("expected disabled auto-heal not to run repair, got attempts=%d", attempts)
	}

	// Verify /api/status exposes auto_heal and doctor_summary
	reqSt := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	reqSt.Host = "127.0.0.1:18899"
	rrSt := httptest.NewRecorder()
	h.ServeHTTP(rrSt, reqSt)
	var body struct {
		AutoHeal      AutoHealStatus `json:"auto_heal"`
		DoctorSummary *DoctorSummary `json:"doctor_summary"`
	}
	if err := json.Unmarshal(rrSt.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode /api/status failed: %v", err)
	}
	if body.AutoHeal.Enabled {
		t.Fatalf("expected auto_heal.enabled=false in /api/status, got %+v", body.AutoHeal)
	}
	if body.DoctorSummary == nil || body.DoctorSummary.Score != 70 {
		t.Fatalf("expected doctor_summary score=70 even when auto-heal disabled, got %+v", body.DoctorSummary)
	}
}
