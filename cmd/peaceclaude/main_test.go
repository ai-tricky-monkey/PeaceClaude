package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

func allocUnusedPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("allocUnusedPort: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func setupIsolatedCLIEnv(t *testing.T) (*config.Config, string) {
	t.Helper()
	home := t.TempDir()
	peaceHome := filepath.Join(home, ".peaceclaude")
	t.Setenv("HOME", home)
	t.Setenv("PEACEGATE_HOME", peaceHome)
	t.Setenv("PEACECLAUDE_HOME", "")
	t.Setenv("PEACECLAUDE_NO_LAUNCHD", "1")
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")

	cfg := config.Default()
	cfg.Listen.HTTPPort = allocUnusedPort(t)
	cfg.Listen.SOCKS5Port = allocUnusedPort(t)
	cfg.Listen.ControlPort = allocUnusedPort(t)
	if err := config.Save(cfg); err != nil {
		t.Fatalf("config.Save: %v", err)
	}
	return cfg, peaceHome
}

func TestRunHelpVersionAndUnknownCommand(t *testing.T) {
	setupIsolatedCLIEnv(t)

	if err := run([]string{"--help"}); err != nil {
		t.Fatalf("run --help: %v", err)
	}
	if err := run([]string{"version"}); err != nil {
		t.Fatalf("run version: %v", err)
	}

	err := run([]string{"nonexistent-subcommand"})
	if err == nil {
		t.Fatal("expected error for unknown command")
	}
	if !strings.Contains(err.Error(), "peacegate --help") {
		t.Fatalf("expected peacegate --help hint, got: %v", err)
	}
	if strings.Contains(err.Error(), "peaceclaude --help") {
		t.Fatalf("legacy peaceclaude --help hint must not appear, got: %v", err)
	}
}

func TestUsageTextContainsDualTrackAliasesAndKeyCommands(t *testing.T) {
	u := usageText()
	for _, want := range []string{
		"PeaceGate",
		"pgate / peaceclaude / pclaude",
		"app [run|takeover|reset|install]",
		"providers [list|enable <id>|disable <id>]",
		"integrate [status|orca|t3code|claude-cli|all]",
		"uninstall [--purge-data]",
	} {
		if !strings.Contains(u, want) {
			t.Fatalf("usageText missing %q", want)
		}
	}
}

func TestCmdProvidersEnableDisableAndProtectClaude(t *testing.T) {
	setupIsolatedCLIEnv(t)

	if err := run([]string{"providers", "list", "--json"}); err != nil {
		t.Fatalf("providers list --json: %v", err)
	}

	if err := run([]string{"providers", "disable", "claude"}); err == nil || !strings.Contains(err.Error(), "必选") {
		t.Fatalf("expected error preventing disabling claude pack, got: %v", err)
	}

	if err := run([]string{"providers", "enable", "openai"}); err != nil {
		t.Fatalf("providers enable openai: %v", err)
	}
	reloaded, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if !slices.Contains(reloaded.Shield.EnabledProviderPacks, "openai") {
		t.Fatalf("expected openai enabled in sandbox config, got %v", reloaded.Shield.EnabledProviderPacks)
	}

	if err := run([]string{"providers", "disable", "openai"}); err != nil {
		t.Fatalf("providers disable openai: %v", err)
	}
	reloaded, err = config.Load()
	if err != nil {
		t.Fatalf("config.Load after disable: %v", err)
	}
	if slices.Contains(reloaded.Shield.EnabledProviderPacks, "openai") {
		t.Fatalf("expected openai disabled in sandbox config, got %v", reloaded.Shield.EnabledProviderPacks)
	}

	if err := run([]string{"providers", "enable", "bogus-pack"}); err == nil {
		t.Fatal("expected error for unknown provider pack")
	}
}

