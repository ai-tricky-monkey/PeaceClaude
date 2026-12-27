package cloudsync

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/profile"
)

type fakeGitHubRepo struct {
	mu          sync.Mutex
	owner       string
	name        string
	private     bool
	exists      bool
	files       map[string][]byte
	shas        map[string]string
	seq         int
	pollCount   int
	authorized  bool
	login       string
	expectToken string
}

func newFakeGitHub(login string, private bool, exists bool) (*fakeGitHubRepo, *httptest.Server) {
	fg := &fakeGitHubRepo{
		owner:       login,
		name:        "peaceclaude-sync",
		private:     private,
		exists:      exists,
		files:       map[string][]byte{},
		shas:        map[string]string{},
		login:       login,
		expectToken: "gho_test_token_123",
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/login/device/code", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"device_code":      "dev-code-1",
			"user_code":        "ABCD-1234",
			"verification_uri": "https://github.com/login/device",
			"expires_in":       900,
			"interval":         1,
		})
	})
	mux.HandleFunc("/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		fg.mu.Lock()
		defer fg.mu.Unlock()
		fg.pollCount++
		if fg.pollCount == 1 && !fg.authorized {
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "authorization_pending"})
			return
		}
		fg.authorized = true
		_ = json.NewEncoder(w).Encode(map[string]string{
			"access_token": fg.expectToken,
			"token_type":   "bearer",
			"scope":        "repo read:user",
		})
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+fg.expectToken {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": "Bad credentials"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"login": fg.login,
			"name":  "Test Monkey",
			"email": "test@example.com",
		})
	})
	mux.HandleFunc("/user/repos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Name    string `json:"name"`
			Private bool   `json:"private"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		fg.mu.Lock()
		fg.exists = true
		fg.name = req.Name
		fg.private = req.Private
		fg.mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":           req.Name,
			"full_name":      fg.login + "/" + req.Name,
			"private":        req.Private,
			"default_branch": "main",
			"owner":          map[string]string{"login": fg.login},
			"html_url":       "https://github.com/" + fg.login + "/" + req.Name,
		})
	})
	mux.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+fg.expectToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		trimmed := strings.TrimPrefix(r.URL.Path, "/repos/")
		parts := strings.SplitN(trimmed, "/", 4)
		if len(parts) < 2 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fg.mu.Lock()
		defer fg.mu.Unlock()
		if len(parts) == 2 {
			if !fg.exists || parts[1] != fg.name {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]string{"message": "Not Found"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":           fg.name,
				"full_name":      fg.owner + "/" + fg.name,
				"private":        fg.private,
				"default_branch": "main",
				"owner":          map[string]string{"login": fg.owner},
				"html_url":       "https://github.com/" + fg.owner + "/" + fg.name,
			})
			return
		}
		if parts[2] != "contents" || len(parts) < 4 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		rel := strings.TrimPrefix(parts[3], "/")
		switch r.Method {
		case http.MethodGet:
			if data, ok := fg.files[rel]; ok {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"name":     filepath.Base(rel),
					"path":     rel,
					"type":     "file",
					"sha":      fg.shas[rel],
					"size":     len(data),
					"encoding": "base64",
					"content":  base64.StdEncoding.EncodeToString(data),
				})
				return
			}
			prefix := rel + "/"
			seen := map[string]bool{}
			var list []map[string]any
			for k, data := range fg.files {
				if !strings.HasPrefix(k, prefix) {
					continue
				}
				rest := strings.TrimPrefix(k, prefix)
				if idx := strings.IndexByte(rest, '/'); idx >= 0 {
					dirName := rest[:idx]
					if !seen["d:"+dirName] {
						seen["d:"+dirName] = true
						list = append(list, map[string]any{
							"name": dirName,
							"path": prefix + dirName,
							"type": "dir",
						})
					}
				} else {
					list = append(list, map[string]any{
						"name": rest,
						"path": k,
						"type": "file",
						"sha":  fg.shas[k],
						"size": len(data),
					})
				}
			}
			if len(list) == 0 {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]string{"message": "Not Found"})
				return
			}
			_ = json.NewEncoder(w).Encode(list)
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			var req struct {
				Content string `json:"content"`
				SHA     string `json:"sha"`
			}
			_ = json.Unmarshal(body, &req)
			dec, _ := base64.StdEncoding.DecodeString(req.Content)
			fg.seq++
			newSHA := fmt.Sprintf("sha-%d", fg.seq)
			fg.files[rel] = dec
			fg.shas[rel] = newSHA
			_ = json.NewEncoder(w).Encode(map[string]any{
				"content": map[string]any{"sha": newSHA, "path": rel},
			})
		case http.MethodDelete:
			delete(fg.files, rel)
			delete(fg.shas, rel)
			_ = json.NewEncoder(w).Encode(map[string]any{"commit": map[string]any{"sha": "del"}})
		}
	})
	return fg, httptest.NewServer(mux)
}

func TestVaultCryptoDefaultsCanaryAndTamperDetection(t *testing.T) {
	if DefaultKDFIterations != 600_000 {
		t.Fatalf("expected DefaultKDFIterations=600000, got %d", DefaultKDFIterations)
	}
	canary, key, salt, err := BuildCanary("correct-horse-battery-staple", "host-a", 10_000)
	if err != nil {
		t.Fatalf("BuildCanary: %v", err)
	}
	if err := VerifyCanary(key, canary); err != nil {
		t.Fatalf("VerifyCanary valid key: %v", err)
	}
	wrongKey, err := DeriveKey("wrong-passphrase", salt, 10_000)
	if err != nil {
		t.Fatalf("DeriveKey wrong: %v", err)
	}
	if err := VerifyCanary(wrongKey, canary); err == nil {
		t.Fatalf("expected wrong passphrase to fail canary verification")
	}

	env, err := EncryptWithKey(key, salt, 10_000, UpstreamVaultPath, "host-a", []byte(`{"secret":"s3cr3t"}`))
	if err != nil {
		t.Fatalf("EncryptWithKey: %v", err)
	}
	if _, err := DecryptWithKey(key, "wrong/aad.json", env); err == nil {
		t.Fatalf("expected AAD mismatch to fail")
	}
	pt, err := DecryptWithKey(key, UpstreamVaultPath, env)
	if err != nil || string(pt) != `{"secret":"s3cr3t"}` {
		t.Fatalf("DecryptWithKey failed: %v %q", err, string(pt))
	}
	// Tamper ciphertext byte
	ct, _ := base64.StdEncoding.DecodeString(env.CiphertextB64)
	ct[0] ^= 0xff
	env.CiphertextB64 = base64.StdEncoding.EncodeToString(ct)
	if _, err := DecryptWithKey(key, UpstreamVaultPath, env); err == nil {
		t.Fatalf("expected tampered ciphertext to fail")
	}
}

func TestPublicRepoHardRejected(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	_, srv := newFakeGitHub("monkey", false, true)
	defer srv.Close()

	mgr := NewManager()
	mgr.SetKDFIterations(10_000)
	mgr.SetGitHubClient(NewGitHubClient(srv.URL, srv.URL, ""))
	cfg := config.Default()
	err := mgr.LoginWithPAT(context.Background(), cfg, "gho_test_token_123", "monkey", "peaceclaude-sync")
	if err == nil || !strings.Contains(err.Error(), "公开仓库") {
		t.Fatalf("expected public repo hard rejection, got: %v", err)
	}
}

func TestDeviceFlowAndRedaction(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	_, srv := newFakeGitHub("monkey", true, false)
	defer srv.Close()

	now := time.Date(2026, 12, 20, 14, 0, 0, 0, time.UTC)
	mgr := NewManager()
	mgr.SetNowFunc(func() time.Time { return now })
	mgr.SetKDFIterations(10_000)
	mgr.SetGitHubClient(NewGitHubClient(srv.URL, srv.URL, ""))
	cfg := config.Default()

	if DefaultGitHubClientID != "Ov23li37WFzwv1XNhHJe" {
		t.Fatalf("expected built-in DefaultGitHubClientID, got %q", DefaultGitHubClientID)
	}
	pf, err := mgr.StartDeviceFlow(context.Background(), cfg, "")
	if err != nil || pf.UserCode != "ABCD-1234" {
		t.Fatalf("StartDeviceFlow: %+v err=%v", pf, err)
	}
	// Before cooldown elapses, server throttle must prevent premature polling.
	ok, st, err := mgr.PollDeviceFlow(context.Background(), cfg)
	if err != nil || ok || st != "waiting_interval" {
		t.Fatalf("immediate poll expected waiting_interval, got ok=%v st=%q err=%v", ok, st, err)
	}
	now = now.Add(7 * time.Second)
	ok, st, err = mgr.PollDeviceFlow(context.Background(), cfg)
	if err != nil || ok || st != "authorization_pending" {
		t.Fatalf("first real poll expected pending, got ok=%v st=%q err=%v", ok, st, err)
	}
	now = now.Add(7 * time.Second)
	ok, st, err = mgr.PollDeviceFlow(context.Background(), cfg)
	if err != nil || !ok || st != "authorized" {
		t.Fatalf("second real poll expected authorized, got ok=%v st=%q err=%v", ok, st, err)
	}
	status := mgr.Status(cfg)
	raw, _ := json.Marshal(status)
	if strings.Contains(string(raw), "gho_test_token_123") {
		t.Fatalf("status leaked access token: %s", string(raw))
	}
}

// Regression test: GitHub Device Flow slow_down penalty loop.
// Rapid polling before NextPollAt must be absorbed locally without hitting GitHub again,
// and slow_down must honor the updated interval before the next real request succeeds.
func TestDeviceFlowSlowDownBackoffAndServerThrottle(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	var mu sync.Mutex
	tokenHits := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/login/device/code", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"device_code":      "dev-sd-1",
			"user_code":        "SLOW-1234",
			"verification_uri": "https://github.com/login/device",
			"expires_in":       900,
			"interval":         5,
		})
	})
	mux.HandleFunc("/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		tokenHits++
		hit := tokenHits
		mu.Unlock()
		if hit == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":    "slow_down",
				"interval": 10,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "gho_sd_ok_token",
			"token_type":   "bearer",
			"scope":        "repo read:user",
		})
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"login": "sduser"})
	})
	mux.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":           "peaceclaude-sync",
			"full_name":      "sduser/peaceclaude-sync",
			"private":        true,
			"default_branch": "main",
			"owner":          map[string]string{"login": "sduser"},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	now := time.Date(2026, 12, 20, 14, 0, 0, 0, time.UTC)
	mgr := NewManager()
	mgr.SetNowFunc(func() time.Time { return now })
	mgr.SetKDFIterations(10_000)
	mgr.SetGitHubClient(NewGitHubClient(srv.URL, srv.URL, ""))
	cfg := config.Default()

	if _, err := mgr.StartDeviceFlow(context.Background(), cfg, ""); err != nil {
		t.Fatalf("StartDeviceFlow: %v", err)
	}
	// Advance past initial 5s+1s safety margin -> GitHub returns slow_down with interval=10.
	now = now.Add(7 * time.Second)
	ok, st, err := mgr.PollDeviceFlow(context.Background(), cfg)
	if err != nil || ok || st != "slow_down" {
		t.Fatalf("expected slow_down, got ok=%v st=%q err=%v", ok, st, err)
	}
	// Rapid retries during cooldown MUST NOT touch GitHub.
	for i := 0; i < 3; i++ {
		now = now.Add(2 * time.Second)
		ok, st, err = mgr.PollDeviceFlow(context.Background(), cfg)
		if err != nil || ok || st != "waiting_interval" {
			t.Fatalf("retry %d expected waiting_interval, got ok=%v st=%q err=%v", i, ok, st, err)
		}
	}
	mu.Lock()
	hits := tokenHits
	mu.Unlock()
	if hits != 1 {
		t.Fatalf("expected server throttle to keep GitHub tokenHits=1, got %d", hits)
	}
	if got := mgr.Status(cfg).PendingFlow.IntervalSec; got != 10 {
		t.Fatalf("expected updated IntervalSec=10, got %d", got)
	}
	// Advance past 10s+2s cooldown -> GitHub grants access_token on hit 2.
	now = now.Add(10 * time.Second)
	ok, st, err = mgr.PollDeviceFlow(context.Background(), cfg)
	if err != nil || !ok || st != "authorized" {
		t.Fatalf("expected authorized after cooldown, got ok=%v st=%q err=%v", ok, st, err)
	}
	if !mgr.Status(cfg).Auth.LoggedIn {
		t.Fatalf("expected logged in after authorized")
	}

	// Verify CancelDeviceFlow clears pending flow cleanly.
	if _, err := mgr.StartDeviceFlow(context.Background(), cfg, ""); err != nil {
		t.Fatalf("StartDeviceFlow 2: %v", err)
	}
	mgr.CancelDeviceFlow()
	if mgr.Status(cfg).PendingFlow != nil {
		t.Fatalf("expected pending flow cleared after cancel")
	}
}

// Regression test: switching from one GitHub account to another must not inherit
// the previous account's RepoOwner from config.json.
func TestSwitchGitHubAccountIgnoresStaleRepoOwner(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	var mu sync.Mutex
	var requestedRepos []string
	mux := http.NewServeMux()
	mux.HandleFunc("/login/device/code", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"device_code":      "dev-sw-1",
			"user_code":        "SWAP-1234",
			"verification_uri": "https://github.com/login/device",
			"expires_in":       900,
			"interval":         5,
		})
	})
	mux.HandleFunc("/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "gho_new_user_token",
			"token_type":   "bearer",
			"scope":        "repo read:user",
		})
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"login": "new-user"})
	})
	mux.HandleFunc("/user/repos", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name    string `json:"name"`
			Private bool   `json:"private"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":           body.Name,
			"full_name":      "new-user/" + body.Name,
			"private":        body.Private,
			"default_branch": "main",
			"owner":          map[string]string{"login": "new-user"},
		})
	})
	mux.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requestedRepos = append(requestedRepos, r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "Not Found"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	now := time.Now().UTC()
	mgr := NewManager()
	mgr.SetNowFunc(func() time.Time { return now })
	mgr.SetGitHubClient(NewGitHubClient(srv.URL, srv.URL, ""))
	cfg := config.Default()
	cfg.CloudSync.RepoOwner = "old-account"

	// 1. Device Flow login ignores stale RepoOwner
	if _, err := mgr.StartDeviceFlow(context.Background(), cfg, ""); err != nil {
		t.Fatalf("StartDeviceFlow: %v", err)
	}
	now = now.Add(7 * time.Second)
	ok, st, err := mgr.PollDeviceFlow(context.Background(), cfg)
	if err != nil || !ok || st != "authorized" {
		t.Fatalf("PollDeviceFlow with stale RepoOwner failed: ok=%v st=%q err=%v", ok, st, err)
	}
	if got := mgr.Status(cfg).Auth.RepoOwner; got != "new-user" {
		t.Fatalf("expected repo bound to new-user, got %q", got)
	}
	if mgr.Status(cfg).PendingFlow != nil {
		t.Fatalf("expected consumed device flow cleared")
	}

	// 2. PAT login without explicit owner also ignores stale RepoOwner
	_ = mgr.Logout()
	if err := mgr.LoginWithPAT(context.Background(), cfg, "gho_new_user_token", "", "peaceclaude-sync"); err != nil {
		t.Fatalf("LoginWithPAT with stale RepoOwner failed: %v", err)
	}
	if got := mgr.Status(cfg).Auth.RepoOwner; got != "new-user" {
		t.Fatalf("expected PAT repo bound to new-user, got %q", got)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range requestedRepos {
		if strings.Contains(p, "/old-account/") {
			t.Fatalf("login must never touch stale owner path %q", p)
		}
	}
}

func TestTwoDeviceEndToEndEncryptedSyncAndLeaseClaim(t *testing.T) {
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	fg, srv := newFakeGitHub("monkey", true, false)
	defer srv.Close()
	ctx := context.Background()

	// === Device A ===
	homeA := t.TempDir()
	t.Setenv("PEACEGATE_HOME", homeA)
	cfgA := config.Default()
	cfgA.ActiveProfile = "work"
	cfgA.Upstream.Mode = "direct-socks5"
	cfgA.Upstream.Address = "proxy.example.com:1080"
	cfgA.Upstream.Username = "proxyuser"
	cfgA.Upstream.Password = "ULTRA_SECRET_PROXY_PASS"
	cfgA.Egress.ExpectedIP = "72.1.139.101"
	cfgA.CloudSync.DeviceName = "MacBook-A"
	if err := config.Save(cfgA); err != nil {
		t.Fatalf("save cfgA: %v", err)
	}

	profA, err := profile.Ensure(cfgA, "work", "primary work profile")
	if err != nil {
		t.Fatalf("Ensure profA: %v", err)
	}
	realMID := strings.Repeat("c3", 32)
	realAntID := "YjYzYTIxNmItNTxmNSxxZxgyLWxwYxxtOxVmYxIzOxYxMTxx"
	_ = os.WriteFile(filepath.Join(profA.CLIConfigDir, ".claude.json"), []byte(`{"machineID":"`+realMID+`","userID":"uid-a-1"}`), 0o600)
	_ = os.WriteFile(filepath.Join(profA.DesktopDir, "ant-did"), []byte(realAntID), 0o600)
	_ = os.WriteFile(filepath.Join(profA.DesktopDir, "Cookies"), []byte("LOCAL_ONLY_COOKIE_DECOY"), 0o600)
	cliSecret := `{"claudeAiOauth":{"accessToken":"sk-ant-oat01-SECRET","subscriptionType":"pro"}}`
	if err := profile.ImportCLICredentialsJSON(profA.CLIConfigDir, []byte(cliSecret)); err != nil {
		t.Fatalf("import cli creds A: %v", err)
	}
	if _, err := profile.CaptureAppIdentity(profA); err != nil {
		t.Fatalf("capture A: %v", err)
	}
	_ = os.WriteFile(filepath.Join(config.SharedRulesDir(), "CLAUDE.md"), []byte("# Shared Rule\n"), 0o600)

	mgrA := NewManager()
	mgrA.SetKDFIterations(10_000)
	mgrA.SetGitHubClient(NewGitHubClient(srv.URL, srv.URL, ""))
	if err := mgrA.LoginWithPAT(ctx, cfgA, "gho_test_token_123", "monkey", "peaceclaude-sync"); err != nil {
		t.Fatalf("login A: %v", err)
	}
	if err := mgrA.UnlockVault(ctx, cfgA, "master-pass-123", true); err != nil {
		t.Fatalf("unlock A: %v", err)
	}
	envA := EnvInput{
		ActiveProfile: "work",
		Gate: egress.GateSnapshot{
			Open:              true,
			EffectiveTimezone: "America/Denver",
			LastGood:          egress.ProbeResult{EgressIP: "72.1.139.101", Country: "US", City: "Cheyenne"},
		},
		ExpectedIP:   "72.1.139.101",
		UpstreamMode: cfgA.Upstream.Mode,
	}
	repA, err := mgrA.SyncNow(ctx, cfgA, envA, SyncOptions{Direction: "both", ClaimActive: true})
	if err != nil {
		t.Fatalf("sync A: %v", err)
	}
	if repA.UpstreamSynced != "pushed" || len(repA.CLICredsPushed) != 1 || repA.CLICredsPushed[0] != "work" {
		t.Fatalf("unexpected sync report A: %+v", repA)
	}

	// Verify GitHub repo contains NO plaintext secrets and NO Cookies file.
	fg.mu.Lock()
	for p, data := range fg.files {
		if strings.Contains(strings.ToLower(p), "cookie") || strings.Contains(strings.ToLower(p), "browser-profile") {
			t.Fatalf("forbidden file uploaded to GitHub: %s", p)
		}
		if strings.Contains(string(data), "ULTRA_SECRET_PROXY_PASS") || strings.Contains(string(data), "sk-ant-oat01-SECRET") || strings.Contains(string(data), "LOCAL_ONLY_COOKIE_DECOY") {
			t.Fatalf("plaintext secret leaked in GitHub file %s", p)
		}
	}
	fg.mu.Unlock()

	// === Device B (brand new empty home) ===
	homeB := t.TempDir()
	t.Setenv("PEACEGATE_HOME", homeB)
	cfgB := config.Default()
	cfgB.CloudSync.DeviceName = "MacBook-B"
	mgrB := NewManager()
	mgrB.SetKDFIterations(10_000)
	mgrB.SetGitHubClient(NewGitHubClient(srv.URL, srv.URL, ""))
	if err := mgrB.LoginWithPAT(ctx, cfgB, "gho_test_token_123", "monkey", "peaceclaude-sync"); err != nil {
		t.Fatalf("login B: %v", err)
	}
	if !mgrB.Status(cfgB).VaultHasCanary {
		t.Fatalf("expected device B to detect existing remote vault canary immediately after login")
	}
	if err := mgrB.UnlockVault(ctx, cfgB, "wrong-pass", false); err == nil {
		t.Fatalf("expected wrong vault passphrase to fail on device B")
	}
	if err := mgrB.UnlockVault(ctx, cfgB, "master-pass-123", false); err != nil {
		t.Fatalf("unlock B: %v", err)
	}
	envB := EnvInput{
		ActiveProfile: "default",
		Gate: egress.GateSnapshot{
			Open:     true,
			LastGood: egress.ProbeResult{EgressIP: "198.51.100.9", Country: "US"},
		},
	}
	repB, err := mgrB.SyncNow(ctx, cfgB, envB, SyncOptions{Direction: "pull"})
	if err != nil {
		t.Fatalf("sync B: %v", err)
	}
	if repB.UpstreamConfig == nil || repB.UpstreamConfig.Upstream.Password != "ULTRA_SECRET_PROXY_PASS" {
		t.Fatalf("expected decrypted upstream password on B, got %+v", repB.UpstreamConfig)
	}
	profB, err := profile.Load(cfgB, "work")
	if err != nil {
		t.Fatalf("expected profile 'work' pulled to B: %v", err)
	}
	if profB.Fingerprint.CLIMachineID != realMID || profB.Fingerprint.DesktopAntID != realAntID {
		t.Fatalf("app-layer IDs mismatch on B: %+v", profB.Fingerprint)
	}
	rawAntB, err := os.ReadFile(filepath.Join(profB.DesktopDir, "ant-did"))
	if err != nil || string(rawAntB) != realAntID {
		t.Fatalf("expected ant-did written on B: %v %q", err, string(rawAntB))
	}
	tokB, subB := profile.LookupOAuthAccessToken(profB.CLIConfigDir)
	if tokB != "sk-ant-oat01-SECRET" || subB != "pro" {
		t.Fatalf("expected decrypted CLI creds imported on B, got tok=%q sub=%q", tokB, subB)
	}
	if _, err := os.Stat(filepath.Join(config.SharedRulesDir(), "CLAUDE.md")); err != nil {
		t.Fatalf("expected CLAUDE.md pulled to B: %v", err)
	}
	stB := mgrB.Status(cfgB)
	if len(stB.Devices) != 2 {
		t.Fatalf("expected 2 devices visible on B, got %d", len(stB.Devices))
	}
	foundIPDiff := false
	for _, d := range stB.EnvDiffs {
		if d.Code == "egress_ip_mismatch" {
			foundIPDiff = true
		}
	}
	if !foundIPDiff {
		t.Fatalf("expected egress_ip_mismatch env diff on B, got %+v", stB.EnvDiffs)
	}
	if len(stB.Leases) != 1 || stB.Leases[0].DeviceName != "MacBook-A" {
		t.Fatalf("expected lease held by MacBook-A, got %+v", stB.Leases)
	}

	// Claim lease on Device B
	claimed, err := mgrB.ClaimLease(ctx, cfgB, "work", "72.1.139.101")
	if err != nil {
		t.Fatalf("ClaimLease B: %v", err)
	}
	if claimed.DeviceName != "MacBook-B" || claimed.ClaimedAt.Before(time.Now().Add(-time.Minute)) {
		t.Fatalf("unexpected claimed lease: %+v", claimed)
	}
}
