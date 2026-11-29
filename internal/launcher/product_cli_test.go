package launcher

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/multiprofile"
)

func TestBuildProductIsolatedEnvAndDryRun(t *testing.T) {
	pgHome := t.TempDir()
	userHome := t.TempDir()
	t.Setenv("PEACEGATE_HOME", pgHome)

	cfg := config.Default()
	cfg.Egress.ExpectedIP = "203.0.113.42"

	codexProf, err := multiprofile.Create(cfg, userHome, "codex", "work", "Work Codex", "")
	if err != nil {
		t.Fatalf("Create codex: %v", err)
	}
	if _, err := multiprofile.Use(cfg, userHome, "codex", "work"); err != nil {
		t.Fatalf("Use codex: %v", err)
	}
	agProf, err := multiprofile.Create(cfg, userHome, "antigravity", "ag-iso", "AG Iso", "")
	if err != nil {
		t.Fatalf("Create antigravity: %v", err)
	}
	gemProf, err := multiprofile.Create(cfg, userHome, "gemini", "gem-iso", "Gem Iso", "")
	if err != nil {
		t.Fatalf("Create gemini: %v", err)
	}

	// Fake executable codex binary for dry-run resolution.
	binDir := filepath.Join(userHome, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeCodex := filepath.Join(binDir, "codex")
	if err := os.WriteFile(fakeCodex, []byte("#!/bin/sh\necho 0.172.0\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	err = LaunchProductCLIWithOptions(context.Background(), cfg, "peacegate", "codex", "", []string{"status"}, true, ProductCLIOptions{
		HomeDir:            userHome,
		BinaryPathOverride: fakeCodex,
		Out:                &buf,
	})
	if err != nil {
		t.Fatalf("LaunchProductCLIWithOptions dry-run: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "product: codex") ||
		!strings.Contains(out, "CODEX_HOME="+codexProf.Path) ||
		!strings.Contains(out, "127.0.0.1:18897") {
		t.Fatalf("unexpected dry-run output:\n%s", out)
	}

	// Verify buildProductIsolatedEnv for Antigravity isolated vs native default.
	gate := egress.GateSnapshot{EffectiveTimezone: "America/Denver"}
	gate.LastGood.EgressIP = "203.0.113.42"
	envIso := buildProductIsolatedEnv(cfg, gate, *agProf, map[string]string{"HOME": agProf.RootDir}, userHome, "/usr/local/bin/agy", []string{"HOME=" + userHome, "PATH=/usr/bin"})
	joinedIso := strings.Join(envIso, "\n")
	if !strings.Contains(joinedIso, "HOME="+agProf.RootDir) || !strings.Contains(joinedIso, "PEACEGATE_ORIGINAL_HOME="+userHome) {
		t.Fatalf("expected isolated HOME for antigravity:\n%s", joinedIso)
	}

	envGem := buildProductIsolatedEnv(cfg, gate, *gemProf, map[string]string{"GEMINI_CLI_HOME": gemProf.RootDir}, userHome, "/usr/local/bin/gemini", []string{"HOME=" + userHome, "PATH=/usr/bin"})
	joinedGem := strings.Join(envGem, "\n")
	if !strings.Contains(joinedGem, "GEMINI_CLI_HOME="+gemProf.RootDir) || !strings.Contains(joinedGem, "HTTP_PROXY=http://127.0.0.1:18897") {
		t.Fatalf("expected GEMINI_CLI_HOME & proxy env:\n%s", joinedGem)
	}

	defAG, defIso, err := multiprofile.ActiveIsolationEnv(cfg, userHome, "antigravity", "default")
	if err != nil {
		t.Fatal(err)
	}
	envDef := buildProductIsolatedEnv(cfg, gate, defAG, defIso, userHome, "/usr/local/bin/agy", []string{"HOME=" + userHome, "PATH=/usr/bin"})
	joinedDef := strings.Join(envDef, "\n")
	if !strings.Contains(joinedDef, "HOME="+userHome) {
		t.Fatalf("default antigravity must preserve original HOME:\n%s", joinedDef)
	}
}
