package launcher

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMacDesktopLaunchPayload(t *testing.T) {
	spec := &DesktopSpec{
		Binary:  "/Applications/Claude.app/Contents/MacOS/Claude",
		DataDir: "/tmp/测试 profile/desktop-data",
		Args: []string{
			"--user-data-dir=/tmp/测试 profile/desktop-data",
			"--proxy-pac-url=http://127.0.0.1:18899/peaceclaude.pac?mode=desktop",
			"--disable-quic", "-AppleLanguages", "(en-US)", "claude://example/test?a=b",
		},
		Env: []string{"CLAUDE_CONFIG_DIR=/tmp/测试 profile", "HTTPS_PROXY=http://127.0.0.1:18897", "TEST=one=two"},
	}
	cmd, err := macDesktopCommand(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path != "/usr/bin/osascript" || len(cmd.Args) != 5 || cmd.Args[4] != macDesktopLauncher {
		t.Fatal("expected a fixed AppKit bridge command with no profile data in argv")
	}
	var input struct {
		Binary, Bundle string
		Args           []string
		Env            map[string]string
	}
	if err := json.NewDecoder(cmd.Stdin).Decode(&input); err != nil {
		t.Fatal(err)
	}
	if input.Bundle != "/Applications/Claude.app" || input.Binary != spec.Binary || !reflect.DeepEqual(input.Args, spec.Args) {
		t.Fatal("launch must preserve the configured app and all arguments")
	}
	for _, entry := range spec.Env {
		k, v, _ := strings.Cut(entry, "=")
		if input.Env[k] != v {
			t.Fatalf("environment mismatch for %s", k)
		}
	}

	line := spec.Binary + " " + strings.Join(spec.Args, " ")
	if !matchesMacDesktop(spec, line) {
		t.Fatal("expected exact isolated process")
	}
	for _, invalid := range []string{
		"/tmp" + line,
		strings.Replace(line, "测试 profile", "other", 1),
		strings.Replace(line, "18899", "18898", 1),
		strings.Replace(line, "--disable-quic", "--disable-quic-extra", 1),
	} {
		if matchesMacDesktop(spec, invalid) {
			t.Fatal("wrong app, profile or network flags must not be accepted")
		}
	}
}

func TestMacDesktopRejectsWrongBundle(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	spec := &DesktopSpec{
		Binary: filepath.Join(t.TempDir(), "Missing.app/Contents/MacOS/Claude"),
		Args:   []string{"--user-data-dir=/tmp/unused"},
	}
	if verifyMacDesktop(ctx, spec) == nil {
		t.Fatal("missing app passed signature verification")
	}
	// Exercise the real LaunchServices error callback without opening any app.
	cmd, err := macDesktopCommand(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.Output()
	if err != nil || !strings.HasPrefix(string(out), "error ") {
		t.Fatalf("expected LaunchServices failure for missing bundle, got %q (%v)", out, err)
	}
}
