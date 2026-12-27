package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"peaceclaude/internal/config"
)

func TestCaptureAndApplyAppIdentityPreservesExistingFields(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PEACEGATE_HOME", tmp)
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	cfg := config.Default()

	p, err := Ensure(cfg, "sync-test", "dev")
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if len(p.Fingerprint.CLIMachineID) != 64 {
		t.Fatalf("expected 64-hex CLIMachineID, got %q (len=%d)", p.Fingerprint.CLIMachineID, len(p.Fingerprint.CLIMachineID))
	}
	if len(p.Fingerprint.DesktopAntID) != 48 {
		t.Fatalf("expected 48-char DesktopAntID, got %q (len=%d)", p.Fingerprint.DesktopAntID, len(p.Fingerprint.DesktopAntID))
	}

	// Simulate real existing .claude.json and ant-did created by Claude clients.
	realMID := strings.Repeat("ab", 32)
	realUID := "usr-real-123"
	realAntID := "YjYzYTIxNmItNTxmNSxxZxgyLWxwYxxtOxVmYxIzOxYxMTxx"
	claudeJSONPath := filepath.Join(p.CLIConfigDir, ".claude.json")
	if err := os.WriteFile(claudeJSONPath, []byte(`{"machineID":"`+realMID+`","userID":"`+realUID+`","numStartups":42}`), 0o600); err != nil {
		t.Fatalf("write .claude.json: %v", err)
	}
	antPath := filepath.Join(p.DesktopDir, "ant-did")
	if err := os.WriteFile(antPath, []byte(realAntID), 0o600); err != nil {
		t.Fatalf("write ant-did: %v", err)
	}

	changed, err := CaptureAppIdentity(p)
	if err != nil {
		t.Fatalf("CaptureAppIdentity: %v", err)
	}
	if !changed {
		t.Fatalf("expected CaptureAppIdentity to detect and persist real IDs")
	}
	if p.Fingerprint.CLIMachineID != realMID || p.Fingerprint.CLIUserID != realUID || p.Fingerprint.DesktopAntID != realAntID {
		t.Fatalf("captured mismatch: %+v", p.Fingerprint)
	}

	// Simulate applying captured IDs onto a second device profile that has unrelated .claude.json keys.
	otherHome := t.TempDir()
	t.Setenv("PEACEGATE_HOME", otherHome)
	dst, err := Ensure(cfg, "sync-test", "")
	if err != nil {
		t.Fatalf("Ensure dst: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dst.CLIConfigDir, ".claude.json"), []byte(`{"theme":"dark","customFlag":true}`), 0o600); err != nil {
		t.Fatalf("write dst .claude.json: %v", err)
	}
	dst.Fingerprint = p.Fingerprint
	if err := SaveSyncedMeta(dst); err != nil {
		t.Fatalf("SaveSyncedMeta: %v", err)
	}
	written, err := ApplyAppIdentity(dst)
	if err != nil {
		t.Fatalf("ApplyAppIdentity: %v", err)
	}
	if len(written) != 2 {
		t.Fatalf("expected 2 written files, got %v", written)
	}
	rawCJ, err := os.ReadFile(filepath.Join(dst.CLIConfigDir, ".claude.json"))
	if err != nil {
		t.Fatalf("read dst .claude.json: %v", err)
	}
	var merged map[string]any
	if err := json.Unmarshal(rawCJ, &merged); err != nil {
		t.Fatalf("unmarshal merged .claude.json: %v", err)
	}
	if merged["machineID"] != realMID || merged["userID"] != realUID || merged["theme"] != "dark" || merged["customFlag"] != true {
		t.Fatalf("unexpected merged .claude.json: %v", merged)
	}
	rawAnt, err := os.ReadFile(filepath.Join(dst.DesktopDir, "ant-did"))
	if err != nil {
		t.Fatalf("read dst ant-did: %v", err)
	}
	if string(rawAnt) != realAntID {
		t.Fatalf("expected exact ant-did %q (no newline), got %q", realAntID, string(rawAnt))
	}
}

func TestExportAndImportCLICredentialsJSON(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	srcDir := filepath.Join(dir, "src")
	dstDir := filepath.Join(dir, "dst")
	sample := `{"claudeAiOauth":{"accessToken":"sk-ant-oat01-test","subscriptionType":"pro","rateLimitTier":"default_claude_pro"}}`

	if err := ImportCLICredentialsJSON(srcDir, []byte("not-json")); err == nil {
		t.Fatalf("expected invalid JSON to be rejected")
	}
	if err := ImportCLICredentialsJSON(srcDir, []byte(sample)); err != nil {
		t.Fatalf("ImportCLICredentialsJSON src: %v", err)
	}
	exported, err := ExportCLICredentialsJSON(srcDir)
	if err != nil {
		t.Fatalf("ExportCLICredentialsJSON: %v", err)
	}
	if err := ImportCLICredentialsJSON(dstDir, exported); err != nil {
		t.Fatalf("ImportCLICredentialsJSON dst: %v", err)
	}
	tok, sub := LookupOAuthAccessToken(dstDir)
	if tok != "sk-ant-oat01-test" || sub != "pro" {
		t.Fatalf("unexpected round-trip token=%q sub=%q", tok, sub)
	}
	fi, err := os.Stat(filepath.Join(dstDir, ".credentials.json"))
	if err != nil {
		t.Fatalf("stat dst creds: %v", err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 perms, got %o", fi.Mode().Perm())
	}
}
