//go:build darwin

package clitools

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func createMockClaudeApp(t *testing.T, appPath, bundleID, version string) {
	t.Helper()
	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		t.Fatalf("mkdir Contents: %v", err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>` + bundleID + `</string>
<key>CFBundleShortVersionString</key><string>` + version + `</string>
<key>CFBundleVersion</key><string>` + version + `</string>
</dict></plist>
`
	if err := os.WriteFile(plistPath, []byte(plist), 0o644); err != nil {
		t.Fatalf("write Info.plist: %v", err)
	}
}

func buildMockClaudeZip(t *testing.T, bundleID, version string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>` + bundleID + `</string>
<key>CFBundleShortVersionString</key><string>` + version + `</string>
<key>CFBundleVersion</key><string>` + version + `</string>
</dict></plist>
`
	w, err := zw.Create("Claude.app/Contents/Info.plist")
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write([]byte(plist)); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestResolveClaudeDesktopAppPathIsolatesTempHome(t *testing.T) {
	tmpHome := t.TempDir()
	got := resolveClaudeDesktopAppPath(EnvOptions{HomeDir: tmpHome})
	want := filepath.Join(tmpHome, "Applications", "Claude.app")
	if got != want {
		t.Fatalf("expected sandboxed app path %q, got %q", want, got)
	}
}

func TestClaudeDesktopInspectCheckAndAtomicUpgrade(t *testing.T) {
	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Applications", "Claude.app")
	createMockClaudeApp(t, appPath, claudeDesktopBundleID, "19.9903.1")
	zipBytes := buildMockClaudeZip(t, claudeDesktopBundleID, "20.3155.1")

	var (
		mu             sync.Mutex
		downloadedZip  bool
		preSwapOrderOK bool
		progressMsgs   []string
	)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/RELEASES.json":
			doc := map[string]any{
				"currentRelease": "20.3155.1",
				"releases": []map[string]any{
					{
						"version": "20.3155.1",
						"updateTo": map[string]any{
							"version": "20.3155.1",
							"url":     srv.URL + "/Claude-20.3155.1.zip",
						},
					},
				},
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(doc)
		case "/Claude-20.3155.1.zip":
			mu.Lock()
			downloadedZip = true
			mu.Unlock()
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(zipBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	env := EnvOptions{
		HomeDir:                  tmp,
		ClaudeDesktopAppPath:     appPath,
		ClaudeDesktopReleasesURL: srv.URL + "/RELEASES.json",
		SkipCodesignVerify:       true,
		HTTPClient:               srv.Client(),
	}

	st := InspectTool(env, ToolClaudeDesktop)
	if !st.Installed || st.CurrentVersion != "19.9903.1" || st.InstallMethod != MethodAppBundle || !st.CanUpgrade {
		t.Fatalf("unexpected desktop inspect status: %+v", st)
	}
	latest, src, errMsg := CheckLatest(context.Background(), env, st)
	if errMsg != "" || latest != "20.3155.1" || src != "downloads.claude.ai" {
		t.Fatalf("unexpected CheckLatest: latest=%q src=%q err=%q", latest, src, errMsg)
	}

	res, sw := upgradeClaudeDesktop(
		context.Background(),
		env,
		func(msg string) {
			mu.Lock()
			progressMsgs = append(progressMsgs, msg)
			mu.Unlock()
		},
		func(EnvOptions) (any, error) {
			mu.Lock()
			preSwapOrderOK = downloadedZip
			mu.Unlock()
			return "swapped", nil
		},
	)
	if !res.OK || !res.Upgraded || res.FromVersion != "19.9903.1" || res.ToVersion != "20.3155.1" || sw != "swapped" {
		t.Fatalf("unexpected desktop upgrade result: %+v sw=%v", res, sw)
	}
	if !preSwapOrderOK {
		t.Fatalf("preSwapHook ran before zip download finished")
	}
	if len(progressMsgs) == 0 {
		t.Fatalf("expected progress callbacks during desktop upgrade")
	}
	after := InspectTool(env, ToolClaudeDesktop)
	if after.CurrentVersion != "20.3155.1" {
		t.Fatalf("expected upgraded bundle version 20.3155.1, got %+v", after)
	}
}

func TestClaudeDesktopRejectsBadBundleIDAndForeignDownloadHost(t *testing.T) {
	// 1. Official releases endpoint must reject non-downloads.claude.ai URLs.
	badManifest := []byte(`{"currentRelease":"20.3155.1","releases":[{"version":"20.3155.1","updateTo":{"version":"20.3155.1","url":"https://evil.example/Claude.zip"}}]}`)
	if _, _, err := parseDesktopReleases(badManifest, DefaultClaudeDesktopReleasesURL); err == nil {
		t.Fatalf("expected foreign download host to be rejected")
	}

	// 2. Mismatched CFBundleIdentifier must fail before preSwapHook runs and leave old app intact.
	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Applications", "Claude.app")
	createMockClaudeApp(t, appPath, claudeDesktopBundleID, "19.9903.1")
	badZip := buildMockClaudeZip(t, "com.evil.fakeclaude", "20.3155.1")

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/RELEASES.json":
			_, _ = w.Write([]byte(`{"currentRelease":"20.3155.1","releases":[{"version":"20.3155.1","updateTo":{"version":"20.3155.1","url":"` + srv.URL + `/bad.zip"}}]}`))
		case "/bad.zip":
			_, _ = w.Write(badZip)
		}
	}))
	defer srv.Close()

	preSwapCalled := false
	res, _ := upgradeClaudeDesktop(context.Background(), EnvOptions{
		HomeDir:                  tmp,
		ClaudeDesktopAppPath:     appPath,
		ClaudeDesktopReleasesURL: srv.URL + "/RELEASES.json",
		SkipCodesignVerify:       true,
		HTTPClient:               srv.Client(),
	}, nil, func(EnvOptions) (any, error) {
		preSwapCalled = true
		return nil, nil
	})
	if res.OK || !strings.Contains(res.Message, "Bundle ID") {
		t.Fatalf("expected Bundle ID rejection, got %+v", res)
	}
	if preSwapCalled {
		t.Fatalf("preSwapHook must never run when verification fails")
	}
	if cur := InspectTool(EnvOptions{HomeDir: tmp, ClaudeDesktopAppPath: appPath}, ToolClaudeDesktop).CurrentVersion; cur != "19.9903.1" {
		t.Fatalf("old app must remain untouched, got version %q", cur)
	}
}
