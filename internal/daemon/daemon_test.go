package daemon

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/profile"
)

func allocFreePorts(t *testing.T, n int) []int {
	t.Helper()
	lns := make([]net.Listener, 0, n)
	ports := make([]int, 0, n)
	defer func() {
		for _, ln := range lns {
			_ = ln.Close()
		}
	}()
	for i := 0; i < n; i++ {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("allocFreePorts(%d): %v", i, err)
		}
		lns = append(lns, ln)
		ports = append(ports, ln.Addr().(*net.TCPAddr).Port)
	}
	return ports
}

func TestDaemonControlAPICSRFAndRedaction(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.HTTPPort = ports[0]
	cfg.Listen.SOCKS5Port = ports[1]
	cfg.Listen.ControlPort = ports[2]
	cfg.Remote.MobilePort = ports[3]
	cfg.Upstream.Password = "top-secret-ws-pass-777"
	cfg.Egress.ExpectedIP = "198.51.100.10"

	srv := New(cfg, "/bin/echo")
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{
			CheckedAt: time.Now().UTC(),
			OK:        true,
			EgressIP:  "198.51.100.10",
			Country:   "US",
			Timezone:  "America/Denver",
			Source:    "mock",
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("Start daemon: %v", err)
	}
	defer srv.Shutdown(context.Background())

	base := "http://" + srv.ControlAddr()

	// Wait briefly for async initial probe so gate becomes open cleanly.
	waitCtx, waitCancel := context.WithTimeout(context.Background(), 3*time.Second)
	srv.Gate().WaitInitialProbe(waitCtx)
	waitCancel()

	// 1. /api/status must succeed and never leak upstream password
	resp, err := http.Get(base + "/api/status")
	if err != nil {
		t.Fatalf("GET /api/status: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status HTTP %d", resp.StatusCode)
	}
	var statusObj map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&statusObj); err != nil {
		t.Fatal(err)
	}
	rawBytes, _ := json.Marshal(statusObj)
	if strings.Contains(string(rawBytes), "top-secret-ws-pass-777") {
		t.Fatal("/api/status leaked upstream password!")
	}

	// 2. Cross-origin POST MUST be rejected by CSRF guard!
	req, _ := http.NewRequest(http.MethodPost, base+"/api/lock", bytes.NewBufferString(`{"locked":true}`))
	req.Header.Set("Origin", "https://evil.example.com")
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin POST, got %d", resp2.StatusCode)
	}

	// 3. Same-origin POST /api/lock MUST lock the gate
	req3, _ := http.NewRequest(http.MethodPost, base+"/api/lock", bytes.NewBufferString(`{"locked":true,"reason":"test lock"}`))
	req3.Header.Set("Origin", base)
	req3.Header.Set("Content-Type", "application/json")
	resp3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("same-origin lock returned HTTP %d", resp3.StatusCode)
	}
	if ok, _ := srv.Gate().AllowTraffic(); ok {
		t.Fatal("gate should be locked after POST /api/lock")
	}

	// 4. Web UI index must render
	resp4, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp4.Body.Close()
	if resp4.StatusCode != http.StatusOK {
		t.Fatalf("GET / returned HTTP %d", resp4.StatusCode)
	}

	// 5. PAC endpoint must serve valid PAC
	resp5, err := http.Get(base + "/peaceclaude.pac")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp5.Body.Close()
	if resp5.StatusCode != http.StatusOK {
		t.Fatalf("GET /peaceclaude.pac returned HTTP %d", resp5.StatusCode)
	}

	// 5b. Multi-account CRUD + detail + usage endpoint + CSRF check
	reqCreate, _ := http.NewRequest(http.MethodPost, base+"/api/profiles/create",
		bytes.NewBufferString(`{"name":"team-us","display_name":"US Max 主号","note":"backup","manual_plan":"Max 5x","manual_registered_at":"2026-06-15"}`))
	reqCreate.Header.Set("Origin", base)
	reqCreate.Header.Set("Content-Type", "application/json")
	respC, err := http.DefaultClient.Do(reqCreate)
	if err != nil || respC.StatusCode != http.StatusOK {
		t.Fatalf("create profile failed: err=%v resp=%v", err, respC)
	}
	_ = respC.Body.Close()

	respAccts, err := http.Get(base + "/api/accounts")
	if err != nil || respAccts.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/accounts failed: err=%v resp=%v", err, respAccts)
	}
	var acctsObj map[string]any
	_ = json.NewDecoder(respAccts.Body).Decode(&acctsObj)
	_ = respAccts.Body.Close()
	acctsBytes, _ := json.Marshal(acctsObj)
	if !strings.Contains(string(acctsBytes), `"Max 5x"`) || !strings.Contains(string(acctsBytes), `"US Max 主号"`) {
		t.Fatalf("unexpected /api/accounts payload: %s", string(acctsBytes))
	}

	respDet, err := http.Get(base + "/api/accounts/detail?name=team-us")
	if err != nil || respDet.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/accounts/detail failed: err=%v resp=%v", err, respDet)
	}
	_ = respDet.Body.Close()

	reqUpd, _ := http.NewRequest(http.MethodPost, base+"/api/accounts/update",
		bytes.NewBufferString(`{"name":"team-us","manual_plan":"Ultra"}`))
	reqUpd.Header.Set("Origin", base)
	reqUpd.Header.Set("Content-Type", "application/json")
	respU, err := http.DefaultClient.Do(reqUpd)
	if err != nil || respU.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/accounts/update failed: err=%v resp=%v", err, respU)
	}
	_ = respU.Body.Close()

	// Cross-origin delete MUST fail 403
	reqDelEvil, _ := http.NewRequest(http.MethodPost, base+"/api/accounts/delete", bytes.NewBufferString(`{"name":"team-us"}`))
	reqDelEvil.Header.Set("Origin", "https://evil.example.com")
	reqDelEvil.Header.Set("Content-Type", "application/json")
	respDelEvil, err := http.DefaultClient.Do(reqDelEvil)
	if err != nil || respDelEvil.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-origin account delete, got err=%v resp=%v", err, respDelEvil)
	}
	_ = respDelEvil.Body.Close()

	reqDelOK, _ := http.NewRequest(http.MethodPost, base+"/api/accounts/delete", bytes.NewBufferString(`{"name":"team-us"}`))
	reqDelOK.Header.Set("Origin", base)
	reqDelOK.Header.Set("Content-Type", "application/json")
	respDelOK, err := http.DefaultClient.Do(reqDelOK)
	if err != nil || respDelOK.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/accounts/delete failed: err=%v resp=%v", err, respDelOK)
	}
	_ = respDelOK.Body.Close()

	// 5c. Appearance update, workbench lock, and remote QR pair -> redeem -> auth -> revoke
	reqApp, _ := http.NewRequest(http.MethodPost, base+"/api/appearance/update",
		bytes.NewBufferString(`{"theme_mode":"light","preset_light":"codex","preset_dark":"ayu","ui_font_size":15,"code_font_size":12}`))
	reqApp.Header.Set("Origin", base)
	reqApp.Header.Set("Content-Type", "application/json")
	respApp, err := http.DefaultClient.Do(reqApp)
	if err != nil || respApp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/appearance/update failed: err=%v resp=%v", err, respApp)
	}
	_ = respApp.Body.Close()

	reqLockUI, _ := http.NewRequest(http.MethodPost, base+"/api/workbench/lock", bytes.NewBufferString(`{"locked":true}`))
	reqLockUI.Header.Set("Origin", base)
	reqLockUI.Header.Set("Content-Type", "application/json")
	respLockUI, err := http.DefaultClient.Do(reqLockUI)
	if err != nil || respLockUI.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/workbench/lock failed: err=%v resp=%v", err, respLockUI)
	}
	_ = respLockUI.Body.Close()

	reqPair, _ := http.NewRequest(http.MethodPost, base+"/api/remote/pair", bytes.NewBufferString(`{"host":"127.0.0.1"}`))
	reqPair.Header.Set("Origin", base)
	reqPair.Header.Set("Content-Type", "application/json")
	respPair, err := http.DefaultClient.Do(reqPair)
	if err != nil || respPair.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/remote/pair failed: err=%v resp=%v", err, respPair)
	}
	var pairObj struct {
		Ticket struct {
			Code string `json:"code"`
			SVG  string `json:"svg"`
		} `json:"ticket"`
	}
	_ = json.NewDecoder(respPair.Body).Decode(&pairObj)
	_ = respPair.Body.Close()
	if !strings.HasPrefix(pairObj.Ticket.Code, "PEACE-") || !strings.Contains(pairObj.Ticket.SVG, "<svg ") {
		t.Fatalf("invalid remote pair ticket: %+v", pairObj)
	}

	// Redeem & call authenticated mobile API via standalone mobile listener port
	mobileBase := "http://" + srv.mobileBindAddr()
	respRedeem, err := http.Post(mobileBase+"/mobile/api/redeem", "application/json",
		bytes.NewBufferString(`{"code":"`+pairObj.Ticket.Code+`","device_name":"QA Phone","os":"iOS"}`))
	if err != nil || respRedeem.StatusCode != http.StatusOK {
		t.Fatalf("POST /mobile/api/redeem failed: err=%v resp=%v", err, respRedeem)
	}
	var redeemRes struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(respRedeem.Body).Decode(&redeemRes)
	_ = respRedeem.Body.Close()
	if redeemRes.Token == "" {
		t.Fatal("empty bearer token after mobile redeem")
	}

	reqMobState, _ := http.NewRequest(http.MethodGet, mobileBase+"/mobile/api/state", nil)
	reqMobState.Header.Set("Authorization", "Bearer "+redeemRes.Token)
	respMobState, err := http.DefaultClient.Do(reqMobState)
	if err != nil || respMobState.StatusCode != http.StatusOK {
		t.Fatalf("GET /mobile/api/state failed: err=%v resp=%v", err, respMobState)
	}
	_ = respMobState.Body.Close()

	// Revoke mobile devices -> mobile state MUST return 401
	reqRev, _ := http.NewRequest(http.MethodPost, base+"/api/remote/revoke", bytes.NewBufferString(`{}`))
	reqRev.Header.Set("Origin", base)
	reqRev.Header.Set("Content-Type", "application/json")
	respRev, err := http.DefaultClient.Do(reqRev)
	if err != nil || respRev.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/remote/revoke failed: err=%v resp=%v", err, respRev)
	}
	_ = respRev.Body.Close()

	reqMobDenied, _ := http.NewRequest(http.MethodGet, base+"/mobile/api/state", nil)
	reqMobDenied.Header.Set("Authorization", "Bearer "+redeemRes.Token)
	respMobDenied, err := http.DefaultClient.Do(reqMobDenied)
	if err != nil || respMobDenied.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after remote revoke, got err=%v resp=%v", err, respMobDenied)
	}
	_ = respMobDenied.Body.Close()

	// 6. Regression guard: POST /api/shutdown MUST close srv.Done() so daemon exits cleanly (no zombie processes).
	reqShut, _ := http.NewRequest(http.MethodPost, base+"/api/shutdown", nil)
	reqShut.Header.Set("Origin", base)
	respShut, err := http.DefaultClient.Do(reqShut)
	if err != nil {
		t.Fatalf("POST /api/shutdown: %v", err)
	}
	_ = respShut.Body.Close()
	select {
	case <-srv.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("srv.Done() was not closed after POST /api/shutdown (zombie daemon regression)")
	}
}

