package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/cloudsync"
	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/policy"
	"peaceclaude/internal/profile"
	"peaceclaude/internal/proxy"
	"peaceclaude/internal/remote"
	"peaceclaude/internal/ui"
	"peaceclaude/internal/version"
)

func (s *Server) controlHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/service/autostart", s.withCSRF(s.handleServiceAutostart))
	mux.HandleFunc("/api/service/restart", s.withCSRF(s.handleServiceRestart))
	mux.HandleFunc("/api/check", s.withCSRF(s.handleCheck))
	mux.HandleFunc("/api/lock", s.withCSRF(s.handleLock))
	mux.HandleFunc("/api/leaks", s.handleLeaks)
	mux.HandleFunc("/api/leaks/clear", s.withCSRF(s.handleLeaksClear))
	mux.HandleFunc("/api/capture", s.handleCapture)
	mux.HandleFunc("/api/capture/toggle", s.withCSRF(s.handleCaptureToggle))
	mux.HandleFunc("/api/capture/clear", s.withCSRF(s.handleCaptureClear))
	mux.HandleFunc("/api/profiles", s.handleProfiles)
	mux.HandleFunc("/api/profiles/create", s.withCSRF(s.handleProfileCreate))
	mux.HandleFunc("/api/profiles/use", s.withCSRF(s.handleProfileUse))
	mux.HandleFunc("/api/profiles/clean", s.withCSRF(s.handleProfileClean))
	mux.HandleFunc("/api/products/overview", s.handleProductsOverview)
	mux.HandleFunc("/api/products/profiles/create", s.withCSRF(s.handleProductProfileCreate))
	mux.HandleFunc("/api/products/profiles/use", s.withCSRF(s.handleProductProfileUse))
	mux.HandleFunc("/api/products/profiles/delete", s.withCSRF(s.handleProductProfileDelete))
	mux.HandleFunc("/api/products/profiles/open", s.withCSRF(s.handleProductProfileOpen))
	mux.HandleFunc("/api/accounts", s.handleAccounts)
	mux.HandleFunc("/api/accounts/detail", s.handleAccountDetail)
	mux.HandleFunc("/api/accounts/update", s.withCSRF(s.handleAccountUpdate))
	mux.HandleFunc("/api/accounts/delete", s.withCSRF(s.handleAccountDelete))
	mux.HandleFunc("/api/accounts/stop-desktop", s.withCSRF(s.handleAccountStopDesktop))
	mux.HandleFunc("/api/rules/toggle", s.withCSRF(s.handleRulesToggle))
	mux.HandleFunc("/api/doctor", s.handleDoctor)
	mux.HandleFunc("/api/doctor/fix", s.withCSRF(s.handleDoctorFix))
	mux.HandleFunc("/api/diagnose", s.handleDiagnose)
	mux.HandleFunc("/api/pause-and-recheck", s.withCSRF(s.handlePauseAndRecheck))
	mux.HandleFunc("/api/inspect/desktop", s.handleInspectDesktop)
	mux.HandleFunc("/api/desktop/takeover", s.withCSRF(s.handleDesktopTakeover))
	mux.HandleFunc("/api/launch/desktop", s.withCSRF(s.handleLaunchDesktop))
	mux.HandleFunc("/api/launch/browser", s.withCSRF(s.handleLaunchBrowser))
	mux.HandleFunc("/api/browser-pac", s.withCSRF(s.handleBrowserPAC))
	mux.HandleFunc("/api/router/status", s.handleRouterStatus)
	mux.HandleFunc("/api/router/config", s.withCSRF(s.handleRouterConfig))
	mux.HandleFunc("/api/router/test", s.withCSRF(s.handleRouterTest))
	mux.HandleFunc("/api/router/dispatch", s.withCSRF(s.handleRouterDispatch))
	mux.HandleFunc("/api/router/default-browser", s.withCSRF(s.handleRouterDefaultBrowser))
	mux.HandleFunc("/api/auth/desktop-relogin/start", s.withCSRF(s.handleDesktopReloginStart))
	mux.HandleFunc("/api/auth/desktop-relogin/cancel", s.withCSRF(s.handleDesktopReloginCancel))
	mux.HandleFunc("/api/auth/open-clipboard-oauth", s.withCSRF(s.handleOpenClipboardOAuth))
	mux.HandleFunc("/api/privacy/exposure", s.handlePrivacyExposure)
	mux.HandleFunc("/api/privacy/claude-code", s.withCSRF(s.handlePrivacyClaudeCodeUpdate))
	mux.HandleFunc("/api/privacy/claude-code/sync-host", s.withCSRF(s.handlePrivacySyncHost))
	mux.HandleFunc("/api/onboarding/state", s.handleOnboardingState)
	mux.HandleFunc("/api/onboarding/parse-uri", s.withCSRF(s.handleOnboardingParseURI))
	mux.HandleFunc("/api/onboarding/test-upstream", s.withCSRF(s.handleOnboardingTestUpstream))
	mux.HandleFunc("/api/native-browsers", s.handleNativeBrowsers)
	mux.HandleFunc("/api/native-browsers/protect", s.withCSRF(s.handleNativeBrowsersProtect))
	mux.HandleFunc("/api/native-browsers/guide", s.withCSRF(s.handleNativeBrowserGuide))
	mux.HandleFunc("/api/config/update", s.withCSRF(s.handleConfigUpdate))
	mux.HandleFunc("/api/workbench/lock", s.withCSRF(s.handleWorkbenchLock))
	mux.HandleFunc("/api/appearance", s.handleAppearanceGet)
	mux.HandleFunc("/api/appearance/update", s.withCSRF(s.handleAppearanceUpdate))
	mux.HandleFunc("/api/remote", s.handleRemoteStatus)
	mux.HandleFunc("/api/remote/approvals", s.handleRemoteApprovals)
	mux.HandleFunc("/api/remote/security-policy", s.withCSRF(s.handleRemoteSecurityPolicy))
	mux.HandleFunc("/api/remote/fences/release", s.withCSRF(s.handleRemoteFenceRelease))
	mux.HandleFunc("/api/remote/pair", s.withCSRF(s.handleRemotePairCreate))
	mux.HandleFunc("/api/remote/revoke", s.withCSRF(s.handleRemoteRevoke))
	mux.HandleFunc("/api/remote/relay", s.withCSRF(s.handleRemoteRelayUpdate))
	mux.HandleFunc("/api/shutdown", s.withCSRF(s.handleShutdown))
	mux.HandleFunc("/peaceclaude.pac", s.handlePAC)
	mux.HandleFunc("/peacegate.pac", s.handlePAC)
	mux.HandleFunc("/api/providers", s.handleProvidersGet)
	mux.HandleFunc("/api/providers/update", s.withCSRF(s.handleProvidersUpdate))
	mux.HandleFunc("/api/integrations", s.handleIntegrationsGet)
	mux.HandleFunc("/api/integrations/apply", s.withCSRF(s.handleIntegrationsApply))
	mux.HandleFunc("/api/integrations/rollback", s.withCSRF(s.handleIntegrationsRollback))
	mux.HandleFunc("/api/integrations/sync-profile", s.withCSRF(s.handleIntegrationsSyncProfile))
	mux.HandleFunc("/api/integrations/settings", s.withCSRF(s.handleIntegrationsSettings))
	mux.HandleFunc("/api/cli-tools", s.handleCLIToolsGet)
	mux.HandleFunc("/api/cli-tools/check", s.withCSRF(s.handleCLIToolsCheck))
	mux.HandleFunc("/api/cli-tools/upgrade", s.withCSRF(s.handleCLIToolsUpgrade))
	mux.HandleFunc("/api/self-update", s.handleSelfUpdateGet)
	mux.HandleFunc("/api/self-update/check", s.withCSRF(s.handleSelfUpdateCheck))
	mux.HandleFunc("/api/self-update/apply", s.withCSRF(s.handleSelfUpdateApply))
	mux.HandleFunc("/api/self-update/dismiss", s.withCSRF(s.handleSelfUpdateDismiss))
	mux.HandleFunc("/api/self-update/open-updates-dir", s.withCSRF(s.handleSelfUpdateOpenUpdatesDir))
	mux.HandleFunc("/api/onestop/catalog", s.handleOneStopCatalog)
	mux.HandleFunc("/api/onestop/status", s.handleOneStopStatus)
	mux.HandleFunc("/api/onestop/start", s.withCSRF(s.handleOneStopStart))
	mux.HandleFunc("/api/onestop/cancel", s.withCSRF(s.handleOneStopCancel))
	mux.HandleFunc("/api/onestop/retry", s.withCSRF(s.handleOneStopRetry))
	mux.HandleFunc("/api/onestop/launch", s.withCSRF(s.handleOneStopLaunch))
	mux.HandleFunc("/api/cloud/status", s.handleCloudStatus)
	mux.HandleFunc("/api/cloud/auth/device/start", s.withCSRF(s.handleCloudDeviceStart))
	mux.HandleFunc("/api/cloud/auth/device/poll", s.withCSRF(s.handleCloudDevicePoll))
	mux.HandleFunc("/api/cloud/auth/device/cancel", s.withCSRF(s.handleCloudDeviceCancel))
	mux.HandleFunc("/api/cloud/open-device-url", s.withCSRF(s.handleCloudOpenDeviceURL))
	mux.HandleFunc("/api/cloud/auth/gh-cli", s.withCSRF(s.handleCloudLoginGHCLI))
	mux.HandleFunc("/api/cloud/auth/pat", s.withCSRF(s.handleCloudLoginPAT))
	mux.HandleFunc("/api/cloud/auth/logout", s.withCSRF(s.handleCloudLogout))
	mux.HandleFunc("/api/cloud/repo/setup", s.withCSRF(s.handleCloudRepoSetup))
	mux.HandleFunc("/api/cloud/vault/unlock", s.withCSRF(s.handleCloudVaultUnlock))
	mux.HandleFunc("/api/cloud/vault/lock", s.withCSRF(s.handleCloudVaultLock))
	mux.HandleFunc("/api/cloud/sync", s.withCSRF(s.handleCloudSync))
	mux.HandleFunc("/api/cloud/lease/claim", s.withCSRF(s.handleCloudLeaseClaim))
	mux.HandleFunc("/api/cloud/device/remove", s.withCSRF(s.handleCloudDeviceRemove))
	mux.HandleFunc("/mobile", func(w http.ResponseWriter, r *http.Request) {
		raw, err := ui.MobileHTML()
		if err != nil {
			http.Error(w, "mobile UI not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(raw)
	})
	mux.HandleFunc("/mobile/api/redeem", s.withCSRF(s.handleMobileRedeem))
	mux.HandleFunc("/mobile/api/state", s.withMobileAuth(s.handleMobileState))
	mux.HandleFunc("/mobile/api/action", s.withMobileAuth(s.handleMobileAction))
	mux.HandleFunc("/mobile/api/egress-profile", s.withMobileAuth(s.handleMobileEgressProfile))
	mux.HandleFunc("/mobile/api/pac", s.withMobileAuth(s.handleMobilePAC))
	mux.HandleFunc("/mobile/api/events", s.withMobileAuth(s.handleMobileEvents))
	s.registerMobileChatRoutes(mux)
	mux.Handle("/", ui.Handler())
	return mux
}

func isLoopbackHostname(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func isValidHostPort(port string) bool {
	if port == "" {
		return false
	}
	for i := 0; i < len(port); i++ {
		if port[i] < '0' || port[i] > '9' {
			return false
		}
	}
	p, err := strconv.Atoi(port)
	return err == nil && p >= 1 && p <= 65535
}

func isLoopbackHostHeader(hostHeader string) bool {
	raw := strings.TrimSpace(hostHeader)
	if raw == "" {
		return false
	}
	if strings.Contains(raw, ":") {
		if h, port, err := net.SplitHostPort(raw); err == nil {
			return isValidHostPort(port) && isLoopbackHostname(h)
		}
		if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
			return isLoopbackHostname(raw[1 : len(raw)-1])
		}
		return isLoopbackHostname(raw)
	}
	return isLoopbackHostname(raw)
}

func isLoopbackOriginURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.User != nil {
		return false
	}
	if !strings.EqualFold(u.Scheme, "http") {
		return false
	}
	return isLoopbackHostname(u.Hostname())
}

