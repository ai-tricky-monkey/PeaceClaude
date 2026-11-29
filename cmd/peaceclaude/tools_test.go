package main

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
	"peaceclaude/internal/integrations"
)

func pickFreePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, p, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(p)
	return port
}

func writeToolExec(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestCmdToolsCheckAndUpgradeLocal(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	cfg := config.Default()
	cfg.Listen.HTTPPort = pickFreePort(t)
	cfg.Listen.SOCKS5Port = pickFreePort(t)
	cfg.Listen.ControlPort = pickFreePort(t)
	cfg.Remote.MobilePort = pickFreePort(t)
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	versionsDir := filepath.Join(home, ".local", "share", "claude", "versions")
	claudeOld := filepath.Join(versionsDir, "2.1.100")
	claudeNew := filepath.Join(versionsDir, "2.1.105")
	claudeBin := filepath.Join(home, ".local", "bin", "claude")
	writeToolExec(t, claudeOld, fmt.Sprintf(`#!/bin/sh
if [ "$1" = "--version" ]; then echo "2.1.100 (Claude Code)"; exit 0; fi
if [ "$1" = "update" ]; then
  printf '#!/bin/sh\necho "2.1.105 (Claude Code)"\n' > %q
  chmod 755 %q
  ln -sf %q %q
  echo "updated claude 2.1.105"
  exit 0
fi
`, claudeNew, claudeNew, claudeNew, claudeBin))

	nvmBin := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "bin")
	_ = os.MkdirAll(filepath.Join(home, ".nvm", "alias"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".nvm", "alias", "default"), []byte("v24.13.0\n"), 0o644)

	geminiPkgDir := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "lib", "node_modules", "@google", "gemini-cli")
	_ = os.MkdirAll(filepath.Join(geminiPkgDir, "bundle"), 0o755)
	_ = os.WriteFile(filepath.Join(geminiPkgDir, "package.json"), []byte(`{"name":"@google/gemini-cli","version":"0.70.0"}`), 0o644)
	writeToolExec(t, filepath.Join(geminiPkgDir, "bundle", "gemini.js"), "#!/bin/sh\necho '0.70.0'\n")
	_ = os.MkdirAll(nvmBin, 0o755)
	_ = os.Symlink("../lib/node_modules/@google/gemini-cli/bundle/gemini.js", filepath.Join(nvmBin, "gemini"))

	writeToolExec(t, filepath.Join(nvmBin, "npm"), fmt.Sprintf(`#!/bin/sh
if [ "$1" = "install" ] && [ "$2" = "-g" ] && [ "$3" = "@google/gemini-cli@latest" ]; then
  printf '{"name":"@google/gemini-cli","version":"0.71.1"}\n' > %q
  echo "upgraded gemini 0.71.1"
  exit 0
fi
exit 1
`, filepath.Join(geminiPkgDir, "package.json")))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/claude/latest":
			_, _ = w.Write([]byte("2.1.105\n"))
		case "/@google/gemini-cli/latest":
			_, _ = w.Write([]byte(`{"version":"0.71.1"}`))
		case "/@openai/codex/latest":
			_, _ = w.Write([]byte(`{"version":"0.172.0"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	prevTools := resolveCLIToolsEnv
	prevInt := resolveIntegrateEnv
	defer func() {
		resolveCLIToolsEnv = prevTools
		resolveIntegrateEnv = prevInt
	}()

	intEnv := integrations.EnvOptions{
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
	if r := integrations.ApplyClaudeCLI(cfg, intEnv); !r.OK {
		t.Fatalf("ApplyClaudeCLI failed: %+v", r)
	}
	resolveIntegrateEnv = func() integrations.EnvOptions { return intEnv }
	resolveCLIToolsEnv = func(_ *config.Config, _ bool) clitools.EnvOptions {
		return clitools.EnvOptions{
			HomeDir:             home,
			ClaudeBinPath:       claudeBin,
			PathEnv:             filepath.Join(home, ".local", "bin") + ":" + nvmBin + ":/usr/bin:/bin",
			ClaudeLatestURL:     srv.URL + "/claude/latest",
			NPMRegistryOverride: srv.URL,
			FallbackRegistryURL: srv.URL,
			HTTPClient:          srv.Client(),
		}
	}

	if err := run([]string{"tools", "status", "--check", "--local", "--json"}); err != nil {
		t.Fatalf("tools status --check --local failed: %v", err)
	}
	if err := run([]string{"tools", "upgrade", "all", "--local", "--json"}); err != nil {
		t.Fatalf("tools upgrade all --local failed: %v", err)
	}

	if st := integrations.InspectClaudeCLI(cfg, intEnv); !st.Integrated {
		t.Fatalf("expected PeaceGate wrapper restored after local claude upgrade: %+v", st)
	}
	geminiSt := clitools.InspectTool(resolveCLIToolsEnv(cfg, false), clitools.ToolGemini)
	if geminiSt.CurrentVersion != "0.71.1" {
		t.Fatalf("expected gemini upgraded to 0.71.1, got %+v", geminiSt)
	}

	if err := run([]string{"tools", "upgrade"}); err == nil || !strings.Contains(err.Error(), "用法") {
		t.Fatalf("expected missing target usage error, got %v", err)
	}
	if err := run([]string{"tools", "unknown"}); err == nil {
		t.Fatalf("expected unknown subcommand error")
	}
}

func TestCmdToolsOnlineDaemonPath(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))

	var checkHits, upgradeHits int
	mockDaemon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/health":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/api/cli-tools/check":
			checkHits++
			_, _ = w.Write([]byte(`{"ok":true,"tools":[{"id":"gemini","name":"Gemini CLI","command":"gemini","installed":true,"current_version":"0.70.0","latest_version":"0.71.1","update_available":true,"can_upgrade":true,"install_method":"npm"}],"summary":{"available_count":1}}`))
		case "/api/cli-tools/upgrade":
			upgradeHits++
			_, _ = w.Write([]byte(`{"ok":true,"results":[{"id":"gemini","name":"Gemini CLI","ok":true,"upgraded":true,"from_version":"0.70.0","to_version":"0.71.1","message":"Gemini CLI 已从 0.70.0 升级到 0.71.1"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockDaemon.Close()

	u, _ := url.Parse(mockDaemon.URL)
	port, _ := strconv.Atoi(u.Port())
	cfg := config.Default()
	cfg.Listen.ControlPort = port
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"tools", "status", "--check", "--json"}); err != nil {
		t.Fatalf("online tools status --check failed: %v", err)
	}
	if err := run([]string{"tools", "upgrade", "gemini"}); err != nil {
		t.Fatalf("online tools upgrade gemini failed: %v", err)
	}
	if checkHits != 1 || upgradeHits != 1 {
		t.Fatalf("expected 1 check + 1 upgrade hit, got check=%d upgrade=%d", checkHits, upgradeHits)
	}
}

