package egress

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"peaceclaude/internal/config"
)

func TestGateFailClosedAndSSEProtection(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	cfg.Egress.AllowedCountries = []string{"US"}
	cfg.Egress.SkipProbeDuringSSE = true

	gate := NewGate(cfg)
	// Initially locked before first probe.
	if ok, _ := gate.AllowTraffic(); ok {
		t.Fatal("gate must start fail-closed before first probe")
	}

	probeCalls := 0
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		probeCalls++
		return ProbeResult{
			CheckedAt: time.Now().UTC(),
			OK:        true,
			EgressIP:  "198.51.100.10",
			Country:   "US",
			Timezone:  "America/Denver",
			Source:    "mock",
		}
	})

	res := gate.Check(context.Background(), false)
	if !res.OK {
		t.Fatalf("expected OK probe, got %+v", res)
	}
	if ok, reason := gate.AllowTraffic(); !ok {
		t.Fatalf("expected gate open, got locked: %s", reason)
	}
	if snap := gate.Snapshot(); snap.EffectiveTimezone != "America/Denver" {
		t.Fatalf("expected synced timezone America/Denver, got %s", snap.EffectiveTimezone)
	}

	// While SSE stream is active, respectSSE=true skips extra probes.
	gate.BeginStream()
	skipped := gate.Check(context.Background(), true)
	if skipped.SkippedReason != "active_sse_stream_protected" || probeCalls != 1 {
		t.Fatalf("expected SSE probe skip, calls=%d skipped=%+v", probeCalls, skipped)
	}
	gate.EndStream()

	// Wrong IP MUST lock immediately even if previously open.
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{
			CheckedAt: time.Now().UTC(),
			OK:        true,
			EgressIP:  "203.0.113.99",
			Country:   "US",
			Source:    "mock",
		}
	})
	bad := gate.Check(context.Background(), false)
	if bad.OK {
		t.Fatalf("expected mismatch failure, got %+v", bad)
	}
	if ok, _ := gate.AllowTraffic(); ok {
		t.Fatal("gate must fail-closed on IP mismatch")
	}

	// Manual lock overrides even valid probes.
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.SetManualLock(true, "emergency stop")
	gate.Check(context.Background(), false)
	if ok, _ := gate.AllowTraffic(); ok {
		t.Fatal("manual lock must keep gate closed")
	}
	gate.SetManualLock(false, "")
	gate.Check(context.Background(), false)
	if ok, _ := gate.AllowTraffic(); !ok {
		t.Fatal("gate should reopen after manual unlock and good probe")
	}
}

func TestGateTransientTimeoutToleranceAndImmediateMismatchLock(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	cfg.Egress.AllowedCountries = []string{"US"}

	gate := NewGate(cfg)
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	if res := gate.Check(context.Background(), false); !res.OK {
		t.Fatalf("expected initial probe OK, got %+v", res)
	}

	// Single transient timeout on an already-open gate MUST NOT sever active login/auth sessions.
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{CheckedAt: time.Now().UTC(), OK: false, FailureReason: "upstream probe failed: context deadline exceeded"}
	})
	gate.Check(context.Background(), false)
	if ok, reason := gate.AllowTraffic(); !ok {
		t.Fatalf("expected gate to tolerate single transient timeout while open, got locked: %s", reason)
	}
	if snap := gate.Snapshot(); snap.ConsecutiveFails != 1 {
		t.Fatalf("expected ConsecutiveFails=1, got %d", snap.ConsecutiveFails)
	}

	// Second consecutive timeout MUST fail-closed immediately.
	gate.Check(context.Background(), false)
	if ok, _ := gate.AllowTraffic(); ok {
		t.Fatal("expected gate to fail-closed after 2 consecutive probe timeouts")
	}

	// Re-open, then verify a single IP mismatch STILL locks immediately with zero tolerance.
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)
	if ok, _ := gate.AllowTraffic(); !ok {
		t.Fatal("expected gate reopened")
	}
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "203.0.113.55", Country: "US"}
	})
	gate.Check(context.Background(), false)
	if ok, _ := gate.AllowTraffic(); ok {
		t.Fatal("expected immediate zero-tolerance lock on IP mismatch")
	}
}