func TestAutoPeaceSafetyGuards(t *testing.T) {
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "")
	t.Setenv("PEACECLAUDE_FORCE_AUTO_PEACE", "")

	// 1. Custom PEACECLAUDE_HOME sandbox MUST disable Auto-Peace automatically unless forced.
	srvSandbox := New(config.Default(), "/usr/bin/true")
	if dis, _ := srvSandbox.shouldDisableAutoPeace(); !dis {
		t.Fatal("expected Auto-Peace to auto-disable when PEACECLAUDE_HOME sandbox is set")
	}
	// Mutating env later must not alter srvSandbox.customHome decision.
	t.Setenv("PEACECLAUDE_HOME", "")
	if dis, _ := srvSandbox.shouldDisableAutoPeace(); !dis {
		t.Fatal("expected srvSandbox.shouldDisableAutoPeace to rely on s.customHome rather than global env")
	}
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	srvDisabled := New(config.Default(), "/usr/bin/true")
	if dis, _ := srvDisabled.shouldDisableAutoPeace(); !dis {
		t.Fatal("expected Auto-Peace disabled when PEACECLAUDE_DISABLE_AUTO_PEACE=1")
	}

	// 2. isAutoPeaceTarget MUST ONLY intercept bare native Claude.app with NO --user-data-dir=.
	nativeBare := host.DesktopProcAudit{
		PID:        "101",
		Isolated:   false,
		RawCommand: "/Applications/Claude.app/Contents/MacOS/Claude",
	}
	if !isAutoPeaceTarget(nativeBare) {
		t.Fatal("expected bare native Claude.app without --user-data-dir to be Auto-Peace target")
	}
	otherSandboxOrIsolated := host.DesktopProcAudit{
		PID:        "102",
		Isolated:   false,
		RawCommand: "/Applications/Claude.app/Contents/MacOS/Claude --user-data-dir=/tmp/other-sandbox/profiles/default/desktop-data --proxy-server=http://127.0.0.1:29897",
	}
	if isAutoPeaceTarget(otherSandboxOrIsolated) {
		t.Fatal("Auto-Peace MUST NOT kill another isolated/sandbox Claude.app carrying --user-data-dir=")
	}
	alreadyIsolated := host.DesktopProcAudit{
		PID:        "103",
		Isolated:   true,
		RawCommand: "/Applications/Claude.app/Contents/MacOS/Claude --user-data-dir=/Users/demo/.peaceclaude/profiles/default/desktop-data",
	}
	if isAutoPeaceTarget(alreadyIsolated) {
		t.Fatal("already isolated instance must not trigger Auto-Peace")
	}

	// 3. Frequency circuit breaker: >= 3 triggers inside 60s MUST pause for 10m.
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	srv := New(cfg, "/usr/bin/true")
	base := time.Now()
	for i := 0; i < 3; i++ {
		if !srv.allowAutoPeaceTrigger(base.Add(time.Duration(i) * 5 * time.Second)) {
			t.Fatalf("trigger %d should be allowed before circuit breaker trips", i+1)
		}
	}
	if srv.allowAutoPeaceTrigger(base.Add(20 * time.Second)) {
		t.Fatal("4th trigger inside 60s MUST trip Auto-Peace circuit breaker")
	}
	if srv.autoPeacePausedUntil.IsZero() || srv.autoPeacePausedUntil.Before(base.Add(9*time.Minute)) {
		t.Fatalf("expected 10m cooldown, got %v", srv.autoPeacePausedUntil)
	}

	// 4. Consecutive failure circuit breaker: >= 2 takeover failures MUST pause Auto-Peace.
	srv2 := New(config.Default(), "/usr/bin/true")
	srv2.recordAutoPeaceOutcome(base, true)
	if !srv2.autoPeacePausedUntil.IsZero() {
		t.Fatal("single failure should not trip pause yet")
	}
	srv2.recordAutoPeaceOutcome(base.Add(5*time.Second), true)
	if srv2.autoPeacePausedUntil.IsZero() {
		t.Fatal("2 consecutive takeover failures MUST trip Auto-Peace circuit breaker")
	}

	// 5. Foreign sandbox isolation guard in isOwnedUnisolatedTarget & BrowserPAC missing field -> 400
	ownProf := config.ProfilesDir()
	foreignSandbox := host.DesktopProcAudit{
		PID:        "777",
		Isolated:   false,
		RawCommand: "/Applications/Claude.app/Contents/MacOS/Claude --user-data-dir=/tmp/peaceclaude-regression.abc/profiles/default/desktop-data",
	}
	if isOwnedUnisolatedTarget(foreignSandbox, ownProf) {
		t.Fatal("TakeoverAllExposed MUST skip foreign sandbox desktop processes")
	}

	reqBadPAC, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/browser-pac", bytes.NewBufferString(`{}`))
	reqBadPAC.Header.Set("Origin", "http://127.0.0.1")
	reqBadPAC.Header.Set("Content-Type", "application/json")
	rr := newResponseRecorder()
	srv2.withCSRF(srv2.handleBrowserPAC)(rr, reqBadPAC)
	if rr.code != http.StatusBadRequest {
		t.Fatalf("expected 400 when enabled boolean omitted in /api/browser-pac, got %d", rr.code)
	}

	// 6. /api/doctor/fix contract: missing action -> 400, enable_hardening -> 200 and fixes config flags.
	reqBadFix, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/doctor/fix", bytes.NewBufferString(`{}`))
	reqBadFix.Header.Set("Origin", "http://127.0.0.1")
	reqBadFix.Header.Set("Content-Type", "application/json")
	rrBadFix := newResponseRecorder()
	srv2.withCSRF(srv2.handleDoctorFix)(rrBadFix, reqBadFix)
	if rrBadFix.code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty /api/doctor/fix, got %d", rrBadFix.code)
	}

	srv2.mu.Lock()
	srv2.cfg.Egress.FailClosed = false
	srv2.cfg.Shield.TelemetryShield = false
	srv2.mu.Unlock()
	reqGoodFix, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/doctor/fix", bytes.NewBufferString(`{"action":"enable_hardening"}`))
	reqGoodFix.Header.Set("Origin", "http://127.0.0.1")
	reqGoodFix.Header.Set("Content-Type", "application/json")
	rrGoodFix := newResponseRecorder()
	srv2.withCSRF(srv2.handleDoctorFix)(rrGoodFix, reqGoodFix)
	if rrGoodFix.code != http.StatusOK {
		t.Fatalf("expected 200 for enable_hardening fix, got %d: %s", rrGoodFix.code, rrGoodFix.body.String())
	}
	snapAfterFix := srv2.configSnapshot()
	if !snapAfterFix.Egress.FailClosed || !snapAfterFix.Shield.TelemetryShield {
		t.Fatalf("expected FailClosed and TelemetryShield enabled after fix, got %+v %+v", snapAfterFix.Egress.FailClosed, snapAfterFix.Shield.TelemetryShield)
	}

	// 7. Native browser shield inspection & selection persistence (with enable_pac=false to stay 100% sandboxed).
	reqNBGet, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/api/native-browsers", nil)
	rrNBGet := newResponseRecorder()
	srv2.handleNativeBrowsers(rrNBGet, reqNBGet)
	if rrNBGet.code != http.StatusOK || !strings.Contains(rrNBGet.body.String(), `"extension_ready":true`) {
		t.Fatalf("expected /api/native-browsers ok + extension_ready=true, got %d: %s", rrNBGet.code, rrNBGet.body.String())
	}

	reqNBProtect, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/native-browsers/protect", bytes.NewBufferString(`{"browsers":["arc","chrome","invalid-browser"],"enable_pac":false}`))
	reqNBProtect.Header.Set("Origin", "http://127.0.0.1")
	reqNBProtect.Header.Set("Content-Type", "application/json")
	rrNBProtect := newResponseRecorder()
	srv2.withCSRF(srv2.handleNativeBrowsersProtect)(rrNBProtect, reqNBProtect)
	if rrNBProtect.code != http.StatusOK || !strings.Contains(rrNBProtect.body.String(), `"ok":true`) {
		t.Fatalf("expected /api/native-browsers/protect ok, got %d: %s", rrNBProtect.code, rrNBProtect.body.String())
	}
	nbCfg := srv2.configSnapshot()
	if len(nbCfg.Shield.ProtectedBrowsers) != 2 || nbCfg.Shield.ProtectedBrowsers[0] != "arc" || nbCfg.Shield.ProtectedBrowsers[1] != "chrome" {
		t.Fatalf("expected normalized ProtectedBrowsers [arc chrome], got %v", nbCfg.Shield.ProtectedBrowsers)
	}
}

