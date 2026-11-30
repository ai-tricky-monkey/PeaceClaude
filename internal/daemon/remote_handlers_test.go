package daemon

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
)

func TestMobileStateImmediateAfterStartAndNoListenerRebuild(t *testing.T) {
	home := filepath.Join(t.TempDir(), ".peaceclaude")
	t.Setenv("PEACEGATE_HOME", home)
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	ports := allocFreePorts(t, 6)
	cfg := config.Default()
	cfg.Listen.HTTPPort = ports[0]
	cfg.Listen.SOCKS5Port = ports[1]
	cfg.Listen.ControlPort = ports[2]
	cfg.Remote.MobilePort = ports[3]
	cfg.Remote.Enabled = true
	cfg.Remote.RelayMode = "lan"
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = fmt.Sprintf("127.0.0.1:%d", ports[4])
	cfg.Egress.ProbeTimeoutSec = 1

	srv := New(cfg, "/bin/echo")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Shutdown(context.Background())

	// Capture initial listener & http.Server pointers installed by Start().
	srv.mobileMu.Lock()
	initSrv := srv.mobileSrv
	initLn := srv.mobileLn
	initAddr := srv.mobileListenAddr
	srv.mobileMu.Unlock()
	if initSrv == nil || initLn == nil || initAddr == "" {
		t.Fatalf("expected mobile listener started synchronously before Control API serves, got srv=%v ln=%v addr=%q", initSrv, initLn, initAddr)
	}

	ctrlBase := "http://" + srv.ControlAddr()
	mobBase := fmt.Sprintf("http://127.0.0.1:%d", cfg.Remote.MobilePort)
	client := &http.Client{Timeout: 15 * time.Second}

	// 1. Immediately pair -> redeem -> GET /mobile/api/state without sleeping or calling /api/doctor first.
	resp, err := client.Post(ctrlBase+"/api/remote/pair", "application/json", bytes.NewBufferString(`{"host":"127.0.0.1"}`))
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	var pairRes struct {
		OK     bool `json:"ok"`
		Ticket struct {
			Code string `json:"code"`
		} `json:"ticket"`
		Status struct {
			ListenAddr string `json:"listen_addr"`
		} `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pairRes); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if !pairRes.OK || pairRes.Ticket.Code == "" {
		t.Fatalf("pair failed: %+v", pairRes)
	}

	// Verify first /api/remote/pair did NOT rebuild mobileSrv/mobileLn (even when ln.Addr is [::]:port).
	srv.mobileMu.Lock()
	afterPair1Srv := srv.mobileSrv
	afterPair1Ln := srv.mobileLn
	srv.mobileMu.Unlock()
	if afterPair1Srv != initSrv || afterPair1Ln != initLn {
		t.Fatalf("first /api/remote/pair unexpectedly rebuilt mobile listener (addr=%q)", initAddr)
	}

	redeemBody, _ := json.Marshal(map[string]string{
		"code":        pairRes.Ticket.Code,
		"device_name": "TestPhone",
		"os":          "iOS",
	})
	resp2, err := client.Post(mobBase+"/mobile/api/redeem", "application/json", bytes.NewReader(redeemBody))
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}
	var redRes struct {
		OK     bool   `json:"ok"`
		Token  string `json:"token"`
		Device struct {
			ID string `json:"id"`
		} `json:"device"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&redRes); err != nil {
		t.Fatal(err)
	}
	_ = resp2.Body.Close()
	if !redRes.OK || redRes.Token == "" {
		t.Fatalf("redeem failed: %+v", redRes)
	}

	reqState, _ := http.NewRequest(http.MethodGet, mobBase+"/mobile/api/state", nil)
	reqState.Header.Set("Authorization", "Bearer "+redRes.Token)
	resp3, err := client.Do(reqState)
	if err != nil {
		t.Fatalf("GET /mobile/api/state failed: %v", err)
	}
	body3, _ := io.ReadAll(resp3.Body)
	_ = resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("GET /mobile/api/state status=%d body=%s", resp3.StatusCode, body3)
	}
	var stateObj map[string]any
	if err := json.Unmarshal(body3, &stateObj); err != nil {
		t.Fatalf("invalid state json: %v body=%s", err, body3)
	}
	if _, ok := stateObj["active_profile"]; !ok {
		t.Fatalf("state missing active_profile: %s", body3)
	}
	if _, ok := stateObj["doctor_summary"]; !ok {
		t.Fatalf("state missing doctor_summary: %s", body3)
	}

	// 2. Second /api/remote/pair must also reuse existing mobileSrv/mobileLn without rebuild.
	respPair2, err := client.Post(ctrlBase+"/api/remote/pair", "application/json", bytes.NewBufferString(`{"host":"127.0.0.1"}`))
	if err != nil {
		t.Fatalf("second pair: %v", err)
	}
	_ = respPair2.Body.Close()
	srv.mobileMu.Lock()
	afterPair2Srv := srv.mobileSrv
	afterPair2Ln := srv.mobileLn
	srv.mobileMu.Unlock()
	if afterPair2Srv != initSrv || afterPair2Ln != initLn {
		t.Fatalf("second /api/remote/pair unexpectedly rebuilt mobile listener")
	}

	// 3. Changing mobile_port via /api/remote/relay MUST rebuild listener onto the new port.
	newPort := ports[5]
	relayBody, _ := json.Marshal(map[string]any{"mobile_port": newPort, "relay_mode": "lan", "enabled": true})
	respRelay, err := client.Post(ctrlBase+"/api/remote/relay", "application/json", bytes.NewReader(relayBody))
	if err != nil {
		t.Fatalf("relay update: %v", err)
	}
	_ = respRelay.Body.Close()
	srv.mobileMu.Lock()
	afterRelaySrv := srv.mobileSrv
	afterRelayLn := srv.mobileLn
	srv.mobileMu.Unlock()
	if afterRelaySrv == initSrv || afterRelayLn == initLn || afterRelaySrv == nil {
		t.Fatalf("changing mobile_port must rebuild mobile listener")
	}
	reqNew, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/mobile/api/state", newPort), nil)
	reqNew.Header.Set("Authorization", "Bearer "+redRes.Token)
	respNew, err := client.Do(reqNew)
	if err != nil {
		t.Fatalf("GET /mobile/api/state on new port failed: %v", err)
	}
	_ = respNew.Body.Close()
	if respNew.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on new port, got %d", respNew.StatusCode)
	}

	// 4. Revoke device invalidates bearer token.
	revBody, _ := json.Marshal(map[string]string{"id": redRes.Device.ID})
	respRev, err := client.Post(ctrlBase+"/api/remote/revoke", "application/json", bytes.NewReader(revBody))
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}
	_ = respRev.Body.Close()
	reqRev, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/mobile/api/state", newPort), nil)
	reqRev.Header.Set("Authorization", "Bearer "+redRes.Token)
	respAfterRev, err := client.Do(reqRev)
	if err != nil {
		t.Fatalf("state after revoke: %v", err)
	}
	_ = respAfterRev.Body.Close()
	if respAfterRev.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after revoke, got %d", respAfterRev.StatusCode)
	}
}

