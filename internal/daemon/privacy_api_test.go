package daemon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"peaceclaude/internal/profile"
)

func TestPrivacyEndpointsCSRFAndSync(t *testing.T) {
	srv := newRouterTestServer(t)
	h := srv.controlHandler()

	// Cross-origin POST must be rejected with 403.
	rrBad := doJSONPost(h, "/api/privacy/claude-code", "https://evil.example", map[string]any{
		"disable_telemetry": false,
	})
	if rrBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 cross-origin, got %d: %s", rrBad.Code, rrBad.Body.String())
	}

	// GET /api/privacy/exposure succeeds.
	reqGet := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18899/api/privacy/exposure?refresh=1", nil)
	rrGet := httptest.NewRecorder()
	h.ServeHTTP(rrGet, reqGet)
	if rrGet.Code != http.StatusOK {
		t.Fatalf("expected 200 GET exposure, got %d: %s", rrGet.Code, rrGet.Body.String())
	}

	// POST /api/privacy/claude-code updates config and syncs profile settings.json.
	rrUpd := doJSONPost(h, "/api/privacy/claude-code", "http://127.0.0.1:18899", map[string]any{
		"disable_telemetry":            true,
		"disable_error_reporting":      true,
		"disable_feedback_survey":      true,
		"disable_feedback_command":     true,
		"disable_nonessential_traffic": true,
		"strip_host_fingerprints":      true,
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
	if env["CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"] != "1" || env["DO_NOT_TRACK"] != "1" {
		t.Fatalf("expected synced env switches, got %+v", env)
	}

	// Disabling nonessential traffic MUST delete the key.
	rrOff := doJSONPost(h, "/api/privacy/claude-code", "http://127.0.0.1:18899", map[string]any{
		"disable_nonessential_traffic": false,
	})
	if rrOff.Code != http.StatusOK {
		t.Fatalf("expected 200 disable nonessential, got %d", rrOff.Code)
	}
	raw2, _ := os.ReadFile(filepath.Join(prof.CLIConfigDir, "settings.json"))
	var doc2 map[string]any
	_ = json.Unmarshal(raw2, &doc2)
	env2 := doc2["env"].(map[string]any)
	if _, exists := env2["CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"]; exists {
		t.Fatalf("expected nonessential key deleted, got %+v", env2)
	}
}