func hasJSONContentType(r *http.Request) bool {
	ct := strings.TrimSpace(r.Header.Get("Content-Type"))
	if ct == "" {
		return false
	}
	mt, _, err := mime.ParseMediaType(ct)
	if err != nil {
		return false
	}
	return strings.EqualFold(mt, "application/json")
}

func requestHasNonEmptyBody(r *http.Request) (bool, error) {
	if r.Body == nil || r.Body == http.NoBody {
		return false, nil
	}
	if r.ContentLength > 0 {
		return true, nil
	}
	if r.ContentLength == 0 {
		return false, nil
	}
	var buf [1]byte
	for {
		n, err := r.Body.Read(buf[:])
		if n > 0 {
			r.Body = struct {
				io.Reader
				io.Closer
			}{
				Reader: io.MultiReader(bytes.NewReader(buf[:n]), r.Body),
				Closer: r.Body,
			}
			return true, nil
		}
		if err == io.EOF {
			_ = r.Body.Close()
			r.Body = http.NoBody
			return false, nil
		}
		if err != nil {
			return false, err
		}
	}
}

func (s *Server) withCSRF(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
			return
		}
		// Ensure Host is strictly loopback (prevents DNS rebinding attacks).
		if !isLoopbackHostHeader(r.Host) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "non-loopback Host rejected"})
			return
		}
		// If browser sends Origin, it MUST strictly match an http:// loopback origin.
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			if !isLoopbackOriginURL(origin) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin mutation rejected"})
				return
			}
		}
		// Defensive Referer check when present.
		if referer := strings.TrimSpace(r.Header.Get("Referer")); referer != "" {
			if !isLoopbackOriginURL(referer) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin referer rejected"})
				return
			}
		}
		// Block cross-site CORS simple requests (e.g. text/plain, application/x-www-form-urlencoded).
		if ct := strings.TrimSpace(r.Header.Get("Content-Type")); ct != "" {
			if !hasJSONContentType(r) {
				writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"})
				return
			}
		} else {
			nonEmpty, err := requestHasNonEmptyBody(r)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if nonEmpty {
				writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"})
				return
			}
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

var errUnsupportedMediaType = errors.New("Content-Type must be application/json")

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	const maxJSONBodyBytes = 256 * 1024
	body, err := io.ReadAll(io.LimitReader(r.Body, maxJSONBodyBytes+1))
	if err != nil {
		return err
	}
	if len(body) > maxJSONBodyBytes {
		return errors.New("JSON body too large")
	}
	if len(body) > 0 && !hasJSONContentType(r) {
		return errUnsupportedMediaType
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return errors.New("JSON body cannot be null")
	}
	return json.Unmarshal(trimmed, dst)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"pid":        os.Getpid(),
		"version":    version.Version,
		"started_at": s.startedAt,
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()

	profs, _ := profile.List(&cfg)
	activeDisplayName := ""
	activeAvatarID := ""
	for _, p := range profs {
		if p.Name == cfg.ActiveProfile || p.Active {
			activeDisplayName = p.DisplayName
			activeAvatarID = p.AvatarID
			break
		}
	}
	directHits := s.currentDirectHits()
	remoteSt := s.remoteMgr.Status(&cfg, s.mobileBindAddr())
	if remoteSt.ActivePair != nil {
		// Redact pairing secret & QR payload from passive polling /api/status;
		// full ticket is returned exclusively by /api/remote and POST /api/remote/pair.
		ap := *remoteSt.ActivePair
		ap.Code = ""
		ap.URL = ""
		ap.SVG = ""
		remoteSt.ActivePair = &ap
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"version":             version.Version,
		"pid":                 os.Getpid(),
		"uptime_sec":          int64(time.Since(s.startedAt).Seconds()),
		"host_user":           currentHostUsername(),
		"ui_locked":           s.uiLocked.Load(),
		"config":              cfg.Redacted(),
		"gate":                s.gate.Snapshot(),
		"stats":               s.audit.Stats(),
		"clash":               host.InspectClash(cfg.Upstream.ClashSocket),
		"vm_proxy":            host.InspectVMProxy(&cfg),
		"active_profile":      cfg.ActiveProfile,
		"active_display_name": activeDisplayName,
		"active_avatar_id":    activeAvatarID,
		"profiles_count":      len(profs),
		"rules":               profile.GetRulesStatus(&cfg),
		"direct_leaks_count":  len(directHits),
		"browser_pac":         host.InspectBrowserPAC(&cfg),
		"temp_auth_guard":     s.tempAuthGuardSnapshot(),
		"browser_router":      s.browserRouterSummary(),
		"service":             launcher.InspectLaunchAgentStatus(&cfg, true, os.Getpid()),
		"upstream_route":      s.gateway.UpstreamRouteStatus(),
		"storage":             s.collectStorageSummary(),
		"remote":              remoteSt,
		"cli_updates":         s.cliTools.Summary(s.effectiveCLIToolsEnv(&cfg)),
		"self_update":         s.selfUpdate.Summary(s.effectiveSelfUpdateEnv(&cfg)),
		"cloud_sync":          s.cloudSync.Summary(),
		"auto_heal":           s.autoHealSnapshot(&cfg),
		"doctor_summary":      s.doctorSummarySnapshot(),
		"privacy_summary":     s.privacySummary(&cfg),
		"onboarding":          s.onboardingState(r.Context(), &cfg, false),
	})
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	res := s.gate.Check(ctx, false)
	writeJSON(w, http.StatusOK, map[string]any{
		"result": res,
		"gate":   s.gate.Snapshot(),
	})
}

