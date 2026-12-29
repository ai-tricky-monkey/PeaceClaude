package clitools

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSemverExtractCompareAndSanitize(t *testing.T) {
	if CompareSemver("2.1.99", "2.1.100") >= 0 {
		t.Fatalf("expected 2.1.99 < 2.1.100")
	}
	if CompareSemver("1.0.0-alpha.1", "1.0.0-alpha.2") >= 0 {
		t.Fatalf("expected alpha.1 < alpha.2")
	}
	if CompareSemver("1.0.0-beta.1", "1.0.0") >= 0 {
		t.Fatalf("expected prerelease < release")
	}
	if !IsUpdateAvailable("0.70.0", "0.71.1") {
		t.Fatalf("expected 0.70.0 -> 0.71.1 update available")
	}
	if IsUpdateAvailable("2.1.330", "2.1.328") {
		t.Fatalf("local newer than mirror cache must NOT report update available")
	}

	noisyGemini := `Invalid configuration in /home/demo/.gemini/settings.json:
Error in: mcpServers.douyin
    Unrecognized key(s) in object: 'disabled'
See: https://geminicli.com/docs/reference/configuration/
0.70.0
`
	if got := ExtractVersion(noisyGemini); got != "0.70.0" {
		t.Fatalf("ExtractVersion(gemini) = %q, want 0.70.0", got)
	}
	if got := ExtractVersion("\x1b[32m2.1.328 (Claude Code)\x1b[0m\n"); got != "2.1.328" {
		t.Fatalf("ExtractVersion(claude) = %q, want 2.1.328", got)
	}
	if got := ExtractVersion("codex-cli 0.172.0"); got != "0.172.0" {
		t.Fatalf("ExtractVersion(codex) = %q, want 0.172.0", got)
	}

	raw := "//registry.npmjs.org/:_authToken=npm_SecretToken1234567890\nAuthorization: Bearer topsecret999\nhttps://alice:hunter2@proxy.example:8080\nok line"
	san := SanitizeOutput(raw, 2048)
	for _, secret := range []string{"npm_SecretToken1234567890", "topsecret999", "alice:hunter2"} {
		if strings.Contains(san, secret) {
			t.Fatalf("SanitizeOutput leaked secret %q: %s", secret, san)
		}
	}
	if !strings.Contains(san, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] placeholder in %s", san)
	}
}

func TestReadNPMRegistryIgnoresAuthTokenAndScoped(t *testing.T) {
	home := t.TempDir()
	npmrc := `//registry.npmjs.org/:_authToken=npm_LeakedDemoToken123456
@scope:registry=https://scoped.example.invalid
registry = https://mirror.example.test/
`
	if err := os.WriteFile(filepath.Join(home, ".npmrc"), []byte(npmrc), 0o600); err != nil {
		t.Fatal(err)
	}
	got := readNPMRegistry(EnvOptions{HomeDir: home})
	if got != "https://mirror.example.test" {
		t.Fatalf("readNPMRegistry = %q, want https://mirror.example.test", got)
	}
}

