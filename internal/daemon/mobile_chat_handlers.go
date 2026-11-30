package daemon

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/chat"
	"peaceclaude/internal/profile"
)

func (s *Server) registerMobileChatRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/mobile/api/chat/options", s.withMobileAuth(s.handleMobileChatOptions))
	mux.HandleFunc("/mobile/api/chat/sessions", s.withMobileAuth(s.handleMobileChatSessions))
	mux.HandleFunc("/mobile/api/chat/sessions/detail", s.withMobileAuth(s.handleMobileChatSessionDetail))
	mux.HandleFunc("/mobile/api/chat/send", s.withMobileAuth(s.handleMobileChatSend))
	mux.HandleFunc("/mobile/api/chat/runs/cancel", s.withMobileAuth(s.handleMobileChatCancel))
	mux.HandleFunc("/mobile/api/chat/media", s.withMobileAuth(s.handleMobileChatMedia))
}

func (s *Server) resolveMobileChatProfile(rawProfile string) (profile.Profile, error) {
	cfg := s.configSnapshot()
	name := strings.TrimSpace(rawProfile)
	if name == "" {
		name = cfg.ActiveProfile
	}
	if name == cfg.ActiveProfile || name == "" || name == "default" {
		p, err := profile.Ensure(&cfg, name, "")
		if err != nil {
			return profile.Profile{}, err
		}
		return *p, nil
	}
	p, err := profile.Load(&cfg, name)
	if err != nil {
		return profile.Profile{}, err
	}
	return *p, nil
}

func (s *Server) handleMobileChatOptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	prof, err := s.resolveMobileChatProfile(r.URL.Query().Get("profile"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	_, workspaces, _ := chat.ListSessions(prof.CLIConfigDir, prof.Name, "", "", 40)
	var cliAvailable bool
	if s.chatRunner != nil && s.chatRunner.FindBinary != nil {
		cfg := s.configSnapshot()
		bin, _ := s.chatRunner.FindBinary(&cfg)
		cliAvailable = strings.TrimSpace(bin) != ""
	}

	gateSnap := s.gate.Snapshot()
	var activeRuns []chat.ActiveRunInfo
	if s.chatRunner != nil {
		activeRuns = s.chatRunner.ActiveRuns()
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"active_profile":   prof.Name,
		"claude_cli_ready": cliAvailable,
		"gate_open":        gateSnap.Open,
		"default_cwd":      chat.DefaultMobileWorkspace(),
		"workspaces":       workspaces,
		"active_runs":      activeRuns,
		"models": []map[string]string{
			{"id": "default", "label": "默认配置", "desc": "跟随当前隔离档案设置"},
			{"id": "opus", "label": "Claude Opus", "desc": "最高推理深度与复杂代码架构"},
			{"id": "sonnet", "label": "Claude Sonnet", "desc": "均衡响应速度与工程能力"},
			{"id": "haiku", "label": "Claude Haiku", "desc": "极速轻量问答与日常检索"},
		},
		"efforts": []map[string]string{
			{"id": "low", "label": "Low · 快速"},
			{"id": "medium", "label": "Medium · 均衡"},
			{"id": "high", "label": "High · 深度"},
			{"id": "xhigh", "label": "xHigh · 极深"},
			{"id": "max", "label": "Max · 极限"},
		},
		"permission_modes": []map[string]any{
			{"id": "plan", "label": "Plan · 只读规划", "desc": "仅分析与制定方案，不改写文件或执行命令", "dangerous": false},
			{"id": "default", "label": "Default · 提问拦截", "desc": "安全问答与基础只读，受限工具在 -p 下自动受控", "dangerous": false},
			{"id": "acceptEdits", "label": "Accept Edits · 自动编辑", "desc": "允许直接修改工作区文件，危险命令仍受限", "dangerous": false},
			{"id": "auto", "label": "Auto · 智能审批", "desc": "由 Claude CLI 分类器自动判断是否放行", "dangerous": false},
			{"id": "bypassPermissions", "label": "Bypass · 全放行模式", "desc": "跳过所有权限与命令确认（高风险：直接读写与执行命令）", "dangerous": true},
		},
	})
}