func TestHandleAccountUpdatePreservesManualLockAndStatusReflectsIdentity(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	srv := New(cfg, "/usr/bin/true")

	// 1. Lock manual_plan first on default profile.
	reqLock, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/accounts/update", bytes.NewBufferString(`{"name":"default","manual_plan":"Max 5x"}`))
	reqLock.Header.Set("Origin", "http://127.0.0.1")
	reqLock.Header.Set("Content-Type", "application/json")
	rrLock := newResponseRecorder()
	srv.withCSRF(srv.handleAccountUpdate)(rrLock, reqLock)
	if rrLock.code != http.StatusOK {
		t.Fatalf("seed manual_plan failed (%d): %s", rrLock.code, rrLock.body.String())
	}

	// 2. Identity-only update (display_name + avatar_id) MUST preserve manual_locked and manual_plan.
	reqIdent, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/accounts/update", bytes.NewBufferString(`{"name":"default","display_name":"金狮主力","avatar_id":"lion"}`))
	reqIdent.Header.Set("Origin", "http://127.0.0.1")
	reqIdent.Header.Set("Content-Type", "application/json")
	rrIdent := newResponseRecorder()
	srv.withCSRF(srv.handleAccountUpdate)(rrIdent, reqIdent)
	if rrIdent.code != http.StatusOK {
		t.Fatalf("identity update failed (%d): %s", rrIdent.code, rrIdent.body.String())
	}
	var updated struct {
		DisplayName  string          `json:"display_name"`
		AvatarID     string          `json:"avatar_id"`
		ManualPlan   string          `json:"manual_plan"`
		ManualLocked bool            `json:"manual_locked"`
		CLICommand   string          `json:"cli_command"`
		Security     AccountSecurity `json:"security"`
		Usage        struct {
			Status string `json:"status"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(rrIdent.body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.DisplayName != "金狮主力" || updated.AvatarID != "lion" || updated.ManualPlan != "Max 5x" || !updated.ManualLocked {
		t.Fatalf("identity update corrupted manual lock or identity: %+v", updated)
	}
	if updated.CLICommand == "" || updated.Security.Score <= 0 || updated.Usage.Status == "" {
		t.Fatalf("handleAccountUpdate must return full accountView with usage/security/cli_command, got %+v", updated)
	}

	// 3. /api/status must expose active_display_name & active_avatar_id for instant sidebar hydration.
	reqSt, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/api/status", nil)
	rrSt := newResponseRecorder()
	srv.handleStatus(rrSt, reqSt)
	if rrSt.code != http.StatusOK {
		t.Fatalf("handleStatus failed: %d", rrSt.code)
	}
	var st struct {
		ActiveDisplayName string `json:"active_display_name"`
		ActiveAvatarID    string `json:"active_avatar_id"`
	}
	if err := json.Unmarshal(rrSt.body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.ActiveDisplayName != "金狮主力" || st.ActiveAvatarID != "lion" {
		t.Fatalf("expected status identity 金狮主力/lion, got %+v", st)
	}
}

func TestDeleteActiveProfileSyncsMemoryConfigAndAccountsExposeSecurityScore(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	srv := New(cfg, "/usr/bin/true")
	if _, err := profile.Ensure(srv.cfg, "default", "Default isolated profile"); err != nil {
		t.Fatal(err)
	}

	// 1. Create a temporary profile and activate it.
	reqCreate, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/profiles/create", bytes.NewBufferString(`{"name":"temp-acct","display_name":"临时账号","use_now":true}`))
	reqCreate.Header.Set("Origin", "http://127.0.0.1")
	reqCreate.Header.Set("Content-Type", "application/json")
	rrCreate := newResponseRecorder()
	srv.withCSRF(srv.handleProfileCreate)(rrCreate, reqCreate)
	if rrCreate.code != http.StatusOK {
		t.Fatalf("create failed: %d %s", rrCreate.code, rrCreate.body.String())
	}
	if got := srv.configSnapshot().ActiveProfile; got != "temp-acct" {
		t.Fatalf("expected active temp-acct, got %s", got)
	}

	// 2. Verify /api/accounts populates security score/grade/summary and reflects FailClosed toggle.
	reqList, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/api/accounts?with_usage=0", nil)
	rrList := newResponseRecorder()
	srv.handleAccounts(rrList, reqList)
	if rrList.code != http.StatusOK {
		t.Fatalf("handleAccounts failed: %d", rrList.code)
	}
	var listResp struct {
		Accounts []struct {
			Name     string          `json:"name"`
			Security AccountSecurity `json:"security"`
		} `json:"accounts"`
	}
	if err := json.Unmarshal(rrList.body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Accounts) < 2 {
		t.Fatalf("expected >=2 accounts, got %d", len(listResp.Accounts))
	}
	scoreBefore := listResp.Accounts[0].Security.Score
	if scoreBefore <= 0 || scoreBefore > 100 || listResp.Accounts[0].Security.Summary == "" {
		t.Fatalf("unexpected account security snapshot: %+v", listResp.Accounts[0].Security)
	}

	srv.mu.Lock()
	next := *srv.cfg
	next.Egress.FailClosed = false
	srv.swapConfigLocked(next)
	srv.mu.Unlock()

	rrList2 := newResponseRecorder()
	srv.handleAccounts(rrList2, reqList)
	var listResp2 struct {
		Accounts []struct {
			Security AccountSecurity `json:"security"`
		} `json:"accounts"`
	}
	if err := json.Unmarshal(rrList2.body.Bytes(), &listResp2); err != nil {
		t.Fatal(err)
	}
	if listResp2.Accounts[0].Security.Score >= scoreBefore {
		t.Fatalf("expected disabling FailClosed to drop account security score (< %d), got %d", scoreBefore, listResp2.Accounts[0].Security.Score)
	}

	// 3. Delete currently active temp-acct; server's in-memory ActiveProfile MUST fall back to "default".
	reqDel, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/accounts/delete", bytes.NewBufferString(`{"name":"temp-acct"}`))
	reqDel.Header.Set("Origin", "http://127.0.0.1")
	reqDel.Header.Set("Content-Type", "application/json")
	rrDel := newResponseRecorder()
	srv.withCSRF(srv.handleAccountDelete)(rrDel, reqDel)
	if rrDel.code != http.StatusOK {
		t.Fatalf("handleAccountDelete failed: %d %s", rrDel.code, rrDel.body.String())
	}
	if got := srv.configSnapshot().ActiveProfile; got != "default" {
		t.Fatalf("expected ActiveProfile to fall back to default after deleting active profile, got %q", got)
	}
}

type simpleRecorder struct {
	code   int
	header http.Header
	body   bytes.Buffer
}

func newResponseRecorder() *simpleRecorder {
	return &simpleRecorder{code: http.StatusOK, header: http.Header{}}
}

func (r *simpleRecorder) Header() http.Header         { return r.header }
func (r *simpleRecorder) Write(b []byte) (int, error) { return r.body.Write(b) }
func (r *simpleRecorder) WriteHeader(statusCode int)  { r.code = statusCode }

func TestParseBootTimeAndBootGraceExemption(t *testing.T) {
	sec, ok := parseBootTimeSec("{ sec = 1795279619, usec = 805208 } Sun Nov 22 00:46:59 2026\n")
	if !ok || sec != 1795279619 {
		t.Fatalf("parseBootTimeSec failed: sec=%d ok=%t", sec, ok)
	}
	if _, badOK := parseBootTimeSec("invalid output"); badOK {
		t.Fatal("expected parseBootTimeSec to reject malformed string")
	}

	cases := []struct {
		name     string
		auto     bool
		uptime   time.Duration
		known    bool
		wantEx   bool
	}{
		{"disabled_auto_peace_always_exempt", false, 30 * time.Second, true, true},
		{"just_booted_within_grace_never_exempt", true, 45 * time.Second, true, false},
		{"edge_3m_still_takes_over", true, 3 * time.Minute, true, false},
		{"mid_session_long_uptime_exempt", true, 2 * time.Hour, true, true},
		{"unknown_uptime_falls_back_to_safe_exempt", true, 0, false, true},
	}
	for _, tc := range cases {
		if got := shouldExemptPreExistingDesktop(tc.auto, tc.uptime, tc.known); got != tc.wantEx {
			t.Fatalf("%s: shouldExemptPreExistingDesktop(%t, %v, %t) = %t, want %t",
				tc.name, tc.auto, tc.uptime, tc.known, got, tc.wantEx)
		}
	}
}

func TestServiceAutostartAPI(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_LAUNCHD", "1")
	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	srv := New(cfg, "/usr/bin/true")

	// 1. /api/status must include service status object with auto_start_enabled=true by default.
	reqStatus, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/api/status", nil)
	rrStatus := newResponseRecorder()
	srv.handleStatus(rrStatus, reqStatus)
	if rrStatus.code != http.StatusOK {
		t.Fatalf("/api/status HTTP %d: %s", rrStatus.code, rrStatus.body.String())
	}
	var stBody struct {
		Service struct {
			Running          bool `json:"running"`
			AutoStartEnabled bool `json:"auto_start_enabled"`
		} `json:"service"`
	}
	if err := json.Unmarshal(rrStatus.body.Bytes(), &stBody); err != nil {
		t.Fatal(err)
	}
	if !stBody.Service.Running || !stBody.Service.AutoStartEnabled {
		t.Fatalf("unexpected service status in /api/status: %+v", stBody.Service)
	}

	// 2. Missing enabled boolean -> 400.
	reqBad, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/service/autostart", bytes.NewBufferString(`{}`))
	reqBad.Header.Set("Origin", "http://127.0.0.1")
	reqBad.Header.Set("Content-Type", "application/json")
	rrBad := newResponseRecorder()
	srv.withCSRF(srv.handleServiceAutostart)(rrBad, reqBad)
	if rrBad.code != http.StatusBadRequest {
		t.Fatalf("expected 400 when enabled omitted, got %d", rrBad.code)
	}

	// 3. Toggle disabled -> persists false in config without touching host LaunchAgent in sandbox.
	reqOff, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/service/autostart", bytes.NewBufferString(`{"enabled":false}`))
	reqOff.Header.Set("Origin", "http://127.0.0.1")
	reqOff.Header.Set("Content-Type", "application/json")
	rrOff := newResponseRecorder()
	srv.withCSRF(srv.handleServiceAutostart)(rrOff, reqOff)
	if rrOff.code != http.StatusOK {
		t.Fatalf("disable autostart HTTP %d: %s", rrOff.code, rrOff.body.String())
	}
	snapOff := srv.configSnapshot()
	if snapOff.ShouldAutoStartLaunchAgent() {
		t.Fatal("expected ShouldAutoStartLaunchAgent=false after disabling via API")
	}

	// 4. Toggle enabled back -> persists true.
	reqOn, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/service/autostart", bytes.NewBufferString(`{"enabled":true}`))
	reqOn.Header.Set("Origin", "http://127.0.0.1")
	reqOn.Header.Set("Content-Type", "application/json")
	rrOn := newResponseRecorder()
	srv.withCSRF(srv.handleServiceAutostart)(rrOn, reqOn)
	if rrOn.code != http.StatusOK {
		t.Fatalf("enable autostart HTTP %d: %s", rrOn.code, rrOn.body.String())
	}
	snapOn := srv.configSnapshot()
	if !snapOn.ShouldAutoStartLaunchAgent() {
		t.Fatal("expected ShouldAutoStartLaunchAgent=true after enabling via API")
	}
}

func TestMobileExtendedStateAndActions(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_LAUNCHD", "1")
	t.Setenv("PEACECLAUDE_NO_SYS_PAC", "1")
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	srv := New(cfg, "/usr/bin/true")
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{
			CheckedAt: time.Now().UTC(),
			OK:        true,
			EgressIP:  "198.51.100.10",
			Country:   "US",
			Timezone:  "America/Denver",
			Source:    "mock",
		}
	})

	// Pair a mobile client via internal RemoteManager
	snapCfg := srv.configSnapshot()
	qr, err := srv.remoteMgr.CreatePairTicket(context.Background(), &snapCfg, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	tok, _, err := srv.remoteMgr.RedeemPair(qr.Code, "iPhone-Test", "iOS")
	if err != nil {
		t.Fatal(err)
	}

	handler := srv.mobileHandler()

	// 1. /mobile/api/state includes version, platform, upstream_route, browser_pac, doctor_summary.
	reqState, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/mobile/api/state", nil)
	reqState.Header.Set("Authorization", "Bearer "+tok)
	rrState := newResponseRecorder()
	handler.ServeHTTP(rrState, reqState)
	if rrState.code != http.StatusOK {
		t.Fatalf("/mobile/api/state HTTP %d: %s", rrState.code, rrState.body.String())
	}
	var st struct {
		Version       string `json:"version"`
		Platform      string `json:"platform"`
		UpstreamRoute struct {
			BypassEnabled bool `json:"bypass_enabled"`
		} `json:"upstream_route"`
		BrowserPAC struct {
			PACURL string `json:"pac_url"`
		} `json:"browser_pac"`
		DoctorSummary struct {
			CriticalTotal int `json:"critical_total"`
		} `json:"doctor_summary"`
	}
	if err := json.Unmarshal(rrState.body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Platform == "" || st.BrowserPAC.PACURL == "" || st.DoctorSummary.CriticalTotal < 10 {
		t.Fatalf("unexpected extended /mobile/api/state payload: %+v", st)
	}

	// 2. lock_gate -> lock_ui -> toggle_pac -> unlock_gate
	postMobile := func(payload string) (int, map[string]any) {
		req, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/mobile/api/action", bytes.NewBufferString(payload))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		rr := newResponseRecorder()
		handler.ServeHTTP(rr, req)
		var m map[string]any
		_ = json.Unmarshal(rr.body.Bytes(), &m)
		return rr.code, m
	}

	c1, m1 := postMobile(`{"action":"lock_gate","reason":"test lock"}`)
	if c1 != http.StatusOK || m1["ok"] != true {
		t.Fatalf("lock_gate failed: %d %v", c1, m1)
	}
	if open, _ := srv.gate.AllowTraffic(); open {
		t.Fatal("expected gate locked after mobile lock_gate")
	}

	c2, m2 := postMobile(`{"action":"lock_ui","locked":true}`)
	if c2 != http.StatusOK || m2["ui_locked"] != true || !srv.uiLocked.Load() {
		t.Fatalf("lock_ui failed: %d %v", c2, m2)
	}
	_, _ = postMobile(`{"action":"lock_ui","locked":false}`)

	c3, m3 := postMobile(`{"action":"toggle_pac","enabled":false}`)
	if c3 != http.StatusOK || m3["enabled"] != false {
		t.Fatalf("toggle_pac=false failed: %d %v", c3, m3)
	}

	c4, m4 := postMobile(`{"action":"unlock_gate"}`)
	if c4 != http.StatusOK || m4["ok"] != true {
		t.Fatalf("unlock_gate failed: %d %v", c4, m4)
	}

	// 3. Concurrency check on multiple profiles ensuring /mobile/api/state finishes within tight budget
	for _, extra := range []string{"extra-one", "extra-two", "extra-three"} {
		_, _ = profile.Ensure(srv.cfg, extra, "Extra "+extra)
	}
	start := time.Now()
	reqMulti, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/mobile/api/state", nil)
	reqMulti.Header.Set("Authorization", "Bearer "+tok)
	rrMulti := newResponseRecorder()
	handler.ServeHTTP(rrMulti, reqMulti)
	elapsed := time.Since(start)
	if rrMulti.code != http.StatusOK || elapsed > 5*time.Second {
		t.Fatalf("multi-profile /mobile/api/state code=%d elapsed=%v body=%s", rrMulti.code, elapsed, rrMulti.body.String())
	}
	var multiRes struct {
		Accounts []map[string]any `json:"accounts"`
	}
	if err := json.Unmarshal(rrMulti.body.Bytes(), &multiRes); err != nil || len(multiRes.Accounts) < 4 {
		t.Fatalf("expected >=4 concurrent accounts in mobile state, got %d err=%v", len(multiRes.Accounts), err)
	}
}

func TestDoctorRepairBrowserShieldsCleansChinesePrefsAndUpgradesArtifacts(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	srv := New(cfg, "/usr/bin/true")
	prof, err := profile.Ensure(srv.cfg, "default", "Default profile")
	if err != nil {
		t.Fatal(err)
	}
	defDir := filepath.Join(prof.BrowserDir, "Default")
	extDir := filepath.Join(prof.BrowserDir, "peace-shield-ext")
	if err := os.MkdirAll(defDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(extDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(defDir, "Preferences"), []byte(`{"intl":{"accept_languages":"zh-CN,zh","selected_languages":"zh-CN,zh"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "shield.js"), []byte(`/* old shield */`), 0o600); err != nil {
		t.Fatal(err)
	}

	reqFix, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/doctor/fix", bytes.NewBufferString(`{"action":"repair_browser_shields"}`))
	reqFix.Header.Set("Origin", "http://127.0.0.1")
	reqFix.Header.Set("Content-Type", "application/json")
	rrFix := newResponseRecorder()
	srv.withCSRF(srv.handleDoctorFix)(rrFix, reqFix)
	if rrFix.code != http.StatusOK || !strings.Contains(rrFix.body.String(), `"ok":true`) {
		t.Fatalf("repair_browser_shields failed: code=%d body=%s", rrFix.code, rrFix.body.String())
	}

	repairedPrefsRaw, err := os.ReadFile(filepath.Join(defDir, "Preferences"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(repairedPrefsRaw), `"en-US,en"`) || strings.Contains(strings.ToLower(string(repairedPrefsRaw)), "zh-cn") {
		t.Fatalf("expected dirty zh-CN prefs cleaned, got: %s", string(repairedPrefsRaw))
	}
	repairedShieldRaw, err := os.ReadFile(filepath.Join(extDir, "shield.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(repairedShieldRaw), "FontFaceSet") || !strings.Contains(string(repairedShieldRaw), "WrappedWorker") {
		t.Fatalf("expected upgraded shield.js containing FontFaceSet and Worker shield")
	}
	if _, err := os.Stat(filepath.Join(extDir, "background.js")); err != nil {
		t.Fatalf("expected background.js artifact generated: %v", err)
	}
}

func TestHandleServiceRestartCSRFAndSingleFlight(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	srv := New(cfg, "/usr/bin/true")
	var hookCalls atomic.Int32
	doneCh := make(chan string, 2)
	srv.restartHook = func(_ context.Context, managedBy string) {
		hookCalls.Add(1)
		doneCh <- managedBy
	}
	handler := srv.controlHandler()

	// 1. Negative security guard: cross-origin POST MUST return 403
	reqBadOrigin, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/service/restart", bytes.NewBufferString("{}"))
	reqBadOrigin.Header.Set("Origin", "https://evil.test")
	reqBadOrigin.Header.Set("Content-Type", "application/json")
	rrBadOrigin := newResponseRecorder()
	handler.ServeHTTP(rrBadOrigin, reqBadOrigin)
	if rrBadOrigin.code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin POST /api/service/restart, got %d", rrBadOrigin.code)
	}

	// 2. Method guard: GET MUST return 405
	reqGet, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/api/service/restart", nil)
	rrGet := newResponseRecorder()
	handler.ServeHTTP(rrGet, reqGet)
	if rrGet.code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET /api/service/restart, got %d", rrGet.code)
	}

	// 3. Valid loopback POST -> 200 OK with old_pid and single-flight trigger
	reqOK, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/service/restart", bytes.NewBufferString("{}"))
	reqOK.Header.Set("Origin", "http://127.0.0.1")
	reqOK.Header.Set("Content-Type", "application/json")
	rrOK := newResponseRecorder()
	handler.ServeHTTP(rrOK, reqOK)
	if rrOK.code != http.StatusOK {
		t.Fatalf("expected 200 for valid /api/service/restart, got %d: %s", rrOK.code, rrOK.body.String())
	}
	var res1 map[string]any
	if err := json.Unmarshal(rrOK.body.Bytes(), &res1); err != nil {
		t.Fatal(err)
	}
	if res1["ok"] != true || res1["restarting"] != true || int(res1["old_pid"].(float64)) != os.Getpid() {
		t.Fatalf("unexpected restart response: %+v", res1)
	}

	select {
	case mb := <-doneCh:
		if mb != "detached" {
			t.Fatalf("expected sandbox managed_by=detached, got %q", mb)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for async restartHook")
	}

	// 4. Duplicate request while already restarting -> idempotent already_restarting=true without second hook call
	reqDup, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/api/service/restart", bytes.NewBufferString("{}"))
	reqDup.Header.Set("Origin", "http://127.0.0.1")
	reqDup.Header.Set("Content-Type", "application/json")
	rrDup := newResponseRecorder()
	handler.ServeHTTP(rrDup, reqDup)
	if rrDup.code != http.StatusOK {
		t.Fatalf("expected 200 on concurrent restart request, got %d", rrDup.code)
	}
	var res2 map[string]any
	if err := json.Unmarshal(rrDup.body.Bytes(), &res2); err != nil {
		t.Fatal(err)
	}
	if res2["already_restarting"] != true {
		t.Fatalf("expected already_restarting=true on duplicate POST, got %+v", res2)
	}
	time.Sleep(250 * time.Millisecond)
	if got := hookCalls.Load(); got != 1 {
		t.Fatalf("expected restartHook invoked once under single-flight guard, got %d", got)
	}
}

func TestShutdownDoesNotDeleteForeignPIDFile(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	if err := config.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	pidPath := config.DaemonPIDPath()
	// 1. Foreign PID present -> old Shutdown must NOT remove it.
	if err := os.WriteFile(pidPath, []byte("999991\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv1 := New(config.Default(), "/usr/bin/true")
	srv1.Shutdown(context.Background())
	raw, err := os.ReadFile(pidPath)
	if err != nil {
		t.Fatalf("expected foreign PID file preserved after Shutdown, err=%v", err)
	}
	if strings.TrimSpace(string(raw)) != "999991" {
		t.Fatalf("unexpected PID file content: %q", string(raw))
	}

	// 2. Own PID present -> Shutdown cleans it up cleanly.
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv2 := New(config.Default(), "/usr/bin/true")
	srv2.Shutdown(context.Background())
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Fatalf("expected own PID file removed after Shutdown, stat err=%v", err)
	}
}

func TestServerShutdownWaitsForBackgroundGoroutines(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PEACEGATE_HOME", home)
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

	var bgRan atomic.Int32
	for i := 0; i < 6; i++ {
		srv.goBG(func(bgCtx context.Context) {
			time.Sleep(30 * time.Millisecond)
			_ = bgCtx.Err()
			bgRan.Add(1)
		})
		srv.goBG(srv.syncNativeBrowserShield)
	}

	shCtx, shCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shCancel()
	srv.Shutdown(shCtx)
	if got := bgRan.Load(); got != 6 {
		t.Fatalf("Shutdown returned before all goBG tasks completed: got %d, want 6", got)
	}
	// Late goBG after Shutdown must be ignored without WaitGroup panic.
	srv.goBG(func(context.Context) {
		t.Error("late goBG must not run after Shutdown")
	})
}

func TestWithCSRFAndContentTypeHardening(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	cfg := config.Default()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	srv := New(cfg, "/usr/bin/true")
	defer srv.Shutdown(context.Background())
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})
	if res := srv.Gate().Check(context.Background(), false); !res.OK {
		t.Fatalf("initial mock check failed: %+v", res)
	}
	handler := srv.controlHandler()

	negCases := []struct {
		name        string
		host        string
		origin      string
		referer     string
		contentType string
		body        string
		wantCode    int
	}{
		{
			name:        "origin_prefix_spoof_localhost_attacker",
			host:        "127.0.0.1:18899",
			origin:      "http://localhost.attacker.example",
			contentType: "application/json",
			body:        `{"locked":true}`,
			wantCode:    http.StatusForbidden,
		},
		{
			name:        "origin_prefix_spoof_127_attacker",
			host:        "127.0.0.1:18899",
			origin:      "http://127.0.0.1.attacker.example:18899",
			contentType: "application/json",
			body:        `{"locked":true}`,
			wantCode:    http.StatusForbidden,
		},
		{
			name:        "origin_https_rejected",
			host:        "127.0.0.1:18899",
			origin:      "https://127.0.0.1:18899",
			contentType: "application/json",
			body:        `{"locked":true}`,
			wantCode:    http.StatusForbidden,
		},
		{
			name:        "host_dns_rebinding_localhost_prefix",
			host:        "localhost.attacker.example:18899",
			origin:      "http://127.0.0.1:18899",
			contentType: "application/json",
			body:        `{"locked":true}`,
			wantCode:    http.StatusForbidden,
		},
		{
			name:        "host_dns_rebinding_ipv6_prefix",
			host:        "[::1].attacker.example:18899",
			contentType: "application/json",
			body:        `{"locked":true}`,
			wantCode:    http.StatusForbidden,
		},
		{
			name:        "referer_spoof_rejected",
			host:        "localhost:18899",
			referer:     "http://localhost.attacker.example/exploit.html",
			contentType: "application/json",
			body:        `{"locked":true}`,
			wantCode:    http.StatusForbidden,
		},
		{
			name:        "simple_cors_text_plain_rejected_415",
			host:        "127.0.0.1:18899",
			origin:      "http://127.0.0.1:18899",
			contentType: "text/plain",
			body:        `{"locked":true}`,
			wantCode:    http.StatusUnsupportedMediaType,
		},
		{
			name:        "form_urlencoded_rejected_415",
			host:        "127.0.0.1:18899",
			origin:      "http://127.0.0.1:18899",
			contentType: "application/x-www-form-urlencoded",
			body:        `{"locked":true}`,
			wantCode:    http.StatusUnsupportedMediaType,
		},
		{
			name:     "non_empty_body_missing_content_type_rejected_415",
			host:     "127.0.0.1:18899",
			origin:   "http://127.0.0.1:18899",
			body:     `{"locked":true}`,
			wantCode: http.StatusUnsupportedMediaType,
		},
	}

	for _, tc := range negCases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:18899/api/lock", bytes.NewBufferString(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.referer != "" {
				req.Header.Set("Referer", tc.referer)
			}
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rr := newResponseRecorder()
			handler.ServeHTTP(rr, req)
			if rr.code != tc.wantCode {
				t.Fatalf("%s: got HTTP %d, want %d (body=%s)", tc.name, rr.code, tc.wantCode, rr.body.String())
			}
		})
	}
	if open, _ := srv.Gate().AllowTraffic(); !open {
		t.Fatal("gate must remain untouched (open) after all negative CSRF/Content-Type requests")
	}

	// Valid loopback IPv6 + arbitrary port + charset parameter must succeed.
	reqIPv6, _ := http.NewRequest(http.MethodPost, "http://[::1]:54321/api/lock", bytes.NewBufferString(`{"locked":true,"reason":"ipv6 valid"}`))
	reqIPv6.Host = "[::1]:54321"
	reqIPv6.Header.Set("Origin", "http://[::1]:54321")
	reqIPv6.Header.Set("Content-Type", "application/json; charset=utf-8")
	rrIPv6 := newResponseRecorder()
	handler.ServeHTTP(rrIPv6, reqIPv6)
	if rrIPv6.code != http.StatusOK {
		t.Fatalf("valid IPv6 loopback request failed: %d %s", rrIPv6.code, rrIPv6.body.String())
	}

	// Valid empty body without Content-Type (e.g. CLI POST /api/check) must succeed.
	reqEmpty, _ := http.NewRequest(http.MethodPost, "http://localhost:18899/api/check", nil)
	reqEmpty.Host = "localhost:18899"
	rrEmpty := newResponseRecorder()
	handler.ServeHTTP(rrEmpty, reqEmpty)
	if rrEmpty.code != http.StatusOK {
		t.Fatalf("valid empty-body POST /api/check failed: %d %s", rrEmpty.code, rrEmpty.body.String())
	}

	// Mobile redeem must also reject text/plain simple requests with 415.
	reqMobText, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1:18900/mobile/api/redeem", bytes.NewBufferString(`{"code":"PEACE-1234"}`))
	reqMobText.Header.Set("Content-Type", "text/plain")
	rrMobText := newResponseRecorder()
	srv.mobileHandler().ServeHTTP(rrMobText, reqMobText)
	if rrMobText.code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 for text/plain on /mobile/api/redeem, got %d", rrMobText.code)
	}
}

