package daemon

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/profile"
)

type desktopSwapState struct {
	WasRunning   bool
	Profile      string
	StoppedCount int
}

func (s *Server) effectiveCLIToolsEnv(cfg *config.Config) clitools.EnvOptions {
	o := s.cliToolsEnv
	if o.HomeDir == "" && s.integrationsEnv.HomeDir != "" {
		o.HomeDir = s.integrationsEnv.HomeDir
	}
	if o.ClaudeBinPath == "" && s.integrationsEnv.ClaudeBinPath != "" {
		o.ClaudeBinPath = s.integrationsEnv.ClaudeBinPath
	}
	if o.ClaudeCLIPath == "" && cfg != nil && strings.TrimSpace(cfg.Binaries.ClaudeCLIPath) != "" {
		o.ClaudeCLIPath = strings.TrimSpace(cfg.Binaries.ClaudeCLIPath)
	}
	if !s.customHome && o.ClaudeDesktopAppPath == "" && cfg != nil && strings.TrimSpace(cfg.Binaries.ClaudeDesktopApp) != "" {
		o.ClaudeDesktopAppPath = strings.TrimSpace(cfg.Binaries.ClaudeDesktopApp)
	}
	if o.HTTPProxyURL == "" && s.httpLn != nil && s.gate != nil && s.gate.Snapshot().Open {
		o.HTTPProxyURL = "http://" + s.HTTPProxyAddr()
	}
	return o.Resolved()
}

func (s *Server) cliToolsCheckLoop(ctx context.Context) {
	cfg := s.configSnapshot()
	s.cliTools.CachedList(s.effectiveCLIToolsEnv(&cfg))

	initial := time.NewTimer(3 * time.Second)
	select {
	case <-ctx.Done():
		initial.Stop()
		return
	case <-initial.C:
	}

	runCheck := func() {
		cfg := s.configSnapshot()
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		s.cliTools.CheckAll(cctx, s.effectiveCLIToolsEnv(&cfg), true)
	}
	runCheck()

	ticker := time.NewTicker(clitools.DefaultCacheTTL)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCheck()
		}
	}
}

func (s *Server) handleCLIToolsGet(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	env := s.effectiveCLIToolsEnv(&cfg)
	refresh := r.URL.Query().Get("refresh") == "1"
	var (
		list    []clitools.ToolStatus
		summary clitools.UpdateSummary
	)
	if refresh {
		cctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		list, summary = s.cliTools.CheckAll(cctx, env, true)
	} else {
		list, summary = s.cliTools.CachedList(env)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"tools":      list,
		"summary":    summary,
		"checked_at": summary.CheckedAt,
	})
}

func (s *Server) handleCLIToolsCheck(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	env := s.effectiveCLIToolsEnv(&cfg)
	cctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	list, summary := s.cliTools.CheckAll(cctx, env, true)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"tools":      list,
		"summary":    summary,
		"checked_at": summary.CheckedAt,
	})
}

