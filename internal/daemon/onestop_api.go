package daemon

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/multiprofile"
	"peaceclaude/internal/onestop"
	"peaceclaude/internal/policy"
	"peaceclaude/internal/profile"
)

func (s *Server) effectiveOneStopEnv(cfg *config.Config) onestop.InstallerEnv {
	o := s.oneStopEnv
	if o.HomeDir == "" {
		o.HomeDir = s.effectiveProductHome()
	}
	if o.AppsDir == "" && s.customHome {
		o.AppsDir = filepath.Join(s.effectiveBaseDir(), "Applications")
	}
	if o.HTTPProxyURL == "" && s.httpLn != nil && s.gate != nil && s.gate.Snapshot().Open {
		o.HTTPProxyURL = "http://" + s.HTTPProxyAddr()
	}
	_ = cfg
	return o
}

func (s *Server) oneStopCallbacks() onestop.ConfigCallbacks {
	return onestop.ConfigCallbacks{
		EnablePack: func(packID string) error {
			if !policy.IsValidProviderPack(packID) {
				return fmt.Errorf("未知安全域包: %s", packID)
			}
			s.mu.Lock()
			next := *s.cfg
			cur := slices.Clone(next.Shield.EnabledProviderPacks)
			if !slices.Contains(cur, packID) {
				cur = append(cur, packID)
			}
			next.Shield.EnabledProviderPacks = cur
			err := s.saveConfig(&next)
			if err == nil {
				s.swapConfigLocked(next)
			}
			s.mu.Unlock()
			if err != nil {
				return err
			}
			s.goBG(s.syncNativeBrowserShield)
			s.goBG(func(context.Context) { s.refreshSystemBrowserPAC() })
			return nil
		},
		EnsureIsolation: func(productID string) (string, error) {
			cfg := s.configSnapshot()
			home := s.effectiveProductHome()
			prod, ok := multiprofile.ParseProduct(productID)
			if !ok {
				return "", fmt.Errorf("未知产品: %s", productID)
			}
			if prod == "claude" {
				name := strings.TrimSpace(cfg.ActiveProfile)
				if name == "" {
					name = "default"
				}
				p, err := profile.Ensure(&cfg, name, "One-stop setup profile")
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("已初始化 Claude 隔离档案 @%s (%s)", p.Name, p.Dir), nil
			}
			spec, ok := multiprofile.Spec(home, prod)
			if !ok {
				return fmt.Sprintf("已跳过 %s 隔离目录初始化", productID), nil
			}
			if spec.SupportsMultiProfile {
				activeName := multiprofile.ActiveProfileName(&cfg, prod)
				if activeName == "" || activeName == "default" {
					if spec.NativeDir != "" {
						_ = os.MkdirAll(spec.NativeDir, 0o700)
					}
					if spec.ProfilesRoot != "" {
						_ = os.MkdirAll(spec.ProfilesRoot, 0o700)
					}
					return fmt.Sprintf("已就绪 %s 隔离根目录 (%s)", spec.Name, spec.ProfilesRoot), nil
				}
				p, err := multiprofile.Create(&cfg, home, prod, activeName, "", "")
				if err != nil && !strings.Contains(err.Error(), "已存在") {
					return "", err
				}
				if p.Path != "" {
					return fmt.Sprintf("已确认 %s 隔离档案 @%s (%s)", spec.Name, p.Name, p.Path), nil
				}
			}
			return fmt.Sprintf("%s 使用本机原生配置目录并由安全域包护航 (%s)", spec.Name, spec.NativeDir), nil
		},
		ApplyClaudePrivacy: func() (string, error) {
			t := true
			s.mu.Lock()
			next := *s.cfg
			next.Shield.ClaudeCodePrivacy.DisableTelemetry = &t
			next.Shield.ClaudeCodePrivacy.DisableErrorReporting = &t
			next.Shield.ClaudeCodePrivacy.DisableFeedbackSurvey = &t
			next.Shield.ClaudeCodePrivacy.DisableFeedbackCommand = &t
			next.Shield.ClaudeCodePrivacy.DisableBugCommand = &t
			next.Shield.ClaudeCodePrivacy.DisableNonessentialTraffic = true
			next.Shield.ClaudeCodePrivacy.StripHostFingerprints = &t
			next.Shield.ClaudeCodePrivacy.DenySensitiveFiles = &t
			err := s.saveConfig(&next)
			if err == nil {
				s.swapConfigLocked(next)
			}
			s.mu.Unlock()
			if err != nil {
				return "", err
			}
			rep, syncErr := profile.ApplyClaudeCodePrivacySettings(&next)
			s.invalidateExposureCache()
			if syncErr != nil {
				return "", syncErr
			}
			return fmt.Sprintf("已启用全套推荐隐私防采集开关与 sensitive deny 规则（已同步 %d 个隔离档案）", rep.Synced), nil
		},
		EnsureClaudeCLIWrapper: func() (string, error) {
			cfg := s.configSnapshot()
			cliEnv := s.effectiveCLIToolsEnv(&cfg)
			ct := clitools.InspectTool(cliEnv, clitools.ToolClaude)
			if !ct.Installed {
				return "未检测到 claude CLI，已跳过包装器挂载", nil
			}
			s.integMu.Lock()
			defer s.integMu.Unlock()
			res := integrations.ApplyClaudeCLI(&cfg, s.integrationEnv())
			if !res.OK {
				if len(res.Warnings) > 0 {
					return "", fmt.Errorf("%s", strings.Join(res.Warnings, "; "))
				}
				return "", fmt.Errorf("挂载 Claude CLI 包装器失败")
			}
			return "已确认 Claude Code CLI 静态出口包装器就绪", nil
		},
		EnsureBrowserRouter: func() (bool, bool, string, error) {
			if runtime.GOOS != "darwin" {
				return false, false, "当前系统不支持 macOS 智能浏览器路由，已跳过", nil
			}
			cur := s.detectDefaultBrowser()
			if strings.EqualFold(cur, host.PeaceClaudeBundleID) {
				return true, false, "PeaceClaude 已是系统默认路由浏览器（Desktop 登录自动进隔离 Chrome）", nil
			}
			if s.customHome {
				return false, true, "沙盒模式已跳过修改真实 macOS 默认浏览器（实机使用时将一键发起切换）", nil
			}
			if _, err := s.ensureLauncherAppInstalled(); err != nil {
				return false, false, "", err
			}
			cfg := s.configSnapshot()
			installed := s.discoverBrowsers()
			if cur != "" && !strings.EqualFold(cur, host.PeaceClaudeBundleID) && cfg.BrowserRouter.FallbackBrowserBundle == "" {
				fb := host.ResolveFallbackBrowser(&cfg, installed, cur)
				if fb.BundleID != "" && !strings.EqualFold(fb.BundleID, host.PeaceClaudeBundleID) {
					s.mu.Lock()
					next := *s.cfg
					next.BrowserRouter.FallbackBrowserBundle = fb.BundleID
					next.BrowserRouter.FallbackBrowserName = fb.Name
					next.BrowserRouter.FallbackBrowserApp = fb.AppPath
					if s.saveConfig(&next) == nil {
						s.swapConfigLocked(next)
					}
					s.mu.Unlock()
				}
			}
			if err := s.setDefaultBrowser(host.PeaceClaudeBundleID); err != nil {
				return false, false, "", err
			}
			return false, true, "已发起系统默认浏览器切换请求；若弹出 macOS 确认窗，请点击「使用 PeaceClaude」", nil
		},
		WireInstalledWorkbenches: func(products []string) (string, error) {
			cfg := s.configSnapshot()
			intEnv := s.integrationEnv()
			statuses := integrations.Status(&cfg, intEnv)
			var targets []integrations.ClientID
			for _, st := range statuses {
				if (st.ID == integrations.ClientOrca || st.ID == integrations.ClientT3Code) && st.Status != "not_installed" {
					targets = append(targets, st.ID)
				}
			}
			if len(targets) == 0 {
				return "未检测到已安装的 Orca 或 T3 Code 工作台，已跳过自动联动", nil
			}
			var provs []string
			for _, p := range products {
				switch p {
				case onestop.ProductClaude:
					provs = append(provs, "claude")
				case onestop.ProductCodex:
					provs = append(provs, "codex")
				case onestop.ProductAntigravity:
					provs = append(provs, "antigravity")
				case onestop.ProductCursor:
					provs = append(provs, "cursor")
				}
			}
			s.integMu.Lock()
			defer s.integMu.Unlock()
			ao := integrations.ApplyOptions{Providers: provs, RestartApp: false, Timezone: s.gateTimezone()}
			var wired []string
			for _, cid := range targets {
				res := s.applyOne(&cfg, intEnv, cid, ao, true)
				if res.OK {
					wired = append(wired, string(cid))
				}
			}
			if len(wired) == 0 {
				return "未需要变更工作台配置，已跳过", nil
			}
			return fmt.Sprintf("已将所选产品同步至工作台：%s", strings.Join(wired, "、")), nil
		},
		InspectProductConfigState: func(productID string) onestop.ProductConfigState {
			cfg := s.configSnapshot()
			home := s.effectiveProductHome()
			enabledPacks := policy.EnabledPackSet(&cfg)
			packID := productID
			if productID == onestop.ProductCodex {
				packID = "openai"
			}
			isoReady := false
			if productID == onestop.ProductClaude {
				name := strings.TrimSpace(cfg.ActiveProfile)
				if name == "" {
					name = "default"
				}
				if _, err := profile.Load(&cfg, name); err == nil {
					isoReady = true
				}
			} else if spec, ok := multiprofile.Spec(home, productID); ok {
				if spec.ProfilesRoot != "" {
					if fi, err := os.Stat(spec.ProfilesRoot); err == nil && fi.IsDir() {
						isoReady = true
					}
				} else if spec.NativeDir != "" {
					if fi, err := os.Stat(spec.NativeDir); err == nil && fi.IsDir() {
						isoReady = true
					}
				}
			}
			exp := s.cachedExposure(&cfg, false)
			privReady := exp.PrivacyEnabledCount >= 7
			routerReady := runtime.GOOS == "darwin" && strings.EqualFold(s.detectDefaultBrowser(), host.PeaceClaudeBundleID)
			return onestop.ProductConfigState{
				PackID:         packID,
				PackEnabled:    enabledPacks[packID],
				IsolationReady: isoReady,
				PrivacyReady:   privReady,
				RouterReady:    routerReady,
			}
		},
	}
}

