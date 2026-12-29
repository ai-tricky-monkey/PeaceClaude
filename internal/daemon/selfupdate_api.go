package daemon

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/selfupdate"
	"peaceclaude/internal/version"
)

func (s *Server) effectiveSelfUpdateEnv(cfg *config.Config) selfupdate.EnvOptions {
	o := s.selfUpdateEnv
	if o.BaseDir == "" {
		o.BaseDir = s.effectiveBaseDir()
	}
	if o.CurrentVersion == "" {
		o.CurrentVersion = version.Version
	}
	if o.CurrentCommit == "" {
		o.CurrentCommit = version.Commit
	}
	if o.TargetBinary == "" {
		s.mu.RLock()
		o.TargetBinary = s.selfBin
		s.mu.RUnlock()
	}
	if !s.customHome {
		o.CustomHome = false
	} else {
		o.CustomHome = true
		if o.ReleasesAPIURL == "" {
			if v := strings.TrimSpace(os.Getenv("PEACECLAUDE_UPDATES_API_URL")); v != "" {
				o.ReleasesAPIURL = v
			}
		}
		if os.Getenv("PEACECLAUDE_ALLOW_INSECURE_TEST_UPDATES") == "1" {
			o.AllowInsecureTestURLs = true
		}
		if os.Getenv("PEACECLAUDE_SKIP_APP_REFRESH") == "1" {
			o.SkipAppRefresh = true
		}
	}
	if o.HTTPProxyURL == "" && s.httpLn != nil && s.gate != nil && s.gate.Snapshot().Open {
		o.HTTPProxyURL = "http://" + s.HTTPProxyAddr()
	}
	_ = cfg
	return o
}

func (s *Server) selfUpdateCheckLoop(ctx context.Context) {
	initial := time.NewTimer(10 * time.Second)
	select {
	case <-ctx.Done():
		initial.Stop()
		return
	case <-initial.C:
	}

	runCheck := func() {
		cfg := s.configSnapshot()
		cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		st, err := s.selfUpdate.Check(cctx, s.effectiveSelfUpdateEnv(&cfg))
		if err != nil {
			log.Printf("[self-update] background check skipped: %v", err)
			return
		}
		if st.UpdateAvailable {
			log.Printf("[self-update] new release detected: v%s (current v%s, notify=%t)", st.LatestVersion, st.CurrentVersion, st.ShouldNotify)
		}
	}
	runCheck()

	ticker := time.NewTicker(selfupdate.DefaultCheckInterval)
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

func (s *Server) handleSelfUpdateGet(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	env := s.effectiveSelfUpdateEnv(&cfg)
	if r.URL.Query().Get("refresh") == "1" {
		cctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		st, err := s.selfUpdate.Check(cctx, env)
		resp := map[string]any{
			"ok":     err == nil,
			"status": st,
		}
		if err != nil {
			resp["error"] = err.Error()
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"status": s.selfUpdate.Status(env),
	})
}

func (s *Server) handleSelfUpdateCheck(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	env := s.effectiveSelfUpdateEnv(&cfg)
	cctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	st, err := s.selfUpdate.Check(cctx, env)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     false,
			"error":  err.Error(),
			"status": st,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"status": st,
	})
}

func (s *Server) handleSelfUpdateDismiss(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Action  string `json:"action"`
		Version string `json:"version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	env := s.effectiveSelfUpdateEnv(&cfg)
	st, err := s.selfUpdate.Dismiss(env, body.Action, body.Version)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":     false,
			"error":  err.Error(),
			"status": st,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"status": st,
	})
}

func (s *Server) handleSelfUpdateApply(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Force bool `json:"force"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	env := s.effectiveSelfUpdateEnv(&cfg)
	env.ForceReinstall = body.Force
	cur := s.selfUpdate.Status(env)
	if cur.Progress.Running {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"started":         false,
			"already_running": true,
			"status":          cur,
		})
		return
	}

	initMsg := "正在启动升级任务…"
	if body.Force {
		initMsg = "正在准备重新安装当前版本…"
	}
	s.selfUpdate.SetProgress("checking", initMsg, true)
	go func() {
		uctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
		defer cancel()
		res, err := s.selfUpdate.Apply(uctx, env)
		if err != nil {
			log.Printf("[self-update] apply failed: %v", err)
			return
		}
		if res.Action != "restart_required" {
			log.Printf("[self-update] apply finished with action=%s msg=%s", res.Action, res.Message)
			return
		}

		// Transition into smooth self-restart so the freshly replaced binary takes over.
		targetBin := strings.TrimSpace(res.TargetBinary)
		if targetBin == "" {
			s.mu.RLock()
			targetBin = s.selfBin
			s.mu.RUnlock()
		}
		st := launcher.InspectLaunchAgentStatus(&cfg, true, os.Getpid())
		managedBy := "detached"
		if launcher.CanManageHostLaunchAgent() {
			if runtime.GOOS == "darwin" && st.LaunchAgentLoaded && st.LaunchAgentValid {
				managedBy = "launchd"
			} else if runtime.GOOS == "linux" && st.LaunchAgentLoaded {
				managedBy = "systemd"
			}
		}

		s.selfUpdate.SetProgress("restarting", "新版本已就绪，正在平滑重启安全网关…", true)
		s.selfUpdate.MarkRestarted(env)

		if !s.restarting.CompareAndSwap(false, true) {
			return
		}
		time.Sleep(250 * time.Millisecond)

		if s.restartHook != nil {
			s.restartHook(context.Background(), managedBy)
			return
		}
		if os.Getenv("PEACECLAUDE_DISABLE_SELF_RESTART") == "1" {
			dctx, dcancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer dcancel()
			s.Shutdown(dctx)
			return
		}
		if err := launcher.TriggerSelfRestart(&cfg, targetBin, managedBy); err != nil {
			log.Printf("[self-update] TriggerSelfRestart(%s) failed: %v", managedBy, err)
			if managedBy == "launchd" {
				dctx, dcancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer dcancel()
				s.Shutdown(dctx)
				return
			}
			s.restarting.Store(false)
			s.selfUpdate.SetProgress("failed", "新版本已替换完成，但自动重启失败，请手动执行 peaceclaude service restart", false)
		}
	}()

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"started": true,
		"old_pid": os.Getpid(),
		"status":  s.selfUpdate.Status(env),
	})
}

func (s *Server) handleSelfUpdateOpenUpdatesDir(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	dir := selfupdate.UpdatesDir(s.effectiveBaseDir())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", dir)
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"path":  dir,
			"error": "无法自动打开文件夹，请手动前往: " + dir,
		})
		return
	}
	go func() { _ = cmd.Wait() }()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"path": dir,
	})
}
