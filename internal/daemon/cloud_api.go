package daemon

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"peaceclaude/internal/cloudsync"
	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/profile"
)

type HandoffYieldEvent struct {
	Profile       string    `json:"profile"`
	TakenByDevice string    `json:"taken_by_device"`
	TakenByHostID string    `json:"taken_by_host_id"`
	StoppedPIDs   int       `json:"stopped_pids"`
	At            time.Time `json:"at"`
}

func (s *Server) recordDesktopLaunched(profName string, at time.Time) {
	if strings.TrimSpace(profName) == "" {
		return
	}
	s.handoffMu.Lock()
	if s.desktopLaunchAt == nil {
		s.desktopLaunchAt = make(map[string]time.Time)
	}
	s.desktopLaunchAt[profName] = at.UTC()
	s.handoffMu.Unlock()
}

func (s *Server) cloudStatusWithHandoff(cfg *config.Config) any {
	st := s.cloudSync.Status(cfg)
	s.handoffMu.Lock()
	var ev *HandoffYieldEvent
	if s.lastYieldEvent != nil {
		cp := *s.lastYieldEvent
		ev = &cp
	}
	s.handoffMu.Unlock()
	return struct {
		cloudsync.CloudStatus
		LastYieldEvent *HandoffYieldEvent `json:"last_yield_event,omitempty"`
	}{
		CloudStatus:    st,
		LastYieldEvent: ev,
	}
}

// checkAndYieldHandoffLeases gracefully closes any local isolated Claude Desktop instance
// whose profile lease was actively claimed by another Mac AFTER this local instance started.
func (s *Server) checkAndYieldHandoffLeases(ctx context.Context, cfg *config.Config, remoteLeases map[string]cloudsync.ProfileLease, fetchRemote bool) int {
	if cfg == nil || s.cloudSync == nil || !cfg.CloudSync.ShouldAutoYieldOnRemoteClaim() {
		return 0
	}
	st := s.cloudSync.Status(cfg)
	if !st.Auth.LoggedIn || strings.TrimSpace(st.LastError) != "" {
		return 0
	}
	inspectFn := s.inspectDesktopFn
	if inspectFn == nil {
		inspectFn = host.InspectRunningDesktop
	}
	stopFn := s.stopPIDsFn
	if stopFn == nil {
		stopFn = launcher.TerminatePIDs
	}

	rep := inspectFn(cfg)
	list, err := profile.List(cfg)
	if err != nil || len(list) == 0 {
		return 0
	}
	localHostID := cloudsync.EnsureHostID()
	now := time.Now().UTC()
	yielded := 0

	for _, p := range list {
		pids := findRunningPIDsForProfile(rep, p)
		if len(pids) == 0 {
			continue
		}
		s.handoffMu.Lock()
		if s.desktopLaunchAt == nil {
			s.desktopLaunchAt = make(map[string]time.Time)
		}
		localSince, ok := s.desktopLaunchAt[p.Name]
		if !ok {
			localSince = now
			s.desktopLaunchAt[p.Name] = now
		}
		s.handoffMu.Unlock()

		var lease *cloudsync.ProfileLease
		if fetchRemote {
			lctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			fetched, ferr := s.cloudSync.FetchRemoteLease(lctx, cfg, p.Name)
			cancel()
			if ferr != nil {
				log.Printf("[cloud-handoff] fetch remote lease for %s failed: %v", p.Name, ferr)
				continue
			}
			lease = fetched
		} else if remoteLeases != nil {
			if l, exists := remoteLeases[p.Name]; exists {
				cp := l
				lease = &cp
			}
		}

		// Four safety guards against false yields & ping-pong loops:
		// 1) different host ID, 2) fresh lease (<=24h), 3) strictly newer than local launch (+15s grace), 4) live PIDs.
		if lease == nil || lease.HostID == "" || lease.HostID == localHostID {
			continue
		}
		if now.Sub(lease.UpdatedAt) > 24*time.Hour {
			continue
		}
		if !lease.UpdatedAt.After(localSince.Add(15 * time.Second)) {
			continue
		}

		stopped := stopFn(pids, 4*time.Second)
		if stopped <= 0 {
			continue
		}
		yielded += stopped
		ev := &HandoffYieldEvent{
			Profile:       p.Name,
			TakenByDevice: lease.DeviceName,
			TakenByHostID: lease.HostID,
			StoppedPIDs:   stopped,
			At:            now,
		}
		s.handoffMu.Lock()
		delete(s.desktopLaunchAt, p.Name)
		s.lastYieldEvent = ev
		s.handoffMu.Unlock()
		log.Printf("[cloud-handoff] yielded profile %s (stopped %d PIDs) to remote device %s (%s)", p.Name, stopped, lease.DeviceName, lease.HostID)
		s.notifyMacOS(
			"PeaceClaude 双机接力已自动让出",
			fmt.Sprintf("账号 %s 已由 %s 接管，本机同账号窗口已静默退出防并发", p.Name, lease.DeviceName),
		)
	}
	return yielded
}

