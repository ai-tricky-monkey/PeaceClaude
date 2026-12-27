package host

import (
	"os"
	"path/filepath"
	"testing"

	"peaceclaude/internal/config"
)

func TestInspectExposureDetects7890HostsAndMITMCA(t *testing.T) {
	tmp := t.TempDir()
	hostsFile := filepath.Join(tmp, "hosts")
	if err := os.WriteFile(hostsFile, []byte(`
# comment line
127.0.0.1 localhost
0.0.0.0 o1158394.ingest.us.sentry.io
127.0.0.1 api.anthropic.com
# 127.0.0.1 claude.ai
`), 0o600); err != nil {
		t.Fatal(err)
	}
	lsof := `
COMMAND   PID USER   FD   TYPE DEVICE SIZE/OFF NODE NAME
clash     123 user    5u  IPv4 0x1      0t0  TCP 127.0.0.1:7890 (LISTEN)
peaceclau 456 user    6u  IPv4 0x2      0t0  TCP 127.0.0.1:18897 (LISTEN)
`
	cfg := config.Default()
	cfg.Identity.Timezone = "America/Denver"
	cfg.Identity.Language = "en-US"

	rep := InspectExposureWithOpts(cfg, ExposureOpts{
		HostsPath:         hostsFile,
		LsofOutput:        &lsof,
		RootCertLabels:    []string{"Apple Root CA", "Proxyman CA (local)"},
		HasRootCertLabels: true,
		DesktopSigOverride: &DesktopSignatureStatus{
			AppPath:    "/Applications/Claude.app",
			Exists:     true,
			Supported:  true,
			Verified:   true,
			Identifier: "com.anthropic.claudefordesktop",
			TeamID:     "Q6L2SF6YDW",
		},
		HostTimezone:  "Asia/Shanghai",
		HostLanguages: []string{"zh-Hans-CN"},
		HostLocale:    "zh_CN",
	})

	if !rep.Port7890Exposed || len(rep.RiskProxyPorts) != 1 || rep.RiskProxyPorts[0].Port != 7890 {
		t.Fatalf("expected 7890 risk port hit (excluding 18897), got %+v", rep.RiskProxyPorts)
	}
	if !rep.HostsPolluted || len(rep.HostsHits) != 2 {
		t.Fatalf("expected 2 hosts pollution hits, got %+v", rep.HostsHits)
	}
	if len(rep.CustomRootCAs) != 1 || rep.CustomRootCAs[0] != "Proxyman CA (local)" {
		t.Fatalf("expected Proxyman CA hit only, got %+v", rep.CustomRootCAs)
	}
	if !rep.DesktopSignature.Verified {
		t.Fatalf("expected verified signature")
	}
	if rep.PrivacyEnabledCount != 5 || rep.PrivacyTotalCount != 6 {
		t.Fatalf("expected default 5/6 privacy switches enabled, got %d/%d", rep.PrivacyEnabledCount, rep.PrivacyTotalCount)
	}
}

func TestInspectExposureCleanState(t *testing.T) {
	tmp := t.TempDir()
	hostsFile := filepath.Join(tmp, "hosts")
	_ = os.WriteFile(hostsFile, []byte("127.0.0.1 localhost\n"), 0o600)
	lsof := "peaceclau 456 user 6u IPv4 0x2 0t0 TCP 127.0.0.1:18897 (LISTEN)\n"
	cfg := config.Default()
	cfg.Identity.Timezone = "America/Denver"
	cfg.Identity.Language = "en-US"

	rep := InspectExposureWithOpts(cfg, ExposureOpts{
		HostsPath:         hostsFile,
		LsofOutput:        &lsof,
		RootCertLabels:    []string{"Apple Root CA", "DigiCert Global Root CA"},
		HasRootCertLabels: true,
		DesktopSigOverride: &DesktopSignatureStatus{
			AppPath:   "/Applications/Claude.app",
			Exists:    true,
			Supported: true,
			Verified:  true,
		},
		HostTimezone:  "America/Denver",
		HostLanguages: []string{"en-US"},
		HostLocale:    "en_US",
	})
	if rep.Port7890Exposed || len(rep.RiskProxyPorts) != 0 || rep.HostsPolluted || len(rep.CustomRootCAs) != 0 {
		t.Fatalf("expected completely clean exposure report, got %+v", rep)
	}
}
