package daemon

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

func testChatPNG() []byte {
	raw, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=")
	return raw
}

func TestMobileChatEndpointsAuthGatesAndStreaming(t *testing.T) {
	srv, _, mobBase, token := setupPairedMobileTestServer(t, func(cfg *config.Config) {
		cfg.ActiveProfile = "default"
	})

	prof, err := profile.Ensure(srv.cfg, "default", "mobile chat test")
	if err != nil {
		t.Fatalf("ensure profile: %v", err)
	}

	workspaceDir := filepath.Join(t.TempDir(), "peace-chat-repo")
	if err := os.MkdirAll(workspaceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mediaFile := filepath.Join(workspaceDir, "preview.png")
	if err := os.WriteFile(mediaFile, testChatPNG(), 0o644); err != nil {
		t.Fatal(err)
	}
	blockedTxt := filepath.Join(workspaceDir, "secret.txt")
	if err := os.WriteFile(blockedTxt, []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}

	sid := "22222222-3333-4444-5555-666666666666"
	projDir := filepath.Join(prof.CLIConfigDir, "projects", "-tmp-peace-chat-repo")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	wsJSON, _ := json.Marshal(workspaceDir)
	lines := []string{
		`{"type":"custom-title","sessionId":"` + sid + `","customTitle":"Mobile Daemon Smoke"}`,
		`{"type":"user","sessionId":"` + sid + `","uuid":"u1","cwd":` + string(wsJSON) + `,"timestamp":"2026-11-29T12:00:00Z","message":{"role":"user","content":"Check preview ` + mediaFile + `"}}`,
		`{"type":"assistant","sessionId":"` + sid + `","uuid":"a1","cwd":` + string(wsJSON) + `,"timestamp":"2026-11-29T12:01:00Z","message":{"role":"assistant","model":"claude-sonnet-4-6","content":[{"type":"text","text":"Verified ` + mediaFile + `"}]}}`,
	}
	if err := os.WriteFile(filepath.Join(projDir, sid+".jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. All 6 chat endpoints reject unauthenticated calls with 401.
	unauthed := []struct {
		method string
		path   string
		body   any
	}{
		{"GET", "/mobile/api/chat/options", nil},
		{"GET", "/mobile/api/chat/sessions", nil},
		{"GET", "/mobile/api/chat/sessions/detail?id=" + sid, nil},
		{"POST", "/mobile/api/chat/send", map[string]string{"prompt": "hi"}},
		{"POST", "/mobile/api/chat/runs/cancel", map[string]string{"run_id": "x"}},
		{"GET", "/mobile/api/chat/media?path=" + url.QueryEscape(mediaFile), nil},
	}
	for _, tc := range unauthed {
		code, _ := doAuthedJSON(t, tc.method, mobBase+tc.path, "", tc.body)
		if code != http.StatusUnauthorized {
			t.Fatalf("%s %s without token: got %d want 401", tc.method, tc.path, code)
		}
	}

	// 2. Options endpoint.
	code, optBody := doAuthedJSON(t, "GET", mobBase+"/mobile/api/chat/options", token, nil)
	if code != http.StatusOK || !strings.Contains(string(optBody), "bypassPermissions") || !strings.Contains(string(optBody), "opus") {
		t.Fatalf("unexpected /mobile/api/chat/options (%d): %s", code, optBody)
	}

	// 3. Sessions list and filter.
	code, sessBody := doAuthedJSON(t, "GET", mobBase+"/mobile/api/chat/sessions?q=Daemon", token, nil)
	if code != http.StatusOK || !strings.Contains(string(sessBody), sid) || !strings.Contains(string(sessBody), "Mobile Daemon Smoke") {
		t.Fatalf("unexpected /mobile/api/chat/sessions (%d): %s", code, sessBody)
	}

	// 4. Session detail.
	code, detBody := doAuthedJSON(t, "GET", mobBase+"/mobile/api/chat/sessions/detail?id="+sid, token, nil)
	if code != http.StatusOK || !strings.Contains(string(detBody), "Verified") {
		t.Fatalf("unexpected /mobile/api/chat/sessions/detail (%d): %s", code, detBody)
	}

	// 5. Media allow/deny.
	reqOK, _ := http.NewRequest("GET", mobBase+"/mobile/api/chat/media?path="+url.QueryEscape(mediaFile), nil)
	reqOK.Header.Set("Authorization", "Bearer "+token)
	respOK, err := http.DefaultClient.Do(reqOK)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, _ := io.ReadAll(respOK.Body)
	_ = respOK.Body.Close()
	if respOK.StatusCode != http.StatusOK || respOK.Header.Get("Content-Type") != "image/png" || len(gotBytes) == 0 {
		t.Fatalf("expected 200 image/png media, got status=%d ct=%q len=%d", respOK.StatusCode, respOK.Header.Get("Content-Type"), len(gotBytes))
	}

	for _, denied := range []string{blockedTxt, "/etc/hosts"} {
		dCode, _ := doAuthedJSON(t, "GET", mobBase+"/mobile/api/chat/media?path="+url.QueryEscape(denied), token, nil)
		if dCode != http.StatusForbidden {
			t.Fatalf("expected 403 for denied media %q, got %d", denied, dCode)
		}
	}

	// 6. Fail-closed Gate Locked -> 503.
	srv.Gate().SetManualLock(true, "emergency lock test")
	lockCode, _ := doAuthedJSON(t, "POST", mobBase+"/mobile/api/chat/send", token, map[string]string{
		"session_id": sid,
		"cwd":        workspaceDir,
		"prompt":     "should fail gate",
	})
	if lockCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when gate locked, got %d", lockCode)
	}
	srv.Gate().SetManualLock(false, "")
	if res := srv.Gate().Check(context.Background(), false); !res.OK {
		t.Fatalf("expected gate probe restore after unlock, got %+v", res)
	}

	// 7. Fenced profile -> 423.
	srv.remoteMgr.FenceProfile("default", "Split-IP test lock", "iPhone")
	fenceCode, _ := doAuthedJSON(t, "POST", mobBase+"/mobile/api/chat/send", token, map[string]string{
		"session_id": sid,
		"cwd":        workspaceDir,
		"prompt":     "should fail fence",
	})
	if fenceCode != http.StatusLocked {
		t.Fatalf("expected 423 when profile fenced, got %d", fenceCode)
	}
	if !srv.remoteMgr.ReleaseProfileFence("default") {
		t.Fatalf("expected ReleaseProfileFence(default) to return true")
	}

	// 8. Authenticated SSE stream via mock CLI binary.
	mockBin := filepath.Join(t.TempDir(), "mock-claude")
	script := "#!/bin/sh\ncat <<'EOF'\n" +
		`{"type":"system","subtype":"init","session_id":"` + sid + `","model":"claude-opus-4-6","cwd":` + string(wsJSON) + "}\n" +
		`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"SSE OK!"}}}` + "\n" +
		`{"type":"result","subtype":"success","session_id":"` + sid + `","result":"SSE OK!","total_cost_usd":0.01,"duration_ms":12,"is_error":false}` + "\n" +
		"EOF\n"
	if err := os.WriteFile(mockBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	srv.chatRunner.FindBinary = func(_ *config.Config) (string, string) {
		return mockBin, "mock-claude"
	}

	sseBody := strings.NewReader(`{"session_id":"` + sid + `","cwd":` + string(wsJSON) + `,"prompt":"hello sse","model":"opus","effort":"high"}`)
	sseReq, _ := http.NewRequest("POST", mobBase+"/mobile/api/chat/send", sseBody)
	sseReq.Header.Set("Authorization", "Bearer "+token)
	sseReq.Header.Set("Content-Type", "application/json")
	sseResp, err := http.DefaultClient.Do(sseReq)
	if err != nil {
		t.Fatal(err)
	}
	sseRaw, _ := io.ReadAll(sseResp.Body)
	_ = sseResp.Body.Close()
	if sseResp.StatusCode != http.StatusOK || !strings.Contains(sseResp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("expected 200 text/event-stream, got %d %q: %s", sseResp.StatusCode, sseResp.Header.Get("Content-Type"), sseRaw)
	}
	sseStr := string(sseRaw)
	for _, want := range []string{"event: run_started", "event: init", "event: text_delta", "SSE OK!", "event: result", "event: done"} {
		if !strings.Contains(sseStr, want) {
			t.Fatalf("expected %q in SSE stream, got:\n%s", want, sseStr)
		}
	}
}