func TestServerBaseDirIsolationFromGlobalEnvMutation(t *testing.T) {
	dir1 := filepath.Join(t.TempDir(), "peace_one")
	dir2 := filepath.Join(t.TempDir(), "peace_two")
	t.Setenv("PEACEGATE_HOME", dir1)
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort, cfg.Listen.SOCKS5Port, cfg.Listen.ControlPort, cfg.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	cfg.Egress.ExpectedIP = "198.51.100.10"

	srv := New(cfg, "/bin/echo")
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer srv.Shutdown(context.Background())

	// Mutate process-wide PEACEGATE_HOME after Server creation/start; Server must stay pinned to dir1.
	t.Setenv("PEACEGATE_HOME", dir2)

	base := "http://" + srv.ControlAddr()
	// 1. /api/status storage summary pinned to dir1
	rSt, err := http.Get(base + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	var stObj struct {
		Storage StorageSummary `json:"storage"`
	}
	_ = json.NewDecoder(rSt.Body).Decode(&stObj)
	_ = rSt.Body.Close()
	if stObj.Storage.BaseDir != dir1 || stObj.Storage.ConfigPath != filepath.Join(dir1, "config.json") || stObj.Storage.BackupsDir != filepath.Join(dir1, "backups") {
		t.Fatalf("storage drifted from dir1 (%s): %+v", dir1, stObj.Storage)
	}

	// 2. /api/integrations backup_root pinned to dir1
	rInt, err := http.Get(base + "/api/integrations")
	if err != nil {
		t.Fatal(err)
	}
	var intObj struct {
		BackupRoot string `json:"backup_root"`
	}
	_ = json.NewDecoder(rInt.Body).Decode(&intObj)
	_ = rInt.Body.Close()
	wantBackupRoot := filepath.Join(dir1, "backups", "integrations")
	if intObj.BackupRoot != wantBackupRoot {
		t.Fatalf("backup_root drifted: got %q want %q", intObj.BackupRoot, wantBackupRoot)
	}

	// 3. /api/native-browsers extension_dir pinned to dir1
	rNB, err := http.Get(base + "/api/native-browsers")
	if err != nil {
		t.Fatal(err)
	}
	var nbObj struct {
		ExtensionDir string `json:"extension_dir"`
	}
	_ = json.NewDecoder(rNB.Body).Decode(&nbObj)
	_ = rNB.Body.Close()
	wantExtDir := filepath.Join(dir1, "extensions", "native-browser-shield")
	if nbObj.ExtensionDir != wantExtDir {
		t.Fatalf("native browser extension_dir drifted: got %q want %q", nbObj.ExtensionDir, wantExtDir)
	}
	if _, err := os.Stat(filepath.Join(wantExtDir, "manifest.json")); err != nil {
		t.Fatalf("expected manifest.json written under dir1 %s: %v", wantExtDir, err)
	}

	// 4. Config mutation & native shield sync write dir1/config.json and dir1/extensions, never dir2.
	rProv, err := http.Post(base+"/api/providers/update", "application/json", strings.NewReader(`{"enabled_provider_packs":["openai"]}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = rProv.Body.Close()
	cfgRaw, err := os.ReadFile(filepath.Join(dir1, "config.json"))
	if err != nil {
		t.Fatalf("expected config saved under dir1: %v", err)
	}
	if !strings.Contains(string(cfgRaw), `"openai"`) {
		t.Fatalf("expected dir1/config.json updated with openai pack, got: %s", cfgRaw)
	}
	if _, err := os.Stat(filepath.Join(dir2, "config.json")); !os.IsNotExist(err) {
		t.Fatalf("dir2/config.json must not be created when Server is pinned to dir1")
	}
	if _, err := os.Stat(filepath.Join(dir2, "extensions", "native-browser-shield")); !os.IsNotExist(err) {
		t.Fatalf("dir2 native-browser-shield must not be created when Server is pinned to dir1")
	}
}

func setupPairedMobileTestServer(t *testing.T, mutCfg func(*config.Config)) (*Server, string, string, string) {
	t.Helper()
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	t.Setenv("PEACECLAUDE_NO_SYS_PAC", "1")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort = ports[0]
	cfg.Listen.SOCKS5Port = ports[1]
	cfg.Listen.ControlPort = ports[2]
	cfg.Remote.MobilePort = ports[3]
	cfg.Remote.Enabled = true
	cfg.Remote.RelayMode = "lan"
	cfg.Egress.ExpectedIP = "198.51.100.25"
	if mutCfg != nil {
		mutCfg(cfg)
	}

	srv := New(cfg, "/bin/echo")
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{
			CheckedAt: time.Now().UTC(),
			OK:        true,
			EgressIP:  "198.51.100.25",
			Country:   "US",
			City:      "Cheyenne",
			Timezone:  "America/Denver",
			Source:    "mock",
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		srv.Shutdown(context.Background())
	})
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}

	ctrlBase := "http://" + srv.ControlAddr()
	mobBase := fmt.Sprintf("http://127.0.0.1:%d", cfg.Remote.MobilePort)
	client := &http.Client{Timeout: 5 * time.Second}

	resp, err := client.Post(ctrlBase+"/api/remote/pair", "application/json", bytes.NewBufferString(`{"host":"127.0.0.1"}`))
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	var pairRes struct {
		OK     bool `json:"ok"`
		Ticket struct {
			Code string `json:"code"`
		} `json:"ticket"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&pairRes)
	_ = resp.Body.Close()
	if !pairRes.OK || pairRes.Ticket.Code == "" {
		t.Fatalf("pair failed: %+v", pairRes)
	}

	redeemBody, _ := json.Marshal(map[string]string{
		"code":        pairRes.Ticket.Code,
		"device_name": "iPhone16Test",
		"os":          "iOS",
	})
	resp2, err := client.Post(mobBase+"/mobile/api/redeem", "application/json", bytes.NewReader(redeemBody))
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}
	var redRes struct {
		OK    bool   `json:"ok"`
		Token string `json:"token"`
	}
	_ = json.NewDecoder(resp2.Body).Decode(&redRes)
	_ = resp2.Body.Close()
	if !redRes.OK || redRes.Token == "" {
		t.Fatalf("redeem failed: %+v", redRes)
	}
	return srv, ctrlBase, mobBase, redRes.Token
}

func doAuthedJSON(t *testing.T, method, urlStr, bearer string, body any) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, urlStr, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, urlStr, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestMobileEgressProfilePACAndPolicyToggle(t *testing.T) {
	_, ctrlBase, mobBase, token := setupPairedMobileTestServer(t, func(cfg *config.Config) {
		cfg.Upstream.Mode = "direct-socks5"
		cfg.Upstream.Address = "203.0.113.88:1080"
		cfg.Upstream.Username = "static-user"
		cfg.Upstream.Password = "s3cr3t-pass"
		cfg.Shield.EnabledProviderPacks = []string{"claude", "gemini"}
	})

	// Unauthenticated request rejected.
	codeUnauth, _ := doAuthedJSON(t, http.MethodGet, mobBase+"/mobile/api/egress-profile", "", nil)
	if codeUnauth != http.StatusUnauthorized {
		t.Fatalf("expected 401 without bearer token, got %d", codeUnauth)
	}

	code, raw := doAuthedJSON(t, http.MethodGet, mobBase+"/mobile/api/egress-profile", token, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /mobile/api/egress-profile status=%d body=%s", code, raw)
	}
	var prof struct {
		OK                   bool     `json:"ok"`
		HostID               string   `json:"host_id"`
		ExpectedIP           string   `json:"expected_ip"`
		EnabledProviderPacks []string `json:"enabled_provider_packs"`
		ProtectedDomains     []string `json:"protected_domains"`
		PACScript            string   `json:"pac_script"`
		Upstream             struct {
			Mode            string `json:"mode"`
			Host            string `json:"host"`
			Port            int    `json:"port"`
			Username        string `json:"username"`
			Password        string `json:"password"`
			DirectReachable bool   `json:"direct_reachable"`
		} `json:"upstream"`
	}
	if err := json.Unmarshal(raw, &prof); err != nil {
		t.Fatalf("decode egress-profile: %v", err)
	}
	if !prof.OK || !strings.HasPrefix(prof.HostID, "host-") || !prof.Upstream.DirectReachable {
		t.Fatalf("unexpected profile metadata: %+v", prof)
	}
	if prof.Upstream.Mode != "direct-socks5" || prof.Upstream.Host != "203.0.113.88" || prof.Upstream.Port != 1080 || prof.Upstream.Password != "s3cr3t-pass" {
		t.Fatalf("upstream creds mismatch: %+v", prof.Upstream)
	}
	if !strings.Contains(prof.PACScript, "SOCKS5 203.0.113.88:1080") || strings.Contains(prof.PACScript, "s3cr3t-pass") {
		t.Fatalf("PAC script invalid or leaked password")
	}

	// /mobile/api/pac returns PAC content-type.
	reqPAC, _ := http.NewRequest(http.MethodGet, mobBase+"/mobile/api/pac", nil)
	reqPAC.Header.Set("Authorization", "Bearer "+token)
	respPAC, err := (&http.Client{Timeout: 5 * time.Second}).Do(reqPAC)
	if err != nil {
		t.Fatal(err)
	}
	pacBytes, _ := io.ReadAll(respPAC.Body)
	_ = respPAC.Body.Close()
	if respPAC.StatusCode != http.StatusOK || !strings.Contains(string(pacBytes), "FindProxyForURL") {
		t.Fatalf("invalid PAC response (%d): %s", respPAC.StatusCode, pacBytes)
	}

	// Turning off allow_mobile_proxy_sync blocks egress-profile with 403 and hides secrets.
	polCode, _ := doAuthedJSON(t, http.MethodPost, ctrlBase+"/api/remote/security-policy", "", map[string]any{
		"allow_mobile_proxy_sync": false,
	})
	if polCode != http.StatusOK {
		t.Fatalf("security-policy status=%d", polCode)
	}
	codeBlocked, rawBlocked := doAuthedJSON(t, http.MethodGet, mobBase+"/mobile/api/egress-profile", token, nil)
	if codeBlocked != http.StatusForbidden {
		t.Fatalf("expected 403 when allow_mobile_proxy_sync=false, got %d body=%s", codeBlocked, rawBlocked)
	}
	if strings.Contains(string(rawBlocked), "s3cr3t-pass") {
		t.Fatalf("blocked response must not contain upstream password")
	}
}

func TestMobileFenceAndMultiHostLeaseBlocking(t *testing.T) {
	_, ctrlBase, mobBase, token := setupPairedMobileTestServer(t, nil)

	// Fence active profile "default" from PeaceSwitch.
	fcCode, fcRaw := doAuthedJSON(t, http.MethodPost, mobBase+"/mobile/api/action", token, map[string]any{
		"action":  "fence_profile",
		"profile": "default",
		"reason":  "Split-IP handoff to Mac-Mini",
	})
	if fcCode != http.StatusOK {
		t.Fatalf("fence_profile status=%d body=%s", fcCode, fcRaw)
	}

	// /mobile/api/state reports lease_state == "fenced" and non-raw email_hash.
	stCode, stRaw := doAuthedJSON(t, http.MethodGet, mobBase+"/mobile/api/state", token, nil)
	if stCode != http.StatusOK {
		t.Fatalf("state status=%d body=%s", stCode, stRaw)
	}
	var st struct {
		HostID   string `json:"host_id"`
		Accounts []struct {
			Name       string `json:"name"`
			LeaseState string `json:"lease_state"`
			EmailHash  string `json:"email_hash"`
		} `json:"accounts"`
	}
	if err := json.Unmarshal(stRaw, &st); err != nil {
		t.Fatal(err)
	}
	foundFenced := false
	for _, a := range st.Accounts {
		if a.Name == "default" && a.LeaseState == "fenced" {
			foundFenced = true
		}
	}
	if st.HostID == "" || !foundFenced {
		t.Fatalf("expected default account fenced in state, got %+v", st)
	}

	// Local profile switch to fenced profile -> 423 Locked.
	useCode, _ := doAuthedJSON(t, http.MethodPost, ctrlBase+"/api/profiles/use", "", map[string]any{"name": "default"})
	if useCode != http.StatusLocked {
		t.Fatalf("expected 423 Locked on handleProfileUse for fenced profile, got %d", useCode)
	}

	// Local launch desktop for fenced profile -> 412 Precondition Failed.
	launchCode, _ := doAuthedJSON(t, http.MethodPost, ctrlBase+"/api/launch/desktop", "", map[string]any{"profile": "default"})
	if launchCode != http.StatusPreconditionFailed {
		t.Fatalf("expected 412 PreconditionFailed on handleLaunchDesktop for fenced profile, got %d", launchCode)
	}

	// Mobile set_active without release_fence -> 423 Locked; with release_fence -> 200 OK & unfences.
	mobSetBlocked, _ := doAuthedJSON(t, http.MethodPost, mobBase+"/mobile/api/action", token, map[string]any{
		"action":  "set_active",
		"profile": "default",
	})
	if mobSetBlocked != http.StatusLocked {
		t.Fatalf("expected 423 Locked on mobile set_active without release_fence, got %d", mobSetBlocked)
	}
	mobSetOK, _ := doAuthedJSON(t, http.MethodPost, mobBase+"/mobile/api/action", token, map[string]any{
		"action":        "set_active",
		"profile":       "default",
		"release_fence": true,
	})
	if mobSetOK != http.StatusOK {
		t.Fatalf("expected 200 OK with release_fence=true, got %d", mobSetOK)
	}

	// Verify /api/remote/fences/release clears a newly created fence too.
	_, _ = doAuthedJSON(t, http.MethodPost, mobBase+"/mobile/api/action", token, map[string]any{
		"action":  "fence_profile",
		"profile": "default",
		"reason":  "Second fence",
	})
	relCode, _ := doAuthedJSON(t, http.MethodPost, ctrlBase+"/api/remote/fences/release", "", map[string]any{"profile": "default"})
	if relCode != http.StatusOK {
		t.Fatalf("fences/release status=%d", relCode)
	}
	useOK, _ := doAuthedJSON(t, http.MethodPost, ctrlBase+"/api/profiles/use", "", map[string]any{"name": "default"})
	if useOK != http.StatusOK {
		t.Fatalf("expected 200 OK after release, got %d", useOK)
	}
}

func TestMobileApprovalGateAndSSEAlerts(t *testing.T) {
	// 1. RequireMobileApproval=true with NO paired devices MUST NOT self-lock local unlock.
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	ports := allocFreePorts(t, 4)
	cfgNoPair := config.Default()
	cfgNoPair.Listen.HTTPPort, cfgNoPair.Listen.SOCKS5Port, cfgNoPair.Listen.ControlPort, cfgNoPair.Remote.MobilePort = ports[0], ports[1], ports[2], ports[3]
	cfgNoPair.Remote.RequireMobileApproval = true
	srvNoPair := New(cfgNoPair, "/bin/echo")
	srvNoPair.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.30", Country: "US", Source: "mock"}
	})
	ctx0, cancel0 := context.WithCancel(context.Background())
	defer cancel0()
	if err := srvNoPair.Start(ctx0); err != nil {
		t.Fatal(err)
	}
	defer srvNoPair.Shutdown(context.Background())
	noPairUnlockCode, _ := doAuthedJSON(t, http.MethodPost, "http://"+srvNoPair.ControlAddr()+"/api/lock", "", map[string]any{"locked": false})
	if noPairUnlockCode != http.StatusOK {
		t.Fatalf("unpaired RequireMobileApproval=true should allow immediate unlock (200), got %d", noPairUnlockCode)
	}

	// 2. With paired device + RequireMobileApproval=true: unlock_gate returns 202 until approved with FaceID.
	srv, ctrlBase, mobBase, token := setupPairedMobileTestServer(t, func(cfg *config.Config) {
		cfg.Remote.RequireMobileApproval = true
	})
	// Open SSE stream first to assert snapshot & real-time events.
	sseCtx, sseCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer sseCancel()
	sseReq, _ := http.NewRequestWithContext(sseCtx, http.MethodGet, mobBase+"/mobile/api/events", nil)
	sseReq.Header.Set("Authorization", "Bearer "+token)
	sseResp, err := (&http.Client{}).Do(sseReq)
	if err != nil {
		t.Fatalf("SSE dial: %v", err)
	}
	defer sseResp.Body.Close()
	sseReader := bufio.NewReader(sseResp.Body)
	firstLine, err := sseReader.ReadString('\n')
	if err != nil || !strings.Contains(firstLine, "event: snapshot") {
		t.Fatalf("expected SSE event: snapshot first line, got %q err=%v", firstLine, err)
	}

	// Lock gate, then attempt local unlock -> 202 Accepted.
	_, _ = doAuthedJSON(t, http.MethodPost, ctrlBase+"/api/lock", "", map[string]any{"locked": true, "reason": "test lock"})
	accCode, accRaw := doAuthedJSON(t, http.MethodPost, ctrlBase+"/api/lock", "", map[string]any{"locked": false, "reason": "manual unlock"})
	if accCode != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted when RequireMobileApproval=true, got %d body=%s", accCode, accRaw)
	}
	var accBody struct {
		ApprovalRequired bool `json:"approval_required"`
		Approval         struct {
			ID string `json:"id"`
		} `json:"approval"`
	}
	if err := json.Unmarshal(accRaw, &accBody); err != nil || !accBody.ApprovalRequired || accBody.Approval.ID == "" {
		t.Fatalf("unexpected 202 payload: %s", accRaw)
	}
	if !srv.Gate().Snapshot().ManualLock {
		t.Fatalf("gate must remain locked before mobile FaceID approval")
	}

	// Disabling PAC also returns 202 Accepted when RequireMobileApproval=true.
	pacCode, _ := doAuthedJSON(t, http.MethodPost, ctrlBase+"/api/browser-pac", "", map[string]any{"enabled": false})
	if pacCode != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted when disabling PAC with RequireMobileApproval=true, got %d", pacCode)
	}

	// Approving without biometric_verified=true MUST fail with 403.
	noBioCode, _ := doAuthedJSON(t, http.MethodPost, mobBase+"/mobile/api/action", token, map[string]any{
		"action":             "approve_request",
		"approval_id":        accBody.Approval.ID,
		"biometric_verified": false,
	})
	if noBioCode != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden without biometric_verified=true, got %d", noBioCode)
	}

	// Approving WITH biometric_verified=true unlocks the gate and consumes the ticket.
	okBioCode, okBioRaw := doAuthedJSON(t, http.MethodPost, mobBase+"/mobile/api/action", token, map[string]any{
		"action":             "approve_request",
		"approval_id":        accBody.Approval.ID,
		"biometric_verified": true,
	})
	if okBioCode != http.StatusOK {
		t.Fatalf("expected 200 OK on FaceID approve, got %d body=%s", okBioCode, okBioRaw)
	}
	if srv.Gate().Snapshot().ManualLock {
		t.Fatalf("gate should be unlocked after approved unlock_gate ticket")
	}

	// Replay MUST fail with 409 Conflict.
	replayCode, _ := doAuthedJSON(t, http.MethodPost, mobBase+"/mobile/api/action", token, map[string]any{
		"action":             "approve_request",
		"approval_id":        accBody.Approval.ID,
		"biometric_verified": true,
	})
	if replayCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on approval replay, got %d", replayCode)
	}

	// Also verify SSE stream received approval_created / approval_resolved lines.
	var sseBuf strings.Builder
	for i := 0; i < 16; i++ {
		line, err := sseReader.ReadString('\n')
		if err != nil {
			break
		}
		sseBuf.WriteString(line)
		if strings.Contains(sseBuf.String(), "approval_resolved") {
			break
		}
	}
	if !strings.Contains(sseBuf.String(), "approval_created") {
		t.Fatalf("expected SSE stream to emit approval_created, got:\n%s", sseBuf.String())
	}
}
