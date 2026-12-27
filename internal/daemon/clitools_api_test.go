package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/integrations"
)

func writeMockExec(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestCLIToolsAPIAndUpgradeWrapperPreservation(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PEACEGATE_HOME", filepath.Join(root, "home", ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	home := filepath.Join(root, "home")
	versionsDir := filepath.Join(home, ".local", "share", "claude", "versions")
	claudeOld := filepath.Join(versionsDir, "2.1.100")
	claudeNew := filepath.Join(versionsDir, "2.1.105")
	claudeBin := filepath.Join(home, ".local", "bin", "claude")

	// Mock native claude that overwrites ~/.local/bin/claude on `update`
	writeMockExec(t, claudeOld, fmt.Sprintf(`#!/bin/sh
if [ "$1" = "--version" ]; then
  echo "2.1.100 (Claude Code)"
  exit 0
fi
if [ "$1" = "update" ]; then
  cat > %q <<'EOF'
#!/bin/sh
echo "2.1.105 (Claude Code)"
EOF
  chmod 755 %q
  ln -sf %q %q
  echo "Updated to 2.1.105"
  exit 0
fi
`, claudeNew, claudeNew, claudeNew, claudeBin))

	// Mock nvm node/npm for codex & gemini + OpenViking-style codex wrapper
	nvmBin := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "bin")
	_ = os.MkdirAll(filepath.Join(home, ".nvm", "alias"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".nvm", "alias", "default"), []byte("v24.13.0\n"), 0o644)

	codexPkgDir := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "lib", "node_modules", "@openai", "codex")
	_ = os.MkdirAll(filepath.Join(codexPkgDir, "bin"), 0o755)
	_ = os.WriteFile(filepath.Join(codexPkgDir, "package.json"), []byte(`{"name":"@openai/codex","version":"0.172.0"}`), 0o644)
	writeMockExec(t, filepath.Join(codexPkgDir, "bin", "codex.js"), "#!/bin/sh\necho '0.172.0'\n")
	_ = os.MkdirAll(nvmBin, 0o755)
	_ = os.Symlink("../lib/node_modules/@openai/codex/bin/codex.js", filepath.Join(nvmBin, "codex"))
	agentsCodex := filepath.Join(home, ".agents", "bin", "codex")
	wrapperBody := fmt.Sprintf("#!/usr/bin/env bash\nREAL_CODEX=%q\nexec \"$REAL_CODEX\" \"$@\"\n", filepath.Join(nvmBin, "codex"))
	writeMockExec(t, agentsCodex, wrapperBody)
	_ = os.Symlink(agentsCodex, filepath.Join(home, ".local", "bin", "codex"))

	geminiPkgDir := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "lib", "node_modules", "@google", "gemini-cli")
	_ = os.MkdirAll(filepath.Join(geminiPkgDir, "bundle"), 0o755)
	_ = os.WriteFile(filepath.Join(geminiPkgDir, "package.json"), []byte(`{"name":"@google/gemini-cli","version":"0.70.0"}`), 0o644)
	writeMockExec(t, filepath.Join(geminiPkgDir, "bundle", "gemini.js"), "#!/bin/sh\necho '0.70.0'\n")
	_ = os.Symlink("../lib/node_modules/@google/gemini-cli/bundle/gemini.js", filepath.Join(nvmBin, "gemini"))

	writeMockExec(t, filepath.Join(nvmBin, "npm"), fmt.Sprintf(`#!/bin/sh
if [ "$1" = "install" ] && [ "$2" = "-g" ] && [ "$3" = "@google/gemini-cli@latest" ]; then
  printf '{"name":"@google/gemini-cli","version":"0.71.1"}\n' > %q
  echo "+ @google/gemini-cli@0.71.1"
  exit 0
fi
if [ "$1" = "install" ] && [ "$2" = "-g" ] && [ "$3" = "@openai/codex@latest" ]; then
  printf '{"name":"@openai/codex","version":"0.172.0"}\n' > %q
  exit 0
fi
exit 1
`, filepath.Join(geminiPkgDir, "package.json"), filepath.Join(codexPkgDir, "package.json")))

	upstreamSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/claude/latest":
			_, _ = w.Write([]byte("2.1.105\n"))
		case "/@openai/codex/latest":
			_, _ = w.Write([]byte(`{"version":"0.172.0"}`))
		case "/@google/gemini-cli/latest":
			_, _ = w.Write([]byte(`{"version":"0.71.1"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstreamSrv.Close()

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	cfg.Egress.ExpectedIP = "198.51.100.10"

	srv := New(cfg, "/bin/echo")
	srv.integrationsEnv = integrations.EnvOptions{
		HomeDir:            home,
		ClaudeBinPath:      claudeBin,
		ZshrcPath:          filepath.Join(home, ".zshrc"),
		CACDir:             filepath.Join(home, ".cac"),
		OrcaAppPath:        filepath.Join(root, "none.app"),
		OrcaDBPath:         filepath.Join(root, "none.db"),
		T3HomeDir:          filepath.Join(root, "none-t3"),
		T3AppPaths:         []string{filepath.Join(root, "none-t3.app")},
		PeaceBinPath:       "/usr/local/bin/peacegate",
		SkipProcessControl: true,
	}
	srv.cliToolsEnv = clitools.EnvOptions{
		HomeDir:             home,
		ClaudeBinPath:       claudeBin,
		PathEnv:             filepath.Join(home, ".local", "bin") + ":" + nvmBin + ":/usr/bin:/bin",
		ClaudeLatestURL:     upstreamSrv.URL + "/claude/latest",
		NPMRegistryOverride: upstreamSrv.URL,
		FallbackRegistryURL: upstreamSrv.URL,
		HTTPClient:          upstreamSrv.Client(),
	}
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Shutdown(context.Background())
	base := "http://" + srv.ControlAddr()

	// Integrate claude CLI first so we can verify wrapper restoration after native update.
	applyBody, _ := json.Marshal(map[string]any{"client": "claude_cli", "providers": []string{"claude"}})
	resp, err := http.Post(base+"/api/integrations/apply", "application/json", bytes.NewReader(applyBody))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("apply claude_cli failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	// Security checks: CSRF cross-origin 403, text/plain 415, null 400, unknown tool 400.
	reqCross, _ := http.NewRequest(http.MethodPost, base+"/api/cli-tools/upgrade", strings.NewReader(`{"tool":"claude"}`))
	reqCross.Header.Set("Origin", "http://localhost.evil.example")
	reqCross.Header.Set("Content-Type", "application/json")
	if r, err := http.DefaultClient.Do(reqCross); err != nil || r.StatusCode != http.StatusForbidden {
		t.Fatalf("expected cross-origin 403, got err=%v status=%d", err, r.StatusCode)
	}
	reqPlain, _ := http.NewRequest(http.MethodPost, base+"/api/cli-tools/upgrade", strings.NewReader(`{"tool":"claude"}`))
	reqPlain.Header.Set("Content-Type", "text/plain")
	if r, err := http.DefaultClient.Do(reqPlain); err != nil || r.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("expected text/plain 415, got err=%v status=%d", err, r.StatusCode)
	}
	for _, bad := range []string{`null`, `{"tool":"nope"}`, `{}`} {
		r, err := http.Post(base+"/api/cli-tools/upgrade", "application/json", strings.NewReader(bad))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusBadRequest {
			t.Fatalf("payload %s expected 400, got %d", bad, r.StatusCode)
		}
	}
	rNullCheck, _ := http.Post(base+"/api/cli-tools/check", "application/json", strings.NewReader(`null`))
	if rNullCheck.StatusCode != http.StatusBadRequest {
		t.Fatalf("/api/cli-tools/check null expected 400, got %d", rNullCheck.StatusCode)
	}
	rNullCheck.Body.Close()

	// Check updates via POST /api/cli-tools/check
	chkResp, err := http.Post(base+"/api/cli-tools/check", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	chkBytes, _ := io.ReadAll(chkResp.Body)
	chkResp.Body.Close()
	if chkResp.StatusCode != 200 {
		t.Fatalf("check failed: %d %s", chkResp.StatusCode, string(chkBytes))
	}
	var chkPayload struct {
		Summary clitools.UpdateSummary `json:"summary"`
		Tools   []clitools.ToolStatus  `json:"tools"`
	}
	if err := json.Unmarshal(chkBytes, &chkPayload); err != nil {
		t.Fatal(err)
	}
	if chkPayload.Summary.AvailableCount != 2 || len(chkPayload.Tools) != len(clitools.AllTools) {
		t.Fatalf("expected 2 updates (claude + gemini) across %d tools, got %+v", len(clitools.AllTools), chkPayload.Summary)
	}

	// /api/status must expose cli_updates
	stResp, err := http.Get(base + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	stBytes, _ := io.ReadAll(stResp.Body)
	stResp.Body.Close()
	var stPayload struct {
		CLIUpdates clitools.UpdateSummary `json:"cli_updates"`
	}
	_ = json.Unmarshal(stBytes, &stPayload)
	if stPayload.CLIUpdates.AvailableCount != 2 {
		t.Fatalf("expected /api/status cli_updates.available_count=2, got %+v", stPayload.CLIUpdates)
	}

	// Upgrade all -> upgrades claude (restoring PeaceGate wrapper!) and gemini, skips up-to-date codex
	upResp, err := http.Post(base+"/api/cli-tools/upgrade", "application/json", strings.NewReader(`{"tool":"all"}`))
	if err != nil {
		t.Fatal(err)
	}
	upBytes, _ := io.ReadAll(upResp.Body)
	upResp.Body.Close()
	if upResp.StatusCode != 200 {
		t.Fatalf("upgrade all failed: %d %s", upResp.StatusCode, string(upBytes))
	}
	var upPayload struct {
		Results []clitools.UpgradeResult `json:"results"`
		Summary clitools.UpdateSummary   `json:"summary"`
	}
	if err := json.Unmarshal(upBytes, &upPayload); err != nil {
		t.Fatal(err)
	}
	if upPayload.Summary.AvailableCount != 0 {
		t.Fatalf("expected 0 updates left after upgrade all, got %+v (%s)", upPayload.Summary, string(upBytes))
	}
	var claudeRes clitools.UpgradeResult
	for _, r := range upPayload.Results {
		if r.ID == clitools.ToolClaude {
			claudeRes = r
		}
	}
	if !claudeRes.OK || !claudeRes.Upgraded || claudeRes.ToVersion != "2.1.105" || !claudeRes.WrapperRestored {
		t.Fatalf("expected claude wrapper restored after native upgrade, got %+v", claudeRes)
	}
	if st := integrations.InspectClaudeCLI(cfg, srv.integrationsEnv); !st.Integrated {
		t.Fatalf("claude wrapper not restored in integrations: %+v", st)
	}
	if gotW, err := os.ReadFile(agentsCodex); err != nil || string(gotW) != wrapperBody {
		t.Fatalf("expected codex OpenViking wrapper preserved: err=%v", err)
	}
}

func TestCLIToolsUpgradeConflict409(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PEACEGATE_HOME", filepath.Join(root, "home", ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	home := filepath.Join(root, "home")
	v := filepath.Join(home, ".local", "share", "claude", "versions", "2.1.100")
	writeMockExec(t, v, "#!/bin/sh\nif [ \"$1\" = \"update\" ]; then sleep 0.6; fi\necho '2.1.100'\n")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	srv := New(cfg, "/bin/echo")
	srv.cliToolsEnv = clitools.EnvOptions{HomeDir: home, PathEnv: "/usr/bin:/bin"}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer srv.Shutdown(context.Background())
	base := "http://" + srv.ControlAddr()

	doneFirst := make(chan int, 1)
	go func() {
		r, err := http.Post(base+"/api/cli-tools/upgrade", "application/json", strings.NewReader(`{"tool":"claude"}`))
		if err != nil {
			doneFirst <- 0
			return
		}
		r.Body.Close()
		doneFirst <- r.StatusCode
	}()

	time.Sleep(120 * time.Millisecond)
	r2, err := http.Post(base+"/api/cli-tools/upgrade", "application/json", strings.NewReader(`{"tool":"claude"}`))
	if err != nil {
		t.Fatal(err)
	}
	r2.Body.Close()
	if r2.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on concurrent claude upgrade, got %d", r2.StatusCode)
	}
	if code1 := <-doneFirst; code1 != 200 {
		t.Fatalf("first upgrade expected 200, got %d", code1)
	}
}
