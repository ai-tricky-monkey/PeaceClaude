package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"peaceclaude/internal/selfupdate"
)

func TestCmdUpgradeHelpAndCheck(t *testing.T) {
	if err := cmdUpgrade([]string{"--help"}); err != nil {
		t.Fatalf("upgrade --help failed: %v", err)
	}
	if err := cmdUpgrade([]string{"--bogus"}); err == nil {
		t.Fatalf("expected unknown flag rejected")
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PEACECLAUDE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_LAUNCHD", "1")
	t.Setenv("PEACECLAUDE_ALLOW_INSECURE_TEST_UPDATES", "1")
	t.Setenv("PEACECLAUDE_SKIP_APP_REFRESH", "1")

	assetName, _, err := selfupdate.ExpectedAssetName("9.9.9", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	body := []byte("#!/bin/sh\necho 'peaceclaude 9.9.9 (test)'\n")
	_ = tw.WriteHeader(&tar.Header{Name: "pkg/peaceclaude", Mode: 0o755, Size: int64(len(body))})
	_, _ = tw.Write(body)
	_ = tw.Close()
	_ = gw.Close()
	sum := sha256.Sum256(buf.Bytes())

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v9.9.9",
				"name":     "PeaceClaude v9.9.9",
				"html_url": srv.URL + "/tag/v9.9.9",
				"body":     "test release",
				"assets": []map[string]any{
					{"name": assetName, "size": buf.Len(), "browser_download_url": srv.URL + "/dl/" + assetName},
					{"name": "SHA256SUMS.txt", "size": 100, "browser_download_url": srv.URL + "/dl/SHA256SUMS.txt"},
				},
			})
		case "/dl/SHA256SUMS.txt":
			_, _ = fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(sum[:]), assetName)
		case "/dl/" + assetName:
			_, _ = w.Write(buf.Bytes())
		}
	}))
	defer srv.Close()
	t.Setenv("PEACECLAUDE_UPDATES_API_URL", srv.URL+"/latest")

	if err := cmdUpgrade([]string{"--check", "--json"}); err != nil {
		t.Fatalf("upgrade --check --json failed: %v", err)
	}
	// Verify state persisted in custom home.
	raw, err := os.ReadFile(filepath.Join(home, ".peaceclaude", "state", "selfupdate.json"))
	if err != nil || !strings.Contains(string(raw), "9.9.9") {
		t.Fatalf("expected persisted selfupdate.json containing 9.9.9, got %q err=%v", string(raw), err)
	}
}