func (s *Server) buildCloudEnvInput(cfg *config.Config) cloudsync.EnvInput {
	cliBin, _ := host.FindRealClaudeCLI(cfg)
	desktopExists := false
	if cfg != nil && strings.TrimSpace(cfg.Binaries.ClaudeDesktopApp) != "" {
		if _, err := os.Stat(cfg.Binaries.ClaudeDesktopApp); err == nil {
			desktopExists = true
		}
	}
	browserBin := launcher.DetectLoginBrowser(cfg)
	pacSt := host.InspectBrowserPAC(cfg)
	vmSt := host.InspectVMProxy(cfg)
	clashSt := host.InspectClash(cfg.Upstream.ClashSocket)
	cliVersions := map[string]string{}
	if s.cliTools != nil {
		for _, item := range s.cliTools.Summary(s.effectiveCLIToolsEnv(cfg)).Items {
			if strings.TrimSpace(item.CurrentVersion) != "" {
				cliVersions[string(item.ID)] = item.CurrentVersion
			}
		}
	}
	var profNames []string
	if list, err := profile.List(cfg); err == nil {
		for _, p := range list {
			profNames = append(profNames, p.Name)
		}
	}
	return cloudsync.EnvInput{
		HostID:          cloudsync.EnsureHostID(),
		DeviceName:      cloudsync.ResolveDeviceName(cfg),
		ActiveProfile:   cfg.ActiveProfile,
		Profiles:        profNames,
		Gate:            s.gate.Snapshot(),
		ExpectedIP:      cfg.Egress.ExpectedIP,
		UpstreamMode:    cfg.Upstream.Mode,
		PAC:             pacSt,
		VMProxy:         vmSt,
		Clash:           clashSt,
		HasClaudeCLI:    cliBin != "",
		HasDesktopApp:   desktopExists,
		HasLoginBrowser: browserBin != "",
		CLIVersions:     cliVersions,
	}
}

func (s *Server) applySyncedUpstream(payload *cloudsync.UpstreamVaultPayload) bool {
	if payload == nil || strings.TrimSpace(payload.Upstream.Address) == "" {
		return false
	}
	s.mu.Lock()
	next := *s.cfg
	next.Upstream = payload.Upstream
	if strings.TrimSpace(payload.ExpectedIP) != "" {
		next.Egress.ExpectedIP = strings.TrimSpace(payload.ExpectedIP)
	}
	if len(payload.AllowedCountry) > 0 {
		next.Egress.AllowedCountries = append([]string(nil), payload.AllowedCountry...)
	}
	err := s.saveConfig(&next)
	if err == nil {
		s.swapConfigLocked(next)
	}
	s.mu.Unlock()
	if err != nil {
		log.Printf("[cloud-sync] failed to persist pulled upstream config: %v", err)
		return false
	}
	if s.gateway != nil {
		s.gateway.OnNetworkChange("cloud_sync_upstream")
	}
	s.goBG(func(bgCtx context.Context) {
		pctx, cancel := context.WithTimeout(bgCtx, 12*time.Second)
		defer cancel()
		s.gate.Check(pctx, false)
	})
	return true
}

