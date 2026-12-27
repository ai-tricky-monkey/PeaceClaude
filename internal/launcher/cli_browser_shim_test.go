package launcher

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/profile"
)

func TestCLIBrowserShimsAndBuildIsolatedEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell shims not used on windows")
	}
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	cfg := config.Default()
	prof, err := profile.Ensure(cfg, "shim-test", "")
	if err != nil {
		t.Fatal(err)
	}
	shimDir, browserCmd, err := EnsureCLIBrowserShims("/usr/local/bin/peaceclaude")
	if err != nil {
		t.Fatalf("EnsureCLIBrowserShims: %v", err)
	}
	fi, err := os.Stat(browserCmd)
	if err != nil || fi.Mode().Perm()&0o100 == 0 {
		t.Fatalf("expected executable browser shim, stat=%v err=%v", fi, err)
	}
	rawBrowser, _ := os.ReadFile(browserCmd)
	if !strings.Contains(string(rawBrowser), "route-url") {
		t.Fatalf("browser shim missing route-url: %s", string(rawBrowser))
	}
	if runtime.GOOS == "darwin" {
		openShim := filepath.Join(shimDir, "open")
		rawOpen, err := os.ReadFile(openShim)
		if err != nil || !strings.Contains(string(rawOpen), "https://claude.ai/*") || !strings.Contains(string(rawOpen), "/usr/bin/open") {
			t.Fatalf("unexpected macOS open shim: err=%v body=%s", err, string(rawOpen))
		}
	}

	env := BuildIsolatedEnvWithBrowserShim(cfg, prof, egress.GateSnapshot{EffectiveTimezone: "America/Denver"}, "/usr/local/bin/peaceclaude", []string{"PATH=/usr/bin:/bin"})
	var gotBrowser, gotPath, gotBin string
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		switch k {
		case "BROWSER":
			gotBrowser = v
		case "PATH":
			gotPath = v
		case "PEACECLAUDE_BIN":
			gotBin = v
		}
	}
	if gotBrowser != browserCmd || gotBin != "/usr/local/bin/peaceclaude" || !strings.HasPrefix(gotPath, shimDir) {
		t.Fatalf("env missing shim wiring: BROWSER=%q BIN=%q PATH=%q", gotBrowser, gotBin, gotPath)
	}
}

func TestInstallDesktopLauncherAppDeclaresURLSchemes(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("darwin Info.plist test")
	}
	outDir := t.TempDir()
	appDir, err := InstallDesktopLauncherAppTo("", outDir)
	if err != nil {
		t.Fatalf("InstallDesktopLauncherAppTo: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(appDir, "Contents", "Info.plist"))
	if err != nil {
		t.Fatal(err)
	}
	plist := string(raw)
	for _, want := range []string{"CFBundleURLTypes", "<string>http</string>", "<string>https</string>", "<string>peaceclaude</string>"} {
		if !strings.Contains(plist, want) {
			t.Fatalf("Info.plist missing %s", want)
		}
	}
}
