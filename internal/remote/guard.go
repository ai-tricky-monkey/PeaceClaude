package remote

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
)

const (
	DefaultApprovalTTL = 120 * time.Second
	maxSecurityAlerts  = 100
	alertDedupWindow   = 5 * time.Minute
)

// ProfileFence records an out-of-band lock placed on a local profile by PeaceSwitch
// (typically during multi-machine Split-IP conflict resolution or exclusive handoff).
type ProfileFence struct {
	Profile        string    `json:"profile"`
	Reason         string    `json:"reason"`
	FencedByDevice string    `json:"fenced_by_device,omitempty"`
	FencedAt       time.Time `json:"fenced_at"`
}

// SecurityAlert captures high-signal security events pushed to paired PeaceSwitch devices.
type SecurityAlert struct {
	Seq          uint64    `json:"seq"`
	ID           string    `json:"id"`
	Severity     string    `json:"severity"` // "critical" | "warning" | "info"
	Category     string    `json:"category"` // "egress_drift" | "host_direct_leak" | "quota_high" | "split_ip_fence" | "approval_pending"
	Title        string    `json:"title"`
	Detail       string    `json:"detail"`
	Profile      string    `json:"profile,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	Acknowledged bool      `json:"acknowledged"`
	dedupKey     string
}

// ApprovalRequest captures an out-of-band confirmation required from a paired iPhone
// before executing sensitive local control-plane transitions (unlock_gate, disable_pac).
type ApprovalRequest struct {
	ID                string         `json:"id"`
	Action            string         `json:"action"` // "unlock_gate" | "disable_pac"
	Summary           string         `json:"summary"`
	Detail            string         `json:"detail"`
	RequestedBy       string         `json:"requested_by,omitempty"`
	Payload           map[string]any `json:"-"`
	Status            string         `json:"status"` // "pending" | "approved" | "denied" | "expired"
	CreatedAt         time.Time      `json:"created_at"`
	ExpiresAt         time.Time      `json:"expires_at"`
	ResolvedAt        *time.Time     `json:"resolved_at,omitempty"`
	ResolvedBy        string         `json:"resolved_by,omitempty"`
	BiometricVerified bool           `json:"biometric_verified,omitempty"`
}

// GuardEvent is streamed over /mobile/api/events SSE to paired PeaceSwitch clients.
type GuardEvent struct {
	Type       string           `json:"type"`
	Seq        uint64           `json:"seq"`
	Timestamp  time.Time        `json:"timestamp"`
	Alert      *SecurityAlert   `json:"alert,omitempty"`
	Approval   *ApprovalRequest `json:"approval,omitempty"`
	Fence      *ProfileFence    `json:"fence,omitempty"`
	Message    string           `json:"message,omitempty"`
}

type guardStore struct {
	mu          sync.Mutex
	hostStateD  string
	hostID      string
	fencesDir   string
	fences      map[string]ProfileFence
	alerts      []SecurityAlert
	approvals   map[string]*ApprovalRequest
	seq         uint64
	subNextID   uint64
	subscribers map[uint64]chan GuardEvent
}

var (
	guardMu    sync.Mutex
	guardByMgr = map[*Manager]*guardStore{}
)

func (m *Manager) guard() *guardStore {
	guardMu.Lock()
	defer guardMu.Unlock()
	if g, ok := guardByMgr[m]; ok {
		return g
	}
	g := &guardStore{
		fences:      map[string]ProfileFence{},
		approvals:   map[string]*ApprovalRequest{},
		subscribers: map[uint64]chan GuardEvent{},
	}
	guardByMgr[m] = g
	return g
}

// EmailHash returns a non-reversible 12-hex-char fingerprint for normalized emails
// so PeaceSwitch can match the same account across hosts without exposing raw addresses.
func EmailHash(email string) string {
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:6])
}

// HasPairedDevices reports whether at least one mobile session is currently authorized.
func (m *Manager) HasPairedDevices() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.devices) > 0
}

// HostID returns a stable persistent workstation ID saved in host_identity.json.
func (m *Manager) HostID() string {
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	stateDir := config.StateDir()
	if g.hostID != "" && g.hostStateD == stateDir {
		return g.hostID
	}
	idPath := filepath.Join(stateDir, "host_identity.json")
	if raw, err := os.ReadFile(idPath); err == nil {
		var saved struct {
			HostID string `json:"host_id"`
		}
		if json.Unmarshal(raw, &saved) == nil && strings.TrimSpace(saved.HostID) != "" {
			g.hostID = strings.TrimSpace(saved.HostID)
			g.hostStateD = stateDir
			return g.hostID
		}
	}
	secret, err := randomSecret(9)
	if err != nil {
		secret = fmt.Sprintf("host-%d", time.Now().UnixNano())
	} else {
		secret = "host-" + secret
	}
	_ = config.EnsureDirs()
	if raw, err := json.MarshalIndent(map[string]string{"host_id": secret}, "", "  "); err == nil {
		tmp := idPath + ".tmp"
		if os.WriteFile(tmp, raw, 0o600) == nil {
			_ = os.Rename(tmp, idPath)
		}
	}
	g.hostID = secret
	g.hostStateD = stateDir
	return g.hostID
}

func (g *guardStore) ensureFencesLoadedLocked() {
	stateDir := config.StateDir()
	if g.fencesDir == stateDir {
		return
	}
	g.fences = map[string]ProfileFence{}
	g.fencesDir = stateDir
	fp := filepath.Join(stateDir, "profile_fences.json")
	raw, err := os.ReadFile(fp)
	if err != nil {
		return
	}
	var list []ProfileFence
	if json.Unmarshal(raw, &list) == nil {
		for _, f := range list {
			if strings.TrimSpace(f.Profile) != "" {
				g.fences[f.Profile] = f
			}
		}
	}
}

func (g *guardStore) saveFencesLocked() {
	_ = config.EnsureDirs()
	stateDir := config.StateDir()
	fp := filepath.Join(stateDir, "profile_fences.json")
	list := make([]ProfileFence, 0, len(g.fences))
	for _, f := range g.fences {
		list = append(list, f)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Profile < list[j].Profile })
	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	tmp := fp + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		_ = os.Rename(tmp, fp)
	}
}

func (g *guardStore) broadcastLocked(ev GuardEvent) {
	g.seq++
	ev.Seq = g.seq
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	for _, ch := range g.subscribers {
		select {
		case ch <- ev:
		default:
		}
	}
}

// FenceProfile isolates a profile on this workstation to prevent cross-host Split-IP usage.
func (m *Manager) FenceProfile(profileName, reason, deviceName string) ProfileFence {
	profileName = strings.TrimSpace(profileName)
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "Fenced by PeaceClaude fleet anti-Split-IP controller"
	}
	g := m.guard()
	g.mu.Lock()
	g.ensureFencesLoadedLocked()
	f := ProfileFence{
		Profile:        profileName,
		Reason:         reason,
		FencedByDevice: strings.TrimSpace(deviceName),
		FencedAt:       time.Now().UTC(),
	}
	g.fences[profileName] = f
	g.saveFencesLocked()
	fc := f
	g.broadcastLocked(GuardEvent{Type: "fence_changed", Fence: &fc, Message: "fenced " + profileName})
	g.mu.Unlock()
	return f
}

// ReleaseProfileFence lifts an existing fence on the named profile.
func (m *Manager) ReleaseProfileFence(profileName string) bool {
	profileName = strings.TrimSpace(profileName)
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.ensureFencesLoadedLocked()
	f, ok := g.fences[profileName]
	if !ok {
		return false
	}
	delete(g.fences, profileName)
	g.saveFencesLocked()
	fc := f
	g.broadcastLocked(GuardEvent{Type: "fence_changed", Fence: &fc, Message: "released " + profileName})
	return true
}

// IsProfileFenced reports whether the named profile currently has an active fleet fence.
func (m *Manager) IsProfileFenced(profileName string) (ProfileFence, bool) {
	profileName = strings.TrimSpace(profileName)
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.ensureFencesLoadedLocked()
	f, ok := g.fences[profileName]
	return f, ok
}

// ProfileFences returns a copy of all active profile fences keyed by profile name.
func (m *Manager) ProfileFences() map[string]ProfileFence {
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.ensureFencesLoadedLocked()
	out := make(map[string]ProfileFence, len(g.fences))
	for k, v := range g.fences {
		out[k] = v
	}
	return out
}

// RecordSecurityAlert appends (or deduplicates within alertDedupWindow) a high-signal security alert.
func (m *Manager) RecordSecurityAlert(severity, category, title, detail, profileName string) SecurityAlert {
	return m.recordSecurityAlertDedup(severity, category, title, detail, profileName, "")
}

// RecordSecurityAlertWithKey works like RecordSecurityAlert with a custom deduplication key.
func (m *Manager) RecordSecurityAlertWithKey(severity, category, title, detail, profileName, customKey string) SecurityAlert {
	return m.recordSecurityAlertDedup(severity, category, title, detail, profileName, customKey)
}

func (m *Manager) recordSecurityAlertDedup(severity, category, title, detail, profileName, customKey string) SecurityAlert {
	now := time.Now().UTC()
	sev := strings.ToLower(strings.TrimSpace(severity))
	if sev == "" {
		sev = "warning"
	}
	cat := strings.TrimSpace(category)
	prof := strings.TrimSpace(profileName)
	dk := strings.TrimSpace(customKey)
	if dk == "" {
		dk = fmt.Sprintf("%s|%s|%s", cat, prof, strings.TrimSpace(title))
	}

	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()

	for i := len(g.alerts) - 1; i >= 0; i-- {
		a := &g.alerts[i]
		if a.dedupKey == dk && !a.Acknowledged && now.Sub(a.CreatedAt) < alertDedupWindow {
			a.Detail = detail
			a.CreatedAt = now
			ac := *a
			g.broadcastLocked(GuardEvent{Type: "alert_added", Alert: &ac})
			return ac
		}
	}

	idSuffix, err := randomSecret(6)
	if err != nil {
		idSuffix = fmt.Sprintf("%d", now.UnixNano())
	}
	g.seq++
	al := SecurityAlert{
		Seq:       g.seq,
		ID:        "alt-" + idSuffix,
		Severity:  sev,
		Category:  cat,
		Title:     title,
		Detail:    detail,
		Profile:   prof,
		CreatedAt: now,
		dedupKey:  dk,
	}
	g.alerts = append(g.alerts, al)
	if len(g.alerts) > maxSecurityAlerts {
		g.alerts = append([]SecurityAlert(nil), g.alerts[len(g.alerts)-maxSecurityAlerts:]...)
	}
	ac := al
	g.broadcastLocked(GuardEvent{Type: "alert_added", Alert: &ac})
	return ac
}

// AckSecurityAlert marks the specified alert as acknowledged.
func (m *Manager) AckSecurityAlert(id string) bool {
	id = strings.TrimSpace(id)
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	for i := range g.alerts {
		if g.alerts[i].ID == id {
			g.alerts[i].Acknowledged = true
			ac := g.alerts[i]
			g.broadcastLocked(GuardEvent{Type: "alert_acked", Alert: &ac})
			return true
		}
	}
	return false
}

// SecurityAlerts returns alerts newest-first.
func (m *Manager) SecurityAlerts(includeAcked bool) []SecurityAlert {
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []SecurityAlert
	for i := len(g.alerts) - 1; i >= 0; i-- {
		if !includeAcked && g.alerts[i].Acknowledged {
			continue
		}
		out = append(out, g.alerts[i])
	}
	return out
}

func (g *guardStore) expireApprovalsLocked(now time.Time) {
	for _, req := range g.approvals {
		if req.Status == "pending" && !now.Before(req.ExpiresAt) {
			req.Status = "expired"
			t := now
			req.ResolvedAt = &t
		}
	}
}

// CreateApprovalRequest registers a time-bounded out-of-band confirmation ticket.
func (m *Manager) CreateApprovalRequest(action, summary, detail, requestedBy string, payload map[string]any, ttl time.Duration) ApprovalRequest {
	if ttl <= 0 {
		ttl = DefaultApprovalTTL
	}
	now := time.Now().UTC()
	idSuffix, err := randomSecret(8)
	if err != nil {
		idSuffix = fmt.Sprintf("%d", now.UnixNano())
	}
	var plCopy map[string]any
	if len(payload) > 0 {
		plCopy = make(map[string]any, len(payload))
		for k, v := range payload {
			plCopy[k] = v
		}
	}

	req := &ApprovalRequest{
		ID:          "apr-" + idSuffix,
		Action:      strings.TrimSpace(action),
		Summary:     summary,
		Detail:      detail,
		RequestedBy: strings.TrimSpace(requestedBy),
		Payload:     plCopy,
		Status:      "pending",
		CreatedAt:   now,
		ExpiresAt:   now.Add(ttl),
	}

	g := m.guard()
	g.mu.Lock()
	g.expireApprovalsLocked(now)
	// Reuse existing pending identical action within active window to avoid flooding.
	for _, existing := range g.approvals {
		if existing.Status == "pending" && existing.Action == req.Action {
			cp := *existing
			g.mu.Unlock()
			return cp
		}
	}
	g.approvals[req.ID] = req
	cp := *req
	g.broadcastLocked(GuardEvent{Type: "approval_created", Approval: &cp})
	g.mu.Unlock()

	m.RecordSecurityAlert("warning", "approval_pending", summary, detail, "")
	return cp
}

// ApproveRequest atomically consumes a pending approval request if unexpired.
func (m *Manager) ApproveRequest(id, deviceName string, biometricVerified bool) (ApprovalRequest, error) {
	id = strings.TrimSpace(id)
	now := time.Now().UTC()
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.expireApprovalsLocked(now)

	req, ok := g.approvals[id]
	if !ok {
		return ApprovalRequest{}, errors.New("审批请求不存在")
	}
	switch req.Status {
	case "expired":
		return ApprovalRequest{}, errors.New("审批请求已超时过期，请在电脑端重新发起")
	case "approved", "denied":
		return ApprovalRequest{}, errors.New("该审批请求已被处理，不可重复使用")
	}
	req.Status = "approved"
	req.ResolvedAt = &now
	req.ResolvedBy = strings.TrimSpace(deviceName)
	req.BiometricVerified = biometricVerified
	cp := *req
	g.broadcastLocked(GuardEvent{Type: "approval_resolved", Approval: &cp})
	return cp, nil
}

// DenyRequest rejects a pending approval request cleanly.
func (m *Manager) DenyRequest(id, deviceName string) (ApprovalRequest, error) {
	id = strings.TrimSpace(id)
	now := time.Now().UTC()
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.expireApprovalsLocked(now)

	req, ok := g.approvals[id]
	if !ok {
		return ApprovalRequest{}, errors.New("审批请求不存在")
	}
	if req.Status != "pending" {
		return ApprovalRequest{}, fmt.Errorf("审批请求当前状态为 %s，无法拒绝", req.Status)
	}
	req.Status = "denied"
	req.ResolvedAt = &now
	req.ResolvedBy = strings.TrimSpace(deviceName)
	cp := *req
	g.broadcastLocked(GuardEvent{Type: "approval_resolved", Approval: &cp})
	return cp, nil
}

// PendingApprovals returns all active pending approval requests newest-first.
func (m *Manager) PendingApprovals() []ApprovalRequest {
	now := time.Now().UTC()
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.expireApprovalsLocked(now)
	var out []ApprovalRequest
	for _, req := range g.approvals {
		if req.Status == "pending" {
			out = append(out, *req)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

// GetApproval returns an approval request by ID after refreshing expiry state.
func (m *Manager) GetApproval(id string) (ApprovalRequest, bool) {
	now := time.Now().UTC()
	g := m.guard()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.expireApprovalsLocked(now)
	req, ok := g.approvals[strings.TrimSpace(id)]
	if !ok {
		return ApprovalRequest{}, false
	}
	return *req, true
}

// SubscribeEvents registers a live SSE event listener and returns a cleanup callback.
func (m *Manager) SubscribeEvents() (<-chan GuardEvent, func()) {
	g := m.guard()
	g.mu.Lock()
	g.subNextID++
	id := g.subNextID
	ch := make(chan GuardEvent, 32)
	g.subscribers[id] = ch
	g.mu.Unlock()

	unsub := func() {
		g.mu.Lock()
		if cur, ok := g.subscribers[id]; ok {
			delete(g.subscribers, id)
			close(cur)
		}
		g.mu.Unlock()
	}
	return ch, unsub
}
