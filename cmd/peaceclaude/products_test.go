package main

import (
	"path/filepath"
	"testing"

	"peaceclaude/internal/config"
	"peaceclaude/internal/multiprofile"
)

func TestCmdProductProfileLifecycleLocal(t *testing.T) {
	pgHome := t.TempDir()
	userHome := t.TempDir()
	t.Setenv("PEACEGATE_HOME", pgHome)
	t.Setenv("HOME", userHome)

	cfg := config.Default()
	cfg.Listen.ControlPort = pickFreePort(t)
	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if err := run([]string{"product-profile", "codex", "create", "c2", "--display-name", "Codex Work", "--use", "--local"}); err != nil {
		t.Fatalf("create codex c2: %v", err)
	}
	reloaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := multiprofile.ActiveProfileName(reloaded, "codex"); got != "c2" {
		t.Fatalf("active codex profile = %q, want c2", got)
	}

	if err := run([]string{"product-profile", "codex", "use", "default", "--local"}); err != nil {
		t.Fatalf("use codex default: %v", err)
	}
	if err := run([]string{"product-profile", "codex", "delete", "c2", "--local"}); err != nil {
		t.Fatalf("delete codex c2: %v", err)
	}
	if err := run([]string{"product-profile", "codex", "list", "--json", "--local"}); err != nil {
		t.Fatalf("list codex json: %v", err)
	}

	if err := run([]string{"product-profile", "gemini", "create", "g2", "--local"}); err != nil {
		t.Fatalf("create gemini g2: %v", err)
	}
	listGem, err := multiprofile.List(reloaded, userHome, "gemini")
	if err != nil || len(listGem) < 2 {
		t.Fatalf("gemini list = %+v err=%v", listGem, err)
	}
	wantPath := filepath.Join(config.ProductProfilesDir(), "gemini", "g2", ".gemini")
	found := false
	for _, item := range listGem {
		if item.Name == "g2" && item.Path == wantPath {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected gemini g2 path %s in %+v", wantPath, listGem)
	}
}