func (s *Server) cloudSyncLoop(ctx context.Context) {
	// Wait briefly after boot so initial egress probe settles before syncing.
	initTimer := time.NewTimer(6 * time.Second)
	select {
	case <-ctx.Done():
		initTimer.Stop()
		return
	case <-initTimer.C:
	}
	syncTick := time.NewTicker(time.Duration(s.configSnapshot().CloudSync.EffectiveIntervalSec()) * time.Second)
	leaseTick := time.NewTicker(60 * time.Second)
	defer syncTick.Stop()
	defer leaseTick.Stop()

	runFullSync := func() {
		cfg := s.configSnapshot()
		if s.cloudSync == nil || !s.cloudSync.Summary().LoggedIn {
			return
		}
		fctx, fcancel := context.WithTimeout(ctx, 15*time.Second)
		if ferr := s.cloudSync.EnsureFreshSession(fctx, &cfg); ferr != nil {
			log.Printf("[cloud-sync] session refresh warning: %v", ferr)
		}
		fcancel()
		if !cfg.CloudSync.ShouldAutoSync() {
			return
		}
		sctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		rep, err := s.cloudSync.SyncNow(sctx, &cfg, s.buildCloudEnvInput(&cfg), cloudsync.SyncOptions{Direction: "both"})
		cancel()
		if err != nil {
			log.Printf("[cloud-sync] background sync warning: %v", err)
			return
		}
		if rep != nil && rep.UpstreamConfig != nil {
			s.applySyncedUpstream(rep.UpstreamConfig)
		}
		s.checkAndYieldHandoffLeases(ctx, &cfg, s.cloudSync.RemoteLeasesMap(), false)
	}

	runFullSync()
	for {
		select {
		case <-ctx.Done():
			return
		case <-syncTick.C:
			runFullSync()
		case <-leaseTick.C:
			cfg := s.configSnapshot()
			if s.cloudSync != nil && cfg.CloudSync.ShouldAutoYieldOnRemoteClaim() && s.cloudSync.Summary().LoggedIn {
				s.checkAndYieldHandoffLeases(ctx, &cfg, nil, true)
			}
		}
	}
}

func (s *Server) handleCloudStatus(w http.ResponseWriter, _ *http.Request) {
	cfg := s.configSnapshot()
	if s.cloudSync == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "cloud sync manager unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, s.cloudStatusWithHandoff(&cfg))
}

func isAllowedGitHubDeviceURL(raw string) bool {
	return strings.HasPrefix(strings.TrimSpace(raw), "https://github.com/")
}

func openSystemBrowserURL(raw string) bool {
	if !isAllowedGitHubDeviceURL(raw) {
		return false
	}
	if runtime.GOOS == "darwin" {
		if strings.EqualFold(host.DetectSystemDefaultBrowser(), host.PeaceClaudeBundleID) {
			fb := host.ResolveFallbackBrowser(config.Default(), host.DiscoverInstalledBrowsers(), host.PeaceClaudeBundleID)
			return host.OpenInFallbackBrowser(fb, raw) == nil
		}
		return exec.Command("open", raw).Start() == nil
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", raw)
	default:
		cmd = exec.Command("xdg-open", raw)
	}
	return cmd.Start() == nil
}

func copyToSystemClipboard(text string) bool {
	if runtime.GOOS != "darwin" || strings.TrimSpace(text) == "" {
		return false
	}
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run() == nil
}

