package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/profile"
)

const (
	defaultTempAuthGuardDuration = 5 * time.Minute
	minTempAuthGuardSec          = 30
	maxTempAuthGuardSec          = 600
	tempAuthGuardPollInterval    = 3 * time.Second
)

// TempAuthGuardState describes an active short-lived system PAC escort window
// used to let Claude Desktop finish re-authentication without permanently enabling PAC.
type TempAuthGuardState struct {
	Active            bool       `json:"active"`
	Profile           string     `json:"profile,omitempty"`
	StartedAt         *time.Time `json:"started_at,omitempty"`
	ExpiresAt         *time.Time `json:"expires_at,omitempty"`
	RemainingSec      int        `json:"remaining_sec,omitempty"`
	PreviousPACEnable bool       `json:"previous_pac_enable"`
	Reason            string     `json:"reason,omitempty"`
}

type tempAuthGuard struct {
	active            bool
	profile           string
	startedAt         time.Time
	expiresAt         time.Time
	previousPACEnable bool
	reason            string
	cancel            context.CancelFunc
}

type browserRouterSummary struct {
	Supported              bool   `json:"supported"`
	IsSystemDefault        bool   `json:"is_system_default"`
	CurrentDefaultBundle   string `json:"current_default_bundle,omitempty"`
	CurrentDefaultName     string `json:"current_default_name,omitempty"`
	FallbackBrowserBundle  string `json:"fallback_browser_bundle,omitempty"`
	FallbackBrowserName    string `json:"fallback_browser_name,omitempty"`
	CLIAutoIsolatedBrowser bool   `json:"cli_auto_isolated_browser"`
	RouteAuthDomains       bool   `json:"route_auth_domains"`
}

func (s *Server) detectDefaultBrowser() string {
	if s.detectDefaultBrowserFn != nil {
		return s.detectDefaultBrowserFn()
	}
	return host.DetectSystemDefaultBrowser()
}

func (s *Server) discoverBrowsers() []host.InstalledBrowser {
	if s.discoverBrowsersFn != nil {
		return s.discoverBrowsersFn()
	}
	return host.DiscoverInstalledBrowsers()
}

func (s *Server) setDefaultBrowser(bundleID string) error {
	if s.setDefaultBrowserFn != nil {
		return s.setDefaultBrowserFn(bundleID)
	}
	return host.SetMacOSDefaultBrowser(bundleID)
}

func (s *Server) ensureLauncherAppInstalled() (bool, error) {
	if s.ensureLauncherAppFn != nil {
		s.mu.RLock()
		bin := s.selfBin
		s.mu.RUnlock()
		if bin == "" {
			bin, _ = os.Executable()
		}
		_, err := s.ensureLauncherAppFn(bin)
		return err == nil, err
	}
	if runtime.GOOS != "darwin" {
		return false, nil
	}
	home, _ := os.UserHomeDir()
	candidates := []string{"/Applications/PeaceClaude.app"}
	if home != "" {
		candidates = append(candidates, filepath.Join(home, "Applications", "PeaceClaude.app"))
	}
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			return false, nil
		}
	}
	s.mu.RLock()
	bin := s.selfBin
	s.mu.RUnlock()
	if bin == "" {
		if exe, err := os.Executable(); err == nil {
			bin = exe
		}
	}
	if bin == "" {
		return false, errors.New("未找到 peaceclaude 可执行文件，无法安装 PeaceClaude.app")
	}
	_, err := launcher.InstallDesktopLauncherApp(bin)
	return err == nil, err
}