func (s *Server) handleLock(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Locked bool   `json:"locked"`
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cfg := s.configSnapshot()
	if !body.Locked && cfg.Remote.RequireMobileApproval && s.remoteMgr != nil && s.remoteMgr.HasPairedDevices() {
		req := s.remoteMgr.CreateApprovalRequest(
			"unlock_gate",
			"桌面端请求解除出口熔断锁定",
			"已开启手机二次确认策略，请打开手机端 PeaceClaude 通过 FaceID 确认放行出站网关",
			"local_console",
			map[string]any{"locked": false, "reason": body.Reason},
			remote.DefaultApprovalTTL,
		)
		writeJSON(w, http.StatusAccepted, map[string]any{
			"ok":                false,
			"approval_required": true,
			"approval":          req,
			"message":           "已发送至手机端 PeaceClaude，请使用 FaceID 批准解除熔断",
		})
		return
	}
	s.gate.SetManualLock(body.Locked, body.Reason)
	closed := 0
	if body.Locked {
		closed = s.gateway.CloseProtectedConns()
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		s.gate.Check(ctx, false)
		cancel()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"closed_conns": closed,
		"gate":         s.gate.Snapshot(),
	})
}

func (s *Server) handleLeaks(w http.ResponseWriter, r *http.Request) {
	if id := strings.TrimSpace(r.URL.Query().Get("id")); id != "" {
		ev, ok := s.audit.GetLeak(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "leak event not found"})
			return
		}
		writeJSON(w, http.StatusOK, ev)
		return
	}
	since := 24 * time.Hour
	if sv := r.URL.Query().Get("since"); sv != "" {
		if d, err := time.ParseDuration(sv); err == nil {
			since = d
		}
	}
	limit := 200
	if lv := r.URL.Query().Get("limit"); lv != "" {
		if n, err := strconv.Atoi(lv); err == nil && n > 0 {
			limit = n
		}
	}
	product := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("product")))
	if !policy.IsValidAuditProduct(product) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid product filter: " + product})
		return
	}
	if product == "" {
		product = "all"
	}
	s.scanDirectSockets()
	events, counts := s.audit.ListLeaksFiltered(since, limit, product)
	writeJSON(w, http.StatusOK, map[string]any{
		"events":              events,
		"product":             product,
		"product_counts":      counts,
		"host_direct_sockets": s.currentDirectHits(),
	})
}

func (s *Server) handleLeaksClear(w http.ResponseWriter, _ *http.Request) {
	s.audit.ClearLeaks()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCapture(w http.ResponseWriter, r *http.Request) {
	limit := 200
	if lv := r.URL.Query().Get("limit"); lv != "" {
		if n, err := strconv.Atoi(lv); err == nil && n > 0 {
			limit = n
		}
	}
	if id := r.URL.Query().Get("id"); id != "" {
		rec, ok := s.audit.GetCapture(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "capture record not found"})
			return
		}
		writeJSON(w, http.StatusOK, rec)
		return
	}
	product := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("product")))
	if !policy.IsValidAuditProduct(product) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid product filter: " + product})
		return
	}
	if product == "" {
		product = "all"
	}
	records, counts := s.audit.ListCapturesFiltered(limit, product)
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":        s.audit.CaptureEnabled(),
		"product":        product,
		"product_counts": counts,
		"records":        records,
	})
}

func (s *Server) handleCaptureToggle(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.audit.SetCaptureEnabled(body.Enabled)
	s.mu.Lock()
	next := *s.cfg
	next.Capture.Enabled = body.Enabled
	_ = s.saveConfig(&next)
	s.swapConfigLocked(next)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": body.Enabled})
}

func (s *Server) handleCaptureClear(w http.ResponseWriter, _ *http.Request) {
	s.audit.ClearCaptures()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleProfiles(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	list, err := profile.List(&cfg)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"active":   cfg.ActiveProfile,
		"profiles": list,
	})
}

