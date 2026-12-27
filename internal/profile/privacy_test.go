package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"peaceclaude/internal/config"
)

func boolPtr(v bool) *bool { return &v }

func TestApplyAndDisableClaudeCodePrivacySettings(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PEACECLAUDE_HOME", tmp)
	t.Setenv("PEACEGATE_HOME", tmp)

	cfg := config.Default()
	cfg.ActiveProfile = "alpha"
	prof, err := Ensure(cfg, "alpha", "test profile")
	if err != nil {
		t.Fatalf("ensure profile: %v", err)
	}

	settingsPath := filepath.Join(prof.CLIConfigDir, "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	seed := `{
  "model": "claude-opus-4",
  "env": {
    "CUSTOM_KEEP": "hello",
    "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "0"
  }
}`
	if err := os.WriteFile(settingsPath, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	// Default config enables telemetry, error reporting, survey, feedback command; disables nonessential traffic.
	rep, err := ApplyClaudeCodePrivacySettings(cfg)
	if err != nil {
		t.Fatalf("apply default privacy: %v", err)
	}
	if rep.Updated != 1 || rep.Synced != 1 {
		t.Fatalf("unexpected report: %+v", rep)
	}

	readEnv := func() map[string]any {
		t.Helper()
		raw, err := os.ReadFile(settingsPath)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		if doc["model"] != "claude-opus-4" {
			t.Fatalf("non-managed field lost: %+v", doc)
		}
		return doc["env"].(map[string]any)
	}

	env := readEnv()
	if env["CUSTOM_KEEP"] != "hello" {
		t.Fatalf("custom env key lost: %+v", env)
	}
	for _, k := range []string{"DISABLE_TELEMETRY", "DO_NOT_TRACK", "DISABLE_ERROR_REPORTING", "CLAUDE_CODE_DISABLE_FEEDBACK_SURVEY", "DISABLE_FEEDBACK_COMMAND"} {
		if env[k] != "1" {
			t.Fatalf("expected %s=1, got %v", k, env[k])
		}
	}
	// Crucial: nonessential traffic was "0" and MUST be deleted, never left as "0".
	if _, exists := env["CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"]; exists {
		t.Fatalf("expected CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC deleted, got %+v", env)
	}

	// Turn off telemetry and turn on nonessential traffic.
	cfg.Shield.ClaudeCodePrivacy.DisableTelemetry = boolPtr(false)
	cfg.Shield.ClaudeCodePrivacy.DisableNonessentialTraffic = true
	if _, err := ApplyClaudeCodePrivacySettings(cfg); err != nil {
		t.Fatalf("apply updated privacy: %v", err)
	}
	env = readEnv()
	for _, k := range []string{"DISABLE_TELEMETRY", "DO_NOT_TRACK"} {
		if _, exists := env[k]; exists {
			t.Fatalf("expected %s deleted when disabled, got %+v", k, env)
		}
	}
	if env["CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"] != "1" {
		t.Fatalf("expected nonessential traffic=1, got %+v", env)
	}
}

func TestApplyClaudeCodePrivacyPreservesCorruptJSON(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PEACECLAUDE_HOME", tmp)
	t.Setenv("PEACEGATE_HOME", tmp)

	cfg := config.Default()
	prof, err := Ensure(cfg, "broken", "corrupt test")
	if err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(prof.CLIConfigDir, "settings.json")
	_ = os.MkdirAll(filepath.Dir(settingsPath), 0o700)
	corrupt := "{not-valid-json"
	_ = os.WriteFile(settingsPath, []byte(corrupt), 0o600)

	rep, err := ApplyClaudeCodePrivacySettings(cfg)
	if err == nil || rep.Errors != 1 {
		t.Fatalf("expected error preserving corrupt JSON, err=%v rep=%+v", err, rep)
	}
	got, _ := os.ReadFile(settingsPath)
	if string(got) != corrupt {
		t.Fatalf("corrupt file was overwritten: %q", string(got))
	}
}