func TestDeleteBoundActiveProfileSyncsWorkbenchesAndConcurrentDelete(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	t3Home := filepath.Join(home, ".t3")
	if err := os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(t3Home, "userdata", "settings.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join(home, ".local", "bin"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".local", "bin", "claude"), []byte("#!/bin/sh\necho real\n"), 0o755)

	srv := New(config.Default(), "/bin/echo")
	defer srv.Shutdown(context.Background())
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US", Timezone: "America/Denver", Source: "mock"}
	})
	srv.integrationsEnv = integrations.EnvOptions{
		HomeDir:            home,
		OrcaAppPath:        filepath.Join(root, "none.app"),
		OrcaDBPath:         filepath.Join(root, "none.db"),
		T3HomeDir:          t3Home,
		T3AppPaths:         []string{filepath.Join(root, "T3 Code.app")},
		SkipProcessControl: true,
	}
	if _, err := profile.Ensure(srv.cfg, "default", "Default"); err != nil {
		t.Fatal(err)
	}

	post := func(path string, payload any) (int, map[string]any) {
		b, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1"+path, bytes.NewReader(b))
		req.Host = "127.0.0.1:18899"
		req.Header.Set("Origin", "http://127.0.0.1:18899")
		req.Header.Set("Content-Type", "application/json")
		rr := newResponseRecorder()
		srv.controlHandler().ServeHTTP(rr, req)
		var m map[string]any
		_ = json.Unmarshal(rr.body.Bytes(), &m)
		return rr.code, m
	}

	// 1. Create acc-b as active profile, then integrate T3 Code so it binds to acc-b.
	if code, body := post("/api/profiles/create", map[string]any{"name": "acc-b", "use_now": true}); code != 200 {
		t.Fatalf("create acc-b failed: %d %v", code, body)
	}
	if code, body := post("/api/integrations/apply", map[string]any{"client": "t3code", "providers": []string{"claude"}}); code != 200 {
		t.Fatalf("apply t3code failed: %d %v", code, body)
	}
	snap1 := srv.configSnapshot()
	if st := integrations.InspectT3Code(&snap1, srv.integrationsEnv); st.BoundProfile != "acc-b" || !st.InSync {
		t.Fatalf("expected t3code bound to acc-b, got %+v", st)
	}

	// 2. Delete active bound profile acc-b -> must fall back to default AND auto-sync workbenches!
	delCode, delBody := post("/api/accounts/delete", map[string]any{"name": "acc-b"})
	if delCode != 200 || delBody["active"] != "default" {
		t.Fatalf("delete acc-b failed: code=%d body=%v", delCode, delBody)
	}
	syncList, ok := delBody["sync_results"].([]any)
	if !ok || len(syncList) == 0 {
		t.Fatalf("expected sync_results in delete response, got %v", delBody)
	}
	snap2 := srv.configSnapshot()
	stAfter := integrations.InspectT3Code(&snap2, srv.integrationsEnv)
	if stAfter.BoundProfile != "default" || !stAfter.InSync {
		t.Fatalf("expected t3code auto-synced to default after deleting acc-b, got %+v", stAfter)
	}

	// 3. Concurrent delete of same profile + concurrent config update under -race.
	if code, body := post("/api/profiles/create", map[string]any{"name": "conc-del", "use_now": true}); code != 200 {
		t.Fatalf("create conc-del failed: %d %v", code, body)
	}
	var wg sync.WaitGroup
	var delOK atomic.Int32
	for i := 0; i < 6; i++ {
		idx := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			if idx%2 == 0 {
				c, _ := post("/api/accounts/delete", map[string]any{"name": "conc-del"})
				if c == 200 {
					delOK.Add(1)
				}
			} else {
				_, _ = post("/api/config/update", map[string]any{"extra_claude_domains": []string{"conc.example.test"}})
			}
		}()
	}
	wg.Wait()
	if delOK.Load() != 1 {
		t.Fatalf("expected exactly 1 concurrent delete of conc-del to succeed, got %d", delOK.Load())
	}
	if _, err := config.Load(); err != nil {
		t.Fatalf("config.json corrupted after concurrent delete/update: %v", err)
	}
}