func (s *Server) handleCloudDeviceStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ClientID    string `json:"client_id"`
		RepoName    string `json:"repo_name"`
		DeviceName  string `json:"device_name"`
		OpenBrowser *bool  `json:"open_browser"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.applyCloudDeviceName(body.DeviceName)
	if rn := strings.TrimSpace(body.RepoName); rn != "" {
		s.mu.Lock()
		next := *s.cfg
		next.CloudSync.RepoName = rn
		if s.saveConfig(&next) == nil {
			s.swapConfigLocked(next)
		}
		s.mu.Unlock()
	}
	cfg := s.configSnapshot()
	cid := strings.TrimSpace(body.ClientID)
	if cid != "" && cid != cfg.CloudSync.GitHubClientID {
		s.mu.Lock()
		next := *s.cfg
		next.CloudSync.GitHubClientID = cid
		if s.saveConfig(&next) == nil {
			s.swapConfigLocked(next)
		}
		cfg = *s.cfg
		s.mu.Unlock()
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	pf, err := s.cloudSync.StartDeviceFlow(ctx, &cfg, cid)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	shouldOpen := true
	if body.OpenBrowser != nil {
		shouldOpen = *body.OpenBrowser
	}
	copied := false
	opened := false
	if !s.customHome && shouldOpen {
		copied = copyToSystemClipboard(pf.UserCode)
		if isAllowedGitHubDeviceURL(pf.VerificationURI) {
			go openSystemBrowserURL(pf.VerificationURI)
			opened = true
		}
	}
	writeJSON(w, http.StatusOK, struct {
		*cloudsync.PendingDeviceFlow
		CodeCopied    bool `json:"code_copied"`
		BrowserOpened bool `json:"browser_opened"`
	}{
		PendingDeviceFlow: pf,
		CodeCopied:        copied,
		BrowserOpened:     opened,
	})
}

func (s *Server) handleCloudOpenDeviceURL(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	target := "https://github.com/login/device"
	if st := s.cloudSync.Status(&cfg); st.PendingFlow != nil && isAllowedGitHubDeviceURL(st.PendingFlow.VerificationURI) {
		target = st.PendingFlow.VerificationURI
	}
	opened := false
	if !s.customHome {
		opened = openSystemBrowserURL(target)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "url": target, "opened": opened})
}

func (s *Server) handleCloudDevicePoll(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	authorized, state, err := s.cloudSync.PollDeviceFlow(ctx, &cfg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"authorized": false, "state": state, "error": err.Error()})
		return
	}
	if authorized {
		s.markCloudEnabled()
	}
	cfg = s.configSnapshot()
	st := s.cloudSync.Status(&cfg)
	retryAfterSec := 0
	intervalSec := 0
	if st.PendingFlow != nil {
		intervalSec = st.PendingFlow.IntervalSec
		if !st.PendingFlow.NextPollAt.IsZero() {
			rem := time.Until(st.PendingFlow.NextPollAt).Seconds()
			if rem > 0 {
				retryAfterSec = int(math.Ceil(rem))
			} else {
				retryAfterSec = 1
			}
		} else if intervalSec > 0 {
			retryAfterSec = intervalSec + 1
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authorized":      authorized,
		"state":           state,
		"retry_after_sec": retryAfterSec,
		"interval_sec":    intervalSec,
		"status":          st,
	})
}

func (s *Server) handleCloudDeviceCancel(w http.ResponseWriter, _ *http.Request) {
	s.cloudSync.CancelDeviceFlow()
	cfg := s.configSnapshot()
	writeJSON(w, http.StatusOK, s.cloudSync.Status(&cfg))
}

func (s *Server) handleCloudLoginGHCLI(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Account    string `json:"account"`
		RepoOwner  string `json:"repo_owner"`
		RepoName   string `json:"repo_name"`
		DeviceName string `json:"device_name"`
	}
	_ = decodeJSON(r, &body)
	s.applyCloudDeviceName(body.DeviceName)
	cfg := s.configSnapshot()
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if err := s.cloudSync.LoginWithGHCLIAccount(ctx, &cfg, body.Account, body.RepoOwner, body.RepoName); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.markCloudEnabled()
	cfg = s.configSnapshot()
	writeJSON(w, http.StatusOK, s.cloudSync.Status(&cfg))
}

func (s *Server) handleCloudLoginPAT(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token      string `json:"token"`
		RepoOwner  string `json:"repo_owner"`
		RepoName   string `json:"repo_name"`
		DeviceName string `json:"device_name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.applyCloudDeviceName(body.DeviceName)
	cfg := s.configSnapshot()
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if err := s.cloudSync.LoginWithPAT(ctx, &cfg, body.Token, body.RepoOwner, body.RepoName); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.markCloudEnabled()
	cfg = s.configSnapshot()
	writeJSON(w, http.StatusOK, s.cloudSync.Status(&cfg))
}

func (s *Server) applyCloudDeviceName(name string) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := *s.cfg
	next.CloudSync.DeviceName = clean
	if s.saveConfig(&next) == nil {
		s.swapConfigLocked(next)
	}
}

func (s *Server) markCloudEnabled() {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := *s.cfg
	next.CloudSync.Enabled = true
	if st := s.cloudSync.Status(&next); st.Auth.LoggedIn {
		next.CloudSync.RepoOwner = st.Auth.RepoOwner
		next.CloudSync.RepoName = st.Auth.RepoName
		next.CloudSync.Branch = st.Auth.Branch
	}
	if s.saveConfig(&next) == nil {
		s.swapConfigLocked(next)
	}
}

func (s *Server) handleCloudLogout(w http.ResponseWriter, _ *http.Request) {
	if err := s.cloudSync.Logout(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.mu.Lock()
	next := *s.cfg
	next.CloudSync.Enabled = false
	next.CloudSync.RepoOwner = ""
	if s.saveConfig(&next) == nil {
		s.swapConfigLocked(next)
	}
	cfg := *s.cfg
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.cloudSync.Status(&cfg))
}

