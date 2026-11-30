package remote

import (
	"testing"
	"time"
)

func TestGuardHostIDPersistenceAndEmailHash(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	m := NewManager()

	id1 := m.HostID()
	id2 := m.HostID()
	if id1 == "" || id1 != id2 {
		t.Fatalf("expected stable HostID, got %q vs %q", id1, id2)
	}

	m2 := NewManager()
	if got := m2.HostID(); got != id1 {
		t.Fatalf("expected persisted HostID across managers: want %q, got %q", id1, got)
	}

	h1 := EmailHash("  Atlas@Example.COM ")
	h2 := EmailHash("atlas@example.com")
	if len(h1) != 12 || h1 != h2 {
		t.Fatalf("expected normalized 12-hex EmailHash, got %q vs %q", h1, h2)
	}
	if EmailHash("") != "" {
		t.Fatalf("expected empty hash for empty email")
	}
}

func TestGuardProfileFencePersistenceAndRelease(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	m := NewManager()

	f := m.FenceProfile("orbit", "active on home-mac", "iPhone")
	if f.Profile != "orbit" || f.FencedByDevice != "iPhone" {
		t.Fatalf("unexpected fence: %+v", f)
	}
	if got, ok := m.IsProfileFenced("orbit"); !ok || got.Reason != "active on home-mac" {
		t.Fatalf("expected orbit fenced, got ok=%t %+v", ok, got)
	}

	m2 := NewManager()
	if _, ok := m2.IsProfileFenced("orbit"); !ok {
		t.Fatalf("expected fence persisted to disk across managers")
	}
	if !m2.ReleaseProfileFence("orbit") {
		t.Fatalf("expected ReleaseProfileFence true")
	}
	if _, ok := m2.IsProfileFenced("orbit"); ok {
		t.Fatalf("expected fence cleared after release")
	}
}

func TestGuardAlertsDeduplicationAndAck(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	m := NewManager()

	a1 := m.RecordSecurityAlert("critical", "egress_drift", "Exit IP drifted", "probe mismatch", "")
	a2 := m.RecordSecurityAlert("critical", "egress_drift", "Exit IP drifted", "still drifting", "")
	if a1.ID != a2.ID {
		t.Fatalf("expected deduplication for identical alert key, got %s vs %s", a1.ID, a2.ID)
	}
	alerts := m.SecurityAlerts(false)
	if len(alerts) != 1 || alerts[0].Detail != "still drifting" {
		t.Fatalf("unexpected alerts list: %+v", alerts)
	}
	if !m.AckSecurityAlert(a1.ID) {
		t.Fatalf("expected AckSecurityAlert true")
	}
	if len(m.SecurityAlerts(false)) != 0 || len(m.SecurityAlerts(true)) != 1 {
		t.Fatalf("unexpected unacked/total counts after ack")
	}
}

func TestGuardApprovalsSingleUseExpiryAndSSE(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	m := NewManager()

	ch, unsub := m.SubscribeEvents()
	defer unsub()

	req := m.CreateApprovalRequest("unlock_gate", "Unlock Egress Gate", "requested via web", "Web UI", map[string]any{"locked": false}, 5*time.Second)
	if req.Status != "pending" || req.ID == "" {
		t.Fatalf("unexpected approval request: %+v", req)
	}

	select {
	case ev := <-ch:
		if ev.Type != "approval_created" || ev.Approval == nil || ev.Approval.ID != req.ID {
			t.Fatalf("unexpected event: %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for approval_created event")
	}

	// Duplicate same pending action reuses active request rather than spamming
	dup := m.CreateApprovalRequest("unlock_gate", "Unlock Egress Gate", "again", "Web UI", nil, 5*time.Second)
	if dup.ID != req.ID {
		t.Fatalf("expected active approval reuse, got %s vs %s", dup.ID, req.ID)
	}

	approved, err := m.ApproveRequest(req.ID, "My iPhone", true)
	if err != nil || approved.Status != "approved" || !approved.BiometricVerified {
		t.Fatalf("ApproveRequest failed: %v %+v", err, approved)
	}
	if _, err := m.ApproveRequest(req.ID, "My iPhone", true); err == nil {
		t.Fatalf("expected replay approval to be rejected")
	}

	// Expiry check
	expReq := m.CreateApprovalRequest("disable_pac", "Disable PAC", "turn off pac", "Web UI", nil, 15*time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	if _, err := m.ApproveRequest(expReq.ID, "My iPhone", true); err == nil {
		t.Fatalf("expected expired approval to fail")
	}
	if len(m.PendingApprovals()) != 0 {
		t.Fatalf("expected zero pending approvals")
	}
}