func (s *Server) handleProfileCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name               string `json:"name"`
		Note               string `json:"note"`
		DisplayName        string `json:"display_name"`
		ManualPlan         string `json:"manual_plan"`
		ManualRegisteredAt string `json:"manual_registered_at"`
		UseNow             bool   `json:"use_now"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.mu.Lock()
	cfg := *s.cfg
	s.mu.Unlock()
	name := strings.TrimSpace(body.Name)
	p, err := profile.Ensure(&cfg, name, strings.TrimSpace(body.Note))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if body.DisplayName != "" || body.ManualPlan != "" || body.ManualRegisteredAt != "" {
		patch := profile.MetaPatch{}
		if body.DisplayName != "" {
			patch.DisplayName = &body.DisplayName
		}
		if body.ManualPlan != "" {
			patch.ManualPlan = &body.ManualPlan
		}
		if body.ManualRegisteredAt != "" {
			patch.ManualRegisteredAt = &body.ManualRegisteredAt
		}
		updated, err2 := profile.UpdateMeta(&cfg, name, patch)
		if err2 != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err2.Error()})
			return
		}
		p = updated
	}
	var syncResults []integrations.ApplyResult
	if body.UseNow {
		s.mu.Lock()
		next := *s.cfg
		next.ActiveProfile = name
		if s.saveConfig(&next) == nil {
			s.swapConfigLocked(next)
		}
		s.mu.Unlock()
		syncResults = s.syncWorkbenchesAfterSwitch()
		p.Active = true
	}
	writeJSON(w, http.StatusOK, struct {
		*profile.Profile
		SyncResults []integrations.ApplyResult `json:"sync_results,omitempty"`
	}{
		Profile:     p,
		SyncResults: syncResults,
	})
}

type AccountSecurity struct {
	Score   int      `json:"score"`
	Grade   string   `json:"grade"` // safe | caution | unsafe
	Label   string   `json:"label"` // 安全 | 需注意 | 存在风险
	Summary string   `json:"summary"`
	Issues  []string `json:"issues,omitempty"`
}

type accountView struct {
	profile.Profile
	Usage             profile.UsageSnapshot `json:"usage"`
	RunningDesktopPID string                `json:"running_desktop_pid,omitempty"`
	CLICommand        string                  `json:"cli_command"`
	Security          AccountSecurity         `json:"security"`
	RemoteLease       *cloudsync.ProfileLease `json:"remote_lease,omitempty"`
}

func computeAccountSecurity(cfg *config.Config, prof profile.Profile, runningPID string, gate egress.GateSnapshot, rep host.DesktopInspectReport, pac host.BrowserPACStatus, vm host.VMProxyStatus, directLeaks int) AccountSecurity {
	score := 100
	var issues []string
	deduct := func(pts int, msg string) {
		score -= pts
		issues = append(issues, msg)
	}
	if !gate.Open {
		deduct(30, "静态出口门禁未放行")
	}
	if !cfg.Egress.FailClosed {
		deduct(20, "未开启 Fail-Closed 熔断")
	}
	if strings.TrimSpace(prof.Fingerprint.DeviceUUID) == "" {
		deduct(15, "缺少独立隔离设备指纹")
	}
	if runningPID == "" && rep.ExposedCount > 0 {
		deduct(15, fmt.Sprintf("检测到 %d 个未隔离原生 Desktop 进程", rep.ExposedCount))
	}
	if directLeaks > 0 {
		deduct(15, fmt.Sprintf("检测到 %d 个宿主机直连 Anthropic Socket", directLeaks))
	}
	if !pac.MatchesPeace {
		deduct(8, "系统浏览器 PAC 未开启")
	}
	if !vm.PeacePFAnchorExists && !vm.LegacyPFAnchorExists {
		deduct(12, "未安装内核 pf 防直连护盾")
	} else if !vm.PeacePFAnchorExists && vm.LegacyPFAnchorExists {
		deduct(8, "仅存在旧版 pf，建议授权安装 PeaceClaude pf 规则")
	}
	if !cfg.Shield.TelemetryShield {
		deduct(5, "未开启遥测屏蔽盾")
	}
	if !cfg.Identity.StripHostAnthropicEnv {
		deduct(5, "未剥离宿主机 Anthropic 环境变量")
	}
	if prof.AuthHealth.DesktopStaleLatch {
		deduct(10, "Desktop 内置 Claude Code 会话过旧（需在 Desktop 内重登）")
	}
	if score < 0 {
		score = 0
	}
	grade := "safe"
	label := "安全"
	if score < 70 {
		grade = "unsafe"
		label = "存在风险"
	} else if score < 90 {
		grade = "caution"
		label = "需注意"
	}
	summary := "隔离、静态出口与防护策略全部就绪"
	if len(issues) > 0 {
		summary = strings.Join(issues, "；")
	}
	return AccountSecurity{
		Score:   score,
		Grade:   grade,
		Label:   label,
		Summary: summary,
		Issues:  issues,
	}
}

func findRunningPIDsForProfile(rep host.DesktopInspectReport, prof profile.Profile) []string {
	var pids []string
	for _, proc := range rep.Processes {
		cmd := proc.RawCommand
		if cmd == "" {
			cmd = proc.Command
		}
		if strings.Contains(cmd, "--user-data-dir="+prof.DesktopDir) {
			pids = append(pids, proc.PID)
		}
	}
	return pids
}

func pickRecommendedProfile(items []accountView) (name string, reason string) {
	if len(items) == 0 {
		return "", ""
	}
	bestIdx := -1
	bestScore := 1e9
	for i, it := range items {
		if it.Usage.FiveHour == nil && it.Usage.Weekly == nil {
			continue
		}
		fh := 0.0
		if it.Usage.FiveHour != nil {
			fh = it.Usage.FiveHour.Utilization
		}
		wk := 0.0
		if it.Usage.Weekly != nil {
			wk = it.Usage.Weekly.Utilization
		}
		score := wk*0.6 + fh*0.4
		if score < bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	if bestIdx >= 0 {
		it := items[bestIdx]
		return it.Name, "当前剩余额度最充裕，建议优先使用"
	}
	return items[0].Name, "当前使用隔离档案"
}

func (s *Server) buildAccountView(cfg *config.Config, p profile.Profile, rep host.DesktopInspectReport, gateSnap egress.GateSnapshot, pacSt host.BrowserPACStatus, vmSt host.VMProxyStatus, directLeaks int, usage profile.UsageSnapshot) accountView {
	pids := findRunningPIDsForProfile(rep, p)
	runningPID := ""
	if len(pids) > 0 {
		runningPID = pids[0]
	}
	cliCmd := "peaceclaude cli --profile " + p.Name
	if p.Name == cfg.ActiveProfile {
		cliCmd = "peaceclaude cli"
	}
	var lease *cloudsync.ProfileLease
	if s.cloudSync != nil {
		if leases := s.cloudSync.RemoteLeasesMap(); leases != nil {
			if l, ok := leases[p.Name]; ok {
				cp := l
				lease = &cp
			}
		}
	}
	return accountView{
		Profile:           p,
		Usage:             usage,
		RunningDesktopPID: runningPID,
		CLICommand:        cliCmd,
		Security:          computeAccountSecurity(cfg, p, runningPID, gateSnap, rep, pacSt, vmSt, directLeaks),
		RemoteLease:       lease,
	}
}

func (s *Server) handleAccounts(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()

	list, err := profile.List(&cfg)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	refresh := r.URL.Query().Get("refresh") == "1"
	withUsage := r.URL.Query().Get("with_usage") != "0"

	rep := host.InspectRunningDesktop(&cfg)
	gateSnap := s.gate.Snapshot()
	pacSt := host.InspectBrowserPAC(&cfg)
	vmSt := host.InspectVMProxy(&cfg)
	directLeaks := len(s.currentDirectHits())
	views := make([]accountView, len(list))

	var wg sync.WaitGroup
	for i, p := range list {
		views[i] = s.buildAccountView(&cfg, p, rep, gateSnap, pacSt, vmSt, directLeaks, profile.UsageSnapshot{Profile: p.Name, Status: "no_token", Source: "none"})
		if withUsage {
			wg.Add(1)
			go func(idx int, prof profile.Profile) {
				defer wg.Done()
				ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
				defer cancel()
				views[idx].Usage = s.getProfileUsage(ctx, &cfg, &prof, refresh)
			}(i, p)
		}
	}
	wg.Wait()

	recName, recReason := pickRecommendedProfile(views)
	writeJSON(w, http.StatusOK, map[string]any{
		"active":                cfg.ActiveProfile,
		"single_active_desktop": cfg.Identity.SingleActiveDesktop,
		"accounts":              views,
		"recommended_profile":   recName,
		"recommended_reason":    recReason,
	})
}

func (s *Server) handleAccountDetail(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		name = cfg.ActiveProfile
	}
	p, err := profile.Load(&cfg, name)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	refresh := r.URL.Query().Get("refresh") == "1"
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	usage := s.getProfileUsage(ctx, &cfg, p, refresh)

	rep := host.InspectRunningDesktop(&cfg)
	view := s.buildAccountView(&cfg, *p, rep, s.gate.Snapshot(), host.InspectBrowserPAC(&cfg), host.InspectVMProxy(&cfg), len(s.currentDirectHits()), usage)
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleAccountUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name               string  `json:"name"`
		DisplayName        *string `json:"display_name"`
		AvatarID           *string `json:"avatar_id"`
		Note               *string `json:"note"`
		ManualPlan         *string `json:"manual_plan"`
		ManualRegisteredAt *string `json:"manual_registered_at"`
		Timezone           *string `json:"timezone"`
		Language           *string `json:"language"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	name := strings.TrimSpace(body.Name)
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	var lockedPtr *bool
	if body.ManualPlan != nil || body.ManualRegisteredAt != nil {
		locked := (body.ManualPlan != nil && strings.TrimSpace(*body.ManualPlan) != "") ||
			(body.ManualRegisteredAt != nil && strings.TrimSpace(*body.ManualRegisteredAt) != "")
		lockedPtr = &locked
	}
	updated, err := profile.UpdateMeta(&cfg, name, profile.MetaPatch{
		DisplayName:        body.DisplayName,
		AvatarID:           body.AvatarID,
		Note:               body.Note,
		ManualPlan:         body.ManualPlan,
		ManualRegisteredAt: body.ManualRegisteredAt,
		ManualLocked:       lockedPtr,
		Timezone:           body.Timezone,
		Language:           body.Language,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	usage := s.getProfileUsage(ctx, &cfg, updated, false)
	rep := host.InspectRunningDesktop(&cfg)
	view := s.buildAccountView(&cfg, *updated, rep, s.gate.Snapshot(), host.InspectBrowserPAC(&cfg), host.InspectVMProxy(&cfg), len(s.currentDirectHits()), usage)
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleAccountDelete(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errUnsupportedMediaType) {
			status = http.StatusUnsupportedMediaType
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	name := strings.TrimSpace(body.Name)
	if err := profile.ValidateName(name); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	cfgPre := s.configSnapshot()
	if p, loadErr := profile.Load(&cfgPre, name); loadErr == nil {
		rep := host.InspectRunningDesktop(&cfgPre)
		if pids := findRunningPIDsForProfile(rep, *p); len(pids) > 0 {
			launcher.TerminatePIDs(pids, 3*time.Second)
		}
	}

	s.mu.Lock()
	next := *s.cfg
	all, err := profile.List(&next)
	if err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var remaining []profile.Profile
	found := false
	for _, item := range all {
		if item.Name == name {
			found = true
			continue
		}
		remaining = append(remaining, item)
	}
	if !found {
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("profile %q does not exist", name)})
		return
	}
	if len(remaining) == 0 {
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "cannot delete the last remaining profile; create another profile first or use peacegate clean"})
		return
	}
	slices.SortFunc(remaining, func(a, b profile.Profile) int {
		return strings.Compare(a.Name, b.Name)
	})

	wasActive := next.ActiveProfile == name
	prevActive := next.ActiveProfile
	if wasActive {
		fallback := remaining[0].Name
		for _, item := range remaining {
			if item.Name == "default" {
				fallback = "default"
				break
			}
		}
		next.ActiveProfile = fallback
		if err := s.saveConfig(&next); err != nil {
			s.mu.Unlock()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		s.swapConfigLocked(next)
	}

	// next.ActiveProfile != name here, so profile.Delete will not call global config.Save.
	var delErr error
	if s.effectiveBaseDir() == config.BaseDir() {
		delErr = profile.Delete(&next, name)
	} else {
		delErr = os.RemoveAll(filepath.Join(s.effectiveBaseDir(), "profiles", name))
	}
	if delErr != nil {
		if wasActive {
			next.ActiveProfile = prevActive
			_ = s.saveConfig(&next)
			s.swapConfigLocked(next)
		}
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": delErr.Error()})
		return
	}
	activeAfter := next.ActiveProfile
	cfgAfter := next
	s.mu.Unlock()

	s.usageMu.Lock()
	delete(s.usageCache, name)
	s.usageMu.Unlock()

	needsSync := wasActive
	if !needsSync {
		for _, st := range integrations.Status(&cfgAfter, s.integrationEnv()) {
			if st.BoundProfile == name {
				needsSync = true
				break
			}
		}
	}
	var syncResults []integrations.ApplyResult
	if needsSync {
		syncResults = s.syncWorkbenchesAfterSwitch()
	}

	resp := map[string]any{"ok": true, "deleted": name, "active": activeAfter}
	if needsSync {
		resp["sync_results"] = syncResults
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleAccountStopDesktop(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = cfg.ActiveProfile
	}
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
}

func (s *Server) handleProfileUse(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	name := strings.TrimSpace(body.Name)
	if s.remoteMgr != nil {
		if fence, fenced := s.remoteMgr.IsProfileFenced(name); fenced {
			writeJSON(w, http.StatusLocked, map[string]any{
				"error":  fmt.Sprintf("账号 %s 已被手机中控台远程隔离（防多机 Split-IP）：%s", name, fence.Reason),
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
	if s.cloudSync != nil && next.CloudSync.ShouldAutoHandoff() && s.cloudSync.Summary().LoggedIn {
		s.goBG(func(bgCtx context.Context) {
			cfgCopy := s.configSnapshot()
			cctx, cancel := context.WithTimeout(bgCtx, 25*time.Second)
			defer cancel()
			_, _ = s.cloudSync.ClaimLease(cctx, &cfgCopy, name, s.gate.Snapshot().LastGood.EgressIP)
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"active": name, "sync_results": s.syncWorkbenchesAfterSwitch()})
}

func (s *Server) handleProfileClean(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name   string `json:"name"`
		DryRun bool   `json:"dry_run"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = cfg.ActiveProfile
	}
	rep, err := profile.CleanProfile(&cfg, name, body.DryRun)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleRulesToggle(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.mu.Lock()
	next := *s.cfg
	st, err := profile.SyncAllRules(&next, body.Enabled)
	if err == nil {
		s.swapConfigLocked(next)
	}
	s.mu.Unlock()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleDoctor(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	rep := host.RunDoctor(ctx, &cfg, true, s.gate.Snapshot())
	s.recordDoctorSummary(rep)
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleDoctorFix(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CheckID string `json:"check_id"`
		Action  string `json:"action"`
		FixAll  bool   `json:"fix_all"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 55*time.Second)
	defer cancel()

	cfg := s.configSnapshot()
	var actions []string
	var errorsList []string
	didHardening := false
	didRecheck := false
	didTakeover := false
	didPF := false
	openWizard := false

	applyAction := func(act string) {
		switch act {
		case "open_setup_wizard", "open_cloud_sync", "open_network_upstream":
			openWizard = true
			return
		case "enable_bypass_vpn":
			s.mu.Lock()
			next := *s.cfg
			bvTrue := true
			next.Upstream.BypassVPN = &bvTrue
			if err := s.saveConfig(&next); err != nil {
				errorsList = append(errorsList, "开启物理网卡直出失败: "+err.Error())
				s.mu.Unlock()
				return
			}
			s.swapConfigLocked(next)
			s.mu.Unlock()
			s.gate.SetManualLock(false, "")
			res := s.gate.Check(ctx, false)
			if res.OK {
				actions = append(actions, fmt.Sprintf("已开启物理网卡绕过企业 VPN 并恢复放行：%s (%s · %dms)", res.EgressIP, res.Country, res.LatencyMs))
			} else {
				actions = append(actions, "已开启物理网卡绕过企业 VPN，但出口探测仍未通过（建议打开接入向导排查）")
				openWizard = true
			}
			return
		case "unlock_gate":
			cfgNow := s.configSnapshot()
			if cfgNow.Remote.RequireMobileApproval && s.remoteMgr != nil && s.remoteMgr.HasPairedDevices() {
				errorsList = append(errorsList, "已开启手机 FaceID 二次审批，请点击顶部「已熔断 · 点击恢复」发起审批")
				return
			}
			s.gate.SetManualLock(false, "")
			res := s.gate.Check(ctx, false)
			if res.OK {
				actions = append(actions, fmt.Sprintf("已解除熔断并复检放行：%s (%s · %dms)", res.EgressIP, res.Country, res.LatencyMs))
			} else {
				errorsList = append(errorsList, "已解除手动锁定，但出口校验仍未通过: "+res.FailureReason)
			}
			return
		case "enable_hardening":
			if didHardening {
				return
			}
			didHardening = true
			s.mu.Lock()
			next := *s.cfg
			next.Egress.FailClosed = true
			next.Shield.TelemetryShield = true
			next.Identity.SyncTimezone = true
			next.Identity.StripHostAnthropicEnv = true
			next.Identity.DisableDesktopQUIC = true
			next.Identity.BlockDesktopLocalDNS = true
			next.Identity.AutoPeaceDesktop = true
			tTrue := true
			next.Shield.ClaudeCodePrivacy.DisableTelemetry = &tTrue
			next.Shield.ClaudeCodePrivacy.DisableErrorReporting = &tTrue
			next.Shield.ClaudeCodePrivacy.DisableFeedbackSurvey = &tTrue
			next.Shield.ClaudeCodePrivacy.DisableFeedbackCommand = &tTrue
			next.Shield.ClaudeCodePrivacy.StripHostFingerprints = &tTrue
			if strings.TrimSpace(next.Identity.Language) == "" {
				next.Identity.Language = "en-US"
			}
			if strings.TrimSpace(next.Identity.Locale) == "" {
				next.Identity.Locale = "en_US.UTF-8"
			}
			if next.Listen.BindAddr == "" {
				next.Listen.BindAddr = "127.0.0.1"
			}
			_, _ = profile.Ensure(&next, next.ActiveProfile, "")
			if err := s.saveConfig(&next); err != nil {
				errorsList = append(errorsList, "保存安全配置失败: "+err.Error())
			} else {
				s.swapConfigLocked(next)
				_ = os.Chmod(s.effectiveConfigPath(), 0o600)
				_, _ = profile.ApplyClaudeCodePrivacySettings(&next)
				s.invalidateExposureCache()
				actions = append(actions, "已一键开启 Fail-Closed 门禁、遥测护盾、Claude Code 隐私开关、时区同步、env 剥离与防 QUIC/UDP 泄漏加固")
			}
			s.mu.Unlock()
		case "enable_pac":
			if !s.customHome {
				if _, _, err := host.SetSystemBrowserPAC(&cfg, true, false); err != nil {
					errorsList = append(errorsList, "开启浏览器 PAC 失败: "+err.Error())
				} else {
					s.mu.Lock()
					next := *s.cfg
					autoTrue := true
					next.Listen.AutoEnableBrowserPAC = &autoTrue
					next.Listen.BrowserPACPaused = false
					if s.saveConfig(&next) == nil {
						s.swapConfigLocked(next)
					}
					s.mu.Unlock()
					actions = append(actions, "已开启系统普通浏览器全局 PAC 接管")
				}
			}
		case "takeover_desktop":
			if didTakeover {
				return
			}
			didTakeover = true
			term, pid, blocked, err := s.TakeoverAllExposed(ctx)
			if err != nil {
				errorsList = append(errorsList, "接管原生 Desktop 失败: "+err.Error())
			} else if blocked != "" {
				errorsList = append(errorsList, "已停止未隔离进程但门禁锁定暂未重启: "+blocked)
			} else {
				actions = append(actions, fmt.Sprintf("已接管 %d 个原生 Desktop 实例并启动隔离窗口 (PID=%d)", term, pid))
			}
		case "repair_browser_shields":
			repaired, healed, warns := launcher.RepairIsolatedBrowserShields(ctx, &cfg)
			if len(repaired) > 0 {
				actions = append(actions, fmt.Sprintf("已清理离线隔离浏览器中文偏好并升级指纹护盾：%s", strings.Join(repaired, ", ")))
			}
			if len(healed) > 0 {
				actions = append(actions, fmt.Sprintf("已无感热恢复运行中隔离浏览器护盾（保留全部标签页）：%s", strings.Join(healed, ", ")))
			}
			for _, wmsg := range warns {
				errorsList = append(errorsList, wmsg)
			}
			if len(repaired) == 0 && len(healed) == 0 && len(warns) == 0 {
				actions = append(actions, "全部隔离浏览器档案护盾已处于最新清洁状态")
			}
		case "recheck_egress":
			if didRecheck {
				return
			}
			didRecheck = true
			s.gate.SetManualLock(false, "")
			res := s.gate.Check(ctx, false)
			if res.OK {
				actions = append(actions, fmt.Sprintf("出口复检通过：%s (%s · %dms)", res.EgressIP, res.Country, res.LatencyMs))
			} else {
				errorsList = append(errorsList, "出口重检仍异常: "+res.FailureReason)
			}
		case "install_pf_and_pac":
			if !s.customHome {
				if _, _, err := host.SetSystemBrowserPAC(&cfg, true, false); err == nil {
					s.mu.Lock()
					next := *s.cfg
					autoTrue := true
					next.Listen.AutoEnableBrowserPAC = &autoTrue
					next.Listen.BrowserPACPaused = false
					if s.saveConfig(&next) == nil {
						s.swapConfigLocked(next)
					}
					s.mu.Unlock()
					actions = append(actions, "已自动开启浏览器全局 PAC")
				}
			}
			fallthrough
		case "install_pf":
			if didPF {
				return
			}
			didPF = true
			if s.customHome {
				actions = append(actions, "沙盒环境跳过 macOS 管理员弹窗授权，请在实际宿主使用 `sudo bash install-pf.sh`")
				return
			}
			if _, err := host.InstallPFPrivileged(ctx, &cfg); err != nil {
				errorsList = append(errorsList, err.Error())
			} else {
				actions = append(actions, "已通过管理员授权成功安装并激活 macOS pf 防直连与 IPv6 阻断规则")
			}
		case "repair_binaries":
			_, _ = profile.Ensure(&cfg, cfg.ActiveProfile, "")
			_, _, _, _ = host.WritePFArtifacts(&cfg)
			actions = append(actions, "已补齐隔离目录与 pf 脚本产物（若缺 CLI 或 Claude.app 请确认系统安装路径）")
		case "switch_upstream_socks5":
			s.mu.Lock()
			next := *s.cfg
			next.Upstream.Mode = "direct-socks5"
			if err := s.saveConfig(&next); err != nil {
				errorsList = append(errorsList, "切换 direct-socks5 失败: "+err.Error())
				s.mu.Unlock()
				return
			}
			s.swapConfigLocked(next)
			s.mu.Unlock()
			s.gate.SetManualLock(false, "")
			res := s.gate.Check(ctx, false)
			if res.OK {
				actions = append(actions, fmt.Sprintf("已切换上游协议为 direct-socks5 并重检出口通过 (%s · %dms)", res.EgressIP, res.LatencyMs))
			} else {
				actions = append(actions, "已切换上游协议为 direct-socks5，请确认静态节点连通性: "+res.FailureReason)
			}
		default:
			if act != "" {
				errorsList = append(errorsList, "未知修复动作: "+act)
			}
		}
	}

	if body.FixAll {
		curRep := host.RunDoctor(ctx, &cfg, true, s.gate.Snapshot())
		needPF := ""
		for _, ck := range curRep.Checks {
			if ck.Status == "pass" || !ck.Fixable {
				continue
			}
			if ck.FixAction == "open_setup_wizard" || ck.FixAction == "open_cloud_sync" || ck.FixAction == "open_network_upstream" {
				openWizard = true
				continue
			}
			if ck.FixAction == "install_pf" || ck.FixAction == "install_pf_and_pac" {
				if needPF == "" || ck.FixAction == "install_pf_and_pac" {
					needPF = ck.FixAction
				}
				continue
			}
			applyAction(ck.FixAction)
		}
		if needPF != "" {
			applyAction(needPF)
		}
	} else {
		act := strings.TrimSpace(body.Action)
		if act == "" && strings.TrimSpace(body.CheckID) != "" {
			curRep := host.RunDoctor(ctx, &cfg, true, s.gate.Snapshot())
			for _, ck := range curRep.Checks {
				if ck.ID == body.CheckID {
					act = ck.FixAction
					break
				}
			}
		}
		if act == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing check_id or action"})
			return
		}
		applyAction(act)
	}

	cfgAfter := s.configSnapshot()
	freshRep := host.RunDoctor(ctx, &cfgAfter, true, s.gate.Snapshot())
	s.recordDoctorSummary(freshRep)
	statusCode := http.StatusOK
	errMsg := ""
	if len(errorsList) > 0 {
		errMsg = strings.Join(errorsList, "；")
		if len(actions) == 0 {
			statusCode = http.StatusPreconditionFailed
		}
	}
	writeJSON(w, statusCode, map[string]any{
		"ok":          len(errorsList) == 0,
		"error":       errMsg,
		"actions":     actions,
		"errors":      errorsList,
		"open_wizard": openWizard,
		"doctor":      freshRep,
	})
}

func (s *Server) handleDiagnose(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	rep := host.Diagnose(ctx, &cfg, s.gate.Snapshot())
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handlePauseAndRecheck(w http.ResponseWriter, r *http.Request) {
	// 1. Immediately pause outbound traffic & cut active protected connections.
	s.gate.SetManualLock(true, "暂停外网执行全量 11 项安全重检")
	closed := s.gateway.CloseProtectedConns()

	// 2. Unlock manual pause and run fresh egress probe; gate stays locked if probe fails.
	s.gate.SetManualLock(false, "")
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	probeRes := s.gate.Check(ctx, false)

	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	doc := host.RunDoctor(ctx, &cfg, true, s.gate.Snapshot())

	writeJSON(w, http.StatusOK, map[string]any{
		"closed_conns": closed,
		"probe":        probeRes,
		"gate":         s.gate.Snapshot(),
		"doctor":       doc,
	})
}

func (s *Server) handleInspectDesktop(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, host.InspectRunningDesktop(&cfg))
}

func (s *Server) handleDesktopTakeover(w http.ResponseWriter, r *http.Request) {
	term, pid, blocked, err := s.TakeoverAllExposed(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if blocked != "" {
		writeJSON(w, http.StatusPreconditionFailed, map[string]any{
			"terminated": term,
			"blocked":    true,
			"error":      "已关闭未隔离原生 Claude.app，但当前出口门禁已锁定，暂未重开: " + blocked,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"terminated":     term,
		"relaunched_pid": pid,
	})
}

func (s *Server) handleLaunchDesktop(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Profile    string `json:"profile"`
		SetActive  bool   `json:"set_active"`
		KeepOthers *bool  `json:"keep_others"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	targetProfile := strings.TrimSpace(body.Profile)
	if targetProfile == "" {
		targetProfile = s.configSnapshot().ActiveProfile
	}
	if s.remoteMgr != nil && targetProfile != "" {
		if fence, fenced := s.remoteMgr.IsProfileFenced(targetProfile); fenced {
			writeJSON(w, http.StatusPreconditionFailed, map[string]any{
				"error":  fmt.Sprintf("账号 %s 已被手机中控台远程隔离（防多机 Split-IP）：%s", targetProfile, fence.Reason),
				"fenced": true,
				"fence":  fence,
			})
			return
		}
	}
	switched := false
	if body.SetActive && strings.TrimSpace(body.Profile) != "" {
		s.mu.Lock()
		next := *s.cfg
		if _, err := profile.Ensure(&next, strings.TrimSpace(body.Profile), ""); err == nil {
			next.ActiveProfile = strings.TrimSpace(body.Profile)
			if s.saveConfig(&next) == nil {
				s.swapConfigLocked(next)
				switched = true
			}
		}
		s.mu.Unlock()
	}
	cfg := s.configSnapshot()

	exclusive := cfg.Identity.SingleActiveDesktop
	if body.KeepOthers != nil {
		exclusive = !*body.KeepOthers
	}
	handoffFrom := ""
	if s.cloudSync != nil && targetProfile != "" {
		if leases := s.cloudSync.RemoteLeasesMap(); leases != nil {
			localHostID := cloudsync.EnsureHostID()
			if l, ok := leases[targetProfile]; ok && l.HostID != "" && l.HostID != localHostID {
				handoffFrom = l.DeviceName
				if handoffFrom == "" {
					handoffFrom = l.HostID
				}
			}
		}
	}
	spec, pid, stoppedOthers, err := launcher.LaunchDesktopWithOptions(r.Context(), &cfg, s.selfBin, body.Profile, launcher.DesktopLaunchOptions{
		ExclusiveSwitch: exclusive,
	})
	if err != nil {
		writeJSON(w, http.StatusPreconditionFailed, map[string]string{"error": err.Error()})
		return
	}
	profile.TouchLastUsed(spec.Profile)
	s.recordDesktopLaunched(spec.Profile, time.Now().UTC())
	if s.cloudSync != nil && cfg.CloudSync.ShouldAutoHandoff() && s.cloudSync.Summary().LoggedIn {
		profCopy := spec.Profile
		s.goBG(func(bgCtx context.Context) {
			cfgCopy := s.configSnapshot()
			cctx, cancel := context.WithTimeout(bgCtx, 20*time.Second)
			defer cancel()
			_, _ = s.cloudSync.ClaimLease(cctx, &cfgCopy, profCopy, s.gate.Snapshot().LastGood.EgressIP)
		})
	}
	var syncResults []integrations.ApplyResult
	if switched {
		syncResults = s.syncWorkbenchesAfterSwitch()
	}
	resp := map[string]any{
		"ok":             true,
		"pid":            pid,
		"profile":        spec.Profile,
		"data_dir":       spec.DataDir,
		"stopped_others": stoppedOthers,
	}
	if handoffFrom != "" {
		resp["handoff_from"] = handoffFrom
	}
	if switched {
		resp["sync_results"] = syncResults
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleLaunchBrowser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Profile string `json:"profile"`
		URL     string `json:"url"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()

	targetURL := strings.TrimSpace(body.URL)
	if targetURL == "" {
		targetURL = "https://claude.ai/login"
	}
	launchRes, err := launcher.LaunchLoginBrowserDetailed(r.Context(), &cfg, s.selfBin, body.Profile, targetURL, false)
	if err != nil {
		writeJSON(w, http.StatusPreconditionFailed, map[string]string{"error": err.Error()})
		return
	}
	profName := strings.TrimSpace(body.Profile)
	if profName == "" {
		profName = cfg.ActiveProfile
	}
	profile.TouchLastUsed(profName)
	if s.cloudSync != nil && cfg.CloudSync.ShouldAutoHandoff() && s.cloudSync.Summary().LoggedIn {
		profCopy := profName
		s.goBG(func(bgCtx context.Context) {
			cfgCopy := s.configSnapshot()
			cctx, cancel := context.WithTimeout(bgCtx, 20*time.Second)
			defer cancel()
			_, _ = s.cloudSync.ClaimLease(cctx, &cfgCopy, profCopy, s.gate.Snapshot().LastGood.EgressIP)
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"browser":        launchRes.Browser,
		"pid":            launchRes.PID,
		"profile":        profName,
		"url":            targetURL,
		"shield_loaded":  launchRes.ShieldLoaded,
		"shield_ext_id":  launchRes.ShieldExtID,
		"shield_healed":  launchRes.ShieldHealed,
		"shield_warning": launchRes.ShieldWarning,
	})
}

func (s *Server) handleBrowserPAC(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
		Enable  *bool `json:"enable"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var wantEnabled bool
	switch {
	case body.Enabled != nil:
		wantEnabled = *body.Enabled
	case body.Enable != nil:
		wantEnabled = *body.Enable
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing required boolean field: enabled"})
		return
	}
	cfg := s.configSnapshot()
	if !wantEnabled && cfg.Remote.RequireMobileApproval && s.remoteMgr != nil && s.remoteMgr.HasPairedDevices() {
		req := s.remoteMgr.CreateApprovalRequest(
			"disable_pac",
			"桌面端请求关闭系统浏览器 PAC 盾牌",
			"关闭系统 PAC 将导致系统浏览器直连风险，请打开手机端 PeaceClaude 通过 FaceID 确认",
			"local_console",
			map[string]any{"enabled": false},
			remote.DefaultApprovalTTL,
		)
		writeJSON(w, http.StatusAccepted, map[string]any{
			"ok":                false,
			"approval_required": true,
			"approval":          req,
			"message":           "已发送至手机端 PeaceClaude，请使用 FaceID 批准关闭 PAC 盾牌",
		})
		return
	}
	st, _, err := host.SetSystemBrowserPAC(&cfg, wantEnabled, false)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.mu.Lock()
	next := *s.cfg
	autoTrue := true
	if wantEnabled {
		next.Listen.AutoEnableBrowserPAC = &autoTrue
		next.Listen.BrowserPACPaused = false
	} else {
		next.Listen.BrowserPACPaused = true
	}
	if s.saveConfig(&next) == nil {
		s.swapConfigLocked(next)
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) effectiveNativeBrowserHome() string {
	if s.customHome {
		if h := strings.TrimSpace(os.Getenv("PEACEGATE_TEST_HOME")); h != "" {
			return h
		}
	}
	return ""
}

func (s *Server) handleNativeBrowsers(w http.ResponseWriter, _ *http.Request) {
	cfg := s.configSnapshot()
	snap := s.gate.Snapshot()
	baseDir := s.effectiveBaseDir()
	testHome := s.effectiveNativeBrowserHome()
	_, _ = launcher.EnsureNativeBrowserShieldFor(baseDir, &cfg, snap)
	rep := launcher.InspectNativeBrowsersWithHomeFor(baseDir, testHome, &cfg, host.InspectBrowserPAC(&cfg), snap)
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleNativeBrowsersProtect(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Browsers             []string  `json:"browsers"`
		ArcProtectedProfiles *[]string `json:"arc_protected_profiles"`
		EnablePAC            *bool     `json:"enable_pac"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	normalized := launcher.NormalizeProtectedBrowsers(body.Browsers)
	wantPAC := true
	if body.EnablePAC != nil {
		wantPAC = *body.EnablePAC
	}

	s.mu.Lock()
	next := *s.cfg
	next.Shield.ProtectedBrowsers = normalized
	if body.ArcProtectedProfiles != nil {
		next.Shield.ArcProtectedProfiles = launcher.NormalizeArcProtectedProfiles(*body.ArcProtectedProfiles)
	}
	if wantPAC {
		autoTrue := true
		next.Listen.AutoEnableBrowserPAC = &autoTrue
		next.Listen.BrowserPACPaused = false
	}
	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	s.mu.Unlock()

	if wantPAC {
		if _, _, err := host.SetSystemBrowserPAC(&next, true, false); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}
	snap := s.gate.Snapshot()
	baseDir := s.effectiveBaseDir()
	testHome := s.effectiveNativeBrowserHome()
	if _, err := launcher.EnsureNativeBrowserShieldFor(baseDir, &next, snap); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	rep := launcher.InspectNativeBrowsersWithHomeFor(baseDir, testHome, &next, host.InspectBrowserPAC(&next), snap)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"report": rep,
	})
}

func (s *Server) handleNativeBrowserGuide(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BrowserID string `json:"browser_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if strings.TrimSpace(body.BrowserID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing browser_id"})
		return
	}
	cfg := s.configSnapshot()
	snap := s.gate.Snapshot()
	baseDir := s.effectiveBaseDir()
	extDir, err := launcher.EnsureNativeBrowserShieldFor(baseDir, &cfg, snap)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var missingSpaces []string
	if strings.EqualFold(strings.TrimSpace(body.BrowserID), "arc") {
		rep := launcher.InspectNativeBrowsersWithHomeFor(baseDir, s.effectiveNativeBrowserHome(), &cfg, host.InspectBrowserPAC(&cfg), snap)
		for _, b := range rep.Browsers {
			if b.ID == "arc" {
				for _, g := range b.ArcSpaceGroups {
					if g.Selected && !g.ExtensionEnabled {
						missingSpaces = append(missingSpaces, g.Spaces...)
					}
				}
			}
		}
	}
	res, err := launcher.OpenNativeBrowserExtensionGuideWithSpaces(body.BrowserID, extDir, missingSpaces)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func sanitizeDomainList(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, item := range in {
		clean := strings.ToLower(strings.TrimSpace(item))
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	return out
}

func (s *Server) handleConfigUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UpstreamMode          string    `json:"upstream_mode"`
		UpstreamAddress       string    `json:"upstream_address"`
		UpstreamUsername      string    `json:"upstream_username"`
		UpstreamPassword      string    `json:"upstream_password"`
		BypassVPN             *bool     `json:"bypass_vpn"`
		OutboundInterface     *string   `json:"outbound_interface"`
		ExpectedIP            *string   `json:"expected_ip"`
		AllowedCountries      []string  `json:"allowed_countries"`
		Language              string    `json:"language"`
		Timezone              *string   `json:"timezone"`
		FailClosed            *bool     `json:"fail_closed"`
		SyncTimezone          *bool     `json:"sync_timezone"`
		TelemetryShield       *bool     `json:"telemetry_shield"`
		StrictDomainIsolation *bool     `json:"strict_domain_isolation"`
		SkipProbeDuringSSE    *bool     `json:"skip_probe_during_sse"`
		StripHostAnthropicEnv *bool     `json:"strip_host_anthropic_env"`
		AllowCorporateDirect  *bool     `json:"allow_corporate_direct"`
		ProxyAuthDomains      *bool     `json:"proxy_auth_domains"`
		DesktopProxyMode      *string   `json:"desktop_proxy_mode"`
		CorporateDomains      *[]string `json:"corporate_domains"`
		ExtraClaudeDomains    *[]string `json:"extra_claude_domains"`
		EnabledProviderPacks  *[]string `json:"enabled_provider_packs"`
		ExtraBlockedDomains   *[]string `json:"extra_blocked_domains"`
		PACFallbackProxy      *string   `json:"pac_fallback_proxy"`
		VMProxyEnabled        *bool     `json:"vm_proxy_enabled"`
		AutoPeaceDesktop      *bool     `json:"auto_peace_desktop"`
		SingleActiveDesktop   *bool     `json:"single_active_desktop"`
		AutoHeal              *bool     `json:"auto_heal"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	s.mu.Lock()
	next := *s.cfg
	if body.UpstreamMode != "" {
		next.Upstream.Mode = body.UpstreamMode
	}
	if body.UpstreamAddress != "" {
		next.Upstream.Address = body.UpstreamAddress
	}
	if body.UpstreamUsername != "" {
		next.Upstream.Username = body.UpstreamUsername
	}
	if body.UpstreamPassword != "" {
		next.Upstream.Password = body.UpstreamPassword
	}
	if body.BypassVPN != nil {
		next.Upstream.BypassVPN = body.BypassVPN
	}
	if body.OutboundInterface != nil {
		next.Upstream.OutboundInterface = strings.TrimSpace(*body.OutboundInterface)
	}
	if body.ExpectedIP != nil {
		next.Egress.ExpectedIP = strings.TrimSpace(*body.ExpectedIP)
	}
	if body.AllowedCountries != nil {
		next.Egress.AllowedCountries = body.AllowedCountries
	}
	if body.Language != "" {
		next.Identity.Language = body.Language
	}
	if body.Timezone != nil {
		next.Identity.Timezone = strings.TrimSpace(*body.Timezone)
	}
	if body.FailClosed != nil {
		next.Egress.FailClosed = *body.FailClosed
	}
	if body.SyncTimezone != nil {
		next.Identity.SyncTimezone = *body.SyncTimezone
	}
	if body.TelemetryShield != nil {
		next.Shield.TelemetryShield = *body.TelemetryShield
	}
	if body.AutoHeal != nil {
		v := *body.AutoHeal
		next.Shield.AutoHeal = &v
		if v {
			s.resetAutoHealBackoff()
			s.goBG(func(bgCtx context.Context) {
				s.runAutoHealPass(bgCtx, "user_enabled")
			})
		}
	}
	if body.StrictDomainIsolation != nil {
		next.Egress.StrictDomainIsolation = *body.StrictDomainIsolation
	}
	if body.SkipProbeDuringSSE != nil {
		next.Egress.SkipProbeDuringSSE = *body.SkipProbeDuringSSE
	}
	if body.StripHostAnthropicEnv != nil {
		next.Identity.StripHostAnthropicEnv = *body.StripHostAnthropicEnv
	}
	if body.AllowCorporateDirect != nil {
		next.Shield.AllowCorporateDirect = *body.AllowCorporateDirect
	}
	if body.ProxyAuthDomains != nil {
		next.Shield.ProxyAuthDomains = *body.ProxyAuthDomains
	}
	if body.DesktopProxyMode != nil {
		next.Shield.DesktopProxyMode = strings.ToLower(strings.TrimSpace(*body.DesktopProxyMode))
	}
	if body.CorporateDomains != nil {
		next.Shield.CorporateDomains = sanitizeDomainList(*body.CorporateDomains)
	}
	if body.ExtraClaudeDomains != nil {
		next.Shield.ExtraClaudeDomains = sanitizeDomainList(*body.ExtraClaudeDomains)
	}
	if body.EnabledProviderPacks != nil {
		next.Shield.EnabledProviderPacks = *body.EnabledProviderPacks
	}
	if body.ExtraBlockedDomains != nil {
		next.Shield.ExtraBlockedDomains = sanitizeDomainList(*body.ExtraBlockedDomains)
	}
	if body.PACFallbackProxy != nil {
		next.Shield.PACFallbackProxy = strings.TrimSpace(*body.PACFallbackProxy)
	}
	if body.VMProxyEnabled != nil {
		next.Listen.VMProxyEnabled = *body.VMProxyEnabled
	}
	if body.AutoPeaceDesktop != nil {
		next.Identity.AutoPeaceDesktop = *body.AutoPeaceDesktop
	}
	if body.SingleActiveDesktop != nil {
		next.Identity.SingleActiveDesktop = *body.SingleActiveDesktop
	}

	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	res := s.gate.Check(ctx, false)
	cancel()
	s.goBG(s.syncNativeBrowserShield)
	s.goBG(func(context.Context) { s.refreshSystemBrowserPAC() })
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"config":         next.Redacted(),
		"probe":          res,
		"gate":           s.gate.Snapshot(),
		"upstream_route": s.gateway.UpstreamRouteStatus(),
	})
}

func (s *Server) handleServiceAutostart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if body.Enabled == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing enabled boolean"})
		return
	}
	enabled := *body.Enabled

	s.mu.Lock()
	next := *s.cfg
	next.Listen.AutoStartLaunchAgent = &enabled
	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	selfBin := s.selfBin
	s.mu.Unlock()

	action := "updated"
	msg := ""
	if !launcher.CanManageHostLaunchAgent() {
		action = "saved_in_sandbox"
		if enabled {
			msg = "已开启开机自启策略（沙盒环境下跳过写入宿主机 LaunchAgent）"
		} else {
			msg = "已关闭开机自启策略（沙盒环境下跳过清理宿主机 LaunchAgent）"
		}
	} else if enabled {
		stBefore := launcher.InspectLaunchAgentStatus(&next, true, os.Getpid())
		if !stBefore.LaunchAgentSet || !stBefore.LaunchAgentValid {
			if _, err := launcher.InstallLaunchAgentPlistOnly(selfBin); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			action = "installed_plist"
		} else {
			action = "already_installed"
		}
		if stBefore.LaunchAgentLoaded {
			msg = "已开启开机自启守护（LaunchAgent 已注册并托管当前服务）"
		} else {
			msg = "已写入 LaunchAgent 开机自启配置；下次启动 PeaceClaude.app 或运行 `peaceclaude service ensure-autostart` 时将自动接入 launchd 托管"
		}
	} else {
		if err := launcher.DisableLaunchAgentAutostart(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		action = "disabled"
		msg = "已移除 LaunchAgent 开机自启项（当前运行中的安全网关保持在线不中断）"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"action":  action,
		"message": msg,
		"service": launcher.InspectLaunchAgentStatus(&next, true, os.Getpid()),
	})
}

func (s *Server) handleServiceRestart(w http.ResponseWriter, _ *http.Request) {
	cfg := s.configSnapshot()
	s.mu.RLock()
	selfBin := s.selfBin
	s.mu.RUnlock()

	st := launcher.InspectLaunchAgentStatus(&cfg, true, os.Getpid())
	managedBy := "detached"
	if launcher.CanManageHostLaunchAgent() {
		if runtime.GOOS == "darwin" && st.LaunchAgentLoaded && st.LaunchAgentValid {
			managedBy = "launchd"
		} else if runtime.GOOS == "linux" && st.LaunchAgentLoaded {
			managedBy = "systemd"
		}
	}

	if !s.restarting.CompareAndSwap(false, true) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":                 true,
			"restarting":         true,
			"already_restarting": true,
			"old_pid":            os.Getpid(),
			"managed_by":         managedBy,
		})
		return
	}

	if s.restartHook == nil && os.Getenv("PEACECLAUDE_DISABLE_SELF_RESTART") != "1" && managedBy == "detached" && strings.TrimSpace(selfBin) == "" {
		s.restarting.Store(false)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "unable to locate peacegate binary for restart"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"restarting": true,
		"old_pid":    os.Getpid(),
		"managed_by": managedBy,
	})
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	go func() {
		time.Sleep(150 * time.Millisecond)
		if s.restartHook != nil {
			s.restartHook(context.Background(), managedBy)
			return
		}
		if os.Getenv("PEACECLAUDE_DISABLE_SELF_RESTART") == "1" {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			s.Shutdown(ctx)
			return
		}
		if err := launcher.TriggerSelfRestart(&cfg, selfBin, managedBy); err != nil {
			log.Printf("[daemon] TriggerSelfRestart(%s) failed: %v", managedBy, err)
			if managedBy == "launchd" {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				s.Shutdown(ctx)
				return
			}
			s.restarting.Store(false)
		}
	}()
}

func (s *Server) handleShutdown(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"shutting_down": true})
	go func() {
		time.Sleep(100 * time.Millisecond)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		s.Shutdown(ctx)
	}()
}

func (s *Server) handlePAC(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfg := *s.cfg
	s.mu.RUnlock()
	mode := r.URL.Query().Get("mode")
	pac := proxy.RenderPAC(&cfg, mode)
	w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, pac)
}