func (s *Server) handleCloudRepoSetup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RepoOwner  string `json:"repo_owner"`
		RepoName   string `json:"repo_name"`
		Branch     string `json:"branch"`
		DeviceName string `json:"device_name"`
		AutoSync   *bool  `json:"auto_sync"`
		Upstream   *bool  `json:"sync_upstream_vault"`
		CLICreds   *bool  `json:"sync_cli_creds_vault"`
		Rules      *bool  `json:"sync_shared_rules"`
		UseProxy   *bool  `json:"use_proxy_for_github"`
		AutoHandoff *bool `json:"auto_handoff"`
		AutoYield  *bool  `json:"auto_yield_on_remote_claim"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.mu.Lock()
	next := *s.cfg
	if strings.TrimSpace(body.DeviceName) != "" {
		next.CloudSync.DeviceName = strings.TrimSpace(body.DeviceName)
	}
	if body.AutoSync != nil {
		next.CloudSync.AutoSync = body.AutoSync
	}
	if body.Upstream != nil {
		next.CloudSync.SyncUpstreamVault = body.Upstream
	}
	if body.CLICreds != nil {
		next.CloudSync.SyncCLICredsVault = body.CLICreds
	}
	if body.Rules != nil {
		next.CloudSync.SyncSharedRules = body.Rules
	}
	if body.UseProxy != nil {
		next.CloudSync.UseProxyForGitHub = body.UseProxy
	}
	if body.AutoHandoff != nil {
		next.CloudSync.AutoHandoff = body.AutoHandoff
	}
	if body.AutoYield != nil {
		next.CloudSync.AutoYieldOnRemoteClaim = body.AutoYield
	}
	if s.saveConfig(&next) == nil {
		s.swapConfigLocked(next)
	}
	cfg := *s.cfg
	s.mu.Unlock()

	if strings.TrimSpace(body.RepoName) != "" || strings.TrimSpace(body.RepoOwner) != "" || strings.TrimSpace(body.Branch) != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		if _, err := s.cloudSync.SetupRepo(ctx, &cfg, body.RepoOwner, body.RepoName, body.Branch); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		s.markCloudEnabled()
		cfg = s.configSnapshot()
	}
	writeJSON(w, http.StatusOK, s.cloudStatusWithHandoff(&cfg))
}

func (s *Server) handleCloudVaultUnlock(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Passphrase string `json:"passphrase"`
		PersistKey bool   `json:"persist_key"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cfg := s.configSnapshot()
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if err := s.cloudSync.UnlockVault(ctx, &cfg, body.Passphrase, body.PersistKey); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.cloudSync.Status(&cfg))
}

func (s *Server) handleCloudVaultLock(w http.ResponseWriter, _ *http.Request) {
	s.cloudSync.LockVault()
	cfg := s.configSnapshot()
	writeJSON(w, http.StatusOK, s.cloudSync.Status(&cfg))
}

func (s *Server) handleCloudSync(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Direction     string `json:"direction"` // "both" | "push" | "pull"
		ClaimActive   bool   `json:"claim_active"`
		ForceApplyIDs bool   `json:"force_apply_ids"`
	}
	_ = decodeJSON(r, &body)
	cfg := s.configSnapshot()
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	rep, err := s.cloudSync.SyncNow(ctx, &cfg, s.buildCloudEnvInput(&cfg), cloudsync.SyncOptions{
		Direction:     body.Direction,
		ClaimActive:   body.ClaimActive,
		ForceApplyIDs: body.ForceApplyIDs,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	upstreamApplied := false
	if rep != nil && rep.UpstreamConfig != nil {
		upstreamApplied = s.applySyncedUpstream(rep.UpstreamConfig)
	}
	cfg = s.configSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"report":           rep,
		"upstream_applied": upstreamApplied,
		"status":           s.cloudStatusWithHandoff(&cfg),
	})
}

func (s *Server) handleCloudLeaseClaim(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Profile string `json:"profile"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cfg := s.configSnapshot()
	profName := strings.TrimSpace(body.Profile)
	if profName == "" {
		profName = cfg.ActiveProfile
	}
	gateSnap := s.gate.Snapshot()
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	lease, err := s.cloudSync.ClaimLease(ctx, &cfg, profName, gateSnap.LastGood.EgressIP)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"lease":  lease,
		"status": s.cloudSync.Status(&cfg),
	})
}

func (s *Server) handleCloudDeviceRemove(w http.ResponseWriter, r *http.Request) {
	var body struct {
		HostID string `json:"host_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cfg := s.configSnapshot()
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := s.cloudSync.RemoveRemoteDevice(ctx, &cfg, body.HostID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.cloudSync.Status(&cfg))
}
