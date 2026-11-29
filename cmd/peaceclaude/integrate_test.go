package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"peaceclaude/internal/config"
	"peaceclaude/internal/integrations"
)

func allocFreePortsExcluding(t *testing.T, count int, exclude ...int) []int {
	t.Helper()
	ex := map[int]bool{}
	for _, p := range exclude {
		ex[p] = true
	}
	var lns []net.Listener
	var ports []int
	defer func() {
		for _, ln := range lns {
			_ = ln.Close()
		}
	}()
	for len(ports) < count {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("alloc port: %v", err)
		}
		p := ln.Addr().(*net.TCPAddr).Port
		if ex[p] {
			_ = ln.Close()
			continue
		}
		ex[p] = true
		lns = append(lns, ln)
		ports = append(ports, p)
	}
	return ports
}

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() {
		os.Stdout = orig
	}()
	runErr := fn()
	_ = w.Close()
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return string(out), runErr
}

func TestCmdIntegrateRoutesThroughRunningDaemon(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("HOME", home)
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")

	type recordedReq struct {
		Method string
		Path   string
		Body   map[string]any
	}
	var mu sync.Mutex
	var reqs []recordedReq

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if r.Body != nil {
			raw, _ := io.ReadAll(r.Body)
			if len(strings.TrimSpace(string(raw))) > 0 {
				_ = json.Unmarshal(raw, &body)
			}
		}
		mu.Lock()
		reqs = append(reqs, recordedReq{Method: r.Method, Path: r.URL.Path, Body: body})
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/health":
			_, _ = w.Write([]byte(`{"ok":true,"pid":4242}`))
		case "/api/integrations":
			_, _ = w.Write([]byte(`{"active_profile":"work-daemon","clients":[{"id":"claude_cli","name":"Claude Code CLI","status":"integrated","summary":"ok"},{"id":"orca","name":"Orca","status":"integrated","summary":"ok"},{"id":"t3code","name":"T3 Code","status":"not_installed","summary":"none"}]}`))
		case "/api/integrations/rollback", "/api/integrations/sync-profile", "/api/integrations/apply":
			_, _ = w.Write([]byte(`{"results":[{"client":"orca","ok":true,"changed":true,"message":"done"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	u, _ := url.Parse(ts.URL)
	ctrlPort, _ := strconv.Atoi(u.Port())
	otherPorts := allocFreePortsExcluding(t, 2, ctrlPort)

	cfg := config.Default()
	cfg.Listen.BindAddr = "127.0.0.1"
	cfg.Listen.HTTPPort = otherPorts[0]
	cfg.Listen.SOCKS5Port = otherPorts[1]
	cfg.Listen.ControlPort = ctrlPort
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	// 1. status --json reads from GET /api/integrations
	out, err := captureStdout(t, func() error {
		return cmdIntegrate([]string{"status", "--json"})
	})
	if err != nil {
		t.Fatalf("status failed: %v", err)
	}
	if !strings.Contains(out, `"work-daemon"`) || !strings.Contains(out, `"claude_cli"`) {
		t.Fatalf("status --json must reflect daemon response, got: %s", out)
	}

	// 2. rollback orca --no-restart routes through POST /api/integrations/rollback
	if _, err := captureStdout(t, func() error {
		return cmdIntegrate([]string{"rollback", "orca", "--no-restart"})
	}); err != nil {
		t.Fatalf("rollback orca failed: %v", err)
	}

	// 3. rollback ALL (case-insensitive) routes through POST /api/integrations/rollback with client="all"
	if _, err := captureStdout(t, func() error {
		return cmdIntegrate([]string{"rollback", "ALL"})
	}); err != nil {
		t.Fatalf("rollback ALL failed: %v", err)
	}

	// 4. sync t3code --force-restart routes through POST /api/integrations/sync-profile with client="t3code"
	if _, err := captureStdout(t, func() error {
		return cmdIntegrate([]string{"sync", "t3code", "--force-restart"})
	}); err != nil {
		t.Fatalf("sync t3code failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	var sawRollbackOrca, sawRollbackAll, sawSyncT3 bool
	for _, rq := range reqs {
		switch rq.Path {
		case "/api/integrations/rollback":
			if rq.Body["client"] == "orca" && rq.Body["restart_app"] == false {
				sawRollbackOrca = true
			}
			if rq.Body["client"] == "all" {
				sawRollbackAll = true
			}
		case "/api/integrations/sync-profile":
			if rq.Body["client"] == "t3code" && rq.Body["restart_app"] == true {
				sawSyncT3 = true
			}
		}
	}
	if !sawRollbackOrca || !sawRollbackAll || !sawSyncT3 {
		t.Fatalf("missing expected daemon API calls: rollbackOrca=%v rollbackAll=%v syncT3=%v reqs=%+v",
			sawRollbackOrca, sawRollbackAll, sawSyncT3, reqs)
	}

	// 5. Invalid targets fail locally without crashing
	if err := cmdIntegrate([]string{"rollback", "invalid-client"}); err == nil {
		t.Fatalf("invalid rollback target must return error")
	}
	if err := cmdIntegrate([]string{"sync", "invalid-client"}); err == nil {
		t.Fatalf("invalid sync target must return error")
	}
}

func TestCmdIntegrateOfflineSandboxUpdatesSyncedClients(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("HOME", home)
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")

	ports := allocFreePortsExcluding(t, 3)
	cfg := config.Default()
	cfg.Listen.HTTPPort = ports[0]
	cfg.Listen.SOCKS5Port = ports[1]
	cfg.Listen.ControlPort = ports[2]
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	t3Home := filepath.Join(home, ".t3")
	if err := os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(t3Home, "userdata", "settings.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}

	origEnv := resolveIntegrateEnv
	resolveIntegrateEnv = func() integrations.EnvOptions {
		return integrations.EnvOptions{
			HomeDir:            home,
			OrcaAppPath:        filepath.Join(root, "none-orca.app"),
			OrcaDBPath:         filepath.Join(root, "none-orca.db"),
			T3HomeDir:          t3Home,
			T3AppPaths:         []string{filepath.Join(root, "T3 Code.app")},
			PeaceBinPath:       "/bin/echo",
			SkipProcessControl: true,
		}
	}
	t.Cleanup(func() { resolveIntegrateEnv = origEnv })

	// 1. Offline apply updates SyncedClients
	if _, err := captureStdout(t, func() error {
		return cmdIntegrate([]string{"apply", "t3code", "--local", "--providers", "claude,antigravity"})
	}); err != nil {
		t.Fatalf("offline apply t3code failed: %v", err)
	}
	loaded1, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(loaded1.Integrations.SyncedClients, "t3code") {
		t.Fatalf("expected SyncedClients to include t3code after offline apply, got %v", loaded1.Integrations.SyncedClients)
	}

	// 2. Offline rollback removes t3code from SyncedClients
	if _, err := captureStdout(t, func() error {
		return cmdIntegrate([]string{"rollback", "t3code", "--local"})
	}); err != nil {
		t.Fatalf("offline rollback t3code failed: %v", err)
	}
	loaded2, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(loaded2.Integrations.SyncedClients, "t3code") {
		t.Fatalf("expected SyncedClients to remove t3code after offline rollback, got %v", loaded2.Integrations.SyncedClients)
	}

	// 3. Offline rollback ALL skips missing clients cleanly
	if _, err := captureStdout(t, func() error {
		return cmdIntegrate([]string{"rollback", "ALL", "--local"})
	}); err != nil {
		t.Fatalf("offline rollback ALL failed: %v", err)
	}
}

func TestCmdProvidersTrailingJSONFlag(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("HOME", home)
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")

	ports := allocFreePortsExcluding(t, 3)
	cfg := config.Default()
	cfg.Listen.HTTPPort = ports[0]
	cfg.Listen.SOCKS5Port = ports[1]
	cfg.Listen.ControlPort = ports[2]
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	out, err := captureStdout(t, func() error {
		return cmdProviders([]string{"enable", "openai", "--json"})
	})
	if err != nil {
		t.Fatalf("cmdProviders enable openai --json failed: %v", err)
	}
	var packs []struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	if jerr := json.Unmarshal([]byte(out), &packs); jerr != nil {
		t.Fatalf("expected valid JSON output when --json follows positional arg, got error=%v out=%q", jerr, out)
	}
	foundOpenAI := false
	for _, p := range packs {
		if p.ID == "openai" && p.Enabled {
			foundOpenAI = true
		}
	}
	if !foundOpenAI {
		t.Fatalf("expected openai enabled in JSON output: %+v", packs)
	}

	outDis, err := captureStdout(t, func() error {
		return cmdProviders([]string{"disable", "openai", "--json"})
	})
	if err != nil {
		t.Fatalf("cmdProviders disable openai --json failed: %v", err)
	}
	var packsDis []struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	if jerr := json.Unmarshal([]byte(outDis), &packsDis); jerr != nil {
		t.Fatalf("expected valid JSON output on disable: %v out=%q", jerr, outDis)
	}
	for _, p := range packsDis {
		if p.ID == "openai" && p.Enabled {
			t.Fatalf("expected openai disabled after disable command: %+v", packsDis)
		}
	}
}

func TestCmdIntegrateOfflineAllFailedDoesNotPersistPacks(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("HOME", home)
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")

	ports := allocFreePortsExcluding(t, 3)
	cfg := config.Default()
	cfg.Listen.HTTPPort = ports[0]
	cfg.Listen.SOCKS5Port = ports[1]
	cfg.Listen.ControlPort = ports[2]
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	origEnv := resolveIntegrateEnv
	resolveIntegrateEnv = func() integrations.EnvOptions {
		return integrations.EnvOptions{
			HomeDir:            home,
			OrcaAppPath:        filepath.Join(root, "none-orca.app"),
			OrcaDBPath:         filepath.Join(root, "none-orca.db"),
			T3HomeDir:          filepath.Join(root, "none-t3"),
			T3AppPaths:         []string{filepath.Join(root, "none-t3.app")},
			PeaceBinPath:       "/bin/echo",
			SkipProcessControl: true,
		}
	}
	t.Cleanup(func() { resolveIntegrateEnv = origEnv })

	// Applying t3code when T3 Code is missing fails; EnabledProviderPacks must NOT be mutated on disk.
	_, err := captureStdout(t, func() error {
		return cmdIntegrate([]string{"apply", "t3code", "--local", "--providers", "claude,codex"})
	})
	if err == nil {
		t.Fatal("expected offline apply t3code to fail when T3 Code is not installed")
	}
	loaded, lerr := config.Load()
	if lerr != nil {
		t.Fatal(lerr)
	}
	if slices.Contains(loaded.Shield.EnabledProviderPacks, "openai") {
		t.Fatalf("EnabledProviderPacks must NOT persist openai when all apply targets failed: %v", loaded.Shield.EnabledProviderPacks)
	}
}
