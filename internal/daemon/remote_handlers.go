package daemon

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/audit"
	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/profile"
	"peaceclaude/internal/remote"
	"peaceclaude/internal/ui"
	"peaceclaude/internal/version"
)

type StorageSummary struct {
	BaseDir              string `json:"base_dir"`
	ConfigPath           string `json:"config_path"`
	ProfilesDir          string `json:"profiles_dir"`
	ProductProfilesDir   string `json:"product_profiles_dir"`
	LogsDir              string `json:"logs_dir"`
	StateDir             string `json:"state_dir"`
	SharedRulesDir       string `json:"shared_rules_dir"`
	BackupsDir           string `json:"backups_dir"`
	BackendType          string `json:"backend_type"`
	RetentionDays        int    `json:"retention_days"`
	ProfilesBytes        int64  `json:"profiles_bytes"`
	ProductProfilesBytes int64  `json:"product_profiles_bytes"`
	LogsBytes            int64  `json:"logs_bytes"`
	LeaksBytes           int64  `json:"leaks_bytes"`
	CapturesBytes        int64  `json:"captures_bytes"`
}

func currentHostUsername() string {
	if u, err := user.Current(); err == nil && strings.TrimSpace(u.Username) != "" {
		return strings.TrimSpace(u.Username)
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Base(h)
	}
	return "local"
}

func dirSizeBytes(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, ierr := d.Info(); ierr == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func fileSizeBytes(p string) int64 {
	if fi, err := os.Stat(p); err == nil {
		return fi.Size()
	}
	return 0
}

var (
	storageCacheMu   sync.Mutex
	storageCacheAt   time.Time
	storageCacheBase string
	storageCacheVal  StorageSummary
)

func (s *Server) collectStorageSummary() StorageSummary {
	base := s.effectiveBaseDir()
	cfgPath := s.effectiveConfigPath()
	storageCacheMu.Lock()
	if storageCacheBase == base && time.Since(storageCacheAt) < 30*time.Second {
		cached := storageCacheVal
		storageCacheMu.Unlock()
		return cached
	}
	storageCacheMu.Unlock()

	profilesDir := filepath.Join(base, "profiles")
	productProfilesDir := filepath.Join(base, "product-profiles")
	logsDir := filepath.Join(base, "logs")
	stateDir := filepath.Join(base, "state")
	sharedRulesDir := filepath.Join(base, "shared-rules")
	backupsDir := filepath.Join(base, "backups")
	leaksPath := filepath.Join(logsDir, "leaks.jsonl")
	capturesPath := filepath.Join(logsDir, "capture.jsonl")

	sum := StorageSummary{
		BaseDir:              base,
		ConfigPath:           cfgPath,
		ProfilesDir:          profilesDir,
		ProductProfilesDir:   productProfilesDir,
		LogsDir:              logsDir,
		StateDir:             stateDir,
		SharedRulesDir:       sharedRulesDir,
		BackupsDir:           backupsDir,
		BackendType:          "本地文件目录 + JSON (0700/0600，非 SQLite)",
		RetentionDays:        audit.DefaultRetentionDays,
		ProfilesBytes:        dirSizeBytes(profilesDir),
		ProductProfilesBytes: dirSizeBytes(productProfilesDir),
		LogsBytes:            dirSizeBytes(logsDir),
		LeaksBytes:           fileSizeBytes(leaksPath),
		CapturesBytes:        fileSizeBytes(capturesPath),
	}

	storageCacheMu.Lock()
	storageCacheBase = base
	storageCacheAt = time.Now()
	storageCacheVal = sum
	storageCacheMu.Unlock()
	return sum
}

func (s *Server) handleWorkbenchLock(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Locked bool `json:"locked"`
	}
	if err := decodeJSON(r, &body); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errUnsupportedMediaType) {
			status = http.StatusUnsupportedMediaType
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	s.uiLocked.Store(body.Locked)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"ui_locked": body.Locked,
	})
}

func (s *Server) handleAppearanceGet(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	app := s.cfg.Appearance
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, app)
}

func (s *Server) handleAppearanceUpdate(w http.ResponseWriter, r *http.Request) {
	var nextApp config.AppearanceConfig
	if err := decodeJSON(r, &nextApp); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.mu.Lock()
	next := *s.cfg
	next.Appearance = nextApp
	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"appearance": next.Appearance,
	})
}

