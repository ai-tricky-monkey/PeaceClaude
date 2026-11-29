package daemon

import (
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
