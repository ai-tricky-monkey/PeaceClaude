package host

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
)

func TestParseUpstreamURIFormats(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		wantMode string
		wantAddr string
		wantUser string
		wantPass string
		wantIP   string
		wantErr  bool
	}{
		{
			name:     "socks5 with auth",
			raw:      "socks5://alice:s3cr3t%21@198.51.100.42:1080",
			wantMode: "direct-socks5",
			wantAddr: "198.51.100.42:1080",
			wantUser: "alice",
			wantPass: "s3cr3t!",
			wantIP:   "198.51.100.42",
		},
		{
			name:     "http remote with auth",
			raw:      "http://bob:pw123@203.0.113.8:8080",
			wantMode: "direct-http",
			wantAddr: "203.0.113.8:8080",
			wantUser: "bob",
			wantPass: "pw123",
			wantIP:   "203.0.113.8",
		},
		{
			name:     "webshare 4-part ip:port:user:pass",
			raw:      "198.51.100.55:5432:wsuser:wspass",
			wantMode: "direct-socks5",
			wantAddr: "198.51.100.55:5432",
			wantUser: "wsuser",
			wantPass: "wspass",
			wantIP:   "198.51.100.55",
		},
		{
			name:     "loopback host:port defaults local-proxy",
			raw:      "127.0.0.1:7897",
			wantMode: "local-proxy",
			wantAddr: "127.0.0.1:7897",
		},
		{
			name:     "http loopback defaults local-proxy",
			raw:      "http://127.0.0.1:6152",
			wantMode: "local-proxy",
			wantAddr: "127.0.0.1:6152",
		},
		{
			name:     "remote host:port defaults direct-socks5",
			raw:      "proxy.acme.example:1080",
			wantMode: "direct-socks5",
			wantAddr: "proxy.acme.example:1080",
		},
		{
			name:    "invalid empty",
			raw:     "   ",
			wantErr: true,
		},
		{
			name:    "invalid scheme",
			raw:     "ftp://198.51.100.1:21",
			wantErr: true,
		},
		{
			name:    "invalid port",
			raw:     "198.51.100.1:99999",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseUpstreamURI(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %+v", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.raw, err)
			}
			if got.Mode != tc.wantMode || got.Address != tc.wantAddr || got.Username != tc.wantUser || got.Password != tc.wantPass || got.ExpectedIP != tc.wantIP {
				t.Fatalf("ParseUpstreamURI(%q) = %+v (pass=%q), want mode=%s addr=%s user=%s pass=%s ip=%s",
					tc.raw, got, got.Password, tc.wantMode, tc.wantAddr, tc.wantUser, tc.wantPass, tc.wantIP)
			}
			if tc.wantPass != "" {
				rawJSON, err := json.Marshal(got)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(rawJSON), tc.wantPass) {
					t.Fatalf("Password leaked into JSON: %s", string(rawJSON))
				}
			}
		})
	}
}