func (s *Server) handleOneStopCatalog(w http.ResponseWriter, _ *http.Request) {
	cfg := s.configSnapshot()
	items := s.oneStop.Catalog(s.effectiveOneStopEnv(&cfg), s.oneStopCallbacks())
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"products": items,
		"job":      s.oneStop.Status(),
	})
}

func (s *Server) handleOneStopStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":  true,
		"job": s.oneStop.Status(),
	})
}

func (s *Server) handleOneStopStart(w http.ResponseWriter, r *http.Request) {
	var body onestop.StartRequest
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	baseCtx := s.bgCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	snap, err := s.oneStop.Start(baseCtx, body, s.effectiveOneStopEnv(&cfg), s.oneStopCallbacks())
	if err != nil {
		code := http.StatusBadRequest
		if snap.Status == "running" {
			code = http.StatusConflict
		}
		writeJSON(w, code, map[string]any{
			"ok":    false,
			"error": err.Error(),
			"job":   snap,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":  true,
		"job": snap,
	})
}

func (s *Server) handleOneStopCancel(w http.ResponseWriter, _ *http.Request) {
	canceled := s.oneStop.Cancel()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"canceled": canceled,
		"job":      s.oneStop.Status(),
	})
}

func (s *Server) handleOneStopRetry(w http.ResponseWriter, _ *http.Request) {
	cfg := s.configSnapshot()
	baseCtx := s.bgCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	snap, err := s.oneStop.RetryFailed(baseCtx, s.effectiveOneStopEnv(&cfg), s.oneStopCallbacks())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": err.Error(),
			"job":   snap,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":  true,
		"job": snap,
	})
}

