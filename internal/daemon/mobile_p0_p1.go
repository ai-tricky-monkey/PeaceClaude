package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/policy"
	"peaceclaude/internal/profile"
	"peaceclaude/internal/proxy"
	"peaceclaude/internal/remote"
)

var defaultMobileDirectDomains = []string{
	"accounts.google.com",
	"apple.com",
	"icloud.com",
	"feishu.cn",
	"larkoffice.com",
	"wechat.com",
	"qq.com",
	"weixin.qq.com",
}

type mobileUpstreamPayload struct {
	Mode            string `json:"mode"`
	Host            string `json:"host"`
	Port            int    `json:"port"`
	Username        string `json:"username,omitempty"`
	Password        string `json:"password,omitempty"`
	DirectReachable bool   `json:"direct_reachable"`
	Note            string `json:"note,omitempty"`
}

type mobileEgressProfileResponse struct {
	OK                   bool                  `json:"ok"`
	HostID               string                `json:"host_id"`
	HostName             string                `json:"host_name"`
	Version              int                   `json:"version"`
	SyncedAt             time.Time             `json:"synced_at"`
	Upstream             mobileUpstreamPayload `json:"upstream"`
	ExpectedIP           string                `json:"expected_ip"`
	Country              string                `json:"country,omitempty"`
	City                 string                `json:"city,omitempty"`
	Timezone             string                `json:"timezone,omitempty"`
	Language             string                `json:"language,omitempty"`
	Locale               string                `json:"locale,omitempty"`
	EnabledProviderPacks []string              `json:"enabled_provider_packs"`
	ProtectedDomains     []string              `json:"protected_domains"`
	DirectDomains        []string              `json:"direct_domains"`
	FailClosed           bool                  `json:"fail_closed"`
	PACScript            string                `json:"pac_script"`
}

func parseUpstreamHostPort(addr string) (string, int) {
	trimmed := strings.TrimSpace(addr)
	if trimmed == "" {
		return "", 0
	}
	h, pStr, err := net.SplitHostPort(trimmed)
	if err != nil {
		return trimmed, 0
	}
	p, err := strconv.Atoi(pStr)
	if err != nil || p <= 0 || p > 65535 {
		return h, 0
	}
	return strings.Trim(h, "[]"), p
}

func enabledPackList(cfg *config.Config) []string {
	set := policy.EnabledPackSet(cfg)
	out := make([]string, 0, len(set))
	for _, p := range policy.ProviderPacks() {
		if set[p.ID] {
			out = append(out, p.ID)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i] == "claude" {
			return true
		}
		if out[j] == "claude" {
			return false
		}
		return out[i] < out[j]
	})
	return out
}