func TestDiagnoseGateFailureScenarios(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	freshCfg := config.Default()
	freshCfg.Egress.ExpectedIP = ""
	freshSnap := egress.GateSnapshot{
		Open:       false,
		LockReason: `upstream probe failed: connect upstream 127.0.0.1:7897: dial tcp 127.0.0.1:7897: connect: connection refused`,
	}
	dFresh := DiagnoseGateFailure(freshCfg, freshSnap, nil)
	if !dFresh.NeedsSetup || dFresh.Code != "needs_setup" || dFresh.PrimaryAction != "open_setup_wizard" {
		t.Fatalf("expected needs_setup for fresh default config, got %+v", dFresh)
	}

	// Local proxy detected during fresh setup should be mentioned in summary
	dFreshWithProxy := DiagnoseGateFailure(freshCfg, freshSnap, []DetectedLocalProxy{
		{Port: 6152, Address: "127.0.0.1:6152", Name: "Surge (HTTP)", Risk: "safe"},
	})
	if !strings.Contains(dFreshWithProxy.Summary, "Surge (HTTP)") {
		t.Fatalf("expected detected proxy mentioned in summary, got %+v", dFreshWithProxy)
	}

	authCfg := config.Default()
	authCfg.Upstream.Mode = "direct-socks5"
	authCfg.Upstream.Address = "198.51.100.10:1080"
	dAuth := DiagnoseGateFailure(authCfg, egress.GateSnapshot{
		Open:       false,
		LockReason: "socks5 username/password auth failed",
	}, nil)
	if dAuth.NeedsSetup || dAuth.Code != "auth_failed" {
		t.Fatalf("expected auth_failed, got %+v", dAuth)
	}

	// Local proxy offline (configured non-default port or previously good)
	localCfg := config.Default()
	localCfg.Upstream.Mode = "local-proxy"
	localCfg.Upstream.Address = "127.0.0.1:6152"
	dLocal := DiagnoseGateFailure(localCfg, egress.GateSnapshot{
		Open:       false,
		LockReason: "dial tcp 127.0.0.1:6152: connect: connection refused",
	}, nil)
	if dLocal.Code != "local_proxy_offline" {
		t.Fatalf("expected local_proxy_offline, got %+v", dLocal)
	}

	toCfg := config.Default()
	toCfg.Upstream.Mode = "direct-socks5"
	toCfg.Upstream.Address = "198.51.100.10:1080"
	bvFalse := false
	toCfg.Upstream.BypassVPN = &bvFalse
	dTimeout := DiagnoseGateFailure(toCfg, egress.GateSnapshot{
		Open:       false,
		LockReason: "context deadline exceeded (Client.Timeout exceeded)",
	}, nil)
	if dTimeout.Code != "timeout_or_vpn" || dTimeout.PrimaryAction != "enable_bypass_vpn" {
		t.Fatalf("expected timeout_or_vpn with enable_bypass_vpn, got %+v", dTimeout)
	}

	driftCfg := config.Default()
	driftCfg.Upstream.Mode = "direct-socks5"
	driftCfg.Upstream.Address = "198.51.100.10:1080"
	driftCfg.Egress.ExpectedIP = "198.51.100.10"
	dDrift := DiagnoseGateFailure(driftCfg, egress.GateSnapshot{
		Open:       false,
		LockReason: "egress IP 203.0.113.9 does not match expected 198.51.100.10",
		LastProbe:  egress.ProbeResult{EgressIP: "203.0.113.9"},
	}, nil)
	if dDrift.Code != "ip_drift" {
		t.Fatalf("expected ip_drift, got %+v", dDrift)
	}

	countryCfg := config.Default()
	countryCfg.Upstream.Mode = "direct-socks5"
	countryCfg.Upstream.Address = "198.51.100.10:1080"
	countryCfg.Egress.AllowedCountries = []string{"US"}
	dCountry := DiagnoseGateFailure(countryCfg, egress.GateSnapshot{
		Open:       false,
		LockReason: "country JP not in allowed list [US]",
		LastProbe:  egress.ProbeResult{Country: "JP"},
	}, nil)
	if dCountry.Code != "country_blocked" {
		t.Fatalf("expected country_blocked, got %+v", dCountry)
	}

	dManual := DiagnoseGateFailure(freshCfg, egress.GateSnapshot{
		Open:       false,
		ManualLock: true,
		LockReason: "manual maintenance",
	}, nil)
	if dManual.Code != "manual_lock" || dManual.PrimaryAction != "unlock_gate" {
		t.Fatalf("expected manual_lock, got %+v", dManual)
	}

	dOK := DiagnoseGateFailure(freshCfg, egress.GateSnapshot{
		Open:     true,
		LastGood: egress.ProbeResult{EgressIP: "198.51.100.10"},
	}, nil)
	if dOK.Code != "ok" || dOK.NeedsSetup {
		t.Fatalf("expected ok, got %+v", dOK)
	}
}

func TestScanLocalProxiesSortsSafeBeforeHighRisk(t *testing.T) {
	hits := scanLocalProxiesWithDialer(context.Background(), func(_ context.Context, addr string) bool {
		return addr == "127.0.0.1:7890" || addr == "127.0.0.1:7897" || addr == "127.0.0.1:6152"
	})
	if len(hits) != 3 {
		t.Fatalf("expected 3 hits, got %+v", hits)
	}
	if hits[0].Port != 6152 || hits[1].Port != 7897 || hits[2].Port != 7890 {
		t.Fatalf("expected safe ports (6152, 7897) before high-risk 7890, got %+v", hits)
	}
	if hits[2].Risk != "high" {
		t.Fatalf("expected 7890 to be high risk, got %+v", hits[2])
	}
}
