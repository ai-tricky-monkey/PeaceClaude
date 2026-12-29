package onestop

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func buildFakeClaudeZip(t *testing.T, ver string) (data []byte, sum string) {
	t.Helper()
	tmp := filepath.Join(t.TempDir(), "fake.zip")
	f, err := os.Create(tmp)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(f)
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>com.anthropic.claudefordesktop</string>
<key>CFBundleShortVersionString</key><string>` + ver + `</string>
</dict></plist>`
	w, err := zw.Create("Claude.app/Contents/Info.plist")
	if err != nil {
		t.Fatalf("zip entry: %v", err)
	}
	if _, err := w.Write([]byte(plist)); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("file close: %v", err)
	}
	data, err = os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}
	h := sha256.Sum256(data)
	return data, hex.EncodeToString(h[:])
}

func TestValidateDownloadURLWhitelist(t *testing.T) {
	claude := productSpecs[ProductClaude]
	if err := validateDownloadURL(DefaultClaudeReleasesURL, "https://downloads.claude.ai/releases/darwin/universal/1.0.0/Claude.zip", claude); err != nil {
		t.Fatalf("expected official URL allowed, got: %v", err)
	}
	if err := validateDownloadURL(DefaultClaudeReleasesURL, "http://downloads.claude.ai/releases/Claude.zip", claude); err == nil {
		t.Fatalf("expected non-HTTPS rejected")
	}
	if err := validateDownloadURL(DefaultClaudeReleasesURL, "https://evil.example/Claude.zip", claude); err == nil {
		t.Fatalf("expected untrusted host rejected")
	}
	agy := productSpecs[ProductAntigravity]
	if err := validateDownloadURL(DefaultAntigravityCaskURL, "https://storage.googleapis.com/other-bucket/Antigravity.dmg", agy); err == nil {
		t.Fatalf("expected non-prefix storage bucket path rejected")
	}
	if err := validateDownloadURL(DefaultAntigravityCaskURL, "https://storage.googleapis.com/antigravity-public/antigravity-hub/1.0/darwin-arm/Antigravity.dmg", agy); err != nil {
		t.Fatalf("expected official antigravity path allowed, got: %v", err)
	}
}

func TestInstallDesktopAppFromMockAndIdempotentSkip(t *testing.T) {
	zipBytes, _ := buildFakeClaudeZip(t, "1.2.3")
	var hits atomic.Int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/RELEASES.json":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"currentRelease": "1.2.3",
				"releases": []map[string]any{{
					"version": "1.2.3",
					"updateTo": map[string]any{
						"version": "1.2.3",
						"url":     srv.URL + "/Claude.zip",
					},
				}},
			})
		case "/Claude.zip":
			hits.Add(1)
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(zipBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	home := t.TempDir()
	apps := filepath.Join(home, "Applications")
	env := InstallerEnv{
		HomeDir:            home,
		AppsDir:            apps,
		GOOS:               "darwin",
		GOARCH:             "arm64",
		SkipCodesignVerify: true,
		ClaudeManifestURL:  srv.URL + "/RELEASES.json",
		HTTPClient:         srv.Client(),
	}

	res1, err := InstallDesktopApp(context.Background(), env, ProductClaude, nil)
	if err != nil {
		t.Fatalf("first install failed: %v", err)
	}
	if !res1.Installed || res1.Skipped || res1.Version != "1.2.3" {
		t.Fatalf("unexpected first install result: %+v", res1)
	}
	if _, err := os.Stat(filepath.Join(apps, "Claude.app", "Contents", "Info.plist")); err != nil {
		t.Fatalf("expected Claude.app installed: %v", err)
	}

	// Second run detects installed Claude.app and skips download cleanly.
	res2, err := InstallDesktopApp(context.Background(), env, ProductClaude, nil)
	if err != nil {
		t.Fatalf("second install failed: %v", err)
	}
	if !res2.Installed || !res2.Skipped {
		t.Fatalf("expected second install skipped, got %+v", res2)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected only 1 download hit, got %d", hits.Load())
	}
}

func TestDownloadSHA256MismatchRejected(t *testing.T) {
	zipBytes, _ := buildFakeClaudeZip(t, "2.0.0")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(zipBytes)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "out.zip")
	badSHA := strings.Repeat("a", 64)
	_, err := downloadWithProgress(context.Background(), InstallerEnv{HTTPClient: srv.Client()}, srv.URL, dest, badSHA, false, nil)
	if err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("expected SHA-256 mismatch error, got: %v", err)
	}
	if _, serr := os.Stat(dest); !os.IsNotExist(serr) {
		t.Fatalf("expected corrupted download removed, stat err=%v", serr)
	}
}

func TestChatGPTDesktopUnsupportedOnAMD64(t *testing.T) {
	st := InspectDesktop(InstallerEnv{
		HomeDir: t.TempDir(),
		GOOS:    "darwin",
		GOARCH:  "amd64",
	}, ProductCodex)
	if st.Supported {
		t.Fatalf("expected ChatGPT Desktop unsupported on darwin/amd64, got %+v", st)
	}
	if !strings.Contains(st.UnsupportedReason, "Apple Silicon") {
		t.Fatalf("expected Apple Silicon explanation, got %q", st.UnsupportedReason)
	}
}

func TestManagerLifecycleAndRetry(t *testing.T) {
	mgr := NewManager()
	var failOnce atomic.Bool
	failOnce.Store(true)
	mgr.cbRun = func(step SetupStep, _ InstallerEnv, _ ConfigCallbacks, emit func(int, string)) (StepStatus, string, string, string, error) {
		emit(50, "working")
		if step.Kind == "enable_pack" && failOnce.CompareAndSwap(true, false) {
			return StepFailed, "", "", "", errors.New("temporary failure")
		}
		if step.Kind == "browser_router" {
			return StepNeedsAction, "等待 macOS 确认", "", "打开系统设置", nil
		}
		return StepDone, "ok", "", "", nil
	}

	opts := Options{EnablePack: true, EnableBrowserRouter: true}
	_, err := mgr.Start(context.Background(), StartRequest{Products: []string{ProductClaude}, Options: &opts}, InstallerEnv{}, ConfigCallbacks{})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	waitDone := func() JobSnapshot {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			st := mgr.Status()
			if st.Status != "running" {
				return st
			}
			time.Sleep(15 * time.Millisecond)
		}
		t.Fatal("job did not finish in time")
		return JobSnapshot{}
	}
	st1 := waitDone()
	if st1.Status != "partial" {
		t.Fatalf("expected partial after 1 fail + 1 needs_action, got %+v", st1)
	}

	// Retry reruns failed + needs_action and completes cleanly.
	if _, err := mgr.RetryFailed(context.Background(), InstallerEnv{}, ConfigCallbacks{}); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	st2 := waitDone()
	if st2.Steps[0].Status != StepDone {
		t.Fatalf("expected pack step done after retry, got %+v", st2.Steps[0])
	}
}

func makeFakeAppBundle(t *testing.T, appsDir, appName, bundleID, ver string) string {
	t.Helper()
	appPath := filepath.Join(appsDir, appName)
	plistDir := filepath.Join(appPath, "Contents")
	if err := os.MkdirAll(plistDir, 0o755); err != nil {
		t.Fatalf("mkdir app: %v", err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>` + bundleID + `</string>
<key>CFBundleShortVersionString</key><string>` + ver + `</string>
</dict></plist>`
	if err := os.WriteFile(filepath.Join(plistDir, "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatalf("write Info.plist: %v", err)
	}
	return appPath
}

func TestLaunchDesktopApp(t *testing.T) {
	home := t.TempDir()
	apps := filepath.Join(home, "Applications")
	cursorPath := makeFakeAppBundle(t, apps, "Cursor.app", "com.todesktop.230313mzl4w4u92", "0.49.0")
	agyPath := makeFakeAppBundle(t, apps, "Antigravity.app", "com.google.antigravity", "1.0.0")
	gptPath := makeFakeAppBundle(t, apps, "ChatGPT.app", "com.openai.codex", "1.2026.1")

	var calls []string
	env := InstallerEnv{
		HomeDir: home,
		AppsDir: apps,
		GOOS:    "darwin",
		GOARCH:  "arm64",
		RunCmdFn: func(_ context.Context, name string, args []string, _ []string) ([]byte, error) {
			calls = append(calls, name+" "+strings.Join(args, " "))
			return nil, nil
		},
	}

	for _, tc := range []struct {
		id       string
		wantPath string
	}{
		{ProductCursor, cursorPath},
		{ProductAntigravity, agyPath},
		{ProductCodex, gptPath},
	} {
		st, err := LaunchDesktopApp(context.Background(), env, tc.id)
		if err != nil {
			t.Fatalf("launch %s failed: %v", tc.id, err)
		}
		if st.Path != tc.wantPath {
			t.Fatalf("launch %s path mismatch: got %q want %q", tc.id, st.Path, tc.wantPath)
		}
	}
	if len(calls) != 3 {
		t.Fatalf("expected 3 open calls, got %v", calls)
	}
	if calls[0] != "open -a "+cursorPath || calls[1] != "open -a "+agyPath || calls[2] != "open -a "+gptPath {
		t.Fatalf("unexpected open args: %v", calls)
	}

	if _, err := LaunchDesktopApp(context.Background(), env, ProductClaude); err == nil || !strings.Contains(err.Error(), "/api/launch/desktop") {
		t.Fatalf("expected claude redirect hint error, got: %v", err)
	}
	if _, err := LaunchDesktopApp(context.Background(), env, "not-a-product"); err == nil {
		t.Fatalf("expected unknown product rejected")
	}

	emptyEnv := InstallerEnv{HomeDir: t.TempDir(), AppsDir: filepath.Join(t.TempDir(), "Applications"), GOOS: "darwin", GOARCH: "arm64", RunCmdFn: env.RunCmdFn}
	if _, err := LaunchDesktopApp(context.Background(), emptyEnv, ProductCursor); err == nil || !strings.Contains(err.Error(), "尚未检测到") {
		t.Fatalf("expected missing app error, got: %v", err)
	}
}