func writeExec(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestInspectAllToolsWithWrapperSymlinkAndSemverSort(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")

	// 1) Claude native versions (verifies 2.1.100 > 2.1.99) + PeaceGate wrapper in ~/.local/bin/claude
	v99 := filepath.Join(home, ".local", "share", "claude", "versions", "2.1.99")
	v100 := filepath.Join(home, ".local", "share", "claude", "versions", "2.1.100")
	writeExec(t, v99, "#!/bin/sh\necho '2.1.99 (Claude Code)'\n")
	writeExec(t, v100, "#!/bin/sh\necho '2.1.100 (Claude Code)'\n")
	claudeWrapper := filepath.Join(home, ".local", "bin", "claude")
	writeExec(t, claudeWrapper, fmt.Sprintf("#!/usr/bin/env bash\n# PeaceGate Fail-Closed launcher\n_embedded_real='%s'\nPEACECLAUDE_ACTIVE=1\nexec /usr/bin/true cli -- \"$@\"\n", v100))

	// 2) Codex: bogus third-party codex-cli earlier in PATH vs OpenViking wrapper -> nvm @openai/codex
	bogusDir := filepath.Join(root, "brew", "bin")
	bogusPkg := filepath.Join(root, "brew", "lib", "node_modules", "codex-cli", "package.json")
	_ = os.MkdirAll(filepath.Dir(bogusPkg), 0o755)
	_ = os.WriteFile(bogusPkg, []byte(`{"name":"codex-cli","version":"0.0.9"}`), 0o644)
	bogusTarget := filepath.Join(root, "brew", "lib", "node_modules", "codex-cli", "bin", "codex")
	writeExec(t, bogusTarget, "#!/bin/sh\necho 'codex-cli 0.0.9'\n")
	_ = os.MkdirAll(bogusDir, 0o755)
	_ = os.Symlink("../lib/node_modules/codex-cli/bin/codex", filepath.Join(bogusDir, "codex"))

	nvmBin := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "bin")
	_ = os.MkdirAll(filepath.Join(home, ".nvm", "alias"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".nvm", "alias", "default"), []byte("v24.13.0\n"), 0o644)
	writeExec(t, filepath.Join(nvmBin, "npm"), "#!/bin/sh\necho npm-mock\n")

	codexPkgDir := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "lib", "node_modules", "@openai", "codex")
	_ = os.MkdirAll(filepath.Join(codexPkgDir, "bin"), 0o755)
	_ = os.WriteFile(filepath.Join(codexPkgDir, "package.json"), []byte(`{"name":"@openai/codex","version":"0.172.0"}`), 0o644)
	writeExec(t, filepath.Join(codexPkgDir, "bin", "codex.js"), "#!/bin/sh\necho 'codex-cli 0.172.0'\n")
	_ = os.MkdirAll(nvmBin, 0o755)
	_ = os.Symlink("../lib/node_modules/@openai/codex/bin/codex.js", filepath.Join(nvmBin, "codex"))

	agentsCodex := filepath.Join(home, ".agents", "bin", "codex")
	writeExec(t, agentsCodex, fmt.Sprintf("#!/usr/bin/env bash\nREAL_CODEX=%q\nexec \"$REAL_CODEX\" \"$@\"\n", filepath.Join(nvmBin, "codex")))
	_ = os.Symlink(agentsCodex, filepath.Join(home, ".local", "bin", "codex"))

	// 3) Gemini via nvm symlink -> package.json 0.70.0
	geminiPkgDir := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "lib", "node_modules", "@google", "gemini-cli")
	_ = os.MkdirAll(filepath.Join(geminiPkgDir, "bundle"), 0o755)
	_ = os.WriteFile(filepath.Join(geminiPkgDir, "package.json"), []byte(`{"name":"@google/gemini-cli","version":"0.70.0"}`), 0o644)
	writeExec(t, filepath.Join(geminiPkgDir, "bundle", "gemini.js"), "#!/bin/sh\necho '0.70.0'\n")
	_ = os.Symlink("../lib/node_modules/@google/gemini-cli/bundle/gemini.js", filepath.Join(nvmBin, "gemini"))

	// Mock upstream servers
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/claude/latest":
			_, _ = w.Write([]byte("2.1.105\n"))
		case "/@openai/codex/latest":
			_, _ = w.Write([]byte(`{"version":"0.173.0"}`))
		case "/@google/gemini-cli/latest":
			_, _ = w.Write([]byte(`{"version":"0.71.1"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	env := EnvOptions{
		HomeDir:             home,
		ExtraBinDirs:        []string{bogusDir},
		PathEnv:             bogusDir + ":/usr/bin:/bin",
		ClaudeLatestURL:     srv.URL + "/claude/latest",
		NPMRegistryOverride: srv.URL,
		FallbackRegistryURL: srv.URL,
		HTTPClient:          srv.Client(),
	}

	mgr := NewManager()
	list, summary := mgr.CheckAll(context.Background(), env, true)
	if len(list) != len(AllTools) {
		t.Fatalf("expected %d tools, got %d", len(AllTools), len(list))
	}
	if summary.AvailableCount != 3 {
		t.Fatalf("expected 3 available updates, got %+v", summary)
	}

	byID := map[ToolID]ToolStatus{}
	for _, st := range list {
		byID[st.ID] = st
	}

	if got := byID[ToolClaude]; !got.Installed || got.CurrentVersion != "2.1.100" || got.LatestVersion != "2.1.105" || got.InstallMethod != MethodNative || got.WrapperPath != claudeWrapper {
		t.Fatalf("unexpected claude status: %+v", got)
	}
	if got := byID[ToolCodex]; !got.Installed || got.PackageName != "@openai/codex" || got.CurrentVersion != "0.172.0" || got.LatestVersion != "0.173.0" || got.InstallMethod != MethodNPM || got.WrapperPath == "" {
		t.Fatalf("unexpected codex status: %+v", got)
	}
	if got := byID[ToolGemini]; !got.Installed || got.PackageName != "@google/gemini-cli" || got.CurrentVersion != "0.70.0" || got.LatestVersion != "0.71.1" || got.InstallMethod != MethodNPM {
		t.Fatalf("unexpected gemini status: %+v", got)
	}
}

func TestUpgradeClaudeNativeAndNPMWithoutOverwritingCodexWrapper(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	versionsDir := filepath.Join(home, ".local", "share", "claude", "versions")
	claudeBin := filepath.Join(home, ".local", "bin", "claude")

	// Mock native claude binary that installs 2.1.105 and overwrites ~/.local/bin/claude on `update`
	oldVer := filepath.Join(versionsDir, "2.1.100")
	writeExec(t, oldVer, fmt.Sprintf(`#!/bin/sh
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
  echo "Successfully updated to 2.1.105"
  exit 0
fi
`, filepath.Join(versionsDir, "2.1.105"), filepath.Join(versionsDir, "2.1.105"), filepath.Join(versionsDir, "2.1.105"), claudeBin))
	writeExec(t, claudeBin, fmt.Sprintf("#!/usr/bin/env bash\n# PeaceGate Fail-Closed launcher\n_embedded_real='%s'\nPEACECLAUDE_ACTIVE=1\nexec /usr/bin/true cli -- \"$@\"\n", oldVer))

	// Mock nvm node/npm for codex + wrapper
	nvmBin := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "bin")
	codexPkgDir := filepath.Join(home, ".nvm", "versions", "node", "v24.13.0", "lib", "node_modules", "@openai", "codex")
	_ = os.MkdirAll(filepath.Join(codexPkgDir, "bin"), 0o755)
	_ = os.WriteFile(filepath.Join(codexPkgDir, "package.json"), []byte(`{"name":"@openai/codex","version":"0.172.0"}`), 0o644)
	writeExec(t, filepath.Join(codexPkgDir, "bin", "codex.js"), "#!/bin/sh\necho '0.172.0'\n")
	_ = os.MkdirAll(nvmBin, 0o755)
	_ = os.Symlink("../lib/node_modules/@openai/codex/bin/codex.js", filepath.Join(nvmBin, "codex"))
	agentsCodex := filepath.Join(home, ".agents", "bin", "codex")
	wrapperText := fmt.Sprintf("#!/usr/bin/env bash\nREAL_CODEX=%q\nexec \"$REAL_CODEX\" \"$@\"\n", filepath.Join(nvmBin, "codex"))
	writeExec(t, agentsCodex, wrapperText)
	_ = os.Symlink(agentsCodex, filepath.Join(home, ".local", "bin", "codex"))

	writeExec(t, filepath.Join(nvmBin, "npm"), fmt.Sprintf(`#!/bin/sh
if [ "$1" = "install" ] && [ "$2" = "-g" ] && [ "$3" = "@openai/codex@latest" ]; then
  printf '{"name":"@openai/codex","version":"0.173.0"}\n' > %q
  echo "npm_SecretShouldBeRedacted updated @openai/codex@0.173.0"
  exit 0
fi
exit 1
`, filepath.Join(codexPkgDir, "package.json")))

	env := EnvOptions{
		HomeDir:      home,
		PathEnv:      filepath.Join(home, ".local", "bin") + ":/usr/bin:/bin",
		HTTPProxyURL: "http://127.0.0.1:18897",
	}

	mgr := NewManager()
	restoredCalled := false
	resClaude, err := mgr.Upgrade(context.Background(), env, ToolClaude, func(o EnvOptions) any {
		return true
	}, func(o EnvOptions, state any, res *UpgradeResult) {
		if was, _ := state.(bool); was {
			// Verify native `update` broke wrapper and postHook restores it
			if _, isPeace := unwrapShellLauncher(claudeBin); !isPeace {
				restoredCalled = true
				res.WrapperRestored = true
			}
		}
	})
	if err != nil || !resClaude.OK || !resClaude.Upgraded || resClaude.ToVersion != "2.1.105" || !restoredCalled || !resClaude.WrapperRestored {
		t.Fatalf("unexpected claude upgrade result: err=%v restored=%v res=%+v", err, restoredCalled, resClaude)
	}

	resCodex, err := mgr.Upgrade(context.Background(), env, ToolCodex, nil, nil)
	if err != nil || !resCodex.OK || !resCodex.Upgraded || resCodex.FromVersion != "0.172.0" || resCodex.ToVersion != "0.173.0" {
		t.Fatalf("unexpected codex upgrade result: err=%v res=%+v", err, resCodex)
	}
	if strings.Contains(resCodex.OutputTail, "npm_SecretShouldBeRedacted") {
		t.Fatalf("expected secret in npm output to be redacted: %s", resCodex.OutputTail)
	}
	// Ensure ~/.agents/bin/codex wrapper was never overwritten
	gotWrapper, err := os.ReadFile(agentsCodex)
	if err != nil || string(gotWrapper) != wrapperText {
		t.Fatalf("expected agents codex wrapper untouched, err=%v", err)
	}
}

func TestManagerConcurrentUpgradeReturnsInProgress(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	versionsDir := filepath.Join(home, ".local", "share", "claude", "versions")
	started := make(chan struct{})
	release := make(chan struct{})

	writeExec(t, filepath.Join(versionsDir, "2.1.100"), "#!/bin/sh\nsleep 0.4\necho '2.1.100 (Claude Code)'\n")
	env := EnvOptions{HomeDir: home, PathEnv: "/usr/bin:/bin"}
	mgr := NewManager()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = mgr.Upgrade(context.Background(), env, ToolClaude, func(EnvOptions) any {
			close(started)
			<-release
			return nil
		}, nil)
	}()

	<-started
	_, err := mgr.Upgrade(context.Background(), env, ToolClaude, nil, nil)
	close(release)
	wg.Wait()

	if !errors.Is(err, ErrUpgradeInProgress) {
		t.Fatalf("expected ErrUpgradeInProgress, got %v", err)
	}
}

func TestUpgradeBlockedWhenThirdPartyCodexOnly(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	brewBin := filepath.Join(root, "brew", "bin")
	pkgJSON := filepath.Join(root, "brew", "lib", "node_modules", "codex-cli", "package.json")
	_ = os.MkdirAll(filepath.Dir(pkgJSON), 0o755)
	_ = os.WriteFile(pkgJSON, []byte(`{"name":"codex-cli","version":"0.0.9"}`), 0o644)
	target := filepath.Join(root, "brew", "lib", "node_modules", "codex-cli", "bin", "codex")
	writeExec(t, target, "#!/bin/sh\necho '0.0.9'\n")
	_ = os.MkdirAll(brewBin, 0o755)
	_ = os.Symlink("../lib/node_modules/codex-cli/bin/codex", filepath.Join(brewBin, "codex"))

	env := EnvOptions{HomeDir: home, PathEnv: brewBin + ":/usr/bin:/bin"}
	res := UpgradeTool(context.Background(), env, ToolCodex)
	if res.OK {
		t.Fatalf("expected third-party codex-cli upgrade to be refused: %+v", res)
	}
	if !strings.Contains(res.Message, "@openai/codex") {
		t.Fatalf("expected warning mentioning @openai/codex, got %q", res.Message)
	}
}

func TestManagerSummaryReflectsLocalAndCacheWithoutNetwork(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	versionsDir := filepath.Join(home, ".local", "share", "claude", "versions")
	writeExec(t, filepath.Join(versionsDir, "2.1.100"), "#!/bin/sh\necho '2.1.100 (Claude Code)'\n")
	env := EnvOptions{HomeDir: home, PathEnv: "/usr/bin:/bin"}

	mgr := NewManager()
	mgr.SeedForTest(ToolClaude, "2.1.105", "mock", "", time.Now())
	_, sum1 := mgr.CachedList(env)
	if sum1.AvailableCount != 1 {
		t.Fatalf("expected 1 update available, got %+v", sum1)
	}
	sum2 := mgr.Summary(env)
	var claudeItem UpdateItem
	for _, it := range sum2.Items {
		if it.ID == ToolClaude {
			claudeItem = it
		}
	}
	if sum2.AvailableCount != 1 || len(sum2.Items) != len(AllTools) || claudeItem.LatestVersion != "2.1.105" {
		t.Fatalf("unexpected Summary: %+v", sum2)
	}
}

func TestHomebrewCaskCheckLatestAndUpgradeConsistency(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	brewBin := filepath.Join(root, "brew", "bin")
	caskBin := filepath.Join(root, "brew", "Caskroom", "claude-code", "2.1.352", "claude")
	writeExec(t, caskBin, "#!/bin/sh\necho '2.1.352 (Claude Code)'\n")
	writeExec(t, filepath.Join(brewBin, "brew"), "#!/bin/sh\necho 'Warning: Not upgrading claude-code, the latest version is already installed'\nexit 0\n")

	var mu sync.Mutex
	caskVer := "2.1.352"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		cv := caskVer
		mu.Unlock()
		switch r.URL.Path {
		case "/@anthropic-ai/claude-code/latest":
			_, _ = fmt.Fprint(w, `{"version":"2.1.358"}`)
		case "/api/cask/claude-code.json":
			_, _ = fmt.Fprintf(w, `{"token":"claude-code","version":"%s"}`, cv)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	env := EnvOptions{
		HomeDir:             home,
		PathEnv:             brewBin + ":/usr/bin:/bin",
		ExtraBinDirs:        []string{brewBin},
		ClaudeCLIPath:       caskBin,
		FallbackRegistryURL: srv.URL,
		HomebrewAPIBaseURL:  srv.URL + "/api",
		HTTPClient:          srv.Client(),
	}

	// 1. 反例守卫：Homebrew cask 绝不能拿 npm 的 2.1.358 误报更新
	st := InspectTool(env, ToolClaude)
	if st.InstallMethod != MethodHomebrew || !st.brewIsCask {
		t.Fatalf("expected homebrew cask install method, got %+v", st)
	}
	latest, src, errMsg := CheckLatest(context.Background(), env, st)
	if errMsg != "" || latest != "2.1.352" || src != "homebrew-cask" {
		t.Fatalf("expected homebrew-cask 2.1.352, got latest=%q src=%q err=%q", latest, src, errMsg)
	}
	if IsUpdateAvailable(st.CurrentVersion, latest) {
		t.Fatalf("expected no update available when cask matches local 2.1.352")
	}

	// 2. 正例：旧缓存残留 npm 2.1.358 时点击升级，升级完成后缓存必须立刻同步为 cask 2.1.352
	mgr := NewManager()
	mgr.SeedForTest(ToolClaude, "2.1.358", "registry.npmjs.org", "", time.Now())
	res, err := mgr.UpgradeWithHooks(context.Background(), env, ToolClaude, UpgradeHooks{})
	if err != nil || !res.OK {
		t.Fatalf("expected upgrade OK, got res=%+v err=%v", res, err)
	}
	if !strings.Contains(res.Message, "homebrew-cask") || !strings.Contains(res.Message, "2.1.352") {
		t.Fatalf("expected channel-aligned latest message, got %q", res.Message)
	}
	list, sum := mgr.CachedList(env)
	var claudeSt ToolStatus
	for _, it := range list {
		if it.ID == ToolClaude {
			claudeSt = it
		}
	}
	if claudeSt.LatestVersion != "2.1.352" || claudeSt.UpdateAvailable || sum.AvailableCount != 0 {
		t.Fatalf("expected cache synced to 2.1.352 with 0 updates, got st=%+v sum=%+v", claudeSt, sum)
	}

	// 3. 滞后诚实提示守卫：远端 cask 已发 2.1.358，但本机 brew upgrade 未升到 2.1.358 时绝不谎称“已是最新版本”
	mu.Lock()
	caskVer = "2.1.358"
	mu.Unlock()
	resStale, err := mgr.UpgradeWithHooks(context.Background(), env, ToolClaude, UpgradeHooks{})
	if err != nil || !resStale.OK {
		t.Fatalf("expected stale upgrade call OK, got res=%+v err=%v", resStale, err)
	}
	if strings.Contains(resStale.Message, "已是最新版本") || !strings.Contains(resStale.Message, "brew update") || !strings.Contains(resStale.Message, "2.1.358") {
		t.Fatalf("expected honest brew update hint message, got %q", resStale.Message)
	}
}
