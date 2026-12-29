package daemon

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/selfupdate"
)

func buildTestUpdateTarGz(t *testing.T, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	if err := tw.WriteHeader(&tar.Header{
		Name: "peaceclaude-v0.4.2/peaceclaude",
		Mode: 0o755,
		Size: int64(len(body)),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	_ = tw.Close()
	_ = gw.Close()
	return buf.Bytes()
}

func TestSelfUpdateAPIFlow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script binary smoke test runs on unix")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PEACECLAUDE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_LAUNCHD", "1")
	t.Setenv("PEACECLAUDE_NO_SYS_PAC", "1")

	binDir := t.TempDir()
	targetBin := filepath.Join(binDir, "peaceclaude")
	if err := os.WriteFile(targetBin, []byte("#!/bin/sh\necho 'peaceclaude 0.4.1 (old)'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	archive := buildTestUpdateTarGz(t, []byte("#!/bin/sh\necho 'peaceclaude 0.4.2 (new)'\n"))
	sum := sha256.Sum256(archive)
	sumHex := hex.EncodeToString(sum[:])
	assetName, _, err := selfupdate.ExpectedAssetName("0.4.2", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}

	var ghSrv *httptest.Server
	ghSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.4.2",
				"name":         "PeaceClaude v0.4.2",
				"html_url":     ghSrv.URL + "/releases/tag/v0.4.2",
				"body":         "- 测试更新日志\n- 支持内部自助升级",
				"published_at": "2026-12-28T00:00:00Z",
				"assets": []map[string]any{
					{"name": assetName, "size": len(archive), "browser_download_url": ghSrv.URL + "/dl/" + assetName},
					{"name": "SHA256SUMS.txt", "size": 120, "browser_download_url": ghSrv.URL + "/dl/SHA256SUMS.txt"},
				},
			})
		case "/dl/SHA256SUMS.txt":
			_, _ = fmt.Fprintf(w, "%s  %s\n", sumHex, assetName)
		case "/dl/" + assetName:
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ghSrv.Close()

	cfg := config.Default()
	srv := New(cfg, targetBin)
	restartedCh := make(chan string, 1)
	srv.restartHook = func(_ context.Context, managedBy string) {
		restartedCh <- managedBy
	}
	srv.selfUpdateEnv = selfupdate.EnvOptions{
		BaseDir:               srv.effectiveBaseDir(),
		CurrentVersion:        "0.4.1",
		TargetBinary:          targetBin,
		ReleasesAPIURL:        ghSrv.URL + "/latest",
		AllowInsecureTestURLs: true,
		CustomHome:            true,
		SkipAppRefresh:        true,
	}

	h := srv.controlHandler()
	req := httptest.NewRequest(http.MethodPost, "/api/self-update/check", bytes.NewBufferString(`{}`))
	req.Host = "127.0.0.1:18899"
	req.Header.Set("Origin", "http://127.0.0.1:18899")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("check expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var checkResp struct {
		OK     bool              `json:"ok"`
		Status selfupdate.Status `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &checkResp); err != nil {
		t.Fatal(err)
	}
	if !checkResp.OK || !checkResp.Status.UpdateAvailable || !checkResp.Status.ShouldNotify {
		t.Fatalf("unexpected check response: %+v", checkResp)
	}

	// Dismiss snooze suppresses should_notify.
	req = httptest.NewRequest(http.MethodPost, "/api/self-update/dismiss", bytes.NewBufferString(`{"action":"snooze"}`))
	req.Host = "127.0.0.1:18899"
	req.Header.Set("Origin", "http://127.0.0.1:18899")
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("dismiss expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	// Apply should download, verify SHA-256, replace binary, and trigger restartHook.
	req = httptest.NewRequest(http.MethodPost, "/api/self-update/apply", bytes.NewBufferString(`{}`))
	req.Host = "127.0.0.1:18899"
	req.Header.Set("Origin", "http://127.0.0.1:18899")
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("apply expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	select {
	case <-restartedCh:
	case <-time.After(30 * time.Second):
		t.Fatalf("timed out waiting for restartHook after self-update apply")
	}

	updated, err := os.ReadFile(targetBin)
	if err != nil || !bytes.Contains(updated, []byte("0.4.2")) {
		t.Fatalf("expected replaced binary to contain 0.4.2, got %q err=%v", string(updated), err)
	}
}

func TestSelfUpdateAPIForceReinstall(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script binary smoke test runs on unix")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PEACECLAUDE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_LAUNCHD", "1")
	t.Setenv("PEACECLAUDE_NO_SYS_PAC", "1")

	binDir := t.TempDir()
	targetBin := filepath.Join(binDir, "peaceclaude")
	if err := os.WriteFile(targetBin, []byte("#!/bin/sh\necho 'peaceclaude 0.4.2 (old)'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	archive := buildTestUpdateTarGz(t, []byte("#!/bin/sh\necho 'peaceclaude 0.4.2 (reinstalled)'\n"))
	sum := sha256.Sum256(archive)
	sumHex := hex.EncodeToString(sum[:])
	assetName, _, err := selfupdate.ExpectedAssetName("0.4.2", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}

	var ghSrv *httptest.Server
	ghSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.4.2",
				"name":         "PeaceClaude v0.4.2",
				"html_url":     ghSrv.URL + "/releases/tag/v0.4.2",
				"body":         "## PeaceClaude v0.4.2\n- 重新安装测试",
				"published_at": "2026-12-28T00:00:00Z",
				"assets": []map[string]any{
					{"name": assetName, "size": len(archive), "browser_download_url": ghSrv.URL + "/dl/" + assetName},
					{"name": "SHA256SUMS.txt", "size": 120, "browser_download_url": ghSrv.URL + "/dl/SHA256SUMS.txt"},
				},
			})
		case "/dl/SHA256SUMS.txt":
			_, _ = fmt.Fprintf(w, "%s  %s\n", sumHex, assetName)
		case "/dl/" + assetName:
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ghSrv.Close()

	cfg := config.Default()
	srv := New(cfg, targetBin)
	restartedCh := make(chan string, 1)
	srv.restartHook = func(_ context.Context, managedBy string) {
		restartedCh <- managedBy
	}
	srv.selfUpdateEnv = selfupdate.EnvOptions{
		BaseDir:               srv.effectiveBaseDir(),
		CurrentVersion:        "0.4.2",
		TargetBinary:          targetBin,
		ReleasesAPIURL:        ghSrv.URL + "/latest",
		AllowInsecureTestURLs: true,
		CustomHome:            true,
		SkipAppRefresh:        true,
	}

	h := srv.controlHandler()
	req := httptest.NewRequest(http.MethodPost, "/api/self-update/apply", bytes.NewBufferString(`{"force":true}`))
	req.Host = "127.0.0.1:18899"
	req.Header.Set("Origin", "http://127.0.0.1:18899")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("force apply expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	select {
	case <-restartedCh:
	case <-time.After(30 * time.Second):
		t.Fatalf("timed out waiting for restartHook after force reinstall")
	}

	updated, err := os.ReadFile(targetBin)
	if err != nil || !bytes.Contains(updated, []byte("reinstalled")) {
		t.Fatalf("expected reinstalled binary, got %q err=%v", string(updated), err)
	}
}