func sameListenPort(boundAddr string, wantPort int) bool {
	if boundAddr == "" || wantPort <= 0 {
		return false
	}
	_, portStr, err := net.SplitHostPort(boundAddr)
	if err != nil {
		return false
	}
	p, err := strconv.Atoi(portStr)
	return err == nil && p == wantPort
}

func (s *Server) syncMobileListener(cfg *config.Config) error {
	wantOn := cfg != nil && cfg.Remote.Enabled && cfg.Remote.RelayMode == "lan"
	wantPort := 18900
	if cfg != nil && cfg.Remote.MobilePort > 0 {
		wantPort = cfg.Remote.MobilePort
	}
	wantAddr := fmt.Sprintf("0.0.0.0:%d", wantPort)

	s.mobileMu.Lock()
	defer s.mobileMu.Unlock()

	if !wantOn {
		s.closeMobileLocked(context.Background())
		return nil
	}
	if s.mobileSrv != nil && (s.mobileBindSpec == wantAddr || sameListenPort(s.mobileListenAddr, wantPort)) {
		return nil
	}
	s.closeMobileLocked(context.Background())

	ln, err := net.Listen("tcp", wantAddr)
	if err != nil {
		return fmt.Errorf("listen mobile remote port %s: %w", wantAddr, err)
	}
	srv := &http.Server{
		Handler:           s.mobileHandler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	s.mobileLn = ln
	s.mobileSrv = srv
	s.mobileListenAddr = ln.Addr().String()
	s.mobileBindSpec = wantAddr
	s.goBG(func(context.Context) {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			// Expected on teardown
		}
	})
	return nil
}

func (s *Server) stopMobileListener(ctx context.Context) {
	s.mobileMu.Lock()
	defer s.mobileMu.Unlock()
	s.closeMobileLocked(ctx)
}

func (s *Server) closeMobileLocked(ctx context.Context) {
	if s.mobileSrv != nil {
		shCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		if err := s.mobileSrv.Shutdown(shCtx); err != nil {
			_ = s.mobileSrv.Close()
		}
		cancel()
		s.mobileSrv = nil
	}
	if s.mobileLn != nil {
		_ = s.mobileLn.Close()
		s.mobileLn = nil
	}
	s.mobileListenAddr = ""
	s.mobileBindSpec = ""
}

func (s *Server) mobileBindAddr() string {
	s.mobileMu.Lock()
	defer s.mobileMu.Unlock()
	return s.mobileListenAddr
}

func (s *Server) handleRemoteStatus(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.remoteMgr.Status(&cfg, s.mobileBindAddr()))
}

func (s *Server) handleRemotePairCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Host string `json:"host"`
	}
	_ = decodeJSON(r, &body)

	s.mu.Lock()
	cfg := *s.cfg
	if cfg.Remote.RelayMode == "" {
		cfg.Remote.RelayMode = "lan"
	}
	if cfg.Remote.RelayMode == "lan" && !cfg.Remote.Enabled {
		cfg.Remote.Enabled = true
		if err := s.saveConfig(&cfg); err == nil {
			s.swapConfigLocked(cfg)
		}
	}
	s.mu.Unlock()

	if cfg.Remote.RelayMode == "lan" {
		if err := s.syncMobileListener(&cfg); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	ticket, err := s.remoteMgr.CreatePairTicket(r.Context(), &cfg, body.Host)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"ticket": ticket,
		"status": s.remoteMgr.Status(&cfg, s.mobileBindAddr()),
	})
}

func (s *Server) handleRemoteRevoke(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	_ = decodeJSON(r, &body)

	var revoked int
	if strings.TrimSpace(body.ID) != "" {
		if s.remoteMgr.RevokeDevice(strings.TrimSpace(body.ID)) {
			revoked = 1
		}
	} else {
		revoked = s.remoteMgr.RevokeAll()
		s.mu.Lock()
		next := *s.cfg
		next.Remote.Enabled = false
		if s.saveConfig(&next) == nil {
			s.swapConfigLocked(next)
		}
		s.mu.Unlock()
		_ = s.syncMobileListener(&next)
	}
	cfg := s.configSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"revoked": revoked,
		"status":  s.remoteMgr.Status(&cfg, s.mobileBindAddr()),
	})
}