func buildMobileDirectDomains(cfg *config.Config) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(raw string) {
		c, ok := policy.ParseSafePACDomain(raw)
		if !ok {
			return
		}
		if _, dup := seen[c]; dup {
			return
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	if cfg != nil && !cfg.Shield.ProxyAuthDomains {
		for _, d := range defaultMobileDirectDomains {
			add(d)
		}
	}
	if cfg != nil {
		for _, rule := range policy.SafeCorporateDomains(cfg) {
			add(rule.Domain)
		}
	}
	return out
}

func isLoopbackUpstreamHost(h string) bool {
	s := strings.ToLower(strings.Trim(strings.TrimSpace(h), "[]"))
	if s == "" || s == "localhost" {
		return true
	}
	if ip, err := netip.ParseAddr(s); err == nil {
		return ip.Unmap().IsLoopback() || ip.IsUnspecified()
	}
	return false
}

func (s *Server) buildMobileEgressProfile(cfg *config.Config) mobileEgressProfileResponse {
	snap := s.gate.Snapshot()
	hostName, _ := os.Hostname()
	upHost, upPort := parseUpstreamHostPort(cfg.Upstream.Address)
	mode := strings.ToLower(strings.TrimSpace(cfg.Upstream.Mode))
	if mode == "" {
		mode = "local-proxy"
	}

	directReachable := (mode == "direct-socks5" || mode == "direct-http") && upHost != "" && upPort > 0
	var note string
	if mode == "local-proxy" {
		directReachable = false
		note = "桌面端当前使用本机 local-proxy 模式，无法直接分享静态出口给 iPhone；请在网络与策略中切换为 direct-socks5 或 direct-http 静态代理后再同步。"
	} else if !directReachable {
		note = "桌面端尚未配置有效的静态出口主机与端口。"
	} else if isLoopbackUpstreamHost(upHost) {
		note = "当前上游指向回环测试地址，真机 iPhone 仅可通过非本机 IP / 域名直连静态节点。"
	}

	expectedIP := strings.TrimSpace(cfg.Egress.ExpectedIP)
	var country, city string
	if snap.LastProbe.OK && strings.TrimSpace(snap.LastProbe.EgressIP) != "" {
		if expectedIP == "" {
			expectedIP = snap.LastProbe.EgressIP
		}
		country = snap.LastProbe.Country
		city = snap.LastProbe.City
	} else if snap.LastGood.OK && strings.TrimSpace(snap.LastGood.EgressIP) != "" {
		if expectedIP == "" {
			expectedIP = snap.LastGood.EgressIP
		}
		country = snap.LastGood.Country
		city = snap.LastGood.City
	}

	directDoms := buildMobileDirectDomains(cfg)
	protectedDoms := policy.EffectiveProtectedDomains(cfg)
	if cfg.Shield.ProxyAuthDomains {
		seenProt := make(map[string]struct{}, len(protectedDoms))
		for _, d := range protectedDoms {
			seenProt[d] = struct{}{}
		}
		for _, d := range policy.AuthDomains() {
			if c, ok := policy.ParseSafePACDomain(d); ok {
				if _, dup := seenProt[c]; !dup {
					seenProt[c] = struct{}{}
					protectedDoms = append(protectedDoms, c)
				}
			}
		}
	}
	failClosedLocked := cfg.Egress.FailClosed && (snap.ManualLock || !directReachable)

	pacScript := proxy.RenderMobilePAC(cfg, mode, upHost, upPort, directDoms, failClosedLocked)

	return mobileEgressProfileResponse{
		OK:       true,
		HostID:   s.remoteMgr.HostID(),
		HostName: hostName,
		Version:  1,
		SyncedAt: time.Now().UTC(),
		Upstream: mobileUpstreamPayload{
			Mode:            mode,
			Host:            upHost,
			Port:            upPort,
			Username:        cfg.Upstream.Username,
			Password:        cfg.Upstream.Password,
			DirectReachable: directReachable,
			Note:            note,
		},
		ExpectedIP:           expectedIP,
		Country:              country,
		City:                 city,
		Timezone:             snap.EffectiveTimezone,
		Language:             snap.EffectiveLanguage,
		Locale:               snap.EffectiveLocale,
		EnabledProviderPacks: enabledPackList(cfg),
		ProtectedDomains:     protectedDoms,
		DirectDomains:        directDoms,
		FailClosed:           cfg.Egress.FailClosed,
		PACScript:            pacScript,
	}
}

func (s *Server) buildMobileEgressSummary(cfg *config.Config) map[string]any {
	prof := s.buildMobileEgressProfile(cfg)
	return map[string]any{
		"allow_sync":             cfg.Remote.ShouldAllowMobileProxySync(),
		"upstream_mode":          prof.Upstream.Mode,
		"upstream_host":          prof.Upstream.Host,
		"upstream_port":          prof.Upstream.Port,
		"direct_reachable":       prof.Upstream.DirectReachable,
		"expected_egress_ip":     prof.ExpectedIP,
		"enabled_provider_packs": prof.EnabledProviderPacks,
		"protected_domain_count": len(prof.ProtectedDomains),
		"timezone":               prof.Timezone,
		"locale":                 prof.Locale,
		"note":                   prof.Upstream.Note,
	}
}

func (s *Server) handleMobileEgressProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	cfg := s.configSnapshot()
	if !cfg.Remote.ShouldAllowMobileProxySync() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "桌面端已关闭「允许 iPhone 同步静态出口」，请在「远程配对」中开启后再试"})
		return
	}
	prof := s.buildMobileEgressProfile(&cfg)
	writeJSON(w, http.StatusOK, prof)
}

func (s *Server) handleMobilePAC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	cfg := s.configSnapshot()
	if !cfg.Remote.ShouldAllowMobileProxySync() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "手机静态出口同步未授权"})
		return
	}
	prof := s.buildMobileEgressProfile(&cfg)
	w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(prof.PACScript))
}

func (s *Server) handleMobileEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming unsupported"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsub := s.remoteMgr.SubscribeEvents()
	defer unsub()

	snapPayload, _ := json.Marshal(map[string]any{
		"type":              "snapshot",
		"host_id":           s.remoteMgr.HostID(),
		"alerts":            s.remoteMgr.SecurityAlerts(false),
		"pending_approvals": s.remoteMgr.PendingApprovals(),
		"fences":            s.remoteMgr.ProfileFences(),
	})
	_, _ = fmt.Fprintf(w, "event: snapshot\ndata: %s\n\n", snapPayload)
	fl.Flush()

	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			_, _ = w.Write([]byte(": ping\n\n"))
			fl.Flush()
		case ev, open := <-ch:
			if !open {
				return
			}
			raw, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.Seq, ev.Type, raw)
			fl.Flush()
		}
	}
}

