package chat

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/profile"
)

func testPNGBytes() []byte {
	// Valid 1x1 transparent PNG.
	raw, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=")
	return raw
}

func TestValidateSessionID(t *testing.T) {
	t.Parallel()
	valid := []string{
		"12345678",
		"550e8400-e29b-41d4-a716-446655440000",
		"session_abc-123_XYZ",
	}
	for _, id := range valid {
		if !ValidateSessionID(id) {
			t.Fatalf("expected valid session id %q", id)
		}
	}

	invalid := []string{
		"",
		"short",
		"../etc/passwd",
		"abc/def12345",
		"bad space 1234",
		strings.Repeat("a", 129),
	}
	for _, id := range invalid {
		if ValidateSessionID(id) {
			t.Fatalf("expected invalid session id %q", id)
		}
	}
}

func TestBuildArgs(t *testing.T) {
	t.Parallel()

	args, err := BuildArgs(SendRequest{Prompt: "hello world"})
	if err != nil {
		t.Fatalf("minimal BuildArgs failed: %v", err)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--output-format stream-json") || !strings.Contains(joined, "--verbose") || !strings.Contains(joined, "--include-partial-messages") {
		t.Fatalf("missing streaming flags: %v", args)
	}
	if strings.Contains(joined, "--resume") || strings.Contains(joined, "--dangerously-skip-permissions") {
		t.Fatalf("unexpected optional flags in minimal args: %v", args)
	}
	if len(args) < 2 || args[len(args)-2] != "--" || args[len(args)-1] != "hello world" {
		t.Fatalf("expected '-- hello world' suffix, got %v", args)
	}

	fullArgs, err := BuildArgs(SendRequest{
		SessionID:      "sess-12345678",
		Model:          "opus",
		Effort:         "xhigh",
		PermissionMode: "bypassPermissions",
		Prompt:         "--not-a-flag",
	})
	if err != nil {
		t.Fatalf("full BuildArgs failed: %v", err)
	}
	fullJoined := strings.Join(fullArgs, " ")
	for _, want := range []string{
		"--resume sess-12345678",
		"--model opus",
		"--effort xhigh",
		"--permission-mode bypassPermissions",
		"--dangerously-skip-permissions",
		"-- --not-a-flag",
	} {
		if !strings.Contains(fullJoined, want) {
			t.Fatalf("expected %q in args %q", want, fullJoined)
		}
	}

	badRequests := []SendRequest{
		{Prompt: "   "},
		{Prompt: "ok", SessionID: "../escape"},
		{Prompt: "ok", Effort: "ultra-turbo"},
		{Prompt: "ok", PermissionMode: "rootAll"},
		{Prompt: "ok", Model: "claude\n--evil"},
	}
	for i, bad := range badRequests {
		if _, err := BuildArgs(bad); err == nil {
			t.Fatalf("case %d (%+v) should fail validation", i, bad)
		}
	}
}