func (s *Server) handleRemoteRelayUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled         *bool  `json:"enabled"`
		RelayMode       string `json:"relay_mode"`
		CustomRelayURL  string `json:"custom_relay_url"`
		RelayAdminToken string `json:"relay_admin_token"`
		MobilePort      int    `json:"mobile_port"`
		TestOnly        bool   `json:"test_only"`
	}
	if err := decodeJSON(r, &body); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errUnsupportedMediaType) {
			status = http.StatusUnsupportedMediaType
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	if body.TestOnly {
		h := s.remoteMgr.CheckRelayHealth(r.Context(), body.CustomRelayURL)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     h.OK,
			"health": h,
		})
		return
	}

	s.mu.Lock()
	next := *s.cfg
	if body.Enabled != nil {
		next.Remote.Enabled = *body.Enabled
	}
	if body.RelayMode != "" {
		next.Remote.RelayMode = body.RelayMode
	}
	if next.Remote.RelayMode == "custom" {
		norm, err := remote.ValidateRelayURL(body.CustomRelayURL)
		if err != nil {
			s.mu.Unlock()
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		next.Remote.CustomRelayURL = norm
	} else if body.CustomRelayURL != "" {
		if norm, err := remote.ValidateRelayURL(body.CustomRelayURL); err == nil {
			next.Remote.CustomRelayURL = norm
		}
	}
	if body.RelayAdminToken != "" {
		next.Remote.RelayAdminToken = body.RelayAdminToken
	}
	if body.MobilePort > 0 {
		next.Remote.MobilePort = body.MobilePort
	}
	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	s.mu.Unlock()

	if err := s.syncMobileListener(&next); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	var health *remote.RelayHealth
	if next.Remote.RelayMode == "custom" && next.Remote.CustomRelayURL != "" {
		h := s.remoteMgr.CheckRelayHealth(r.Context(), next.Remote.CustomRelayURL)
		health = &h
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"health": health,
		"status": s.remoteMgr.Status(&next, s.mobileBindAddr()),
	})
}

func (s *Server) mobileHandler() http.Handler {
	mux := http.NewServeMux()
	servePage := func(w http.ResponseWriter, _ *http.Request) {
		raw, err := ui.MobileHTML()
		if err != nil {
			http.Error(w, "mobile UI missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(raw)
	}
	mux.HandleFunc("/", servePage)
	mux.HandleFunc("/mobile", servePage)
	mux.HandleFunc("/mobile/api/redeem", s.handleMobileRedeem)
	mux.HandleFunc("/mobile/api/state", s.withMobileAuth(s.handleMobileState))
	mux.HandleFunc("/mobile/api/action", s.withMobileAuth(s.handleMobileAction))
	mux.HandleFunc("/mobile/api/egress-profile", s.withMobileAuth(s.handleMobileEgressProfile))
	mux.HandleFunc("/mobile/api/pac", s.withMobileAuth(s.handleMobilePAC))
	mux.HandleFunc("/mobile/api/events", s.withMobileAuth(s.handleMobileEvents))
	s.registerMobileChatRoutes(mux)
	return mux
}

func (s *Server) handleMobileRedeem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var body struct {
		Code       string `json:"code"`
		DeviceName string `json:"device_name"`
		OS         string `json:"os"`
	}
	if err := decodeJSON(r, &body); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errUnsupportedMediaType) {
			status = http.StatusUnsupportedMediaType
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	tok, dev, err := s.remoteMgr.RedeemPair(body.Code, body.DeviceName, body.OS)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"token":  tok,
		"device": dev,
	})
}

type mobileDeviceContextKey struct{}

func mobileDeviceFromContext(r *http.Request) (config.PairedDevice, bool) {
	if r == nil {
		return config.PairedDevice{}, false
	}
	dev, ok := r.Context().Value(mobileDeviceContextKey{}).(config.PairedDevice)
	return dev, ok
}

func mobileDeviceName(r *http.Request) string {
	if dev, ok := mobileDeviceFromContext(r); ok && strings.TrimSpace(dev.Name) != "" {
		return strings.TrimSpace(dev.Name)
	}
	return "PeaceClaude iOS"
}

