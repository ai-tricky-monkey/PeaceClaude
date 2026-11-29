package daemon

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
	"peaceclaude/internal/integrations"
)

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
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少 tool 参数（可选: claude, codex, gemini, all）"})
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
		}

		var preHook func(clitools.EnvOptions) any
		var postHook func(clitools.EnvOptions, any, *clitools.UpgradeResult)
		if id == clitools.ToolClaude {
			preHook = func(clitools.EnvOptions) any {
				s.integMu.Lock()
				defer s.integMu.Unlock()
				c := s.configSnapshot()
				return integrations.InspectClaudeCLI(&c, s.integrationEnv()).Integrated
			}
			postHook = func(_ clitools.EnvOptions, state any, res *clitools.UpgradeResult) {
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
		}

		res, err := s.cliTools.Upgrade(r.Context(), env, id, preHook, postHook)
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