func (s *Server) browserRouterSummary() browserRouterSummary {
	cfg := s.configSnapshot()
	cur := s.detectDefaultBrowser()
	curName := ""
	if strings.EqualFold(cur, host.PeaceClaudeBundleID) {
		curName = "PeaceClaude"
	} else if cur != "" {
		for _, b := range s.discoverBrowsers() {
			if strings.EqualFold(b.BundleID, cur) {
				curName = b.Name
				break
			}
		}
	}
	return browserRouterSummary{
		Supported:              runtime.GOOS == "darwin",
		IsSystemDefault:        strings.EqualFold(cur, host.PeaceClaudeBundleID),
		CurrentDefaultBundle:   cur,
		CurrentDefaultName:     curName,
		FallbackBrowserBundle:  cfg.BrowserRouter.FallbackBrowserBundle,
		FallbackBrowserName:    cfg.BrowserRouter.FallbackBrowserName,
		CLIAutoIsolatedBrowser: cfg.BrowserRouter.ShouldCLIAutoIsolatedBrowser(),
		RouteAuthDomains:       cfg.BrowserRouter.ShouldRouteAuthDomains(),
	}
}

func (s *Server) tempAuthGuardSnapshot() TempAuthGuardState {
	s.tempGuardMu.Lock()
	defer s.tempGuardMu.Unlock()
	if !s.tempGuard.active {
		return TempAuthGuardState{}
	}
	now := time.Now()
	rem := int(time.Until(s.tempGuard.expiresAt).Seconds())
	if rem < 0 {
		rem = 0
	}
	if !now.Before(s.tempGuard.expiresAt) {
		return TempAuthGuardState{}
	}
	st := s.tempGuard.startedAt
	ex := s.tempGuard.expiresAt
	return TempAuthGuardState{
		Active:            true,
		Profile:           s.tempGuard.profile,
		StartedAt:         &st,
		ExpiresAt:         &ex,
		RemainingSec:      rem,
		PreviousPACEnable: s.tempGuard.previousPACEnable,
		Reason:            s.tempGuard.reason,
	}
}

func (s *Server) inspectPACForGuard(cfg *config.Config) host.BrowserPACStatus {
	if s.inspectPACFn != nil {
		return s.inspectPACFn(cfg)
	}
	return host.InspectBrowserPAC(cfg)
}

func (s *Server) setPACForGuard(cfg *config.Config, enabled bool) error {
	if s.setPACFn != nil {
		return s.setPACFn(cfg, enabled)
	}
	if s.customHome || os.Getenv("PEACECLAUDE_NO_SYS_PAC") != "" {
		return nil
	}
	_, _, err := host.SetSystemBrowserPAC(cfg, enabled, false)
	return err
}

func (s *Server) readClipboardForAuth() (string, error) {
	if s.readClipboardFn != nil {
		return s.readClipboardFn()
	}
	if runtime.GOOS != "darwin" {
		return "", errors.New("当前系统不支持自动读取剪贴板，请手动传入链接")
	}
	out, err := exec.Command("/usr/bin/pbpaste").Output()
	if err != nil {
		return "", fmt.Errorf("读取剪贴板失败: %w", err)
	}
	return string(out), nil
}

func (s *Server) openIsolatedURL(ctx context.Context, cfg *config.Config, profileName, targetURL string) (string, int, error) {
	if s.openIsolatedURLFn != nil {
		return s.openIsolatedURLFn(ctx, cfg, profileName, targetURL)
	}
	res, err := launcher.LaunchLoginBrowserDetailed(ctx, cfg, s.selfBin, profileName, targetURL, false)
	if err != nil {
		return "", 0, err
	}
	return res.Browser, res.PID, nil
}

func (s *Server) openFallbackURL(target host.InstalledBrowser, rawURL string) error {
	if s.openFallbackURLFn != nil {
		return s.openFallbackURLFn(target, rawURL)
	}
	return host.OpenInFallbackBrowser(target, rawURL)
}