func (s *Server) handleMobileChatSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	prof, err := s.resolveMobileChatProfile(r.URL.Query().Get("profile"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	limit := 40
	if rawLim := strings.TrimSpace(r.URL.Query().Get("limit")); rawLim != "" {
		if n, perr := strconv.Atoi(rawLim); perr == nil && n > 0 {
			limit = n
		}
	}
	q := r.URL.Query().Get("q")
	cwd := r.URL.Query().Get("cwd")

	sessions, workspaces, err := chat.ListSessions(prof.CLIConfigDir, prof.Name, q, cwd, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	var activeRuns []chat.ActiveRunInfo
	runningSet := map[string]bool{}
	if s.chatRunner != nil {
		activeRuns = s.chatRunner.ActiveRuns()
		for _, ar := range activeRuns {
			if ar.SessionID != "" {
				runningSet[ar.SessionID] = true
			}
		}
	}
	for i := range sessions {
		if runningSet[sessions[i].ID] {
			sessions[i].Running = true
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"profile":     prof.Name,
		"sessions":    sessions,
		"workspaces":  workspaces,
		"active_runs": activeRuns,
	})
}

func (s *Server) handleMobileChatSessionDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	sid := strings.TrimSpace(r.URL.Query().Get("id"))
	if !chat.ValidateSessionID(sid) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "非法的 session id"})
		return
	}
	prof, err := s.resolveMobileChatProfile(r.URL.Query().Get("profile"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	maxMsgs := 120
	if rawMax := strings.TrimSpace(r.URL.Query().Get("max_messages")); rawMax != "" {
		if n, perr := strconv.Atoi(rawMax); perr == nil && n > 0 && n <= 400 {
			maxMsgs = n
		}
	}

	detail, err := chat.GetSessionDetail(prof.CLIConfigDir, prof.Name, sid, maxMsgs)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if s.chatRunner != nil {
		for _, ar := range s.chatRunner.ActiveRuns() {
			if ar.SessionID == detail.Summary.ID {
				detail.Summary.Running = true
				break
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"profile": prof.Name,
		"detail":  detail,
	})
}

func (s *Server) handleMobileChatSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req chat.SendRequest
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if _, err := chat.BuildArgs(req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	prof, err := s.resolveMobileChatProfile(req.Profile)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if s.remoteMgr != nil {
		if fence, fenced := s.remoteMgr.IsProfileFenced(prof.Name); fenced {
			writeJSON(w, http.StatusLocked, map[string]any{
				"error":  "当前隔离档案已被远程隔离锁定（防 Split-IP）：" + fence.Reason,
				"fenced": true,
			})
			return
		}
	}

	gateSnap := s.gate.Snapshot()
	if !gateSnap.Open {
		reason := gateSnap.LockReason
		if reason == "" {
			reason = "静态出口异常或已手动熔断"
		}
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"error": "Fail-Closed 门禁已锁止，已阻断远程发起 Claude 会话：" + reason,
			"gate":  gateSnap,
		})
		return
	}

	if s.chatRunner == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "chat runner unavailable"})
		return
	}

	cfg := s.configSnapshot()
	if s.chatRunner.FindBinary != nil {
		if bin, _ := s.chatRunner.FindBinary(&cfg); strings.TrimSpace(bin) == "" {
			writeJSON(w, http.StatusFailedDependency, map[string]string{"error": "桌面端未检测到可用的原生 Claude CLI"})
			return
		}
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming unsupported"})
		return
	}

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	var sseMu sync.Mutex
	emit := func(ev chat.StreamEvent) {
		raw, merr := json.Marshal(ev)
		if merr != nil {
			return
		}
		sseMu.Lock()
		defer sseMu.Unlock()
		_, _ = w.Write([]byte("event: " + ev.Event + "\ndata: " + string(raw) + "\n\n"))
		flusher.Flush()
	}

	stopKA := make(chan struct{})
	var kaWG sync.WaitGroup
	kaWG.Add(1)
	go func() {
		defer kaWG.Done()
		ticker := time.NewTicker(12 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopKA:
				return
			case <-r.Context().Done():
				return
			case <-ticker.C:
				sseMu.Lock()
				_, _ = w.Write([]byte(": keepalive\n\n"))
				flusher.Flush()
				sseMu.Unlock()
			}
		}
	}()

	_ = s.chatRunner.RunStream(r.Context(), &cfg, &prof, gateSnap, req, emit)
	close(stopKA)
	kaWG.Wait()
}

func (s *Server) handleMobileChatCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var body struct {
		RunID string `json:"run_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	runID := strings.TrimSpace(body.RunID)
	if runID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run_id required"})
		return
	}
	cancelled := s.chatRunner != nil && s.chatRunner.Cancel(runID)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"run_id":    runID,
		"cancelled": cancelled,
	})
}

func (s *Server) handleMobileChatMedia(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	rawPath := strings.TrimSpace(r.URL.Query().Get("path"))
	if rawPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path required"})
		return
	}

	extraRoots := []string{s.baseDir, chat.DefaultMobileWorkspace()}
	absPath, contentType, err := chat.ResolveSafeMediaPath(rawPath, extraRoots)
	if err != nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
		return
	}

	f, err := os.Open(absPath)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil || st.IsDir() {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "media file unavailable"})
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, max-age=120")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, filepath.Base(absPath), st.ModTime(), f)
}