func TestCmdAppSubcommandValidation(t *testing.T) {
	cfg, _ := setupIsolatedCLIEnv(t)
	if _, err := profile.Ensure(cfg, cfg.ActiveProfile, "test"); err != nil {
		t.Fatalf("profile.Ensure: %v", err)
	}

	err := run([]string{"app", "bogus"})
	if err == nil || !strings.Contains(err.Error(), "takeover") {
		t.Fatalf("expected unknown app error listing takeover, got: %v", err)
	}

	if err := run([]string{"app", "reset", "--dry-run"}); err != nil {
		t.Fatalf("app reset --dry-run: %v", err)
	}
}

func TestCmdIntegrateValidationAndStatus(t *testing.T) {
	setupIsolatedCLIEnv(t)

	if err := run([]string{"integrate", "status", "--json"}); err != nil {
		t.Fatalf("integrate status --json: %v", err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"integrate", "apply"}, "用法:"},
		{[]string{"integrate", "rollback"}, "用法:"},
		{[]string{"integrate", "rollback", "bogus"}, "未知回滚目标"},
		{[]string{"integrate", "bogus"}, "未知 integrate 子命令"},
	} {
		err := run(tc.args)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("integrate %v = %v, want substring %q", tc.args, err, tc.want)
		}
	}
}

func TestCmdConfigSetAndShow(t *testing.T) {
	setupIsolatedCLIEnv(t)

	if err := run([]string{"config", "set", "cli_path", "/sandbox/bin/claude"}); err != nil {
		t.Fatalf("config set cli_path: %v", err)
	}
	reloaded, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if reloaded.Binaries.ClaudeCLIPath != "/sandbox/bin/claude" {
		t.Fatalf("expected persisted cli_path, got %q", reloaded.Binaries.ClaudeCLIPath)
	}

	if err := run([]string{"config", "set", "no_such_key", "1"}); err == nil {
		t.Fatal("expected error for unsupported config key")
	}
	if err := run([]string{"config", "show"}); err != nil {
		t.Fatalf("config show: %v", err)
	}
}