func (s *Server) focusOrLaunchDesktopForRelogin(ctx context.Context, cfg *config.Config, prof *profile.Profile) (bool, int, error) {
	if s.focusDesktopFn != nil {
		err := s.focusDesktopFn(cfg, prof.Name)
		return err == nil, 0, err
	}
	rep := host.InspectRunningDesktop(cfg)
	pids := findRunningPIDsForProfile(rep, *prof)
	if len(pids) > 0 {
		if runtime.GOOS == "darwin" {
			script := fmt.Sprintf(`tell application "System Events" to set frontmost of first process whose unix id is %s to true`, pids[0])
			if err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script).Run(); err != nil {
				_ = exec.CommandContext(ctx, "/usr/bin/osascript", "-e", `tell application "Claude" to activate`).Run()
			}
		}
		return true, 0, nil
	}
	_, pid, _, err := launcher.LaunchDesktopWithOptions(ctx, cfg, s.selfBin, prof.Name, launcher.DesktopLaunchOptions{
		ExclusiveSwitch: cfg.Identity.SingleActiveDesktop,
	})
	if err != nil {
		return false, 0, err
	}
	return true, pid, nil
}

// finishTempAuthGuard ends any active temporary PAC escort window and restores
// system PAC to OFF if it was originally disabled before the escort started.
func (s *Server) finishTempAuthGuard(reason string) (wasActive bool, pacRestored bool) {
	s.tempGuardMu.Lock()
	if !s.tempGuard.active {
		s.tempGuardMu.Unlock()
		return false, false
	}
	prevPAC := s.tempGuard.previousPACEnable
	cancel := s.tempGuard.cancel
	profName := s.tempGuard.profile
	s.tempGuard = tempAuthGuard{}
	s.tempGuardMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if !prevPAC {
		cfg := s.configSnapshot()
		if err := s.setPACForGuard(&cfg, false); err != nil {
			log.Printf("[temp-auth-guard] restore PAC off failed (%s, profile=%s): %v", reason, profName, err)
		} else {
			pacRestored = true
			log.Printf("[temp-auth-guard] ended (%s, profile=%s), system PAC restored to OFF", reason, profName)
		}
	} else {
		log.Printf("[temp-auth-guard] ended (%s, profile=%s), system PAC kept ON (was already enabled)", reason, profName)
	}
	return true, pacRestored
}

func (s *Server) handleRouterStatus(w http.ResponseWriter, _ *http.Request) {
	cfg := s.configSnapshot()
	writeJSON(w, http.StatusOK, s.routerStatusSnapshot(&cfg))
}

func (s *Server) handleRouterConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FallbackBrowserBundle  *string   `json:"fallback_browser_bundle"`
		CLIAutoIsolatedBrowser *bool     `json:"cli_auto_isolated_browser"`
		RouteAuthDomains       *bool     `json:"route_auth_domains"`
		ExtraIsolatedDomains   *[]string `json:"extra_isolated_domains"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if body.FallbackBrowserBundle != nil {
		val := strings.TrimSpace(*body.FallbackBrowserBundle)
		if strings.EqualFold(val, host.PeaceClaudeBundleID) {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "日常转交浏览器不能设置为 PeaceClaude 自身（防死循环保护）",
			})
			return
		}
	}
	installed := host.DiscoverInstalledBrowsers()

	s.mu.Lock()
	next := *s.cfg
	if body.FallbackBrowserBundle != nil {
		val := strings.TrimSpace(*body.FallbackBrowserBundle)
		if val == "" {
			next.BrowserRouter.FallbackBrowserBundle = ""
			next.BrowserRouter.FallbackBrowserName = ""
			next.BrowserRouter.FallbackBrowserApp = ""
		} else {
			next.BrowserRouter.FallbackBrowserBundle = val
			next.BrowserRouter.FallbackBrowserName = ""
			next.BrowserRouter.FallbackBrowserApp = ""
			for _, b := range installed {
				if strings.EqualFold(b.BundleID, val) {
					next.BrowserRouter.FallbackBrowserBundle = b.BundleID
					next.BrowserRouter.FallbackBrowserName = b.Name
					next.BrowserRouter.FallbackBrowserApp = b.AppPath
					break
				}
			}
		}
	}
	if body.CLIAutoIsolatedBrowser != nil {
		v := *body.CLIAutoIsolatedBrowser
		next.BrowserRouter.CLIAutoIsolatedBrowser = &v
	}
	if body.RouteAuthDomains != nil {
		v := *body.RouteAuthDomains
		next.BrowserRouter.RouteAuthDomains = &v
	}
	if body.ExtraIsolatedDomains != nil {
		next.BrowserRouter.ExtraIsolatedDomains = append([]string(nil), (*body.ExtraIsolatedDomains)...)
	}
	err := s.saveConfig(&next)
	if err == nil {
		s.swapConfigLocked(next)
	}
	s.mu.Unlock()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, host.InspectBrowserRouterStatus(&next, s.routerHist))
}

func (s *Server) resolveFallbackForConfig(cfg *config.Config) host.InstalledBrowser {
	return host.ResolveFallbackBrowser(cfg, host.DiscoverInstalledBrowsers(), host.DetectSystemDefaultBrowser())
}

func (s *Server) handleRouterTest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL     string `json:"url"`
		Profile string `json:"profile"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	if p := strings.TrimSpace(body.Profile); p != "" {
		if err := profile.ValidateName(p); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		cfg.ActiveProfile = p
	}
	fallback := s.resolveFallbackForConfig(&cfg)
	dec := host.DecideBrowserRoute(&cfg, body.URL, fallback)
	writeJSON(w, http.StatusOK, publicRouteDecision(dec))
}