func (s *Server) handleOneStopLaunch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "仅支持 POST 请求"})
		return
	}
	var body struct {
		Product string `json:"product"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	id, ok := onestop.ParseProduct(body.Product)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("不支持的 AI 产品: %s（支持 claude / codex / antigravity / cursor）", body.Product),
		})
		return
	}
	if id == onestop.ProductClaude {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "Claude Desktop 请通过 /api/launch/desktop 启动，以保持账号隔离与防串号护航",
		})
		return
	}
	cfg := s.configSnapshot()
	env := s.effectiveOneStopEnv(&cfg)
	var (
		st  onestop.DesktopStatus
		err error
	)
	if s.customHome && env.RunCmdFn == nil {
		st = onestop.InspectDesktop(env, id)
		if !st.Installed || strings.TrimSpace(st.Path) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"ok":    false,
				"error": fmt.Sprintf("尚未检测到已安装的 %s，请先执行一站式安装", st.AppName),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"product":  id,
			"app_name": st.AppName,
			"path":     st.Path,
			"version":  st.Version,
			"message":  fmt.Sprintf("已校验 %s（沙盒模式未拉起真实应用）", st.AppName),
		})
		return
	}
	st, err = onestop.LaunchDesktopApp(r.Context(), env, id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	ver := ""
	if st.Version != "" {
		ver = " v" + st.Version
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"product":  id,
		"app_name": st.AppName,
		"path":     st.Path,
		"version":  st.Version,
		"message":  fmt.Sprintf("已启动 %s%s", strings.TrimSuffix(st.AppName, ".app"), ver),
	})
}