func TestResolveSafeMediaPath(t *testing.T) {
	root := t.TempDir()
	outsideRoot := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("TMPDIR", root)

	allowedImg := filepath.Join(root, "shots", "demo.png")
	if err := os.MkdirAll(filepath.Dir(allowedImg), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(allowedImg, testPNGBytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	resolved, mime, err := ResolveSafeMediaPath(allowedImg, []string{root})
	if err != nil {
		t.Fatalf("expected allowed png to resolve, got err: %v", err)
	}
	if mime != "image/png" || resolved == "" {
		t.Fatalf("unexpected mime=%q resolved=%q", mime, resolved)
	}

	// Disallowed extension & system path.
	badExt := filepath.Join(root, "script.sh")
	_ = os.WriteFile(badExt, []byte("#!/bin/sh\n"), 0o644)
	if _, _, err := ResolveSafeMediaPath(badExt, []string{root}); err == nil {
		t.Fatalf("expected .sh to be rejected")
	}
	if _, _, err := ResolveSafeMediaPath("/etc/hosts", []string{root}); err == nil {
		t.Fatalf("expected /etc/hosts to be rejected")
	}

	// Sensitive path inside allowed root.
	sensImg := filepath.Join(root, ".ssh", "secret.png")
	_ = os.MkdirAll(filepath.Dir(sensImg), 0o700)
	_ = os.WriteFile(sensImg, testPNGBytes(), 0o600)
	if _, _, err := ResolveSafeMediaPath(sensImg, []string{root}); err == nil {
		t.Fatalf("expected sensitive .ssh path to be rejected")
	}

	// Outside allowed root via symlink.
	outsideFile := filepath.Join(outsideRoot, "outside.png")
	_ = os.WriteFile(outsideFile, testPNGBytes(), 0o644)
	symlinkEscape := filepath.Join(root, "escape.png")
	if err := os.Symlink(outsideFile, symlinkEscape); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ResolveSafeMediaPath(symlinkEscape, []string{root}); err == nil {
		t.Fatalf("expected symlink escape outside allowed root to be rejected")
	}
}

func TestListSessionsAndGetSessionDetail(t *testing.T) {
	configDir := t.TempDir()
	wsAlpha := filepath.Join(t.TempDir(), "alpha-repo")
	wsBeta := filepath.Join(t.TempDir(), "beta-repo")
	if err := os.MkdirAll(wsAlpha, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(wsBeta, 0o755); err != nil {
		t.Fatal(err)
	}

	shotPath := filepath.Join(wsAlpha, "shot.png")
	if err := os.WriteFile(shotPath, testPNGBytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	sidAlpha := "11111111-2222-3333-4444-555555555555"
	sidBeta := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"

	projAlpha := filepath.Join(configDir, "projects", "-tmp-alpha-repo")
	projBeta := filepath.Join(configDir, "projects", "-tmp-beta-repo")
	if err := os.MkdirAll(projAlpha, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(projBeta, 0o755); err != nil {
		t.Fatal(err)
	}

	longPayload := strings.Repeat("A", 140*1024) // > 64KB default Scanner limit
	alphaLines := []string{
		`{"type":"custom-title","sessionId":"` + sidAlpha + `","customTitle":"iOS 对话架构验证"}`,
		`{"type":"user","sessionId":"` + sidAlpha + `","uuid":"u1","cwd":` + mustJSON(wsAlpha) + `,"gitBranch":"feat/chat","timestamp":"2026-11-29T10:00:00Z","message":{"role":"user","content":"请检查一下 ` + shotPath + ` 和 https://example.com/spec 以及 ~/.ssh/id_rsa"}}`,
		`{"type":"assistant","sessionId":"` + sidAlpha + `","uuid":"a1","cwd":` + mustJSON(wsAlpha) + `,"timestamp":"2026-11-29T10:01:00Z","effort":"high","message":{"role":"assistant","model":"claude-opus-4-6","content":[{"type":"thinking","thinking":"分析结构中"},{"type":"text","text":"已完成分析，见附图 ` + shotPath + ` 与 https://peaceclaude.dev/docs\n\n` + longPayload + `"},{"type":"tool_use","id":"tool_1","name":"Read","input":{"file_path":"README.md"}}]}}`,
		`{"type":"user","sessionId":"` + sidAlpha + `","uuid":"u2","cwd":` + mustJSON(wsAlpha) + `,"timestamp":"2026-11-29T10:02:00Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"tool_1","content":"README ok","is_error":false}]}}`,
	}
	alphaFile := filepath.Join(projAlpha, sidAlpha+".jsonl")
	if err := os.WriteFile(alphaFile, []byte(strings.Join(alphaLines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	betaLines := []string{
		`{"type":"user","sessionId":"` + sidBeta + `","uuid":"b-u1","cwd":` + mustJSON(wsBeta) + `,"timestamp":"2026-11-29T09:00:00Z","message":{"role":"user","content":"Beta task checklist"}}`,
		`{"type":"assistant","sessionId":"` + sidBeta + `","uuid":"b-a1","cwd":` + mustJSON(wsBeta) + `,"timestamp":"2026-11-29T09:01:00Z","message":{"role":"assistant","model":"claude-sonnet-4-6","content":[{"type":"text","text":"All green."}]}}`,
	}
	betaFile := filepath.Join(projBeta, sidBeta+".jsonl")
	if err := os.WriteFile(betaFile, []byte(strings.Join(betaLines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	alphaTime := time.Now().Add(-2 * time.Minute)
	betaTime := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(alphaFile, alphaTime, alphaTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(betaFile, betaTime, betaTime); err != nil {
		t.Fatal(err)
	}

	summaries, workspaces, err := ListSessions(configDir, "atlas-studio", "", "", 20)
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	if len(summaries) != 2 {
		t.Fatalf("expected 2 summaries, got %d", len(summaries))
	}
	if summaries[0].ID != sidAlpha || summaries[0].Title != "iOS 对话架构验证" {
		t.Fatalf("expected newest titled alpha session first, got %+v", summaries[0])
	}
	if len(workspaces) < 2 {
		t.Fatalf("expected >= 2 workspace options, got %+v", workspaces)
	}

	// Query and CWD filter.
	filtered, _, err := ListSessions(configDir, "atlas-studio", "Beta", wsBeta, 20)
	if err != nil {
		t.Fatalf("filtered ListSessions failed: %v", err)
	}
	if len(filtered) != 1 || filtered[0].ID != sidBeta {
		t.Fatalf("expected only beta session, got %+v", filtered)
	}

	// Detailed transcript with thinking, long text, tool_use, tool_result, web + image attachment (never .ssh).
	detail, err := GetSessionDetail(configDir, "atlas-studio", sidAlpha, 120)
	if err != nil {
		t.Fatalf("GetSessionDetail failed: %v", err)
	}
	if detail.Summary.ID != sidAlpha || len(detail.Messages) != 3 {
		t.Fatalf("unexpected detail summary/messages: summary=%+v len=%d", detail.Summary, len(detail.Messages))
	}
	assistantMsg := detail.Messages[1]
	if assistantMsg.Role != "assistant" || len(assistantMsg.Blocks) != 3 {
		t.Fatalf("unexpected assistant blocks: %+v", assistantMsg)
	}
	if assistantMsg.Blocks[0].Type != "thinking" || assistantMsg.Blocks[1].Type != "text" || assistantMsg.Blocks[2].Type != "tool_use" {
		t.Fatalf("unexpected block types: %+v", assistantMsg.Blocks)
	}
	if !strings.Contains(assistantMsg.Blocks[1].Text, longPayload[:128]) {
		t.Fatalf("expected >140KB assistant text preserved")
	}
	var sawWeb, sawImg bool
	for _, att := range assistantMsg.Attachments {
		if att.Kind == "web" && strings.Contains(att.URL, "peaceclaude.dev") {
			sawWeb = true
		}
		if att.Kind == "image" && strings.HasSuffix(att.LocalPath, "shot.png") {
			sawImg = true
		}
	}
	if !sawWeb || !sawImg {
		t.Fatalf("expected web and local image attachments parsed, got %+v", assistantMsg.Attachments)
	}
	for _, att := range detail.Messages[0].Attachments {
		if strings.Contains(att.LocalPath, ".ssh") || strings.Contains(att.URL, ".ssh") {
			t.Fatalf("sensitive .ssh path leaked into attachments: %+v", att)
		}
	}
}

func TestRunnerRunStreamDeduplicatesAndCancels(t *testing.T) {
	binDir := t.TempDir()
	mockCLI := filepath.Join(binDir, "claude")
	script := "#!/bin/sh\ncat <<'EOF'\n" +
		`{"type":"system","subtype":"init","session_id":"run-1111-2222-3333","model":"claude-opus-4-6","cwd":` + mustJSON(binDir) + "}\n" +
		`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"Step 1 "}}}` + "\n" +
		`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Hello "}}}` + "\n" +
		`{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"tool_use","id":"t1","name":"Bash"}}}` + "\n" +
		`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"input_json_delta","partial_json":"{\"command\":\"ls\"}"}}}` + "\n" +
		`{"type":"assistant","message":{"model":"claude-opus-4-6","content":[{"type":"thinking","thinking":"Step 1 "},{"type":"text","text":"Hello "},{"type":"tool_use","id":"t1","name":"Bash"}]}}` + "\n" +
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"fileA\nfileB","is_error":false}]}}` + "\n" +
		`{"type":"result","subtype":"success","session_id":"run-1111-2222-3333","result":"Hello ","total_cost_usd":0.01,"duration_ms":42,"is_error":false}` + "\n" +
		"EOF\n"
	if err := os.WriteFile(mockCLI, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	runner := NewRunner()
	runner.FindBinary = func(_ *config.Config) (string, string) {
		return mockCLI, "test-mock"
	}
	runner.BuildEnv = func(_ *config.Config, prof *profile.Profile, _ egress.GateSnapshot, base []string) []string {
		return append(append([]string(nil), base...), "PEACE_ISOLATED_PROFILE="+prof.Name)
	}

	cfg := config.Default()
	prof := &profile.Profile{
		Name:         "atlas-studio",
		CLIConfigDir: t.TempDir(),
	}
	gate := egress.GateSnapshot{Open: true, ExpectedIP: "198.51.100.77"}

	var mu sync.Mutex
	var events []StreamEvent
	err := runner.RunStream(context.Background(), cfg, prof, gate, SendRequest{
		SessionID: "run-1111-2222-3333",
		CWD:       binDir,
		Prompt:    "run test",
		Model:     "opus",
		Effort:    "high",
	}, func(ev StreamEvent) {
		mu.Lock()
		events = append(events, ev)
		mu.Unlock()
	})
	if err != nil {
		t.Fatalf("RunStream failed: %v", err)
	}

	var textBuf, thinkBuf bytes.Buffer
	var sawToolStart, sawToolResult, sawResult, sawDone bool
	for _, ev := range events {
		switch ev.Event {
		case "thinking_delta":
			thinkBuf.WriteString(ev.Delta)
		case "text_delta":
			textBuf.WriteString(ev.Delta)
		case "tool_start":
			sawToolStart = true
		case "tool_result":
			sawToolResult = true
		case "result":
			sawResult = true
		case "done":
			sawDone = ev.Status == "completed"
		}
	}
	if thinkBuf.String() != "Step 1 " {
		t.Fatalf("expected deduplicated thinking 'Step 1 ', got %q", thinkBuf.String())
	}
	if textBuf.String() != "Hello " {
		t.Fatalf("expected deduplicated text 'Hello ', got %q", textBuf.String())
	}
	if !sawToolStart || !sawToolResult || !sawResult || !sawDone {
		t.Fatalf("missing expected lifecycle events: start=%v result=%v res=%v done=%v", sawToolStart, sawToolResult, sawResult, sawDone)
	}

	// Blocking script to verify Cancel() and ActiveRuns() and concurrent same-session rejection.
	slowCLI := filepath.Join(binDir, "claude-slow")
	slowScript := "#!/bin/sh\necho '{\"type\":\"system\",\"subtype\":\"init\",\"session_id\":\"slow-1111-2222-3333\",\"model\":\"sonnet\",\"cwd\":\"" + binDir + "\"}'\nsleep 30\n"
	if err := os.WriteFile(slowCLI, []byte(slowScript), 0o755); err != nil {
		t.Fatal(err)
	}
	runner.FindBinary = func(_ *config.Config) (string, string) {
		return slowCLI, "slow-mock"
	}

	runIDCh := make(chan string, 1)
	doneCh := make(chan error, 1)
	var cancelStatus string
	var statusMu sync.Mutex

	go func() {
		doneCh <- runner.RunStream(context.Background(), cfg, prof, gate, SendRequest{
			SessionID: "slow-1111-2222-3333",
			CWD:       binDir,
			Prompt:    "slow task",
		}, func(ev StreamEvent) {
			if ev.Event == "run_started" {
				select {
				case runIDCh <- ev.RunID:
				default:
				}
			}
			if ev.Event == "done" {
				statusMu.Lock()
				cancelStatus = ev.Status
				statusMu.Unlock()
			}
		})
	}()

	var activeRunID string
	select {
	case activeRunID = <-runIDCh:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for slow run to start")
	}

	if active := runner.ActiveRuns(); len(active) != 1 || active[0].RunID != activeRunID {
		t.Fatalf("expected 1 active run %q, got %+v", activeRunID, active)
	}

	// Same session concurrent invocation must fail.
	errDup := runner.RunStream(context.Background(), cfg, prof, gate, SendRequest{
		SessionID: "slow-1111-2222-3333",
		CWD:       binDir,
		Prompt:    "duplicate",
	}, func(_ StreamEvent) {})
	if errDup == nil {
		t.Fatalf("expected concurrent invocation on same session to be rejected")
	}

	if !runner.Cancel(activeRunID) {
		t.Fatalf("expected Cancel(%q) to return true", activeRunID)
	}
	select {
	case <-doneCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for cancelled run to finish")
	}
	statusMu.Lock()
	gotCancelStatus := cancelStatus
	statusMu.Unlock()
	if gotCancelStatus != "cancelled" {
		t.Fatalf("expected cancelled done status, got %q", gotCancelStatus)
	}
	if left := runner.ActiveRuns(); len(left) != 0 {
		t.Fatalf("expected 0 active runs after cancel, got %+v", left)
	}
}

func mustJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