func (s *Server) withMobileAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		tok := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") || tok == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对或凭证无效，请在电脑端重新扫码"})
			return
		}
		dev, ok := s.remoteMgr.AuthenticateBearer(tok)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "设备会话已失效或已被电脑端撤回"})
			return
		}
		ctx := context.WithValue(r.Context(), mobileDeviceContextKey{}, dev)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) handleMobileState(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()

	list, _ := profile.List(&cfg)
	rep := host.InspectRunningDesktop(&cfg)
	refresh := r.URL.Query().Get("refresh") == "1"

	usageBudget := 4 * time.Second
	if refresh {
		usageBudget = 10 * time.Second
	}
	usageCtx, usageCancel := context.WithTimeout(r.Context(), usageBudget)
	defer usageCancel()

	fences := s.remoteMgr.ProfileFences()
	accounts := make([]map[string]any, len(list))
	var wg sync.WaitGroup
	for i := range list {
		idx := i
		p := list[idx]
		wg.Add(1)
		go func() {
			defer wg.Done()
			pids := findRunningPIDsForProfile(rep, p)
			runningPID := ""
			if len(pids) > 0 {
				runningPID = pids[0]
			}
			usage := s.getProfileUsage(usageCtx, &cfg, &p, refresh)
			activated := p.HasCLICreds || p.HasDesktopAuth || p.Account.Source == "claude_json"
			emailHash := remote.EmailHash(p.Account.Email)
			leaseState := "standby"
			fencedReason := ""
			if f, fenced := fences[p.Name]; fenced {
				leaseState = "fenced"
				fencedReason = f.Reason
			} else if p.Active || runningPID != "" {
				leaseState = "active"
			}
			maxUtil := 0.0
			if usage.FiveHour != nil && usage.FiveHour.Utilization > maxUtil {
				maxUtil = usage.FiveHour.Utilization
			}
			if usage.Weekly != nil && usage.Weekly.Utilization > maxUtil {
				maxUtil = usage.Weekly.Utilization
			}
			if maxUtil >= 85 && activated {
				label := strings.TrimSpace(p.DisplayName)
				if label == "" {
					label = p.Name
				}
				s.remoteMgr.RecordSecurityAlertWithKey(
					"warning",
					"quota_high",
					fmt.Sprintf("账号 %s 配额已达 %.0f%%", label, maxUtil),
					"接近限额阈值，建议通过手机端 PeaceClaude 切换备用账号或检查高消耗任务。",
					p.Name,
					"quota_high|"+p.Name,
				)
			}
			accounts[idx] = map[string]any{
				"name":                p.Name,
				"display_name":        p.DisplayName,
				"active":              p.Active,
				"activated":           activated,
				"running_desktop_pid": runningPID,
				"plan_label":          p.Account.PlanLabel,
				"email":               p.Account.Email,
				"email_hash":          emailHash,
				"lease_state":         leaseState,
				"fenced_reason":       fencedReason,
				"account_age_text":    p.Account.AccountAgeText,
				"usage":               usage,
			}
		}()
	}

	gateSnap := s.gate.Snapshot()
	var docRep host.DoctorReport
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.mobileDocMu.Lock()
		cachedValid := !refresh &&
			!s.mobileDocAt.IsZero() &&
			time.Since(s.mobileDocAt) < 10*time.Second &&
			s.mobileDocOpen == gateSnap.Open &&
			s.mobileDocProf == cfg.ActiveProfile
		cached := s.mobileDocReport
		s.mobileDocMu.Unlock()
		if cachedValid {
			docRep = cached
			return
		}
		docCtx, docCancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer docCancel()
		rep := host.RunDoctor(docCtx, &cfg, true, gateSnap)
		docRep = rep
		s.mobileDocMu.Lock()
		s.mobileDocReport = rep
		s.mobileDocAt = time.Now()
		s.mobileDocOpen = gateSnap.Open
		s.mobileDocProf = cfg.ActiveProfile
		s.mobileDocMu.Unlock()
	}()

	var pacStatus host.BrowserPACStatus
	wg.Add(1)
	go func() {
		defer wg.Done()
		pacStatus = host.InspectBrowserPAC(&cfg)
	}()

	wg.Wait()
	hostName, _ := os.Hostname()

	alerts := s.remoteMgr.SecurityAlerts(false)
	if alerts == nil {
		alerts = []remote.SecurityAlert{}
	}
	pendingApprovals := s.remoteMgr.PendingApprovals()
	if pendingApprovals == nil {
		pendingApprovals = []remote.ApprovalRequest{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version":                 version.Version,
		"platform":                runtime.GOOS,
		"host_id":                 s.remoteMgr.HostID(),
		"host_name":               hostName,
		"gate":                    gateSnap,
		"stats":                   s.audit.Stats(),
		"active_profile":          cfg.ActiveProfile,
		"ui_locked":               s.uiLocked.Load(),
		"require_mobile_approval": cfg.Remote.RequireMobileApproval,
		"upstream_route":          s.gateway.UpstreamRouteStatus(),
		"mobile_egress_summary":   s.buildMobileEgressSummary(&cfg),
		"browser_pac":             pacStatus,
		"doctor_summary": map[string]any{
			"score":           docRep.Score,
			"grade":           docRep.Grade,
			"critical_passed": docRep.CriticalPassed,
			"critical_total":  docRep.CriticalTotal,
		},
		"accounts":          accounts,
		"alerts":            alerts,
		"pending_approvals": pendingApprovals,
	})
}

