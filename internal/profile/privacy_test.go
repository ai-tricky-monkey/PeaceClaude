package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
    "DISABLE_AUTOUPDATER": "0",
    "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "0"
  },
  "permissions": {
    "defaultMode": "acceptEdits",
    "deny": ["Bash(rm -rf /:*)"]
  }
}`
	if err := os.WriteFile(settingsPath, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	// Default config enables telemetry, error reporting, survey, feedback command, bug command, deny rules;
	// disables autoupdater and nonessential traffic.
	rep, err := ApplyClaudeCodePrivacySettings(cfg)
	if err != nil {
		t.Fatalf("apply default privacy: %v", err)
	}
	if rep.Updated != 1 || rep.Synced != 1 {
		t.Fatalf("unexpected report: %+v", rep)
	}
	if rep.Profiles[0].DenyRulesCount != len(ManagedSensitiveFileDenyRules) || !rep.Profiles[0].SensitiveFilesDenied {
		t.Fatalf("expected all managed deny rules synced, got %+v", rep.Profiles[0])
	}

	readDoc := func() map[string]any {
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
		return doc
	}

	doc := readDoc()
	env := doc["env"].(map[string]any)
	if env["CUSTOM_KEEP"] != "hello" {
		t.Fatalf("custom env key lost: %+v", env)
	}
	for _, k := range []string{"DISABLE_TELEMETRY", "DO_NOT_TRACK", "DISABLE_ERROR_REPORTING", "CLAUDE_CODE_DISABLE_FEEDBACK_SURVEY", "DISABLE_FEEDBACK_COMMAND", "DISABLE_BUG_COMMAND"} {
		if env[k] != "1" {
			t.Fatalf("expected %s=1, got %v", k, env[k])
		}
	}
	// Crucial: "0" values MUST be deleted, never left as "0".
	for _, k := range []string{"DISABLE_AUTOUPDATER", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"} {
		if _, exists := env[k]; exists {
			t.Fatalf("expected %s deleted, got %+v", k, env)
		}
	}

	perms := doc["permissions"].(map[string]any)
	if perms["defaultMode"] != "acceptEdits" {
		t.Fatalf("permissions.defaultMode lost: %+v", perms)
	}
	deny := perms["deny"].([]any)
	if len(deny) != 1+len(ManagedSensitiveFileDenyRules) {
		t.Fatalf("expected custom rule + %d managed rules, got %v", len(ManagedSensitiveFileDenyRules), deny)
	}

	// Re-applying is idempotent.
	rep2, err := ApplyClaudeCodePrivacySettings(cfg)
	if err != nil || rep2.Updated != 0 || rep2.Synced != 1 {
		t.Fatalf("expected idempotent reapply (updated=0), got rep=%+v err=%v", rep2, err)
	}

	// Disable telemetry, bug command, and sensitive file deny rules; enable autoupdater & nonessential traffic.
	cfg.Shield.ClaudeCodePrivacy.DisableTelemetry = boolPtr(false)
	cfg.Shield.ClaudeCodePrivacy.DisableBugCommand = boolPtr(false)
	cfg.Shield.ClaudeCodePrivacy.DenySensitiveFiles = boolPtr(false)
	cfg.Shield.ClaudeCodePrivacy.DisableAutoupdater = true
	cfg.Shield.ClaudeCodePrivacy.DisableNonessentialTraffic = true
	if _, err := ApplyClaudeCodePrivacySettings(cfg); err != nil {
		t.Fatalf("apply updated privacy: %v", err)
	}
	doc = readDoc()
	env = doc["env"].(map[string]any)
	for _, k := range []string{"DISABLE_TELEMETRY", "DO_NOT_TRACK", "DISABLE_BUG_COMMAND"} {
		if _, exists := env[k]; exists {
			t.Fatalf("expected %s deleted when disabled, got %+v", k, env)
		}
	}
	for _, k := range []string{"DISABLE_AUTOUPDATER", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"} {
		if env[k] != "1" {
			t.Fatalf("expected %s=1, got %+v", k, env)
		}
	}
	perms = doc["permissions"].(map[string]any)
	deny = perms["deny"].([]any)
	if len(deny) != 1 || deny[0] != "Bash(rm -rf /:*)" {
		t.Fatalf("expected only custom deny rule preserved, got %v", deny)
	}
}

func TestEnsureCLISettingsSeedsFullPrivacyAndDenyRules(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PEACECLAUDE_HOME", tmp)
	t.Setenv("PEACEGATE_HOME", tmp)

	cfg := config.Default()
	prof, err := Ensure(cfg, "fresh", "new profile")
	if err != nil {
		t.Fatal(err)
	}
	st := InspectClaudeCodePrivacySettings(cfg)
	if len(st.Profiles) != 1 || !st.Profiles[0].Synced || !st.Profiles[0].SensitiveFilesDenied {
		t.Fatalf("new profile %s should be fully synced on Ensure, got %+v", prof.Name, st)
	}
}

func TestHostClaudePrivacySyncPreservesProxyAndDefaultMode(t *testing.T) {
	tmp := t.TempDir()
	hostPath := filepath.Join(tmp, ".claude", "settings.json")
	_ = os.MkdirAll(filepath.Dir(hostPath), 0o700)
	seed := `{
  "env": {
    "HTTP_PROXY": "http://127.0.0.1:7897",
    "CLAUDE_CODE_AUTO_MODE_SERVER": "https://corp.example"
  },
  "permissions": {
    "defaultMode": "bypassPermissions"
  }
}`
	if err := os.WriteFile(hostPath, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := config.Default()
	insp := InspectHostClaudePrivacySettings(cfg, hostPath)
	if insp.Synced || insp.DenyRulesCount != 0 {
		t.Fatalf("expected unsynced host settings before apply, got %+v", insp)
	}
	applied, err := ApplyHostClaudePrivacySettings(cfg, hostPath)
	if err != nil || !applied.Updated || !applied.Synced || !applied.SensitiveFilesDenied {
		t.Fatalf("host apply failed: st=%+v err=%v", applied, err)
	}
	raw, _ := os.ReadFile(hostPath)
	var doc map[string]any
	_ = json.Unmarshal(raw, &doc)
	env := doc["env"].(map[string]any)
	if env["HTTP_PROXY"] != "http://127.0.0.1:7897" || env["CLAUDE_CODE_AUTO_MODE_SERVER"] != "https://corp.example" {
		t.Fatalf("host env overwritten: %+v", env)
	}
	if env["DISABLE_BUG_COMMAND"] != "1" || env["DISABLE_TELEMETRY"] != "1" {
		t.Fatalf("host privacy env missing: %+v", env)
	}
	perms := doc["permissions"].(map[string]any)
	if perms["defaultMode"] != "bypassPermissions" {
		t.Fatalf("host defaultMode overwritten: %+v", perms)
	}
}

func TestApplyClaudeCodePrivacyPreservesCorruptJSONAndInvalidPermissions(t *testing.T) {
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

	badPerms := `{"permissions": {"deny": "not-an-array"}}`
	_ = os.WriteFile(settingsPath, []byte(badPerms), 0o600)
	rep2, err2 := ApplyClaudeCodePrivacySettings(cfg)
	if err2 == nil || rep2.Errors != 1 {
		t.Fatalf("expected error preserving invalid permissions.deny, err=%v rep=%+v", err2, rep2)
	}
	got2, _ := os.ReadFile(settingsPath)
	if string(got2) != badPerms {
		t.Fatalf("invalid permissions file was overwritten: %q", string(got2))
	}
}

func TestBuildDockerIsolationCommand(t *testing.T) {
	cfg := config.Default()
	prof := &Profile{Name: "work", CLIConfigDir: "/tmp/pc/profiles/work/claude-config", Timezone: "America/Denver"}
	cmd := BuildDockerIsolationCommand(cfg, prof, "/tmp/my repo")
	for _, want := range []string{
		"docker run --rm -it",
		"--add-host=host.docker.internal:host-gateway",
		"'/tmp/my repo':/workspace",
		"'/tmp/pc/profiles/work/claude-config':/home/node/.claude",
		"HTTP_PROXY=http://host.docker.internal:18897",
		"ALL_PROXY=socks5h://host.docker.internal:18898",
		"TZ=America/Denver",
		"-e DISABLE_BUG_COMMAND=1",
	} {
		if !strings.Contains(cmd, want) {
			t.Fatalf("docker cmd missing %q:\n%s", want, cmd)
		}
	}
	if strings.Contains(cmd, "docker.sock") {
		t.Fatalf("docker cmd must never mount docker.sock:\n%s", cmd)
	}
}