func (s *Server) handleRouterDispatch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL     string `json:"url"`
		Profile string `json:"profile"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	targetProf := cfg.ActiveProfile
	if p := strings.TrimSpace(body.Profile); p != "" {
		if err := profile.ValidateName(p); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		targetProf = p
	}
	routeCfg := cfg
	routeCfg.ActiveProfile = targetProf
	fallback := s.resolveFallbackForConfig(&routeCfg)
	dec := host.DecideBrowserRoute(&routeCfg, body.URL, fallback)
	// Strip raw query/fragment inside RouteHistory so OAuth codes never hit logs.
	s.routerHist.Record(dec)

	switch dec.Target {
	case "isolated_browser":
		browserName, pid, err := s.openIsolatedURL(r.Context(), &cfg, dec.Profile, dec.URL)
		if err != nil {
			writeJSON(w, http.StatusPreconditionFailed, map[string]any{
				"ok":       false,
				"error":    err.Error(),
				"decision": publicRouteDecision(dec),
			})
			return
		}
		profile.TouchLastUsed(dec.Profile)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"action":   "isolated_browser",
			"browser":  browserName,
			"pid":      pid,
			"profile":  dec.Profile,
			"decision": publicRouteDecision(dec),
		})
	case "fallback_browser":
		fb := host.InstalledBrowser{
			BundleID: dec.FallbackBundle,
			Name:     dec.FallbackName,
			AppPath:  dec.FallbackApp,
		}
		if err := s.openFallbackURL(fb, dec.URL); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{
				"ok":       false,
				"error":    err.Error(),
				"decision": publicRouteDecision(dec),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"action":   "fallback_browser",
			"browser":  dec.FallbackName,
			"decision": publicRouteDecision(dec),
		})
	case "peaceclaude_ui":
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"action":   "peaceclaude_ui",
			"decision": publicRouteDecision(dec),
		})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":       false,
			"error":    dec.Reason,
			"decision": publicRouteDecision(dec),
		})
	}
}

// publicRouteDecision omits raw URL query strings/fragments from API responses and logs.
func publicRouteDecision(d host.RouteDecision) host.RouteDecision {
	d.URL = d.SanitizedURL
	return d
}

func (s *Server) routerStatusSnapshot(cfg *config.Config) host.BrowserRouterStatus {
	if s.detectDefaultBrowserFn == nil && s.discoverBrowsersFn == nil {
		return host.InspectBrowserRouterStatus(cfg, s.routerHist)
	}
	installed := s.discoverBrowsers()
	curDefault := s.detectDefaultBrowser()
	fallback := host.ResolveFallbackBrowser(cfg, installed, curDefault)
	curName := ""
	for i := range installed {
		if strings.EqualFold(installed[i].BundleID, curDefault) {
			installed[i].IsCurrentDefault = true
			curName = installed[i].Name
		}
	}
	if strings.EqualFold(curDefault, host.PeaceClaudeBundleID) {
		curName = "PeaceClaude"
	}
	return host.BrowserRouterStatus{
		Supported:              runtime.GOOS == "darwin",
		IsSystemDefault:        strings.EqualFold(curDefault, host.PeaceClaudeBundleID),
		CurrentDefaultBundle:   curDefault,
		CurrentDefaultName:     curName,
		Fallback:               fallback,
		InstalledBrowsers:      installed,
		CLIAutoIsolatedBrowser: cfg.BrowserRouter.ShouldCLIAutoIsolatedBrowser(),
		RouteAuthDomains:       cfg.BrowserRouter.ShouldRouteAuthDomains(),
		ExtraIsolatedDomains:   append([]string(nil), cfg.BrowserRouter.ExtraIsolatedDomains...),
		RecentRoutes:           s.routerHist.List(),
	}
}

func (s *Server) handleRouterDefaultBrowser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Action                string `json:"action"` // set_peaceclaude | restore_fallback | open_settings
		FallbackBrowserBundle string `json:"fallback_browser_bundle"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if s.customHome {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "沙盒隔离环境禁止修改真实 macOS 默认浏览器",
		})
		return
	}
	cfg := s.configSnapshot()
	switch strings.TrimSpace(body.Action) {
	case "set_peaceclaude":
		explicitFB := strings.TrimSpace(body.FallbackBrowserBundle)
		if strings.EqualFold(explicitFB, host.PeaceClaudeBundleID) {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "日常转交浏览器不能设置为 PeaceClaude 自身（防死循环保护）",
			})
			return
		}
		appInstalled, appErr := s.ensureLauncherAppInstalled()
		if appErr != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "安装或注册 PeaceClaude.app 失败: " + appErr.Error(),
			})
			return
		}
		installed := s.discoverBrowsers()
		curDefault := s.detectDefaultBrowser()
		// Persist an explicit fallback browser choice, or auto-remember the current non-PeaceClaude default browser.
		saveFB := host.InstalledBrowser{}
		if explicitFB != "" {
			saveFB = host.InstalledBrowser{BundleID: explicitFB}
			for _, b := range installed {
				if strings.EqualFold(b.BundleID, explicitFB) {
					saveFB = b
					break
				}
			}
		} else if curDefault != "" && !strings.EqualFold(curDefault, host.PeaceClaudeBundleID) && cfg.BrowserRouter.FallbackBrowserBundle == "" {
			saveFB = host.ResolveFallbackBrowser(&cfg, installed, curDefault)
		}
		if saveFB.BundleID != "" && !strings.EqualFold(saveFB.BundleID, host.PeaceClaudeBundleID) {
			s.mu.Lock()
			next := *s.cfg
			next.BrowserRouter.FallbackBrowserBundle = saveFB.BundleID
			next.BrowserRouter.FallbackBrowserName = saveFB.Name
			next.BrowserRouter.FallbackBrowserApp = saveFB.AppPath
			if s.saveConfig(&next) == nil {
				s.swapConfigLocked(next)
			}
			s.mu.Unlock()
			cfg = s.configSnapshot()
		}
		resolvedFB := host.ResolveFallbackBrowser(&cfg, installed, curDefault)
		fbName := resolvedFB.Name
		if fbName == "" {
			fbName = resolvedFB.BundleID
		}
		if fbName == "" {
			fbName = "原浏览器"
		}
		if strings.EqualFold(curDefault, host.PeaceClaudeBundleID) {
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":              true,
				"already_default": true,
				"app_installed":   appInstalled,
				"fallback_name":   fbName,
				"message":         fmt.Sprintf("PeaceClaude 已是系统默认路由浏览器（日常网页由 %s 打开）", fbName),
				"status":          s.routerStatusSnapshot(&cfg),
			})
			return
		}
		if err := s.setDefaultBrowser(host.PeaceClaudeBundleID); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"already_default": false,
			"app_installed":   appInstalled,
			"fallback_name":   fbName,
			"message":         fmt.Sprintf("已发起默认浏览器切换请求（日常网页仍由 %s 打开）；若弹出 macOS 系统确认窗，请点击「使用 PeaceClaude」。", fbName),
			"status":          s.routerStatusSnapshot(&cfg),
		})
	case "restore_fallback":
		fb := host.ResolveFallbackBrowser(&cfg, s.discoverBrowsers(), s.detectDefaultBrowser())
		if fb.BundleID == "" || strings.EqualFold(fb.BundleID, host.PeaceClaudeBundleID) {
			fb = host.InstalledBrowser{BundleID: "com.apple.Safari", Name: "Safari"}
		}
		if err := s.setDefaultBrowser(fb.BundleID); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"message": fmt.Sprintf("已请求将系统默认浏览器还原为 %s", fb.Name),
			"status":  s.routerStatusSnapshot(&cfg),
		})
	case "open_settings":
		if err := host.OpenDefaultBrowserSystemSettings(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"message": "已打开 macOS 系统设置（桌面与程序坞 → 默认网页浏览器）",
		})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "未知 action（可用: set_peaceclaude | restore_fallback | open_settings）",
		})
	}
}

