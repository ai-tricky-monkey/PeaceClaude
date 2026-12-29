package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func buildFakeTarGz(t *testing.T, rootDir, binaryName string, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	name := rootDir + "/" + binaryName
	hdr := &tar.Header{
		Name: name,
		Mode: 0o755,
		Size: int64(len(body)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatalf("write tar header: %v", err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatalf("write tar body: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	return buf.Bytes()
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestCompareVersionsAndIsNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.4.0", "0.4.1", -1},
		{"v0.4.0", "0.4.0", 0},
		{"0.4.10", "0.4.2", 1},
		{"0.4.1-rc.1", "0.4.1", -1},
		{"0.4.1-alpha.1", "0.4.1-beta.1", -1},
		{"1.0.0", "0.9.9", 1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Fatalf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
	if IsNewerVersion("dev", "0.4.1") {
		t.Fatalf("expected dev build not to trigger IsNewerVersion")
	}
	if !IsNewerVersion("0.4.0", "0.4.1") {
		t.Fatalf("expected 0.4.1 newer than 0.4.0")
	}
	if IsNewerVersion("0.4.1", "0.4.0") {
		t.Fatalf("expected 0.4.0 not newer than 0.4.1")
	}
}

func TestExpectedAssetName(t *testing.T) {
	name, mode, err := ExpectedAssetName("v0.4.1", "darwin", "arm64")
	if err != nil || name != "peaceclaude-v0.4.1-macos-universal.tar.gz" || mode != "auto" {
		t.Fatalf("unexpected darwin mapping: name=%q mode=%q err=%v", name, mode, err)
	}
	name, mode, err = ExpectedAssetName("0.4.1", "linux", "amd64")
	if err != nil || name != "PeaceClaude-v0.4.1-linux-amd64.tar.gz" || mode != "auto" {
		t.Fatalf("unexpected linux mapping: name=%q mode=%q err=%v", name, mode, err)
	}
	name, mode, err = ExpectedAssetName("0.4.1", "windows", "amd64")
	if err != nil || name != "PeaceClaude-v0.4.1-windows-amd64.zip" || mode != "manual_download" {
		t.Fatalf("unexpected windows mapping: name=%q mode=%q err=%v", name, mode, err)
	}
}

func TestValidateURLWhitelists(t *testing.T) {
	o := EnvOptions{Repo: DefaultRepo}.resolved()
	if _, err := validateReleaseAPIURL(DefaultReleasesAPIURL, o); err != nil {
		t.Fatalf("expected official API URL accepted: %v", err)
	}
	if _, err := validateReleaseAPIURL("https://evil.example/latest", o); err == nil {
		t.Fatalf("expected untrusted API host rejected")
	}
	if _, err := validateAssetURL("https://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.4.1/peaceclaude-v0.4.1-macos-universal.tar.gz", o); err != nil {
		t.Fatalf("expected official GitHub release asset accepted: %v", err)
	}
	if _, err := validateAssetURL("https://github.com/other/repo/releases/download/v0.4.1/peaceclaude.tar.gz", o); err == nil {
		t.Fatalf("expected wrong repo release path rejected")
	}
	if _, err := validateAssetURL("http://github.com/ai-tricky-monkey/PeaceClaude/releases/download/v0.4.1/a.tar.gz", o); err == nil {
		t.Fatalf("expected non-HTTPS asset URL rejected")
	}
}

func TestCheckDismissAndPersist(t *testing.T) {
	baseDir := t.TempDir()
	now := time.Date(2026, 12, 28, 1, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(githubRelease{
			TagName:     "v0.4.2",
			Name:        "PeaceClaude v0.4.2",
			HTMLURL:     "https://github.com/ai-tricky-monkey/PeaceClaude/releases/tag/v0.4.2",
			Body:        "## 更新内容\n- 修复若干体验问题",
			PublishedAt: "2026-12-28T00:00:00Z",
		})
	}))
	defer srv.Close()

	mgr := NewManager()
	env := EnvOptions{
		BaseDir:               baseDir,
		CurrentVersion:        "0.4.1",
		GOOS:                  "darwin",
		GOARCH:                "arm64",
		TargetBinary:          filepath.Join(t.TempDir(), "peaceclaude"),
		ReleasesAPIURL:        srv.URL,
		AllowInsecureTestURLs: true,
		Now:                   func() time.Time { return now },
	}
	st, err := mgr.Check(context.Background(), env)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if !st.UpdateAvailable || !st.ShouldNotify || st.LatestVersion != "0.4.2" {
		t.Fatalf("unexpected status after check: %+v", st)
	}

	// Snooze for 24h suppresses notification.
	st, err = mgr.Dismiss(env, "snooze", "")
	if err != nil {
		t.Fatalf("snooze failed: %v", err)
	}
	if !st.Snoozed || st.ShouldNotify {
		t.Fatalf("expected snoozed state to suppress notification: %+v", st)
	}

	// Reload in fresh manager verifies disk persistence.
	mgr2 := NewManager()
	st2 := mgr2.Status(env)
	if !st2.Snoozed || st2.ShouldNotify {
		t.Fatalf("expected snooze persisted across restart: %+v", st2)
	}

	// After 25h snooze expires.
	envLater := env
	envLater.Now = func() time.Time { return now.Add(25 * time.Hour) }
	if !mgr2.Status(envLater).ShouldNotify {
		t.Fatalf("expected notification resumed after snooze expired")
	}

	// Ignore version persists.
	st, err = mgr2.Dismiss(envLater, "ignore", "0.4.2")
	if err != nil {
		t.Fatalf("ignore failed: %v", err)
	}
	if st.ShouldNotify || st.IgnoredVersion != "0.4.2" {
		t.Fatalf("expected ignore to suppress notification: %+v", st)
	}
	if _, err := mgr2.Dismiss(envLater, "clear", ""); err != nil {
		t.Fatalf("clear failed: %v", err)
	}
	if !mgr2.Status(envLater).ShouldNotify {
		t.Fatalf("expected clear to re-enable notification")
	}
}

func TestApplyAutoUpgradeAndRollbackOnAppRefreshFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script fake binary test runs on unix")
	}
	baseDir := t.TempDir()
	binDir := t.TempDir()
	targetBin := filepath.Join(binDir, "peaceclaude")
	oldScript := []byte("#!/bin/sh\necho 'peaceclaude 0.4.0 (old)'\n")
	if err := os.WriteFile(targetBin, oldScript, 0o755); err != nil {
		t.Fatalf("write old binary: %v", err)
	}
	newScript := []byte("#!/bin/sh\necho 'peaceclaude 0.4.1 (new)'\n")
	assetName, _, err := ExpectedAssetName("0.4.1", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatalf("ExpectedAssetName: %v", err)
	}
	archive := buildFakeTarGz(t, "peaceclaude-v0.4.1-stage", "peaceclaude", newScript)
	goodSHA := sha256Hex(archive)

	var srv *httptest.Server
	serveBadSHA := false
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v0.4.1",
				Name:    "PeaceClaude v0.4.1",
				HTMLURL: srv.URL + "/tag/v0.4.1",
				Body:    "Self update support",
				Assets: []githubAsset{
					{Name: assetName, Size: int64(len(archive)), BrowserDownloadURL: srv.URL + "/dl/" + assetName},
					{Name: "SHA256SUMS.txt", Size: 120, BrowserDownloadURL: srv.URL + "/dl/SHA256SUMS.txt"},
				},
			})
		case "/dl/SHA256SUMS.txt":
			sum := goodSHA
			if serveBadSHA {
				sum = strings.Repeat("0", 64)
			}
			_, _ = fmt.Fprintf(w, "%s  %s\n", sum, assetName)
		case "/dl/" + assetName:
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	mgr := NewManager()
	env := EnvOptions{
		BaseDir:               baseDir,
		CurrentVersion:        "0.4.0",
		GOOS:                  runtime.GOOS,
		GOARCH:                runtime.GOARCH,
		TargetBinary:          targetBin,
		ReleasesAPIURL:        srv.URL + "/latest",
		AllowInsecureTestURLs: true,
		CustomHome:            true,
		SkipAppRefresh:        false,
	}

	// 1. Bad SHA-256 must fail and leave targetBin untouched.
	serveBadSHA = true
	res, err := mgr.Apply(context.Background(), env)
	if err == nil || res.OK {
		t.Fatalf("expected bad checksum to fail: res=%+v err=%v", res, err)
	}
	gotOld, _ := os.ReadFile(targetBin)
	if string(gotOld) != string(oldScript) {
		t.Fatalf("expected old binary preserved on checksum mismatch")
	}

	// 2. RefreshAppFn failure on macOS must roll back binary to old version.
	serveBadSHA = false
	if runtime.GOOS == "darwin" {
		envFailApp := env
		envFailApp.RefreshAppFn = func(context.Context, string) error {
			return errors.New("app bundle refresh boom")
		}
		res, err = mgr.Apply(context.Background(), envFailApp)
		if err == nil || res.OK || !strings.Contains(err.Error(), "已自动回滚") {
			t.Fatalf("expected rollback on app refresh failure: res=%+v err=%v", res, err)
		}
		gotRolled, _ := os.ReadFile(targetBin)
		if string(gotRolled) != string(oldScript) {
			t.Fatalf("expected old binary restored after rollback, got %q", string(gotRolled))
		}
	}

	// 3. Successful upgrade replaces binary, creates alias symlinks, and refreshes app hook.
	appRefreshed := false
	envOK := env
	envOK.RefreshAppFn = func(_ context.Context, newBin string) error {
		appRefreshed = true
		if newBin != targetBin {
			return fmt.Errorf("unexpected newBin: %s", newBin)
		}
		return nil
	}
	res, err = mgr.Apply(context.Background(), envOK)
	if err != nil || !res.OK || !res.Upgraded || res.Action != "restart_required" {
		t.Fatalf("expected successful auto upgrade: res=%+v err=%v", res, err)
	}
	if runtime.GOOS == "darwin" && (!appRefreshed || !res.AppRefreshed) {
		t.Fatalf("expected RefreshAppFn invoked on darwin")
	}
	out, err := exec.Command(targetBin, "version").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "0.4.1") {
		t.Fatalf("expected upgraded binary to print 0.4.1, got %q err=%v", string(out), err)
	}
	if _, err := os.Readlink(filepath.Join(binDir, "pclaude")); err != nil {
		t.Fatalf("expected pclaude symlink created: %v", err)
	}
}

