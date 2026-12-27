//go:build darwin

package host

import (
	"os"
	"path/filepath"
	"testing"
)

// Regression test: previously inspectDesktopSignature invoked /usr/bin/test (nonexistent on macOS,
// where test lives at /bin/test), causing existing Claude.app bundles to be misreported as missing.
func TestInspectDesktopSignatureDetectsExistingDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "Missing.app")
	if got := inspectDesktopSignature(missing); got.Exists || got.Verified {
		t.Fatalf("expected missing app to report Exists=false, got %+v", got)
	}

	fakeApp := filepath.Join(t.TempDir(), "FakeClaude.app")
	if err := os.MkdirAll(fakeApp, 0o755); err != nil {
		t.Fatal(err)
	}
	got := inspectDesktopSignature(fakeApp)
	if !got.Exists {
		t.Fatalf("expected existing app bundle directory to report Exists=true, got %+v", got)
	}
	if got.Verified {
		t.Fatalf("unsigned fake app directory must not pass official signature verification: %+v", got)
	}
}