func (s *Server) handleRemoteApprovals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	if id := strings.TrimSpace(r.URL.Query().Get("id")); id != "" {
		req, ok := s.remoteMgr.GetApproval(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "approval not found"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "approval": req})
		return
	}
	cfg := s.configSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"host_id":                 s.remoteMgr.HostID(),
		"allow_mobile_proxy_sync": cfg.Remote.ShouldAllowMobileProxySync(),
		"require_mobile_approval": cfg.Remote.RequireMobileApproval,
		"has_paired_devices":      s.remoteMgr.HasPairedDevices(),
		"pending_approvals":       s.remoteMgr.PendingApprovals(),
		"alerts":                  s.remoteMgr.SecurityAlerts(false),
		"fences":                  s.remoteMgr.ProfileFences(),
	})
}

func (s *Server) handleRemoteSecurityPolicy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var body struct {
		AllowMobileProxySync  *bool `json:"allow_mobile_proxy_sync"`
		RequireMobileApproval *bool `json:"require_mobile_approval"`
	}
	if err := decodeJSON(r, &body); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errUnsupportedMediaType) {
			status = http.StatusUnsupportedMediaType
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	s.mu.Lock()
	next := *s.cfg
	if body.AllowMobileProxySync != nil {
		v := *body.AllowMobileProxySync
		next.Remote.AllowMobileProxySync = &v
	}
	if body.RequireMobileApproval != nil {
		next.Remote.RequireMobileApproval = *body.RequireMobileApproval
	}
	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                      true,
		"allow_mobile_proxy_sync": next.Remote.ShouldAllowMobileProxySync(),
		"require_mobile_approval": next.Remote.RequireMobileApproval,
	})
}

func (s *Server) handleRemoteFenceRelease(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var body struct {
		Profile string `json:"profile"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	name := strings.TrimSpace(body.Profile)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "profile required"})
		return
	}
	released := s.remoteMgr.ReleaseProfileFence(name)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"profile":  name,
		"released": released,
		"fences":   s.remoteMgr.ProfileFences(),
	})
}

// executeApprovalAction atomically performs the operation authorized by an out-of-band FaceID approval.
func (s *Server) executeApprovalAction(ctx context.Context, req remote.ApprovalRequest) (map[string]any, error) {
	switch req.Action {
	case "unlock_gate":
		s.gate.SetManualLock(false, "")
		checkCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		res := s.gate.Check(checkCtx, false)
		cancel()
		return map[string]any{"result": res, "gate": s.gate.Snapshot()}, nil
	case "disable_pac":
		s.mu.Lock()
		next := *s.cfg
		f := false
		next.Listen.AutoEnableBrowserPAC = &f
		next.Listen.BrowserPACPaused = true
		if err := s.saveConfig(&next); err != nil {
			s.mu.Unlock()
			return nil, err
		}
		s.swapConfigLocked(next)
		s.mu.Unlock()
		var pacSt host.BrowserPACStatus
		if !s.customHome && os.Getenv("PEACECLAUDE_NO_SYS_PAC") == "" {
			var pacErr error
			pacSt, _, pacErr = host.SetSystemBrowserPAC(&next, false, false)
			if pacErr != nil {
				return nil, pacErr
			}
		} else {
			pacSt = host.InspectBrowserPAC(&next)
		}
		return map[string]any{"browser_pac": pacSt}, nil
	default:
		return nil, fmt.Errorf("unsupported approved action %q", req.Action)
	}
}

func (s *Server) fenceLocalProfile(cfg *config.Config, name, reason, deviceName string) map[string]any {
	stopped := 0
	if p, err := profile.Load(cfg, name); err == nil {
		rep := host.InspectRunningDesktop(cfg)
		pids := findRunningPIDsForProfile(rep, *p)
		if len(pids) > 0 {
			stopped = launcher.TerminatePIDs(pids, 4*time.Second)
		}
	}
	closed := s.gateway.CloseProtectedConns()
	fence := s.remoteMgr.FenceProfile(name, reason, deviceName)
	s.remoteMgr.RecordSecurityAlert(
		"warning",
		"split_ip_fence",
		fmt.Sprintf("账号 %s 已被多机中控隔离", name),
		fence.Reason,
		name,
	)
	return map[string]any{
		"ok":           true,
		"profile":      name,
		"stopped":      stopped,
		"closed_conns": closed,
		"fence":        fence,
	}
}