func TestParallelProbeFastestWins(t *testing.T) {
	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(4 * time.Second):
			_, _ = w.Write([]byte("198.51.100.99"))
		}
	}))
	defer slowSrv.Close()

	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer errSrv.Close()

	fastSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ip=198.51.100.10\nloc=US\ncolo=BOS\n"))
	}))
	defer fastSrv.Close()

	start := time.Now()
	res := probeSourcesParallel(context.Background(), &http.Client{Timeout: 5 * time.Second}, 5*time.Second, []probeSource{
		{name: "slow1", url: slowSrv.URL, kind: "plain"},
		{name: "err2", url: errSrv.URL, kind: "plain"},
		{name: "slow3", url: slowSrv.URL, kind: "plain"},
		{name: "fast4", url: fastSrv.URL, kind: "trace"},
	})
	elapsed := time.Since(start)
	if !res.OK || res.EgressIP != "198.51.100.10" || res.Source != "fast4" {
		t.Fatalf("unexpected parallel probe result: %+v", res)
	}
	if elapsed > 1200*time.Millisecond {
		t.Fatalf("parallel probe took too long (%v), expected fast source win", elapsed)
	}
}

func TestFetchEgressEndpointEmptyBodyNoPanic(t *testing.T) {
	emptySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer emptySrv.Close()

	if _, _, _, err := fetchEgressEndpoint(context.Background(), emptySrv.Client(), emptySrv.URL, "plain"); err == nil {
		t.Fatal("expected error for empty plain egress response body, not panic or success")
	}
}

func TestValidateEgressPolicyRejectsUnknownCountryWhenAllowedListSet(t *testing.T) {
	cfg := config.Default()
	cfg.Egress.ExpectedIP = ""
	cfg.Egress.AllowedCountries = []string{"US"}

	res := ProbeResult{
		OK:       true,
		EgressIP: "198.51.100.10",
		Country:  "",
	}
	if msg := ValidateEgressPolicy(cfg, res); msg == "" {
		t.Fatal("expected policy rejection when AllowedCountries is set, ExpectedIP is empty, and Country is unknown")
	}
}

func TestGateTrafficPolicyStateManualLockDistinction(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	gate := NewGate(cfg)

	open, manual, reason := gate.TrafficPolicyState()
	if open || manual || reason == "" {
		t.Fatalf("initial gate state expected open=false manual=false non-empty reason, got open=%t manual=%t reason=%q", open, manual, reason)
	}

	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)
	open, manual, reason = gate.TrafficPolicyState()
	if !open || manual || reason != "" {
		t.Fatalf("open gate state mismatch: open=%t manual=%t reason=%q", open, manual, reason)
	}

	gate.SetManualLock(true, "e2e emergency")
	open, manual, reason = gate.TrafficPolicyState()
	if open || !manual || reason != "e2e emergency" {
		t.Fatalf("manual lock state mismatch: open=%t manual=%t reason=%q", open, manual, reason)
	}
	if ok, allowReason := gate.AllowTraffic(); ok || allowReason != "manual fail-closed lock active" {
		t.Fatalf("AllowTraffic compatibility mismatch: ok=%t reason=%q", ok, allowReason)
	}

	gate.SetManualLock(false, "")
	gate.Check(context.Background(), false)
	open, manual, _ = gate.TrafficPolicyState()
	if !open || manual {
		t.Fatalf("expected reopened after manual unlock + good probe: open=%t manual=%t", open, manual)
	}
}