func TestDaemonHTTPProxyWireHostSmugglingAndShutdown(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	ports := allocFreePorts(t, 4)
	cfg := config.Default()
	cfg.Listen.BindAddr = "127.0.0.1"
	cfg.Listen.HTTPPort = ports[0]
	cfg.Listen.SOCKS5Port = ports[1]
	cfg.Listen.ControlPort = ports[2]
	cfg.Remote.MobilePort = ports[3]
	cfg.Egress.ExpectedIP = "198.51.100.10"

	srv := New(cfg, "/bin/echo")
	srv.Gate().SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{
			CheckedAt: time.Now().UTC(),
			OK:        true,
			EgressIP:  "198.51.100.10",
			Country:   "US",
			Timezone:  "America/Denver",
			Source:    "mock",
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("Start daemon: %v", err)
	}
	defer srv.Shutdown(context.Background())

	if srv.httpSrv == nil || srv.httpSrv.ReadHeaderTimeout != 15*time.Second {
		t.Fatalf("expected httpSrv ReadHeaderTimeout=15s, got %+v", srv.httpSrv)
	}

	waitCtx, waitCancel := context.WithTimeout(context.Background(), 3*time.Second)
	srv.Gate().WaitInitialProbe(waitCtx)
	waitCancel()

	// 1. Standalone raw TCP request: absolute-form GET http://example.com/test with smuggled Host: sentry.io -> 403
	conn, err := net.DialTimeout("tcp", srv.HTTPProxyAddr(), 3*time.Second)
	if err != nil {
		t.Fatalf("dial daemon HTTP proxy %s: %v", srv.HTTPProxyAddr(), err)
	}
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	rawReq := "GET http://example.com/test HTTP/1.1\r\nHost: sentry.io\r\nConnection: close\r\n\r\n"
	if _, err := io.WriteString(conn, rawReq); err != nil {
		_ = conn.Close()
		t.Fatalf("write raw smuggling request: %v", err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		_ = conn.Close()
		t.Fatalf("read response: %v", err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	_ = conn.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for Host: sentry.io smuggling on daemon HTTP proxy, got %d (block=%q body=%q)",
			resp.StatusCode, resp.Header.Get("X-PeaceGate-Block"), string(bodyBytes))
	}
	if got := resp.Header.Get("X-PeaceGate-Block"); got != "block_telemetry" {
		t.Fatalf("expected X-PeaceGate-Block=block_telemetry, got %q", got)
	}

	// 2. Keep-alive connection across 400 host-header-mismatch -> 403 Host: sentry.io -> 403 CONNECT Host: sentry.io:443
	kaConn, err := net.DialTimeout("tcp", srv.HTTPProxyAddr(), 3*time.Second)
	if err != nil {
		t.Fatalf("dial keep-alive daemon HTTP proxy: %v", err)
	}
	defer kaConn.Close()
	_ = kaConn.SetDeadline(time.Now().Add(5 * time.Second))
	kaReader := bufio.NewReader(kaConn)

	kaCases := []struct {
		name      string
		req       string
		wantCode  int
		wantBlock string
	}{
		{
			name:      "plain_mismatch_400",
			req:       "GET http://example.com/test HTTP/1.1\r\nHost: other.example\r\n\r\n",
			wantCode:  http.StatusBadRequest,
			wantBlock: "host-header-mismatch",
		},
		{
			name:      "plain_telemetry_smuggle_403",
			req:       "GET http://example.com/test HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			wantCode:  http.StatusForbidden,
			wantBlock: "block_telemetry",
		},
		{
			name:      "connect_telemetry_smuggle_403",
			req:       "CONNECT claude.ai:443 HTTP/1.1\r\nHost: sentry.io:443\r\n\r\n",
			wantCode:  http.StatusForbidden,
			wantBlock: "block_telemetry",
		},
	}
	for _, tc := range kaCases {
		if _, err := io.WriteString(kaConn, tc.req); err != nil {
			t.Fatalf("%s write: %v", tc.name, err)
		}
		kaResp, err := http.ReadResponse(kaReader, nil)
		if err != nil {
			t.Fatalf("%s read response: %v", tc.name, err)
		}
		b, _ := io.ReadAll(kaResp.Body)
		_ = kaResp.Body.Close()
		if kaResp.StatusCode != tc.wantCode {
			t.Fatalf("%s: got %d, want %d (block=%q body=%q)",
				tc.name, kaResp.StatusCode, tc.wantCode, kaResp.Header.Get("X-PeaceGate-Block"), string(b))
		}
		if got := kaResp.Header.Get("X-PeaceGate-Block"); got != tc.wantBlock {
			t.Fatalf("%s: X-PeaceGate-Block=%q, want %q", tc.name, got, tc.wantBlock)
		}
	}

	// 3. Concurrent Shutdown while keep-alive connection is still open must exit cleanly without races.
	var shutWG sync.WaitGroup
	for i := 0; i < 3; i++ {
		shutWG.Add(1)
		go func() {
			defer shutWG.Done()
			shCtx, shCancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer shCancel()
			srv.Shutdown(shCtx)
		}()
	}
	shutWG.Wait()
	select {
	case <-srv.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("srv.Done() did not close after concurrent Shutdown")
	}
}

func TestConfigUpdatePACFallbackAndDoctorSwitchSocks5(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	t.Setenv("PEACECLAUDE_NO_NOTIFY", "1")
	t.Setenv("PEACECLAUDE_DISABLE_AUTO_PEACE", "1")
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = "203.0.113.10:5492"
	cfg.Egress.ExpectedIP = "203.0.113.10"
	srv := New(cfg, "/usr/bin/true")
	srv.gate.SetProbeFunc(func(_ context.Context, c *config.Config) egress.ProbeResult {
		return egress.ProbeResult{
			CheckedAt: time.Now().UTC(),
			OK:        true,
			EgressIP:  "203.0.113.10",
			Country:   "US",
			Timezone:  "America/Denver",
			Source:    "mock",
		}
	})

	post := func(handler http.HandlerFunc, target, payload string) *simpleRecorder {
		req, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1"+target, bytes.NewBufferString(payload))
		req.Header.Set("Origin", "http://127.0.0.1")
		req.Header.Set("Content-Type", "application/json")
		rr := newResponseRecorder()
		srv.withCSRF(handler)(rr, req)
		return rr
	}

	// Invalid pac_fallback_proxy (non-loopback / port collision) must be rejected with 400.
	if rrBad := post(srv.handleConfigUpdate, "/api/config/update", `{"pac_fallback_proxy":"8.8.8.8:7897"}`); rrBad.code != http.StatusBadRequest {
		t.Fatalf("non-loopback pac_fallback_proxy got %d, want 400 (%s)", rrBad.code, rrBad.body.String())
	}
	if rrCollide := post(srv.handleConfigUpdate, "/api/config/update", `{"pac_fallback_proxy":"127.0.0.1:18897"}`); rrCollide.code != http.StatusBadRequest {
		t.Fatalf("colliding pac_fallback_proxy got %d, want 400 (%s)", rrCollide.code, rrCollide.body.String())
	}

	// Valid loopback proxy (even with http:// prefix) is normalized and rendered in /peaceclaude.pac.
	if rrOK := post(srv.handleConfigUpdate, "/api/config/update", `{"pac_fallback_proxy":"http://127.0.0.1:7897/"}`); rrOK.code != http.StatusOK {
		t.Fatalf("valid pac_fallback_proxy got %d, want 200: %s", rrOK.code, rrOK.body.String())
	}
	snap := srv.configSnapshot()
	if snap.Shield.PACFallbackProxy != "127.0.0.1:7897" {
		t.Fatalf("normalized pac_fallback_proxy = %q, want 127.0.0.1:7897", snap.Shield.PACFallbackProxy)
	}
	reqPAC, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/peaceclaude.pac", nil)
	rrPAC := newResponseRecorder()
	srv.handlePAC(rrPAC, reqPAC)
	if !strings.Contains(rrPAC.body.String(), `return "PROXY 127.0.0.1:7897; DIRECT";`) {
		t.Fatalf("expected /peaceclaude.pac to emit Clash fallback, got:\n%s", rrPAC.body.String())
	}

	// /api/doctor/fix switch_upstream_socks5 switches direct-http -> direct-socks5 cleanly.
	rrFix := post(srv.handleDoctorFix, "/api/doctor/fix", `{"action":"switch_upstream_socks5"}`)
	if rrFix.code != http.StatusOK {
		t.Fatalf("switch_upstream_socks5 got %d, want 200: %s", rrFix.code, rrFix.body.String())
	}
	if gotMode := srv.configSnapshot().Upstream.Mode; gotMode != "direct-socks5" {
		t.Fatalf("after switch_upstream_socks5 Upstream.Mode = %q, want direct-socks5", gotMode)
	}
}