func TestRunUninstallRemovesAllAppsAndPreservesOthers(t *testing.T) {
	_, peaceHome := setupIsolatedCLIEnv(t)
	root := t.TempDir()
	sysApps := filepath.Join(root, "Applications")
	userApps := filepath.Join(root, "UserApplications")

	for _, p := range []string{
		filepath.Join(sysApps, "PeaceGate.app"),
		filepath.Join(sysApps, "PeaceClaude.app"),
		filepath.Join(sysApps, "KeepMe.app"),
		filepath.Join(userApps, "CageClaude.app"),
		filepath.Join(userApps, "Claude (cageclaude).app"),
		filepath.Join(userApps, "Claude (peaceclaude).app"),
	} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", p, err)
		}
	}

	serviceCalled := false
	stubUninstallService := func(*config.Config) error {
		serviceCalled = true
		return nil
	}

	if err := runUninstall([]string{"--app"}, []string{sysApps, userApps}, stubUninstallService); err != nil {
		t.Fatalf("runUninstall without purge: %v", err)
	}
	if !serviceCalled {
		t.Fatal("expected uninstallService callback to be invoked")
	}
	for _, gone := range []string{
		filepath.Join(sysApps, "PeaceGate.app"),
		filepath.Join(sysApps, "PeaceClaude.app"),
		filepath.Join(userApps, "CageClaude.app"),
		filepath.Join(userApps, "Claude (cageclaude).app"),
		filepath.Join(userApps, "Claude (peaceclaude).app"),
	} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("expected launcher bundle %s to be removed, err=%v", gone, err)
		}
	}
	if _, err := os.Stat(filepath.Join(sysApps, "KeepMe.app")); err != nil {
		t.Fatalf("unrelated KeepMe.app must be preserved: %v", err)
	}
	if _, err := os.Stat(peaceHome); err != nil {
		t.Fatalf("peaceHome must be preserved without --purge-data: %v", err)
	}

	// Re-create one app and verify --purge-data removes peaceHome too.
	if err := os.MkdirAll(filepath.Join(sysApps, "PeaceGate.app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := runUninstall([]string{"--app", "--purge-data"}, []string{sysApps, userApps}, stubUninstallService); err != nil {
		t.Fatalf("runUninstall --app --purge-data: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sysApps, "PeaceGate.app")); !os.IsNotExist(err) {
		t.Fatalf("PeaceGate.app should be removed on --purge-data")
	}
	if _, err := os.Stat(peaceHome); !os.IsNotExist(err) {
		t.Fatalf("peaceHome %s should be purged on --purge-data", peaceHome)
	}
}

func TestRunUninstallWithoutConfigCreatesNoFilesAndSurfacesServiceError(t *testing.T) {
	home := t.TempDir()
	peaceHome := filepath.Join(home, ".peaceclaude")
	t.Setenv("HOME", home)
	t.Setenv("PEACEGATE_HOME", peaceHome)
	t.Setenv("PEACECLAUDE_HOME", "")

	appDir := filepath.Join(home, "Applications")
	if err := os.MkdirAll(filepath.Join(appDir, "PeaceGate.app"), 0o755); err != nil {
		t.Fatal(err)
	}

	var receivedCfg *config.Config
	err := runUninstall([]string{"--app"}, []string{appDir}, func(cfg *config.Config) error {
		receivedCfg = cfg
		return nil
	})
	if err != nil {
		t.Fatalf("runUninstall without config.json failed: %v", err)
	}
	if receivedCfg == nil {
		t.Fatal("expected uninstallService to receive default config when config.json is absent")
	}
	if _, err := os.Stat(config.ConfigPath()); !os.IsNotExist(err) {
		t.Fatalf("runUninstall must NOT create config.json when absent, err=%v", err)
	}
	if _, err := os.Stat(peaceHome); !os.IsNotExist(err) {
		t.Fatalf("runUninstall must NOT create empty peaceHome %s when absent, err=%v", peaceHome, err)
	}
	if _, err := os.Stat(filepath.Join(appDir, "PeaceGate.app")); !os.IsNotExist(err) {
		t.Fatalf("PeaceGate.app should still be removed even when config.json is absent")
	}

	// Verify uninstallService error is surfaced rather than silently discarded.
	wantErr := errors.New("launchctl bootout failed")
	err = runUninstall([]string{"--no-app"}, []string{appDir}, func(*config.Config) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected runUninstall to surface service uninstall error %v, got %v", wantErr, err)
	}
}

func TestRunSetupAndUninstallSandboxProtectionAndAppFlags(t *testing.T) {
	_, _ = setupIsolatedCLIEnv(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "Applications")
	appBundle := filepath.Join(appDir, "PeaceGate.app")
	if err := os.MkdirAll(appBundle, 0o755); err != nil {
		t.Fatal(err)
	}

	// 1. In custom PEACEGATE_HOME sandbox without --app, runSetup MUST skip installApp.
	installCalls := 0
	stubInstall := func(string) (string, error) {
		installCalls++
		return appBundle, nil
	}
	stubStart := func(*config.Config, string, bool) error { return nil }

	if err := runSetup([]string{"--no-launchd"}, stubInstall, stubStart); err != nil {
		t.Fatalf("runSetup sandbox default: %v", err)
	}
	if installCalls != 0 {
		t.Fatalf("expected runSetup in custom home sandbox to skip app install without --app, got %d calls", installCalls)
	}

	// 2. Explicit --no-app skips installApp; --app forces installApp even in sandbox.
	if err := runSetup([]string{"--no-app", "--no-launchd"}, stubInstall, stubStart); err != nil {
		t.Fatalf("runSetup --no-app: %v", err)
	}
	if installCalls != 0 {
		t.Fatalf("expected --no-app to skip app install, got %d", installCalls)
	}
	if err := runSetup([]string{"--app", "--no-launchd"}, stubInstall, stubStart); err != nil {
		t.Fatalf("runSetup --app: %v", err)
	}
	if installCalls != 1 {
		t.Fatalf("expected --app to force app install in sandbox, got %d calls", installCalls)
	}
	if err := runSetup([]string{"--app", "--no-app"}, stubInstall, stubStart); err == nil {
		t.Fatal("expected error when passing both --app and --no-app to setup")
	}

	// 3. In custom PEACEGATE_HOME sandbox without --app, runUninstall MUST NOT remove PeaceGate.app.
	if err := runUninstall(nil, []string{appDir}, func(*config.Config) error { return nil }); err != nil {
		t.Fatalf("runUninstall sandbox default: %v", err)
	}
	if _, err := os.Stat(appBundle); err != nil {
		t.Fatalf("sandbox runUninstall without --app must preserve PeaceGate.app, err=%v", err)
	}
	if err := runUninstall([]string{"--no-app"}, []string{appDir}, func(*config.Config) error { return nil }); err != nil {
		t.Fatalf("runUninstall --no-app: %v", err)
	}
	if _, err := os.Stat(appBundle); err != nil {
		t.Fatalf("runUninstall --no-app must preserve PeaceGate.app, err=%v", err)
	}
	if err := runUninstall([]string{"--app", "--no-app"}, []string{appDir}, func(*config.Config) error { return nil }); err == nil {
		t.Fatal("expected error when passing both --app and --no-app to uninstall")
	}

	// 4. Without custom home env (PEACEGATE_HOME/PEACECLAUDE_HOME unset), --no-app still skips and default installs.
	t.Setenv("PEACEGATE_HOME", "")
	t.Setenv("PEACECLAUDE_HOME", "")
	installCalls = 0
	if err := runSetup([]string{"--no-app", "--no-launchd"}, stubInstall, stubStart); err != nil {
		t.Fatalf("runSetup non-sandbox --no-app: %v", err)
	}
	if installCalls != 0 {
		t.Fatalf("expected --no-app to skip app install even outside sandbox, got %d", installCalls)
	}
	if err := runSetup([]string{"--no-launchd"}, stubInstall, stubStart); err != nil {
		t.Fatalf("runSetup non-sandbox default: %v", err)
	}
	if installCalls != 1 {
		t.Fatalf("expected default non-sandbox runSetup to install app, got %d", installCalls)
	}
	if err := runUninstall([]string{"--no-app"}, []string{appDir}, func(*config.Config) error { return nil }); err != nil {
		t.Fatalf("runUninstall non-sandbox --no-app: %v", err)
	}
	if _, err := os.Stat(appBundle); err != nil {
		t.Fatalf("non-sandbox runUninstall --no-app must preserve PeaceGate.app, err=%v", err)
	}
}

func TestProfileCreateTrailingFlagsAndUsageOrder(t *testing.T) {
	setupIsolatedCLIEnv(t)

	err := run([]string{"profile", "create"})
	if err == nil || !strings.Contains(err.Error(), "用法: peacegate profile create [--note '...'] [--use] <name>") {
		t.Fatalf("expected updated usage order in profile create error, got: %v", err)
	}

	if err := run([]string{"profile", "create", "acct2", "--note", "work", "--use"}); err != nil {
		t.Fatalf("profile create with trailing flags failed: %v", err)
	}
	reloaded, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if reloaded.ActiveProfile != "acct2" {
		t.Fatalf("expected ActiveProfile=acct2 after --use, got %q", reloaded.ActiveProfile)
	}
	list, err := profile.List(reloaded)
	if err != nil {
		t.Fatalf("profile.List: %v", err)
	}
	var found bool
	for _, p := range list {
		if p.Name == "acct2" && p.Note == "work" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected created profile acct2 with note=work, got %+v", list)
	}
}
