package daemon

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"peaceclaude/internal/cloudsync"
	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/profile"
)

func newDaemonMockGitHub(login string, tok string) *httptest.Server {
	var mu sync.Mutex
	files := map[string][]byte{}
	shas := map[string]string{}
	repoCreated := false
	repoName := "peaceclaude-sync"
	seq := 0

	mux := http.NewServeMux()
	mux.HandleFunc("/login/device/code", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.FormValue("client_id") != cloudsync.DefaultGitHubClientID {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "bad_client_id"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"device_code":      "dev-code-1",
			"user_code":        "WXYZ-5678",
			"verification_uri": "https://github.com/login/device",
			"expires_in":       900,
			"interval":         1,
		})
	})
	mux.HandleFunc("/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"access_token": tok,
			"token_type":   "bearer",
			"scope":        "repo read:user",
		})
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+tok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"login": login, "name": "Cloud Tester"})
	})
	mux.HandleFunc("/user/repos", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name    string `json:"name"`
			Private bool   `json:"private"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		repoCreated = true
		repoName = body.Name
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":           body.Name,
			"full_name":      login + "/" + body.Name,
			"private":        body.Private,
			"default_branch": "main",
			"owner":          map[string]string{"login": login},
			"html_url":       "https://github.com/" + login + "/" + body.Name,
		})
	})
	mux.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/repos/"), "/", 4)
		mu.Lock()
		defer mu.Unlock()
		if len(parts) == 2 {
			if !repoCreated {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":           repoName,
				"full_name":      login + "/" + repoName,
				"private":        true,
				"default_branch": "main",
				"owner":          map[string]string{"login": login},
			})
			return
		}
		if len(parts) < 4 || parts[2] != "contents" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		rel := strings.TrimPrefix(parts[3], "/")
		switch r.Method {
		case http.MethodGet:
			if d, ok := files[rel]; ok {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"name":     filepath.Base(rel),
					"path":     rel,
					"type":     "file",
					"sha":      shas[rel],
					"size":     len(d),
					"encoding": "base64",
					"content":  base64.StdEncoding.EncodeToString(d),
				})
				return
			}
			prefix := rel + "/"
			var list []map[string]any
			seen := map[string]bool{}
			for k, d := range files {
				if !strings.HasPrefix(k, prefix) {
					continue
				}
				rest := strings.TrimPrefix(k, prefix)
				if idx := strings.IndexByte(rest, '/'); idx >= 0 {
					dn := rest[:idx]
					if !seen["d:"+dn] {
						seen["d:"+dn] = true
						list = append(list, map[string]any{"name": dn, "path": prefix + dn, "type": "dir"})
					}
				} else {
					list = append(list, map[string]any{"name": rest, "path": k, "type": "file", "sha": shas[k], "size": len(d)})
				}
			}
			if len(list) == 0 {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(list)
		case http.MethodPut:
			raw, _ := io.ReadAll(r.Body)
			var req struct {
				Content string `json:"content"`
			}
			_ = json.Unmarshal(raw, &req)
			dec, _ := base64.StdEncoding.DecodeString(req.Content)
			seq++
			sha := fmt.Sprintf("s-%d", seq)
			files[rel] = dec
			shas[rel] = sha
			_ = json.NewEncoder(w).Encode(map[string]any{"content": map[string]any{"sha": sha}})
		case http.MethodDelete:
			delete(files, rel)
			delete(shas, rel)
			_ = json.NewEncoder(w).Encode(map[string]any{"commit": map[string]any{"sha": "del"}})
		}
	})
	return httptest.NewServer(mux)
}

func TestCloudSyncAPILifecycleAndCSRF(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PEACEGATE_HOME", tmp)
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	t.Setenv("PEACECLAUDE_NO_SYS_PAC", "1")

	cfg := config.Default()
	cfg.Upstream.Address = "127.0.0.1:7897"
	srv := New(cfg, "peaceclaude")
	ghSrv := newDaemonMockGitHub("clouduser", "ghp_secret_pat_999")
	defer ghSrv.Close()
	srv.cloudSync.SetKDFIterations(10_000)
	srv.cloudSync.SetGitHubClient(cloudsync.NewGitHubClient(ghSrv.URL, ghSrv.URL, ""))
	h := srv.controlHandler()

	doPost := func(path string, body map[string]any, origin string) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18899"+path, bytes.NewReader(raw))
		req.Host = "127.0.0.1:18899"
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr
	}

	// 1. CSRF blocks cross-origin POST
	if rr := doPost("/api/cloud/auth/pat", map[string]any{"token": "ghp_secret_pat_999"}, "https://evil.example"); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin POST, got %d", rr.Code)
	}

	// 2. PAT login creates private repo & never echoes token
	rr := doPost("/api/cloud/auth/pat", map[string]any{"token": "ghp_secret_pat_999", "device_name": "DevMac"}, "http://127.0.0.1:18899")
	if rr.Code != http.StatusOK {
		t.Fatalf("PAT login failed: %d %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "ghp_secret_pat_999") {
		t.Fatalf("PAT leaked in response body: %s", rr.Body.String())
	}

	// 3. Unlock vault
	if rr := doPost("/api/cloud/vault/unlock", map[string]any{"passphrase": "pass-123", "persist_key": false}, "http://127.0.0.1:18899"); rr.Code != http.StatusOK {
		t.Fatalf("unlock failed: %d %s", rr.Code, rr.Body.String())
	}

	// 4. Sync now
	rr = doPost("/api/cloud/sync", map[string]any{"direction": "both", "claim_active": true}, "http://127.0.0.1:18899")
	if rr.Code != http.StatusOK {
		t.Fatalf("sync failed: %d %s", rr.Code, rr.Body.String())
	}

	// 5. Claim lease
	rr = doPost("/api/cloud/lease/claim", map[string]any{"profile": "default"}, "http://127.0.0.1:18899")
	if rr.Code != http.StatusOK {
		t.Fatalf("claim lease failed: %d %s", rr.Code, rr.Body.String())
	}

	// 6. Status endpoint exposes redacted summary & zero secrets
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18899/api/status", nil)
	req.Host = "127.0.0.1:18899"
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"clouduser"`) || strings.Contains(rr.Body.String(), "ghp_secret_pat_999") {
		t.Fatalf("unexpected /api/status response: %d %s", rr.Code, rr.Body.String())
	}

	// 7. Logout clears session
	if rr := doPost("/api/cloud/auth/logout", map[string]any{}, "http://127.0.0.1:18899"); rr.Code != http.StatusOK {
		t.Fatalf("logout failed: %d %s", rr.Code, rr.Body.String())
	}
	if srv.cloudSync.Summary().LoggedIn {
		t.Fatalf("expected logged out after logout")
	}
	if got := srv.configSnapshot().CloudSync.RepoOwner; got != "" {
		t.Fatalf("expected RepoOwner cleared on logout, got %q", got)
	}

	// 8. One-click Device Flow works with zero client_id (built-in official OAuth App)
	now := time.Now().UTC()
	srv.cloudSync.SetNowFunc(func() time.Time { return now })
	rr = doPost("/api/cloud/auth/device/start", map[string]any{"open_browser": false}, "http://127.0.0.1:18899")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"WXYZ-5678"`) {
		t.Fatalf("device start failed: %d %s", rr.Code, rr.Body.String())
	}
	rr = doPost("/api/cloud/open-device-url", map[string]any{}, "http://127.0.0.1:18899")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"https://github.com/login/device"`) {
		t.Fatalf("open-device-url failed: %d %s", rr.Code, rr.Body.String())
	}
	// Immediate poll must return waiting_interval (server-side throttle guard).
	rr = doPost("/api/cloud/auth/device/poll", map[string]any{}, "http://127.0.0.1:18899")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"waiting_interval"`) || !strings.Contains(rr.Body.String(), `"retry_after_sec"`) {
		t.Fatalf("expected waiting_interval guard, got: %d %s", rr.Code, rr.Body.String())
	}
	now = now.Add(10 * time.Second)
	rr = doPost("/api/cloud/auth/device/poll", map[string]any{}, "http://127.0.0.1:18899")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"authorized":true`) {
		t.Fatalf("device poll failed: %d %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "ghp_secret_pat_999") {
		t.Fatalf("device poll leaked token: %s", rr.Body.String())
	}
	// 9. Cancel device flow endpoint clears pending state
	if rr := doPost("/api/cloud/auth/device/start", map[string]any{"open_browser": false}, "http://127.0.0.1:18899"); rr.Code != http.StatusOK {
		t.Fatalf("device start 2 failed: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doPost("/api/cloud/auth/device/cancel", map[string]any{}, "http://127.0.0.1:18899"); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"pending_flow":null`) && strings.Contains(rr.Body.String(), `"user_code":"WXYZ-5678"`) {
		t.Fatalf("device cancel failed: %d %s", rr.Code, rr.Body.String())
	}
}

func TestDualMacAutoHandoffAndYieldNoPingPong(t *testing.T) {
	home := filepath.Join(t.TempDir(), ".peaceclaude")
	t.Setenv("PEACEGATE_HOME", home)
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	cfg := config.Default()
	cfg.Listen.ControlPort = 18899
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	pWork, err := profile.Ensure(cfg, "work", "")
	if err != nil {
		t.Fatal(err)
	}
	pOther, err := profile.Ensure(cfg, "other", "")
	if err != nil {
		t.Fatal(err)
	}

	ghSrv := newDaemonMockGitHub("monkey", "ghp_secret_dual_mac")
	defer ghSrv.Close()

	srv := New(cfg, "/bin/echo")
	srv.cloudSync.SetKDFIterations(10_000)
	srv.cloudSync.SetGitHubClient(cloudsync.NewGitHubClient(ghSrv.URL, ghSrv.URL, ""))
	mux := srv.controlHandler()

	post := func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
		req.Host = "127.0.0.1:18899"
		req.Header.Set("Origin", "http://127.0.0.1:18899")
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)
		return rr
	}

	if rr := post("/api/cloud/auth/pat", map[string]any{"token": "ghp_secret_dual_mac", "repo_name": "peaceclaude-sync"}); rr.Code != http.StatusOK {
		t.Fatalf("pat login failed: %d %s", rr.Code, rr.Body.String())
	}

	// Verify policy endpoint persists auto_handoff, auto_yield_on_remote_claim & sync_cli_creds_vault=false
	if rr := post("/api/cloud/repo/setup", map[string]any{
		"sync_cli_creds_vault":       false,
		"auto_handoff":               true,
		"auto_yield_on_remote_claim": true,
	}); rr.Code != http.StatusOK {
		t.Fatalf("repo/setup failed: %d %s", rr.Code, rr.Body.String())
	}
	snap := srv.configSnapshot()
	if snap.CloudSync.ShouldSyncCLICredsVault() || !snap.CloudSync.ShouldAutoHandoff() || !snap.CloudSync.ShouldAutoYieldOnRemoteClaim() {
		t.Fatalf("unexpected persisted policy: %+v", snap.CloudSync)
	}

	var mu sync.Mutex
	var stoppedPIDs []string
	srv.inspectDesktopFn = func(_ *config.Config) host.DesktopInspectReport {
		return host.DesktopInspectReport{
			RunningCount: 2,
			Processes: []host.DesktopProcAudit{
				{PID: "111", RawCommand: "Claude --user-data-dir=" + pWork.DesktopDir},
				{PID: "222", RawCommand: "Claude --user-data-dir=" + pOther.DesktopDir},
			},
		}
	}
	srv.stopPIDsFn = func(pids []string, _ time.Duration) int {
		mu.Lock()
		stoppedPIDs = append(stoppedPIDs, pids...)
		mu.Unlock()
		return len(pids)
	}

	now := time.Now().UTC()
	srv.recordDesktopLaunched("work", now.Add(-60*time.Second))
	srv.recordDesktopLaunched("other", now.Add(-60*time.Second))

	// Negative 1: remote lease older than localLaunch + 15s grace -> MUST NOT yield (anti ping-pong)
	staleLeases := map[string]cloudsync.ProfileLease{
		"work": {
			Profile:    "work",
			HostID:     "host-other-mac",
			DeviceName: "Mac-Mini",
			UpdatedAt:  now.Add(-55 * time.Second), // only +5s after local launch
		},
	}
	if n := srv.checkAndYieldHandoffLeases(context.Background(), &snap, staleLeases, false); n != 0 {
		t.Fatalf("must not yield to stale lease, got stopped=%d", n)
	}

	// Negative 2: auto_yield_on_remote_claim = false -> MUST NOT yield even to newer lease
	falseVal := false
	snapOff := snap
	snapOff.CloudSync.AutoYieldOnRemoteClaim = &falseVal
	freshLeases := map[string]cloudsync.ProfileLease{
		"work": {
			Profile:    "work",
			HostID:     "host-other-mac",
			DeviceName: "Mac-Mini",
			UpdatedAt:  now.Add(-10 * time.Second), // +50s after local launch
		},
	}
	if n := srv.checkAndYieldHandoffLeases(context.Background(), &snapOff, freshLeases, false); n != 0 {
		t.Fatalf("must not yield when disabled, got stopped=%d", n)
	}

	// Positive: newer remote claim on "work" gracefully yields ONLY PID 111 and leaves "other" (222) untouched
	if n := srv.checkAndYieldHandoffLeases(context.Background(), &snap, freshLeases, false); n != 1 {
		t.Fatalf("expected 1 yielded PID, got %d", n)
	}
	mu.Lock()
	gotStopped := append([]string(nil), stoppedPIDs...)
	mu.Unlock()
	if len(gotStopped) != 1 || gotStopped[0] != "111" {
		t.Fatalf("expected only PID 111 stopped, got %+v", gotStopped)
	}
	srv.handoffMu.Lock()
	ev := srv.lastYieldEvent
	srv.handoffMu.Unlock()
	if ev == nil || ev.Profile != "work" || ev.TakenByDevice != "Mac-Mini" {
		t.Fatalf("expected lastYieldEvent recorded, got %+v", ev)
	}
}