func (s *Server) handleDesktopReloginStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Profile     string `json:"profile"`
		DurationSec int    `json:"duration_sec"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	profName := strings.TrimSpace(body.Profile)
	if profName == "" {
		profName = cfg.ActiveProfile
	}
	prof, err := profile.Load(&cfg, profName)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	dur := defaultTempAuthGuardDuration
	if body.DurationSec > 0 {
		sec := body.DurationSec
		if sec < minTempAuthGuardSec {
			sec = minTempAuthGuardSec
		}
		if sec > maxTempAuthGuardSec {
			sec = maxTempAuthGuardSec
		}
		dur = time.Duration(sec) * time.Second
	}

	if s.setPACFn == nil && strings.EqualFold(host.DetectSystemDefaultBrowser(), host.PeaceClaudeBundleID) {
		focused, launchedPID, focusErr := s.focusOrLaunchDesktopForRelogin(r.Context(), &cfg, prof)
		msg := "PeaceClaude 已担任系统默认浏览器，已聚焦 Claude Desktop，点击「Sign in again」将自动路由至隔离 Chrome 完成重登。"
		if focusErr != nil {
			msg += "（聚焦窗口失败，请手动切至 Claude Desktop：" + focusErr.Error() + "）"
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":                      true,
			"guard":                   s.tempAuthGuardSnapshot(),
			"pac_temporarily_enabled": false,
			"desktop_focused":         focused,
			"launched_pid":            launchedPID,
			"message":                 msg,
		})
		return
	}

	pacSt := s.inspectPACForGuard(&cfg)
	prevPAC := pacSt.SystemPACEnable

	// Preserve original PAC state when restarting an already-active guard window.
	s.tempGuardMu.Lock()
	var oldCancel context.CancelFunc
	if s.tempGuard.active {
		prevPAC = s.tempGuard.previousPACEnable
		oldCancel = s.tempGuard.cancel
	}
	s.tempGuardMu.Unlock()
	if oldCancel != nil {
		oldCancel()
	}

	pacTempEnabled := false
	if !prevPAC {
		if err := s.setPACForGuard(&cfg, true); err != nil {
			writeJSON(w, http.StatusPreconditionFailed, map[string]string{
				"error": "临时开启系统 PAC 失败: " + err.Error(),
			})
			return
		}
		pacTempEnabled = true
	}

	initialStale := profile.HasDesktopStaleSessionLatch(prof.DesktopDir)
	now := time.Now()
	expiresAt := now.Add(dur)

	baseCtx := s.bgCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	guardCtx, guardCancel := context.WithCancel(baseCtx)
	s.tempGuardMu.Lock()
	s.tempGuard = tempAuthGuard{
		active:            true,
		profile:           prof.Name,
		startedAt:         now,
		expiresAt:         expiresAt,
		previousPACEnable: prevPAC,
		reason:            "Desktop 重登临时护航",
		cancel:            guardCancel,
	}
	s.tempGuardMu.Unlock()

	desktopDir := prof.DesktopDir
	s.goBG(func(bgCtx context.Context) {
		ticker := time.NewTicker(tempAuthGuardPollInterval)
		defer ticker.Stop()
		timer := time.NewTimer(dur)
		defer timer.Stop()
		for {
			select {
			case <-bgCtx.Done():
				return
			case <-guardCtx.Done():
				return
			case <-timer.C:
				s.finishTempAuthGuard("timeout")
				return
			case <-ticker.C:
				if initialStale && !profile.HasDesktopStaleSessionLatch(desktopDir) {
					s.finishTempAuthGuard("stale_latch_cleared")
					return
				}
			}
		}
	})

	focused, launchedPID, focusErr := s.focusOrLaunchDesktopForRelogin(r.Context(), &cfg, prof)
	msg := "已开启临时 PAC 护航，请在 Claude Desktop 内点击「Sign in again」完成重登；完成后自动关闭 PAC 还原原状。"
	if !pacTempEnabled && prevPAC {
		msg = "系统 PAC 原已开启，已聚焦 Claude Desktop，请在窗口内点击「Sign in again」完成重登。"
	}
	if focusErr != nil {
		msg += "（聚焦窗口失败，请手动切至 Claude Desktop：" + focusErr.Error() + "）"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                      true,
		"guard":                   s.tempAuthGuardSnapshot(),
		"pac_temporarily_enabled": pacTempEnabled,
		"desktop_focused":         focused,
		"launched_pid":            launchedPID,
		"message":                 msg,
	})
}

func (s *Server) handleDesktopReloginCancel(w http.ResponseWriter, _ *http.Request) {
	wasActive, pacRestored := s.finishTempAuthGuard("manual_cancel")
	msg := "当前无活跃的临时护航窗口"
	if wasActive && pacRestored {
		msg = "已结束临时护航并自动还原关闭系统 PAC"
	} else if wasActive {
		msg = "已结束临时护航（系统 PAC 原先已开启，保持不变）"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"was_active":   wasActive,
		"pac_restored": pacRestored,
		"guard":        s.tempAuthGuardSnapshot(),
		"message":      msg,
	})
}

func (s *Server) handleOpenClipboardOAuth(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL     string `json:"url"`
		Profile string `json:"profile"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	rawURL := strings.TrimSpace(body.URL)
	if rawURL == "" {
		clip, err := s.readClipboardForAuth()
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		rawURL = strings.TrimSpace(clip)
	}
	// Take only the first non-empty line in case clipboard has trailing text.
	if i := strings.IndexAny(rawURL, "\r\n"); i >= 0 {
		rawURL = strings.TrimSpace(rawURL[:i])
	}
	if rawURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "剪贴板为空，请先复制 AI 登录/OAuth 链接"})
		return
	}
	cfg := s.configSnapshot()
	profName := strings.TrimSpace(body.Profile)
	if profName == "" {
		profName = cfg.ActiveProfile
	}
	routeCfg := cfg
	routeCfg.ActiveProfile = profName
	ok, reason := host.IsIsolatedAIURL(&routeCfg, rawURL)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("已拒绝：剪贴板内容不是受护 AI/OAuth 链接（%s）", reason),
		})
		return
	}
	dec := host.DecideBrowserRoute(&routeCfg, rawURL, s.resolveFallbackForConfig(&routeCfg))
	s.routerHist.Record(dec)
	browserName, pid, err := s.openIsolatedURL(r.Context(), &cfg, profName, rawURL)
	if err != nil {
		writeJSON(w, http.StatusPreconditionFailed, map[string]string{"error": err.Error()})
		return
	}
	profile.TouchLastUsed(profName)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"sanitized_url": dec.SanitizedURL,
		"reason":        dec.Reason,
		"profile":       profName,
		"browser":       browserName,
		"pid":           pid,
	})
}