func TestApplyManualDownloadForWindows(t *testing.T) {
	baseDir := t.TempDir()
	zipPayload := []byte("PK-fake-windows-archive-bytes")
	sum := sha256Hex(zipPayload)
	assetName := "PeaceClaude-v0.4.1-windows-amd64.zip"

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v0.4.1",
				Assets: []githubAsset{
					{Name: assetName, Size: int64(len(zipPayload)), BrowserDownloadURL: srv.URL + "/dl/" + assetName},
					{Name: "SHA256SUMS.txt", Size: 120, BrowserDownloadURL: srv.URL + "/dl/SHA256SUMS.txt"},
				},
			})
		case "/dl/SHA256SUMS.txt":
			_, _ = fmt.Fprintf(w, "%s  %s\n", sum, assetName)
		case "/dl/" + assetName:
			_, _ = w.Write(zipPayload)
		}
	}))
	defer srv.Close()

	mgr := NewManager()
	res, err := mgr.Apply(context.Background(), EnvOptions{
		BaseDir:               baseDir,
		CurrentVersion:        "0.4.0",
		GOOS:                  "windows",
		GOARCH:                "amd64",
		ReleasesAPIURL:        srv.URL + "/latest",
		AllowInsecureTestURLs: true,
	})
	if err != nil || !res.OK || res.Action != "manual_download" {
		t.Fatalf("expected manual_download on windows: res=%+v err=%v", res, err)
	}
	if _, err := os.Stat(res.DownloadedPath); err != nil {
		t.Fatalf("expected downloaded archive saved at %s: %v", res.DownloadedPath, err)
	}
}

func TestApplyForceReinstallSameVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script smoke test runs on unix")
	}
	baseDir := t.TempDir()
	binDir := t.TempDir()
	targetBin := filepath.Join(binDir, "peaceclaude")
	oldScript := []byte("#!/bin/sh\necho 'peaceclaude 0.4.2 (old)'\n")
	if err := os.WriteFile(targetBin, oldScript, 0o755); err != nil {
		t.Fatal(err)
	}
	newScript := []byte("#!/bin/sh\necho 'peaceclaude 0.4.2 (reinstalled)'\n")
	assetName, _, err := ExpectedAssetName("0.4.2", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}
	archive := buildFakeTarGz(t, "peaceclaude-v0.4.2", "peaceclaude", newScript)
	sum := sha256Hex(archive)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v0.4.2",
				Assets: []githubAsset{
					{Name: assetName, Size: int64(len(archive)), BrowserDownloadURL: srv.URL + "/dl/" + assetName},
					{Name: "SHA256SUMS.txt", Size: 120, BrowserDownloadURL: srv.URL + "/dl/SHA256SUMS.txt"},
				},
			})
		case "/dl/SHA256SUMS.txt":
			_, _ = fmt.Fprintf(w, "%s  %s\n", sum, assetName)
		case "/dl/" + assetName:
			_, _ = w.Write(archive)
		}
	}))
	defer srv.Close()

	mgr := NewManager()
	env := EnvOptions{
		BaseDir:               baseDir,
		CurrentVersion:        "0.4.2",
		TargetBinary:          targetBin,
		ReleasesAPIURL:        srv.URL + "/latest",
		AllowInsecureTestURLs: true,
		CustomHome:            true,
		SkipAppRefresh:        true,
	}

	// Without ForceReinstall, same version reports up_to_date and leaves file untouched.
	resNoForce, err := mgr.Apply(context.Background(), env)
	if err != nil || !resNoForce.OK || resNoForce.Upgraded || resNoForce.Action != "up_to_date" {
		t.Fatalf("expected up_to_date without ForceReinstall: res=%+v err=%v", resNoForce, err)
	}
	gotOld, _ := os.ReadFile(targetBin)
	if string(gotOld) != string(oldScript) {
		t.Fatalf("expected binary untouched without ForceReinstall, got %q", string(gotOld))
	}

	// With ForceReinstall=true, same version downloads, verifies SHA-256, and replaces binary.
	envForce := env
	envForce.ForceReinstall = true
	resForce, err := mgr.Apply(context.Background(), envForce)
	if err != nil || !resForce.OK || !resForce.Upgraded || resForce.Action != "restart_required" {
		t.Fatalf("expected restart_required with ForceReinstall: res=%+v err=%v", resForce, err)
	}
	if !strings.Contains(resForce.Message, "重新安装") {
		t.Fatalf("expected reinstall wording in message, got %q", resForce.Message)
	}
	gotNew, _ := os.ReadFile(targetBin)
	if string(gotNew) != string(newScript) {
		t.Fatalf("expected reinstalled binary content, got %q", string(gotNew))
	}
}
