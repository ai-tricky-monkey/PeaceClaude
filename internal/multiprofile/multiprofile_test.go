package multiprofile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"peaceclaude/internal/config"
)

func TestMultiProductProfilesLifecycleAndIsolationEnv(t *testing.T) {
	pgHome := t.TempDir()
	userHome := t.TempDir()
	t.Setenv("PEACEGATE_HOME", pgHome)

	cfg := config.Default()
	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save default: %v", err)
	}

	// Default list for codex/gemini/antigravity includes native default first.
	for _, prod := range []string{"codex", "gemini", "antigravity"} {
		list, err := List(cfg, userHome, prod)
		if err != nil {
			t.Fatalf("List(%s): %v", prod, err)
		}
		if len(list) != 1 || !list[0].IsDefault || !list[0].Active || list[0].IsIsolated {
			t.Fatalf("List(%s) initial = %+v", prod, list)
		}
	}

	// Reject creating "default" or path traversal.
	if _, err := Create(cfg, userHome, "codex", "default", "", ""); err == nil {
		t.Fatal("creating default must fail")
	}
	if _, err := Create(cfg, userHome, "codex", "../escape", "", ""); err == nil {
		t.Fatal("creating traversal name must fail")
	}
	if _, err := Create(cfg, userHome, "cursor", "work", "", ""); err == nil {
		t.Fatal("creating cursor profile must fail")
	}

	// Create and switch codex profile -> CODEX_HOME points to isolated dir.
	codexProf, err := Create(cfg, userHome, "codex", "work", "Work Codex", "isolated account")
	if err != nil {
		t.Fatalf("Create codex: %v", err)
	}
	if codexProf.EnvVar != "CODEX_HOME" || codexProf.Path != filepath.Join(config.ProductProfilesDir(), "codex", "work") {
		t.Fatalf("unexpected codex profile: %+v", codexProf)
	}
	if err := os.WriteFile(filepath.Join(codexProf.Path, "auth.json"), []byte(`{"token":"placeholder"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Use(cfg, userHome, "codex", "work"); err != nil {
		t.Fatalf("Use codex work: %v", err)
	}
	p, env, err := ActiveIsolationEnv(cfg, userHome, "codex", "")
	if err != nil {
		t.Fatalf("ActiveIsolationEnv codex: %v", err)
	}
	if !p.AuthDetected || env["CODEX_HOME"] != codexProf.RootDir {
		t.Fatalf("codex isolation env = %+v prof=%+v", env, p)
	}

	// Create gemini profile -> GEMINI_CLI_HOME is parent dir, actual Path has /.gemini subdir.
	gemProf, err := Create(cfg, userHome, "gemini", "gem2", "Gemini 2", "")
	if err != nil {
		t.Fatalf("Create gemini: %v", err)
	}
	if gemProf.EnvVar != "GEMINI_CLI_HOME" || gemProf.EnvValue != gemProf.RootDir || gemProf.Path != filepath.Join(gemProf.RootDir, ".gemini") {
		t.Fatalf("unexpected gemini profile paths: %+v", gemProf)
	}
	if fi, err := os.Stat(gemProf.Path); err != nil || !fi.IsDir() {
		t.Fatalf("gemini .gemini subdir missing: %v", err)
	}

	// Create antigravity profile -> HOME is sandbox root, Path is .gemini/antigravity.
	agProf, err := Create(cfg, userHome, "antigravity", "ag2", "AG Sandbox", "")
	if err != nil {
		t.Fatalf("Create antigravity: %v", err)
	}
	if agProf.EnvVar != "HOME" || agProf.EnvValue != agProf.RootDir || agProf.Path != filepath.Join(agProf.RootDir, ".gemini", "antigravity") {
		t.Fatalf("unexpected antigravity profile paths: %+v", agProf)
	}
	_, envAG, err := ActiveIsolationEnv(cfg, userHome, "antigravity", "ag2")
	if err != nil || envAG["HOME"] != agProf.RootDir {
		t.Fatalf("ActiveIsolationEnv antigravity = %+v err=%v", envAG, err)
	}
	// Native default antigravity must NOT override HOME.
	_, envAGDef, err := ActiveIsolationEnv(cfg, userHome, "antigravity", "default")
	if err != nil || len(envAGDef) != 0 {
		t.Fatalf("default antigravity must keep native HOME untouched, got %+v err=%v", envAGDef, err)
	}

	// Delete protections: cannot delete default or active profile.
	if err := Delete(cfg, userHome, "codex", "default"); err == nil {
		t.Fatal("deleting default must fail")
	}
	if err := Delete(cfg, userHome, "codex", "work"); err == nil {
		t.Fatal("deleting active profile must fail")
	}
	// Switch back to default and delete isolated profile cleanly.
	if _, err := Use(cfg, userHome, "codex", "default"); err != nil {
		t.Fatalf("Use codex default: %v", err)
	}
	if err := Delete(cfg, userHome, "codex", "work"); err != nil {
		t.Fatalf("Delete codex work: %v", err)
	}
	if _, err := os.Stat(codexProf.RootDir); !os.IsNotExist(err) {
		t.Fatalf("deleted profile dir still exists: %s", codexProf.RootDir)
	}
}

func TestIsAllowedOpenPathWhitelist(t *testing.T) {
	pgHome := t.TempDir()
	userHome := t.TempDir()
	t.Setenv("PEACEGATE_HOME", pgHome)
	cfg := config.Default()

	allowed := []string{
		filepath.Join(userHome, ".codex"),
		filepath.Join(userHome, ".gemini", "antigravity"),
		filepath.Join(userHome, ".cursor"),
		filepath.Join(config.ProductProfilesDir(), "codex", "work"),
		filepath.Join(config.ProfilesDir(), "default", "claude-config"),
	}
	for _, p := range allowed {
		if !IsAllowedOpenPath(cfg, userHome, p) {
			t.Fatalf("expected allowed path: %s", p)
		}
	}

	blocked := []string{
		"/etc/passwd",
		filepath.Join(userHome, ".ssh"),
		filepath.Join(config.ProductProfilesDir(), "..", "..", "etc"),
		"relative/path",
		"",
	}
	for _, p := range blocked {
		if strings.TrimSpace(p) != "" && IsAllowedOpenPath(cfg, userHome, p) {
			t.Fatalf("expected blocked path: %s", p)
		}
	}
}