func (s *Server) handleCLIToolsUpgrade(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Tool string `json:"tool"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	rawTool := strings.TrimSpace(body.Tool)
	if rawTool == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少 tool 参数（可选: claude-desktop, claude, codex, gemini, all）"})
		return
	}

	var targets []clitools.ToolID
	isAll := strings.EqualFold(rawTool, "all")
	if isAll {
		targets = append(targets, clitools.AllTools...)
	} else if id, ok := clitools.ParseToolID(rawTool); ok {
		targets = []clitools.ToolID{id}
	} else {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知 CLI 工具: " + body.Tool})
		return
	}

	cfg := s.configSnapshot()
	env := s.effectiveCLIToolsEnv(&cfg)
	var beforeList []clitools.ToolStatus
	if isAll {
		beforeList, _ = s.cliTools.CachedList(env)
	}

	byID := map[clitools.ToolID]clitools.ToolStatus{}
	for _, item := range beforeList {
		byID[item.ID] = item
	}

	results := make([]clitools.UpgradeResult, 0, len(targets))
	for _, id := range targets {
		if isAll {
			cur := byID[id]
			if !cur.Installed {
				results = append(results, clitools.UpgradeResult{
					ID:      id,
					Name:    cur.Name,
					OK:      true,
					Message: "未安装，已跳过",
				})
				continue
			}
			if !cur.CanUpgrade {
				results = append(results, clitools.UpgradeResult{
					ID:      id,
					Name:    cur.Name,
					OK:      true,
					Message: cur.Note,
				})
				continue
			}
			if cur.LatestVersion != "" && !cur.UpdateAvailable {
				results = append(results, clitools.UpgradeResult{
					ID:          id,
					Name:        cur.Name,
					OK:          true,
					FromVersion: cur.CurrentVersion,
					ToVersion:   cur.CurrentVersion,
					Message:     cur.Name + " 已是最新版本 " + cur.CurrentVersion + "，已跳过",
				})
				continue
			}
			if id == clitools.ToolClaudeDesktop && !s.customHome {
				c := s.configSnapshot()
				if rep := host.InspectRunningDesktop(&c); len(rep.Processes) > 0 {
					results = append(results, clitools.UpgradeResult{
						ID:          id,
						Name:        cur.Name,
						OK:          true,
						FromVersion: cur.CurrentVersion,
						ToVersion:   cur.CurrentVersion,
						Message:     "Claude Desktop 正在运行，为防打断当前会话请单独点击 Claude Desktop 卡片上的「立即升级」",
					})
					continue
				}
			}
		}

		var hooks clitools.UpgradeHooks
		switch id {
		case clitools.ToolClaude:
			hooks.PreHook = func(clitools.EnvOptions) any {
				s.integMu.Lock()
				defer s.integMu.Unlock()
				c := s.configSnapshot()
				return integrations.InspectClaudeCLI(&c, s.integrationEnv()).Integrated
			}
			hooks.PostHook = func(_ clitools.EnvOptions, state any, res *clitools.UpgradeResult) {
				wasIntegrated, _ := state.(bool)
				if !wasIntegrated {
					return
				}
				s.integMu.Lock()
				defer s.integMu.Unlock()
				c := s.configSnapshot()
				intEnv := s.integrationEnv()
				if !integrations.InspectClaudeCLI(&c, intEnv).Integrated {
					applyRes := integrations.ApplyClaudeCLI(&c, intEnv)
					if applyRes.OK {
						res.WrapperRestored = true
						res.Message += "（已自动恢复 PeaceClaude 静态 IP 包装器）"
					} else {
						res.OK = false
						res.Message += "（警告：恢复 PeaceClaude 包装器失败：" + applyRes.Message + "）"
					}
				}
			}
		case clitools.ToolClaudeDesktop:
			hooks.PreSwapHook = func(clitools.EnvOptions) (any, error) {
				if s.customHome {
					return desktopSwapState{}, nil
				}
				c := s.configSnapshot()
				rep := host.InspectRunningDesktop(&c)
				if len(rep.Processes) == 0 {
					return desktopSwapState{Profile: c.ActiveProfile}, nil
				}
				targetProf := c.ActiveProfile
				profs, _ := profile.List(&c)
				var pids []string
				for _, proc := range rep.Processes {
					pids = append(pids, proc.PID)
					raw := proc.RawCommand
					if raw == "" {
						raw = proc.Command
					}
					for _, p := range profs {
						if p.DesktopDir != "" && strings.Contains(raw, "--user-data-dir="+p.DesktopDir) {
							targetProf = p.Name
							break
						}
					}
				}
				stopped := launcher.TerminatePIDs(pids, 6*time.Second)
				return desktopSwapState{
					WasRunning:   true,
					Profile:      targetProf,
					StoppedCount: stopped,
				}, nil
			}
			hooks.PostHook = func(_ clitools.EnvOptions, state any, res *clitools.UpgradeResult) {
				sw, ok := state.(desktopSwapState)
				if !ok || !sw.WasRunning || !res.OK || s.customHome {
					return
				}
				c := s.configSnapshot()
				lctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				spec, pid, _, err := launcher.LaunchDesktopWithOptions(lctx, &c, s.selfBin, sw.Profile, launcher.DesktopLaunchOptions{
					ExclusiveSwitch: c.Identity.SingleActiveDesktop,
				})
				if err != nil {
					res.Message += fmt.Sprintf("（警告：新版本已安装，但自动重拉隔离窗口失败：%v，请手动点击「启动 Desktop」）", err)
					return
				}
				res.Message += fmt.Sprintf("（已自动重启隔离窗口：档案 %s · PID %d）", spec.Profile, pid)
			}
		}

		res, err := s.cliTools.UpgradeWithHooks(r.Context(), env, id, hooks)
		if err != nil {
			if errors.Is(err, clitools.ErrUpgradeInProgress) && !isAll {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			results = append(results, clitools.UpgradeResult{
				ID:      id,
				Name:    string(id),
				OK:      false,
				Message: err.Error(),
			})
			continue
		}
		results = append(results, res)
	}

	tools, summary := s.cliTools.CachedList(env)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"results": results,
		"tools":   tools,
		"summary": summary,
	})
}
