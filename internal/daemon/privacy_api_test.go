package daemon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"peaceclaude/internal/profile"
)

func TestPrivacyEndpointsCSRFAndSync(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	hostPath := filepath.Join(fakeHome, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(hostPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hostPath, []byte(`{"env":{"HTTP_PROXY":"http://127.0.0.1:7897"},"permissions":{"defaultMode":"bypassPermissions"}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	srv := newRouterTestServer(t)
	h := srv.controlHandler()

	// Cross-origin POST must be rejected with 403.
	rrBad := doJSONPost(h, "/api/privacy/claude-code", "https://evil.example", map[string]any{
		"disable_telemetry": false,
	})
	if rrBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 cross-origin, got %d: %s", rrBad.Code, rrBad.Body.String())
	}
	rrBadHost := doJSONPost(h, "/api/privacy/claude-code/sync-host", "https://evil.example", map[string]any{})
	if rrBadHost.Code != http.StatusForbidden {
		t.Fatalf("expected 403 cross-origin sync-host, got %d: %s", rrBadHost.Code, rrBadHost.Body.String())
	}

	// GET /api/privacy/exposure succeeds and exposes docker_command & managed_deny_rules.
	reqGet := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18899/api/privacy/exposure?refresh=1", nil)
	rrGet := httptest.NewRecorder()
	h.ServeHTTP(rrGet, reqGet)
	if rrGet.Code != http.StatusOK {
		t.Fatalf("expected 200 GET exposure, got %d: %s", rrGet.Code, rrGet.Body.String())
	}
	var getBody map[string]any
	if err := json.Unmarshal(rrGet.Body.Bytes(), &getBody); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(getBody["docker_command"].(string), "docker run --rm -it") {
		t.Fatalf("expected docker_command in exposure response, got %+v", getBody["docker_command"])
	}
	rules, ok := getBody["managed_deny_rules"].([]any)
	if !ok || len(rules) != len(profile.ManagedSensitiveFileDenyRules) {
		t.Fatalf("expected %d managed_deny_rules, got %+v", len(profile.ManagedSensitiveFileDenyRules), getBody["managed_deny_rules"])
	}

	// POST /api/privacy/claude-code updates config and syncs profile settings.json.
	rrUpd := doJSONPost(h, "/api/privacy/claude-code", "http://127.0.0.1:18899", map[string]any{
		"disable_telemetry":            true,
		"disable_error_reporting":      true,
		"disable_feedback_survey":      true,
		"disable_feedback_command":     true,
		"disable_bug_command":          true,
		"disable_autoupdater":          true,
		"disable_nonessential_traffic": true,
		"strip_host_fingerprints":      true,
		"deny_sensitive_files":         true,
	})
	if rrUpd.Code != http.StatusOK {
		t.Fatalf("expected 200 update privacy, got %d: %s", rrUpd.Code, rrUpd.Body.String())
	}

	cfg := srv.configSnapshot()
	prof, err := profile.Load(&cfg, "work")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(prof.CLIConfigDir, "settings.json"))
	if err != nil {
		t.Fatalf("read settings.json: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	env := doc["env"].(map[string]any)
	for _, k := range []string{"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC", "DO_NOT_TRACK", "DISABLE_BUG_COMMAND", "DISABLE_AUTOUPDATER"} {
		if env[k] != "1" {
			t.Fatalf("expected %s=1, got %+v", k, env)
		}
	}
	perms := doc["permissions"].(map[string]any)
	if len(perms["deny"].([]any)) != len(profile.ManagedSensitiveFileDenyRules) {
		t.Fatalf("expected managed deny rules, got %+v", perms)
	}

	// Host sync endpoint updates fake ~/.claude/settings.json without clobbering HTTP_PROXY or defaultMode.
	rrHost := doJSONPost(h, "/api/privacy/claude-code/sync-host", "http://127.0.0.1:18899", map[string]any{})
	if rrHost.Code != http.StatusOK {
		t.Fatalf("expected 200 sync-host, got %d: %s", rrHost.Code, rrHost.Body.String())
	}
	rawHost, _ := os.ReadFile(hostPath)
	var hostDoc map[string]any
	_ = json.Unmarshal(rawHost, &hostDoc)
	if hostDoc["env"].(map[string]any)["HTTP_PROXY"] != "http://127.0.0.1:7897" ||
		hostDoc["permissions"].(map[string]any)["defaultMode"] != "bypassPermissions" ||
		hostDoc["env"].(map[string]any)["DISABLE_BUG_COMMAND"] != "1" {
		t.Fatalf("unexpected synced host doc: %+v", hostDoc)
	}

	// Disabling nonessential traffic, autoupdater, and deny rules MUST delete keys & managed rules.
	rrOff := doJSONPost(h, "/api/privacy/claude-code", "http://127.0.0.1:18899", map[string]any{
		"disable_nonessential_traffic": false,
		"disable_autoupdater":          false,
		"deny_sensitive_files":         false,
	})
	if rrOff.Code != http.StatusOK {
		t.Fatalf("expected 200 disable privacy flags, got %d", rrOff.Code)
	}
	raw2, _ := os.ReadFile(filepath.Join(prof.CLIConfigDir, "settings.json"))
	var doc2 map[string]any
	_ = json.Unmarshal(raw2, &doc2)
	env2 := doc2["env"].(map[string]any)
	for _, k := range []string{"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC", "DISABLE_AUTOUPDATER"} {
		if _, exists := env2[k]; exists {
			t.Fatalf("expected %s key deleted, got %+v", k, env2)
		}
	}
	if _, hasPerms := doc2["permissions"]; hasPerms {
		t.Fatalf("expected empty permissions removed when deny rules disabled, got %+v", doc2["permissions"])
	}
}