func TestGateUpdateConfigAndSetOnStateChange(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	cfg1 := config.Default()
	cfg1.Egress.ExpectedIP = "198.51.100.10"
	cfg1.Egress.AllowedCountries = []string{"US"}
	cfg1.Identity.Language = "en-US"

	gate := NewGate(cfg1)
	type stateEvt struct {
		open   bool
		reason string
		ip     string
	}
	var events []stateEvt
	gate.SetOnStateChange(func(open bool, reason string, res ProbeResult) {
		events = append(events, stateEvt{open: open, reason: reason, ip: res.EgressIP})
	})

	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)
	if len(events) != 1 || !events[0].open {
		t.Fatalf("expected initial transition to open event, got %+v", events)
	}

	cfg2 := config.Default()
	cfg2.Egress.ExpectedIP = "203.0.113.20"
	cfg2.Egress.AllowedCountries = []string{"GB"}
	cfg2.Identity.Language = "en-GB"
	cfg2.Identity.Timezone = "Europe/London"
	gate.UpdateConfig(cfg2)

	snap := gate.Snapshot()
	if snap.ExpectedIP != "203.0.113.20" || snap.EffectiveLanguage != "en-GB" || snap.EffectiveTimezone != "Europe/London" {
		t.Fatalf("UpdateConfig did not reflect in Snapshot: %+v", snap)
	}

	// Next probe returns old IP -> mismatches updated cfg2 -> locks immediately and fires onStateChange(false).
	gate.Check(context.Background(), false)
	if len(events) != 2 || events[1].open || events[1].reason == "" {
		t.Fatalf("expected mismatch lock transition event after UpdateConfig, got %+v", events)
	}

	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "203.0.113.20", Country: "GB"}
	})
	gate.Check(context.Background(), false)
	if len(events) != 3 || !events[2].open {
		t.Fatalf("expected reopen transition event after matching updated ExpectedIP, got %+v", events)
	}

	gate.SetManualLock(true, "manual cut")
	if len(events) != 4 || events[3].open || events[3].reason != "manual cut" {
		t.Fatalf("expected manual lock state change event, got %+v", events)
	}
}

func TestGateTransientConfirmRecoversWithoutSeveringConns(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	cfg.Egress.AllowedCountries = []string{"US"}

	gate := NewGate(cfg)
	if gate.transientConfirmDelay != 1500*time.Millisecond {
		t.Fatalf("expected default transientConfirmDelay=1500ms, got %s", gate.transientConfirmDelay)
	}
	gate.SetTransientConfirmDelay(5 * time.Millisecond)

	var transitions []bool
	gate.SetOnStateChange(func(open bool, _ string, _ ProbeResult) {
		transitions = append(transitions, open)
	})

	callIdx := 0
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) ProbeResult {
		callIdx++
		switch callIdx {
		case 1:
			return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
		case 2:
			return ProbeResult{CheckedAt: time.Now().UTC(), OK: false, FailureReason: "upstream probe failed: context deadline exceeded"}
		case 3:
			return ProbeResult{CheckedAt: time.Now().UTC(), OK: false, FailureReason: "upstream probe failed: i/o timeout"}
		case 4:
			// Confirmation re-probe succeeds immediately after transient VPN jitter!
			return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
		case 5:
			return ProbeResult{CheckedAt: time.Now().UTC(), OK: false, FailureReason: "upstream probe failed: timeout 1"}
		case 6:
			return ProbeResult{CheckedAt: time.Now().UTC(), OK: false, FailureReason: "upstream probe failed: timeout 2"}
		default:
			// Confirmation re-probe catches real IP mismatch -> MUST lock immediately.
			return ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "203.0.113.99", Country: "US"}
		}
	})

	// Initial open.
	if res := gate.Check(context.Background(), false); !res.OK {
		t.Fatalf("expected initial open, got %+v", res)
	}
	// First transient timeout -> tolerated (no re-probe yet).
	gate.Check(context.Background(), false)
	if snap := gate.Snapshot(); !snap.Open || snap.ConsecutiveFails != 1 {
		t.Fatalf("expected open with ConsecutiveFails=1, got %+v", snap)
	}
	// Second transient timeout triggers quick confirmation re-probe (#4), recovers cleanly without closing gate!
	res2 := gate.Check(context.Background(), false)
	if !res2.OK {
		t.Fatalf("expected confirmation re-probe recovery to return OK, got %+v", res2)
	}
	if snap := gate.Snapshot(); !snap.Open || snap.ConsecutiveFails != 0 {
		t.Fatalf("expected gate to stay OPEN with ConsecutiveFails=0 after confirm recovery, got %+v", snap)
	}
	if len(transitions) != 1 || !transitions[0] {
		t.Fatalf("expected only initial open transition (0 severed drops), got %+v", transitions)
	}

	// Now fail once (#5), then fail second time (#6) where confirmation (#7) discovers wrong IP -> immediate hard lock.
	gate.Check(context.Background(), false)
	gate.Check(context.Background(), false)
	if ok, _ := gate.AllowTraffic(); ok {
		t.Fatal("expected immediate lock when confirmation re-probe sees wrong IP")
	}
	if len(transitions) != 2 || transitions[1] {
		t.Fatalf("expected lock state transition after unrecovered confirmation mismatch, got %+v", transitions)
	}
}