func (s *Server) handleMobileAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var body struct {
		Action            string `json:"action"` // set_active | launch_desktop | stop_desktop | check_gate | lock_gate | unlock_gate | lock_ui | toggle_pac | fence_profile | release_fence | approve_request | deny_request | ack_alert | set_mobile_approval
		Profile           string `json:"profile"`
		Locked            *bool  `json:"locked"`
		Enabled           *bool  `json:"enabled"`
		Reason            string `json:"reason"`
		ApprovalID        string `json:"approval_id"`
		AlertID           string `json:"alert_id"`
		BiometricVerified bool   `json:"biometric_verified"`
		ReleaseFence      bool   `json:"release_fence"`
	}
	if err := decodeJSON(r, &body); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errUnsupportedMediaType) {
			status = http.StatusUnsupportedMediaType
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	name := strings.TrimSpace(body.Profile)
	if name == "" {
		name = cfg.ActiveProfile
	}

	switch body.Action {
	case "set_active":
		if fence, fenced := s.remoteMgr.IsProfileFenced(name); fenced {
			if body.ReleaseFence {
				s.remoteMgr.ReleaseProfileFence(name)
			} else {
				writeJSON(w, http.StatusLocked, map[string]any{
					"error":  fmt.Sprintf("账号 %s 当前处于多机隔离状态：%s", name, fence.Reason),
					"fenced": true,
					"fence":  fence,
				})
				return
			}
		}
		s.mu.Lock()
		next := *s.cfg
		if _, err := profile.Ensure(&next, name, ""); err != nil {
			s.mu.Unlock()
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		next.ActiveProfile = name
		err := s.saveConfig(&next)
		if err == nil {
			s.swapConfigLocked(next)
		}
		s.mu.Unlock()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "active": name, "sync_results": s.syncWorkbenchesAfterSwitch()})
	case "launch_desktop":
		if fence, fenced := s.remoteMgr.IsProfileFenced(name); fenced {
			if body.ReleaseFence {
				s.remoteMgr.ReleaseProfileFence(name)
			} else {
				writeJSON(w, http.StatusPreconditionFailed, map[string]any{
					"error":  fmt.Sprintf("账号 %s 当前处于多机隔离状态：%s", name, fence.Reason),
					"fenced": true,
					"fence":  fence,
				})
				return
			}
		}
		spec, pid, stopped, err := launcher.LaunchDesktopWithOptions(r.Context(), &cfg, s.selfBin, name, launcher.DesktopLaunchOptions{
			ExclusiveSwitch: cfg.Identity.SingleActiveDesktop,
		})
		if err != nil {
			writeJSON(w, http.StatusPreconditionFailed, map[string]string{"error": err.Error()})
			return
		}
		profile.TouchLastUsed(spec.Profile)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pid": pid, "profile": spec.Profile, "stopped_others": stopped})
	case "stop_desktop":
		p, err := profile.Load(&cfg, name)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		rep := host.InspectRunningDesktop(&cfg)
		pids := findRunningPIDsForProfile(rep, *p)
		stopped := 0
		if len(pids) > 0 {
			stopped = launcher.TerminatePIDs(pids, 4*time.Second)
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "stopped": stopped})
	case "check_gate":
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		res := s.gate.Check(ctx, false)
		cancel()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res, "gate": s.gate.Snapshot()})
	case "lock_gate":
		reason := strings.TrimSpace(body.Reason)
		if reason == "" {
			reason = "Locked from mobile PeaceClaude remote"
		}
		s.gate.SetManualLock(true, reason)
		closed := s.gateway.CloseProtectedConns()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":           true,
			"closed_conns": closed,
			"gate":         s.gate.Snapshot(),
		})
	case "unlock_gate":
		s.gate.SetManualLock(false, "")
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		res := s.gate.Check(ctx, false)
		cancel()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"result": res,
			"gate":   s.gate.Snapshot(),
		})
	case "lock_ui":
		want := !s.uiLocked.Load()
		if body.Locked != nil {
			want = *body.Locked
		}
		s.uiLocked.Store(want)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":        true,
			"ui_locked": want,
		})
	case "toggle_pac":
		curPAC := host.InspectBrowserPAC(&cfg)
		want := !curPAC.MatchesPeace
		if body.Enabled != nil {
			want = *body.Enabled
		}
		s.mu.Lock()
		next := *s.cfg
		next.Listen.AutoEnableBrowserPAC = &want
		next.Listen.BrowserPACPaused = !want
		if err := s.saveConfig(&next); err != nil {
			s.mu.Unlock()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		s.swapConfigLocked(next)
		s.mu.Unlock()

		var pacSt host.BrowserPACStatus
		if !s.customHome && os.Getenv("PEACECLAUDE_NO_SYS_PAC") == "" {
			var pacErr error
			pacSt, _, pacErr = host.SetSystemBrowserPAC(&next, want, false)
			if pacErr != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": pacErr.Error()})
				return
			}
		} else {
			pacSt = host.InspectBrowserPAC(&next)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":          true,
			"enabled":     want,
			"browser_pac": pacSt,
		})
	case "fence_profile":
		target := strings.TrimSpace(body.Profile)
		if target == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "profile required"})
			return
		}
		resp := s.fenceLocalProfile(&cfg, target, body.Reason, mobileDeviceName(r))
		writeJSON(w, http.StatusOK, resp)
	case "release_fence":
		target := strings.TrimSpace(body.Profile)
		if target == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "profile required"})
			return
		}
		released := s.remoteMgr.ReleaseProfileFence(target)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"profile":  target,
			"released": released,
			"fences":   s.remoteMgr.ProfileFences(),
		})
	case "approve_request":
		if strings.TrimSpace(body.ApprovalID) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "approval_id required"})
			return
		}
		if !body.BiometricVerified {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "需要完成 iOS FaceID / 生物识别认证后方可批准敏感操作"})
			return
		}
		approved, err := s.remoteMgr.ApproveRequest(body.ApprovalID, mobileDeviceName(r), true)
		if err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		execRes, execErr := s.executeApprovalAction(r.Context(), approved)
		if execErr != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": execErr.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"approval": approved,
			"executed": execRes,
		})
	case "deny_request":
		if strings.TrimSpace(body.ApprovalID) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "approval_id required"})
			return
		}
		denied, err := s.remoteMgr.DenyRequest(body.ApprovalID, mobileDeviceName(r))
		if err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"approval": denied,
		})
	case "ack_alert":
		if strings.TrimSpace(body.AlertID) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "alert_id required"})
			return
		}
		acked := s.remoteMgr.AckSecurityAlert(body.AlertID)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"acked":  acked,
			"alerts": s.remoteMgr.SecurityAlerts(false),
		})
	case "set_mobile_approval":
		if body.Enabled == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "enabled boolean required"})
			return
		}
		s.mu.Lock()
		next := *s.cfg
		next.Remote.RequireMobileApproval = *body.Enabled
		if err := s.saveConfig(&next); err != nil {
			s.mu.Unlock()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		s.swapConfigLocked(next)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":                      true,
			"require_mobile_approval": next.Remote.RequireMobileApproval,
		})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unsupported mobile action"})
	}
}
