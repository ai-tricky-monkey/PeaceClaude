package proxy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"peaceclaude/internal/audit"
	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/policy"
	"peaceclaude/internal/upstream"
)

func startFakeUpstreamHTTPProxy(t *testing.T, backendAddr string) (string, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				br := bufio.NewReader(conn)
				req, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				if req.Method == http.MethodConnect {
					dst, err := net.Dial("tcp", backendAddr)
					if err != nil {
						_, _ = io.WriteString(conn, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
						return
					}
					defer dst.Close()
					_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
					go func() {
						_, _ = io.Copy(dst, br)
						_ = dst.Close()
					}()
					_, _ = io.Copy(conn, dst)
				}
			}(c)
		}
	}()
	return ln.Addr().String(), func() { _ = ln.Close() }
}

func TestGatewayFailClosedTelemetryAndSOCKS5(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())

	// Target backend simulating an Anthropic HTTP endpoint over tunnel.
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("proxied-ok"))
	}))
	defer backend.Close()
	backendAddr := strings.TrimPrefix(backend.URL, "http://")

	upAddr, stopUp := startFakeUpstreamHTTPProxy(t, backendAddr)
	defer stopUp()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = upAddr
	cfg.Egress.ExpectedIP = "198.51.100.10"
	cfg.Egress.FailClosed = true
	cfg.Shield.TelemetryShield = true
	cfg.Capture.Enabled = true

	gate := egress.NewGate(cfg)
	eng := policy.NewEngine(cfg)
	store := audit.NewStore(true, 100)
	gw := NewGateway(cfg, eng, gate, store)

	httpSrv := httptest.NewServer(gw)
	defer httpSrv.Close()
	proxyURL, _ := url.Parse(httpSrv.URL)

	// Start local SOCKS5 listener too.
	socksLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socksLn.Close()
	go func() { _ = gw.ServeSOCKS5(socksLn) }()

	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
		Timeout:   3 * time.Second,
	}

	// 1. Gate is LOCKED initially -> HTTP proxy to api.anthropic.com MUST return 503 Fail-Closed!
	resp, err := client.Get("http://api.anthropic.com/v1/messages")
	if err != nil {
		t.Fatalf("expected 503 response, got error: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 fail-closed when locked, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-PeaceClaude-Block") != "block_failclosed" {
		t.Fatalf("missing block header: %q", resp.Header.Get("X-PeaceClaude-Block"))
	}
	if resp.Header.Get("X-PeaceGate-Block") != "block_failclosed" {
		t.Fatalf("missing PeaceGate block header: %q", resp.Header.Get("X-PeaceGate-Block"))
	}

	// SOCKS5 MUST also reject when locked.
	sDialer := &upstream.Dialer{Mode: "direct-socks5", Address: socksLn.Addr().String(), Timeout: 2 * time.Second}
	if _, err := sDialer.DialContext(context.Background(), "tcp", "api.anthropic.com:443"); err == nil {
		t.Fatal("SOCKS5 must fail-closed when gate is locked")
	}

	// 2. Open gate via mock probe matching expected IP.
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)

	// 3. Telemetry MUST STILL be blocked even when gate is OPEN.
	resp, err = client.Get("http://o1158394.ingest.us.sentry.io/api/1/store/")
	if err != nil {
		t.Fatalf("telemetry request err: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for telemetry, got %d", resp.StatusCode)
	}

	// 4. Verified Anthropic request over HTTP proxy + SOCKS5 MUST succeed via upstream!
	req, _ := http.NewRequest("GET", "http://api.anthropic.com/v1/messages?api_key=sk-secret-abc", nil)
	req.Header.Set("Authorization", "Bearer sk-ant-secret-xyz")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("open anthropic request failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != "proxied-ok" {
		t.Fatalf("unexpected open response: code=%d body=%q", resp.StatusCode, string(body))
	}

	// Verify SOCKS5 succeeds when gate is open.
	sConn, err := sDialer.DialContext(context.Background(), "tcp", "api.anthropic.com:80")
	if err != nil {
		t.Fatalf("SOCKS5 open dial failed: %v", err)
	}
	_, _ = io.WriteString(sConn, "GET / HTTP/1.1\r\nHost: api.anthropic.com\r\nConnection: close\r\n\r\n")
	rawSocks, _ := io.ReadAll(sConn)
	_ = sConn.Close()
	if !strings.Contains(string(rawSocks), "proxied-ok") {
		t.Fatalf("unexpected SOCKS5 response: %q", string(rawSocks))
	}

	// 5. Verify captures recorded requests and NEVER leaked secrets.
	caps := store.ListCaptures(20)
	if len(caps) < 3 {
		t.Fatalf("expected >=3 captures, got %d", len(caps))
	}
	for _, c := range caps {
		if strings.Contains(c.Path, "sk-secret-abc") {
			t.Fatalf("capture path leaked query secret: %s", c.Path)
		}
		if v, ok := c.RequestHeaders["Authorization"]; ok && v != audit.RedactedToken {
			t.Fatalf("capture leaked Authorization header: %s", v)
		}
	}

	// 6. Verify PAC output contains expected domains and Anthropic CIDRs.
	pac := RenderPAC(cfg, "claude")
	for _, need := range []string{"anthropic.com", "claude.ai", "160.79.104.0", "18897"} {
		if !strings.Contains(pac, need) {
			t.Fatalf("PAC missing %q", need)
		}
	}
}

func TestRenderPACCoversGoogleOAuthAndKeepsWWWGoogleDirect(t *testing.T) {
	// Default strict Claude-only mode: ONLY Claude/Anthropic domains + CIDRs go to PROXY;
	// Google login, www.google.com, Cloudflare Turnstile, Apple etc. MUST return DIRECT.
	cfgDefault := config.Default()
	pacDefault := RenderPAC(cfgDefault, "claude")
	for _, want := range []string{
		"anthropic.com",
		"claude.ai",
		"claude.com",
		"claudeusercontent.com",
		"160.79.104.0",
		"return \"DIRECT\";",
	} {
		if !strings.Contains(pacDefault, want) {
			t.Fatalf("default PAC missing %q", want)
		}
	}
	for _, mustStayDirect := range []string{
		"accounts.google.com",
		"oauth2.googleapis.com",
		"www.googleapis.com",
		"challenges.cloudflare.com",
		"appleid.apple.com",
		`"www.google.com"`,
		`".google.com"`,
		`".sentry.io"`,
	} {
		if strings.Contains(pacDefault, mustStayDirect) {
			t.Fatalf("default strict Claude-only PAC must NOT match %s:\n%s", mustStayDirect, pacDefault)
		}
	}

	// Opt-in ProxyAuthDomains=true: Google OAuth & verification assets routed, while www.google.com/sentry.io stay DIRECT.
	cfgAuth := config.Default()
	cfgAuth.Shield.ProxyAuthDomains = true
	pacAuth := RenderPAC(cfgAuth, "claude")
	for _, want := range []string{
		"accounts.google.com",
		"oauth2.googleapis.com",
		"apis.google.com",
		"fonts.gstatic.com",
		"lh3.googleusercontent.com",
		"hcaptcha.com",
		"challenges.cloudflare.com",
		"stripe.network",
		"return \"DIRECT\";",
	} {
		if !strings.Contains(pacAuth, want) {
			t.Fatalf("ProxyAuthDomains PAC missing %q", want)
		}
	}
	for _, mustNotWildcard := range []string{
		`"www.google.com"`,
		`".google.com"`,
		`".googleapis.com"`,
		`".gstatic.com"`,
		`".googleusercontent.com"`,
		`".sentry.io"`,
	} {
		if strings.Contains(pacAuth, mustNotWildcard) {
			t.Fatalf("PAC must NOT wildcard %s so non-Claude websites stay DIRECT:\n%s", mustNotWildcard, pacAuth)
		}
	}
}

func TestRenderPACLoginAndDesktopIncludeChallengeBillingWhileDefaultKeepsDirect(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.ProxyAuthDomains = false
	cfg.Shield.TelemetryShield = true

	// 1. Host system default PAC ("claude") keeps general browsers direct for third-party challenge/auth domains.
	pacClaude := RenderPAC(cfg, "claude")
	for _, keepDirect := range []string{"challenges.cloudflare.com", "hcaptcha.com", "stripe.com", "accounts.google.com"} {
		if strings.Contains(pacClaude, keepDirect) {
			t.Fatalf("default host PAC must keep %s DIRECT:\n%s", keepDirect, pacClaude)
		}
	}

	// 2. Both "desktop" and "login" modes must include embedded challenge/billing domains while leaving Google OAuth DIRECT.
	for _, mode := range []string{"desktop", "login"} {
		pac := RenderPAC(cfg, mode)
		if !strings.Contains(pac, "mode="+mode) {
			t.Fatalf("expected mode=%s header comment in PAC:\n%s", mode, pac)
		}
		for _, want := range []string{
			"claude.ai",
			"anthropic.com",
			"challenges.cloudflare.com",
			"turnstile.cloudflare.com",
			"hcaptcha.com",
			"stripe.com",
			"js.stripe.com",
			"stripe.network",
			"stytch.com",
			"sentry.io",
		} {
			if !strings.Contains(pac, want) {
				t.Fatalf("mode=%s PAC missing %q:\n%s", mode, want, pac)
			}
		}
		if strings.Contains(pac, "accounts.google.com") {
			t.Fatalf("mode=%s PAC must keep Google OAuth DIRECT when ProxyAuthDomains=false:\n%s", mode, pac)
		}
	}
}

func TestGatewayConnectRetriesTransientUpstreamFailureAndBackupFailover(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("retry-ok"))
	}))
	defer backend.Close()
	backendAddr := strings.TrimPrefix(backend.URL, "http://")

	// Flaky primary upstream: drops the very first connection immediately with EOF, succeeds on retry.
	var attempts atomic.Int32
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			n := attempts.Add(1)
			go func(conn net.Conn, attempt int32) {
				defer conn.Close()
				if attempt == 1 {
					return
				}
				br := bufio.NewReader(conn)
				req, err := http.ReadRequest(br)
				if err != nil || req.Method != http.MethodConnect {
					return
				}
				dst, err := net.Dial("tcp", backendAddr)
				if err != nil {
					return
				}
				defer dst.Close()
				_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
				go func() { _, _ = io.Copy(dst, br) }()
				_, _ = io.Copy(conn, dst)
			}(c, n)
		}
	}()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = ln.Addr().String()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	gate := egress.NewGate(cfg)
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)

	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(false, 10))
	httpSrv := httptest.NewServer(gw)
	defer httpSrv.Close()
	proxyURL, _ := url.Parse(httpSrv.URL)

	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
		Timeout:   5 * time.Second,
	}
	resp, err := client.Get("http://claude.ai/")
	if err != nil {
		t.Fatalf("expected transparent retry on EOF, got err: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != "retry-ok" {
		t.Fatalf("unexpected retry response: code=%d body=%q", resp.StatusCode, string(body))
	}
	if attempts.Load() < 2 {
		t.Fatalf("expected >=2 upstream attempts, got %d", attempts.Load())
	}

	// Backup failover test: point primary at closed port, backup at healthy fake upstream.
	deadLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	deadAddr := deadLn.Addr().String()
	_ = deadLn.Close()

	backupAddr, stopBackup := startFakeUpstreamHTTPProxy(t, backendAddr)
	defer stopBackup()

	cfgBackup := config.Default()
	cfgBackup.Upstream.Mode = "direct-http"
	cfgBackup.Upstream.Address = deadAddr
	cfgBackup.Upstream.BackupMode = "direct-http"
	cfgBackup.Upstream.BackupAddress = backupAddr
	cfgBackup.Egress.ExpectedIP = "198.51.100.10"
	gw.UpdateConfig(cfgBackup)

	resp2, err := client.Get("http://claude.ai/")
	if err != nil {
		t.Fatalf("expected failover to backup upstream, got err: %v", err)
	}
	body2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK || string(body2) != "retry-ok" {
		t.Fatalf("unexpected backup response: code=%d body=%q", resp2.StatusCode, string(body2))
	}
}

func TestGatewayConcurrentConnectAndHotReloadRace(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("concurrent-ok"))
	}))
	defer backend.Close()
	backendAddr := strings.TrimPrefix(backend.URL, "http://")

	upAddr, stopUp := startFakeUpstreamHTTPProxy(t, backendAddr)
	defer stopUp()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = upAddr
	cfg.Egress.ExpectedIP = "198.51.100.10"

	gate := egress.NewGate(cfg)
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)

	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(false, 100))
	httpSrv := httptest.NewServer(gw)
	defer httpSrv.Close()
	proxyURL, _ := url.Parse(httpSrv.URL)

	socksLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socksLn.Close()
	go func() { _ = gw.ServeSOCKS5(socksLn) }()

	stopReload := make(chan struct{})
	var reloadWG sync.WaitGroup
	reloadWG.Add(1)
	go func() {
		defer reloadWG.Done()
		for i := 0; ; i++ {
			select {
			case <-stopReload:
				return
			default:
				next := config.Default()
				next.Upstream.Mode = "direct-http"
				next.Upstream.Address = upAddr
				next.Egress.ExpectedIP = "198.51.100.10"
				next.Shield.AllowCorporateDirect = (i%2 == 0)
				gw.UpdateConfig(next)
				time.Sleep(5 * time.Millisecond)
			}
		}
	}()

	const workers = 16
	const iters = 4
	errCh := make(chan error, workers*iters)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			client := &http.Client{
				Transport: &http.Transport{
					Proxy:             http.ProxyURL(proxyURL),
					DisableKeepAlives: true,
				},
				Timeout: 5 * time.Second,
			}
			sDialer := &upstream.Dialer{Mode: "direct-socks5", Address: socksLn.Addr().String(), Timeout: 4 * time.Second}
			for j := 0; j < iters; j++ {
				if (id+j)%2 == 0 {
					resp, err := client.Get("http://api.anthropic.com/v1/messages")
					if err != nil {
						errCh <- err
						return
					}
					body, _ := io.ReadAll(resp.Body)
					_ = resp.Body.Close()
					if resp.StatusCode != http.StatusOK || string(body) != "concurrent-ok" {
						errCh <- context.DeadlineExceeded
						return
					}
				} else {
					c, err := sDialer.DialContext(context.Background(), "tcp", "api.anthropic.com:80")
					if err != nil {
						errCh <- err
						return
					}
					_, _ = io.WriteString(c, "GET / HTTP/1.1\r\nHost: api.anthropic.com\r\nConnection: close\r\n\r\n")
					raw, _ := io.ReadAll(c)
					_ = c.Close()
					if !strings.Contains(string(raw), "concurrent-ok") {
						errCh <- context.DeadlineExceeded
						return
					}
				}
			}
		}(w)
	}
	wg.Wait()
	close(stopReload)
	reloadWG.Wait()
	close(errCh)

	for e := range errCh {
		t.Fatalf("concurrent request failed under hot reload: %v", e)
	}
	if active := gate.ActiveStreams(); active != 0 {
		t.Fatalf("expected 0 active streams after completion, got %d", active)
	}
}

func TestTunnelBidirectionalHalfCloseCleansUpNoLeak(t *testing.T) {
	// Subcase 1: Client sends request then immediately CloseWrite (half-close);
	// upstream delays 250ms before sending response (simulating slow/SSE reply).
	// tunnelBidirectional MUST NOT prematurely terminate the upstream read stream.
	// Use real loopback TCP listeners because net.Pipe lacks CloseWrite().
	ln1, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln1.Close()
	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln2.Close()

	clientTCP, err := net.Dial("tcp", ln1.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer clientTCP.Close()
	gwClientSide, err := ln1.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer gwClientSide.Close()

	srvSideCh := make(chan net.Conn, 1)
	go func() {
		c, _ := ln2.Accept()
		srvSideCh <- c
	}()
	gwUpSide, err := net.Dial("tcp", ln2.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer gwUpSide.Close()
	upServer := <-srvSideCh
	defer upServer.Close()

	tunnelDone := make(chan struct{})
	go func() {
		tunnelBidirectional(gwClientSide, gwClientSide, gwUpSide)
		close(tunnelDone)
	}()

	_, _ = io.WriteString(clientTCP, "PING")
	_ = clientTCP.(*net.TCPConn).CloseWrite()

	buf := make([]byte, 4)
	if _, err := io.ReadFull(upServer, buf); err != nil || string(buf) != "PING" {
		t.Fatalf("server failed reading request: %v %q", err, string(buf))
	}
	time.Sleep(250 * time.Millisecond)
	_, _ = io.WriteString(upServer, "PONG-OK")
	_ = upServer.Close()

	gotResp, err := io.ReadAll(clientTCP)
	if err != nil || string(gotResp) != "PONG-OK" {
		t.Fatalf("upstream response truncated after client CloseWrite: err=%v body=%q", err, string(gotResp))
	}
	select {
	case <-tunnelDone:
	case <-time.After(2 * time.Second):
		t.Fatal("tunnel did not finish promptly after both halves closed")
	}

	// Subcase 2: Upstream finishes writing and closes, while client lingers without closing its write side.
	// tunnelBidirectional MUST reap within the bounded ~3s idle window (< 4.5s).
	clientTCP2, err := net.Dial("tcp", ln1.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer clientTCP2.Close()
	gwClient2, err := ln1.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer gwClient2.Close()

	srvSideCh2 := make(chan net.Conn, 1)
	go func() {
		c, _ := ln2.Accept()
		srvSideCh2 <- c
	}()
	gwUp2, err := net.Dial("tcp", ln2.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer gwUp2.Close()
	upServer2 := <-srvSideCh2
	defer upServer2.Close()

	start := time.Now()
	tunnelDone2 := make(chan struct{})
	go func() {
		tunnelBidirectional(gwClient2, gwClient2, gwUp2)
		close(tunnelDone2)
	}()

	_, _ = io.WriteString(upServer2, "DONE")
	_ = upServer2.Close()

	got2, _ := io.ReadAll(clientTCP2)
	if string(got2) != "DONE" {
		t.Fatalf("expected DONE, got %q", string(got2))
	}
	select {
	case <-tunnelDone2:
		if elapsed := time.Since(start); elapsed > 4500*time.Millisecond {
			t.Fatalf("half-open linger reaper took too long: %v", elapsed)
		}
	case <-time.After(4500 * time.Millisecond):
		t.Fatal("tunnel leaked goroutine when client kept write side open after upstream close")
	}
}

func TestSecurityAndRoutingRegressions(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())

	// 1. PAC normalizes trailing dot FQDN and skips www.google.com
	cfg := config.Default()
	pac := RenderPAC(cfg, "claude")
	if !strings.Contains(pac, `replace(/\.+$/, "")`) {
		t.Fatalf("expected PAC JS to strip trailing dots from FQDN:\n%s", pac)
	}

	// 2. VMProxy non-loopback client cannot access loopback control targets
	cfgVM := config.Default()
	cfgVM.Listen.VMProxyEnabled = true
	cfgVM.Listen.VMProxySubnets = []string{"192.168.64.0/24"}
	gateVM := egress.NewGate(cfgVM)
	gwVM := NewGateway(cfgVM, policy.NewEngine(cfgVM), gateVM, audit.NewStore(false, 10))
	decVM := gwVM.evaluateForClient("192.168.64.5:51234", "127.0.0.1:18899")
	if decVM.Action != policy.ActionBlockPrivate {
		t.Fatalf("expected VMProxy non-loopback client to be blocked from host loopback, got %+v", decVM)
	}

	// 3. SOCKS5 ATYP=DOMAIN rejects CRLF/whitespace hostnames
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() { _ = gwVM.ServeSOCKS5(ln) }()

	c, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte{0x05, 0x01, 0x00})
	var m [2]byte
	_, _ = io.ReadFull(c, m[:])
	badHost := "claude.ai\r\nEvil: 1"
	req := []byte{0x05, 0x01, 0x00, 0x03, byte(len(badHost))}
	req = append(req, []byte(badHost)...)
	req = append(req, 0x01, 0xbb)
	_, _ = c.Write(req)
	var rep [10]byte
	_, err = io.ReadFull(c, rep[:])
	if err != nil || rep[1] != 0x02 {
		t.Fatalf("expected SOCKS5 0x02 reject for CRLF host, got err=%v rep=%v", err, rep)
	}

	// 4. Secondary Fail-Closed TOCTOU guard: gate locks while upstream CONNECT dial is in flight -> MUST 503
	gateTOCTOU := egress.NewGate(cfg)
	gateTOCTOU.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gateTOCTOU.Check(context.Background(), false)

	// Slow upstream accept that locks the gate right before responding 200.
	slowUpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer slowUpLn.Close()
	go func() {
		for {
			uc, err := slowUpLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				br := bufio.NewReader(conn)
				_, _ = http.ReadRequest(br)
				gateTOCTOU.SetManualLock(true, "locked during in-flight dial")
				time.Sleep(50 * time.Millisecond)
				_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
				time.Sleep(200 * time.Millisecond)
			}(uc)
		}
	}()

	cfgTOCTOU := config.Default()
	cfgTOCTOU.Upstream.Mode = "direct-http"
	cfgTOCTOU.Upstream.Address = slowUpLn.Addr().String()
	gwTOCTOU := NewGateway(cfgTOCTOU, policy.NewEngine(cfgTOCTOU), gateTOCTOU, audit.NewStore(false, 10))
	proxySrv := httptest.NewServer(gwTOCTOU)
	defer proxySrv.Close()

	rawConn, err := net.DialTimeout("tcp", strings.TrimPrefix(proxySrv.URL, "http://"), 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer rawConn.Close()
	_, _ = io.WriteString(rawConn, "CONNECT claude.ai:443 HTTP/1.1\r\nHost: claude.ai:443\r\n\r\n")
	resp, err := http.ReadResponse(bufio.NewReader(rawConn), &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatalf("read CONNECT response failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 after post-dial gate lock TOCTOU check, got HTTP %d", resp.StatusCode)
	}
}

func TestRenderPACDesktopModeRoutesClaudeTelemetryBlockedAndDirectIntranet(t *testing.T) {
	cfg := config.Default()
	cfg.Listen.BindAddr = "127.0.0.1"
	cfg.Listen.HTTPPort = 18897
	cfg.Listen.SOCKS5Port = 18898
	cfg.Shield.TelemetryShield = true
	cfg.Shield.ExtraClaudeDomains = []string{"custom-claude.example"}
	cfg.Shield.ExtraBlockedDomains = []string{"tracker.example"}

	desktopPAC := RenderPAC(cfg, "desktop")
	if !strings.Contains(desktopPAC, "PeaceClaude PAC (mode=desktop)") {
		t.Fatalf("expected mode=desktop header in PAC:\n%s", desktopPAC)
	}
	for _, wantDomain := range []string{
		"claude.ai",
		"api.anthropic.com",
		"anthropic.com",
		"custom-claude.example",
		"sentry.io",
		"statsigapi.net",
		"tracker.example",
	} {
		clean := wantDomain
		if strings.Contains(wantDomain, "api.anthropic.com") {
			clean = "anthropic.com"
		}
		if !strings.Contains(desktopPAC, `"`+clean+`"`) {
			t.Fatalf("desktop PAC missing domain %q:\n%s", clean, desktopPAC)
		}
	}

	// Standard host-browser mode ("claude") must keep third-party sentry.io DIRECT.
	claudePAC := RenderPAC(cfg, "claude")
	if !strings.Contains(claudePAC, "PeaceClaude PAC (mode=claude)") {
		t.Fatalf("expected mode=claude header in PAC:\n%s", claudePAC)
	}
	if strings.Contains(claudePAC, `"sentry.io"`) || strings.Contains(claudePAC, `"tracker.example"`) {
		t.Fatalf("claude PAC unexpectedly routed sentry.io or extra_blocked_domains through proxy:\n%s", claudePAC)
	}
	if !strings.Contains(claudePAC, `"custom-claude.example"`) {
		t.Fatalf("claude PAC missing extra_claude_domains entry:\n%s", claudePAC)
	}
	// Unknown intranet / private domains must not appear in either PAC so FindProxyForURL returns DIRECT.
	if strings.Contains(desktopPAC, "unknown-corp.internal") {
		t.Fatalf("desktop PAC should not hardcode arbitrary intranet domains:\n%s", desktopPAC)
	}
}

func TestRenderPACModeAllCorporateGuardAndOrder(t *testing.T) {
	// 1. nil cfg must not panic in mode=all
	pacNil := RenderPAC(nil, "all")
	if !strings.Contains(pacNil, "FindProxyForURL") || !strings.Contains(pacNil, `"claude.ai"`) {
		t.Fatalf("RenderPAC(nil, all) produced unexpected output:\n%s", pacNil)
	}

	// 2. Malicious/overbroad/conflicting corporate domains must be rejected, and protected AI domains + CIDRs
	// must precede corporate DIRECT rules.
	cfg := config.Default()
	cfg.Shield.EnabledProviderPacks = []string{"claude", "openai", "antigravity", "cursor"}
	cfg.Shield.AllowCorporateDirect = true
	cfg.Shield.CorporateDomains = []string{
		".com",
		".cn",
		".com.cn",
		".claude.ai",
		"api.anthropic.com",
		"googleapis.com",
		"160.79.104.10",
		`bad";return "DIRECT";//`,
		".corp.internal",
		"git.corp.org",
	}

	pac := RenderPAC(cfg, " all ")
	for _, forbidden := range []string{`".com"`, `".cn"`, `".com.cn"`, `return "DIRECT";` + "\n" + `  if (dnsDomainIs(host, ".claude.ai")`, `bad";return`} {
		if strings.Contains(pac, forbidden) {
			t.Fatalf("mode=all PAC leaked forbidden/injected rule %q:\n%s", forbidden, pac)
		}
	}
	if strings.Contains(pac, `"googleapis.com"`) {
		t.Fatalf("mode=all PAC must reject parent conflict googleapis.com:\n%s", pac)
	}

	claudeIdx := strings.Index(pac, `"claude.ai"`)
	cidrIdx := strings.Index(pac, `isInNet(host, "160.79.104.0"`)
	corpIdx := strings.Index(pac, `"corp.internal"`)
	if claudeIdx < 0 || cidrIdx < 0 || corpIdx < 0 || !(claudeIdx < corpIdx && cidrIdx < corpIdx) {
		t.Fatalf("protected domains and Anthropic CIDRs must precede corporate DIRECT rules (claude=%d cidr=%d corp=%d):\n%s", claudeIdx, cidrIdx, corpIdx, pac)
	}
	if !strings.Contains(pac, `if (host === "git.corp.org") return "DIRECT";`) {
		t.Fatalf("expected exact match rule for git.corp.org:\n%s", pac)
	}

	if nodeBin, err := exec.LookPath("node"); err == nil {
		harness := `
const vm = require('vm');
const pac = process.argv[1];
const ctx = {
  isPlainHostName: h => h.indexOf('.') === -1,
  dnsDomainIs: (h, d) => h.length >= d.length && h.slice(h.length - d.length) === d,
  isInNet: (h, net, mask) => {
    const toNum = ip => ip.split('.').reduce((a, b) => ((a << 8) + Number(b)) >>> 0, 0);
    return (toNum(h) & toNum(mask)) === (toNum(net) & toNum(mask));
  },
};
vm.createContext(ctx);
vm.runInContext(pac, ctx);
const checks = [
  ['https://claude.ai/', 'claude.ai'],
  ['https://oauth2.googleapis.com/', 'oauth2.googleapis.com'],
  ['https://160.79.104.10/', '160.79.104.10'],
  ['https://[2607:6bc0::1]/', '[2607:6bc0::1]'],
  ['https://example.com/', 'example.com'],
  ['https://example.cn/', 'example.cn'],
  ['https://sub.git.corp.org/', 'sub.git.corp.org'],
  ['https://git.corp.org/', 'git.corp.org'],
  ['https://intranet.corp.internal/', 'intranet.corp.internal'],
  ['http://localhost/', 'localhost'],
  ['http://printer.local/', 'printer.local'],
];
console.log(JSON.stringify(checks.map(([u, h]) => [h, ctx.FindProxyForURL(u, h)])));
`
		out, err := exec.Command(nodeBin, "-e", harness, pac).CombinedOutput()
		if err != nil {
			t.Fatalf("node PAC eval failed: %v (%s)", err, string(out))
		}
		var results [][]string
		if err := json.Unmarshal(out, &results); err != nil {
			t.Fatalf("parse node PAC results: %v (%s)", err, string(out))
		}
		got := map[string]string{}
		for _, pair := range results {
			got[pair[0]] = pair[1]
		}
		for _, proxyHost := range []string{"claude.ai", "oauth2.googleapis.com", "160.79.104.10", "[2607:6bc0::1]", "example.com", "example.cn", "sub.git.corp.org"} {
			if !strings.HasPrefix(got[proxyHost], "PROXY ") {
				t.Fatalf("expected %s to route via PROXY in mode=all, got %q", proxyHost, got[proxyHost])
			}
		}
		for _, directHost := range []string{"git.corp.org", "intranet.corp.internal", "localhost", "printer.local"} {
			if got[directHost] != "DIRECT" {
				t.Fatalf("expected %s to route DIRECT in mode=all, got %q", directHost, got[directHost])
			}
		}
	}
}

func TestRenderPACExtraDomainsSanitization(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.ExtraClaudeDomains = []string{
		"https://custom-claude.example.org/path",
		"*.claude.ai",
		`evil.example"; alert(1); //`,
		"bad host.example",
		"custom-claude.example.org",
	}
	cfg.Shield.ExtraBlockedDomains = []string{
		"tracker.example",
		"bad\nline.example",
	}
	pac := RenderPAC(cfg, "desktop")
	if strings.Contains(pac, "alert(1)") || strings.Contains(pac, "bad host") || strings.Contains(pac, "bad\nline") {
		t.Fatalf("PAC must reject injected ExtraClaudeDomains/ExtraBlockedDomains:\n%s", pac)
	}
	if cnt := strings.Count(pac, `host === "custom-claude.example.org"`); cnt != 1 {
		t.Fatalf("expected custom-claude.example.org rule once, got count=%d:\n%s", cnt, pac)
	}
	if !strings.Contains(pac, `"tracker.example"`) {
		t.Fatalf("expected valid ExtraBlockedDomains entry tracker.example:\n%s", pac)
	}
}

func TestRenderPACIPv4MappedIPv6AndLocalhostSubdomains(t *testing.T) {
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable for PAC vm verification")
	}

	cfg := config.Default()
	cfg.Shield.AllowCorporateDirect = true
	cfg.Shield.CorporateDomains = []string{".corp.internal"}
	// Ensure non-public IPs injected into ExtraClaudeDomains/ExtraBlockedDomains are rejected by ParseSafePACDomain.
	cfg.Shield.ExtraClaudeDomains = []string{"http://127.0.0.1:8080/admin", "https://[::1]:8080/", "169.254.169.254", "10.0.0.1"}
	cfg.Shield.ExtraBlockedDomains = []string{"127.0.0.1", "[::1]", "10.0.0.1"}

	evalNode := func(pac string, checks [][2]string) map[string]string {
		harness := `
const vm = require('vm');
const pac = process.argv[1];
const checks = JSON.parse(process.argv[2]);
const ctx = {
  isPlainHostName: h => h.indexOf('.') === -1,
  dnsDomainIs: (h, d) => h.length >= d.length && h.slice(h.length - d.length) === d,
  isInNet: (h, net, mask) => {
    const toNum = ip => ip.split('.').reduce((a, b) => ((a << 8) + Number(b)) >>> 0, 0);
    return (toNum(h) & toNum(mask)) === (toNum(net) & toNum(mask));
  },
};
vm.createContext(ctx);
vm.runInContext(pac, ctx);
console.log(JSON.stringify(checks.map(([u, h]) => [h, ctx.FindProxyForURL(u, h)])));
`
		checksJSON, _ := json.Marshal(checks)
		out, err := exec.Command(nodeBin, "-e", harness, pac, string(checksJSON)).CombinedOutput()
		if err != nil {
			t.Fatalf("node PAC eval failed: %v (%s)", err, string(out))
		}
		var pairs [][]string
		if err := json.Unmarshal(out, &pairs); err != nil {
			t.Fatalf("parse node PAC results: %v (%s)", err, string(out))
		}
		got := map[string]string{}
		for _, p := range pairs {
			got[p[0]] = p[1]
		}
		return got
	}

	checks := [][2]string{
		{"https://[::ffff:160.79.104.10]/", "::ffff:160.79.104.10"},
		{"https://[::ffff:160.79.104.10]/", "[::ffff:160.79.104.10]"},
		{"https://[::ffff:a04f:680a]/", "::ffff:a04f:680a"},
		{"https://[::ffff:a04f:680a]/", "[::ffff:a04f:680a]"},
		{"https://[0:0:0:0:0:ffff:160.79.104.10]/", "0:0:0:0:0:ffff:160.79.104.10"},
		{"https://[0000:0000:0000:0000:0000:ffff:a04f:680a]/", "0000:0000:0000:0000:0000:ffff:a04f:680a"},
		{"https://[::160.79.104.10]/", "::160.79.104.10"},
		{"http://127.0.0.1:8080/", "127.0.0.1"},
		{"http://[::1]:8080/", "::1"},
		{"http://[::ffff:127.0.0.1]:8080/", "::ffff:127.0.0.1"},
		{"http://[::ffff:7f00:1]:8080/", "::ffff:7f00:1"},
		{"http://169.254.169.254/latest/meta-data/", "169.254.169.254"},
		{"http://10.0.0.1/", "10.0.0.1"},
		{"http://app.localhost:3000/", "app.localhost"},
		{"http://sub.app.localhost/", "sub.app.localhost"},
	}

	for _, mode := range []string{"claude", "desktop"} {
		pac := RenderPAC(cfg, mode)
		got := evalNode(pac, checks)
		for _, proxyHost := range []string{
			"::ffff:160.79.104.10",
			"[::ffff:160.79.104.10]",
			"::ffff:a04f:680a",
			"[::ffff:a04f:680a]",
			"0:0:0:0:0:ffff:160.79.104.10",
			"0000:0000:0000:0000:0000:ffff:a04f:680a",
		} {
			if !strings.HasPrefix(got[proxyHost], "PROXY ") {
				t.Fatalf("mode=%s expected IPv4-mapped Anthropic IP %s -> PROXY, got %q", mode, proxyHost, got[proxyHost])
			}
		}
		for _, directHost := range []string{
			"::160.79.104.10",
			"127.0.0.1",
			"::1",
			"::ffff:127.0.0.1",
			"::ffff:7f00:1",
			"169.254.169.254",
			"10.0.0.1",
			"app.localhost",
		} {
			if got[directHost] != "DIRECT" {
				t.Fatalf("mode=%s expected non-Anthropic/non-public %s -> DIRECT, got %q", mode, directHost, got[directHost])
			}
		}
	}

	pacAll := RenderPAC(cfg, "all")
	gotAll := evalNode(pacAll, checks)
	for _, directHost := range []string{
		"127.0.0.1",
		"::1",
		"::ffff:127.0.0.1",
		"::ffff:7f00:1",
		"app.localhost",
		"sub.app.localhost",
	} {
		if gotAll[directHost] != "DIRECT" {
			t.Fatalf("mode=all expected local/loopback %s -> DIRECT, got %q", directHost, gotAll[directHost])
		}
	}
	for _, proxyHost := range []string{"::ffff:160.79.104.10", "::ffff:a04f:680a"} {
		if !strings.HasPrefix(gotAll[proxyHost], "PROXY ") {
			t.Fatalf("mode=all expected %s -> PROXY, got %q", proxyHost, gotAll[proxyHost])
		}
	}
}

func TestGatewayManualLockForces503WhenFailClosedFalse(t *testing.T) {
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())

	// Dead upstream port: if ManualLock fails to block and dials upstream, gateway returns 502 instead of 503.
	deadLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	deadAddr := deadLn.Addr().String()
	_ = deadLn.Close()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = deadAddr
	cfg.Egress.FailClosed = false

	gate := egress.NewGate(cfg)
	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(true, 50))
	httpSrv := httptest.NewServer(gw)
	defer httpSrv.Close()
	proxyURL, _ := url.Parse(httpSrv.URL)

	socksLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socksLn.Close()
	go func() { _ = gw.ServeSOCKS5(socksLn) }()

	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL), DisableKeepAlives: true},
		Timeout:   3 * time.Second,
	}

	// 1. Before manual lock (FailClosed=false, unprobed gate): attempts upstream dial and fails with 502.
	resp502, err := client.Get("http://api.anthropic.com/v1/test")
	if err != nil {
		t.Fatalf("expected 502 response when FailClosed=false without manual lock, got %v", err)
	}
	_ = resp502.Body.Close()
	if resp502.StatusCode != http.StatusBadGateway {
		t.Fatalf("expected 502 before manual lock when FailClosed=false, got %d", resp502.StatusCode)
	}

	// 2. Activate explicit administrator ManualLock -> plain HTTP, CONNECT, and SOCKS5 MUST block (503 / 0x02).
	gate.SetManualLock(true, "e2e emergency")

	resp503, err := client.Get("http://api.anthropic.com/v1/test")
	if err != nil {
		t.Fatalf("plain HTTP manual lock err: %v", err)
	}
	_ = resp503.Body.Close()
	if resp503.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on plain HTTP under ManualLock with FailClosed=false, got %d", resp503.StatusCode)
	}
	if resp503.Header.Get("X-PeaceGate-Block") != "block_failclosed" || resp503.Header.Get("X-PeaceClaude-Block") != "block_failclosed" {
		t.Fatalf("missing block_failclosed headers: peacegate=%q peaceclaude=%q",
			resp503.Header.Get("X-PeaceGate-Block"), resp503.Header.Get("X-PeaceClaude-Block"))
	}

	rawConn, err := net.DialTimeout("tcp", strings.TrimPrefix(httpSrv.URL, "http://"), 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer rawConn.Close()
	_, _ = io.WriteString(rawConn, "CONNECT api.anthropic.com:443 HTTP/1.1\r\nHost: api.anthropic.com:443\r\n\r\n")
	connResp, err := http.ReadResponse(bufio.NewReader(rawConn), &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatalf("read CONNECT response failed: %v", err)
	}
	_ = connResp.Body.Close()
	if connResp.StatusCode != http.StatusServiceUnavailable || connResp.Header.Get("X-PeaceClaude-Block") != "block_failclosed" {
		t.Fatalf("expected CONNECT 503 block_failclosed under ManualLock, got code=%d hdr=%q",
			connResp.StatusCode, connResp.Header.Get("X-PeaceClaude-Block"))
	}

	sDialer := &upstream.Dialer{Mode: "direct-socks5", Address: socksLn.Addr().String(), Timeout: 2 * time.Second}
	if _, err := sDialer.DialContext(context.Background(), "tcp", "api.anthropic.com:443"); err == nil {
		t.Fatal("SOCKS5 must reject under ManualLock even when FailClosed=false")
	}

	// 3. Unlock -> returns to FailClosed=false behavior (no longer forced 503 by ManualLock).
	gate.SetManualLock(false, "")
	respAfter, err := client.Get("http://api.anthropic.com/v1/test")
	if err != nil {
		t.Fatalf("plain HTTP after unlock err: %v", err)
	}
	_ = respAfter.Body.Close()
	if respAfter.StatusCode != http.StatusBadGateway {
		t.Fatalf("expected 502 after manual unlock when FailClosed=false, got %d", respAfter.StatusCode)
	}
}

func TestRenderPACDefaultIncludesFuckClaudeAppAndModeAllBoundary(t *testing.T) {
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable for PAC vm verification")
	}

	evalNode := func(pac string, checks [][2]string) map[string]string {
		harness := `
const vm = require('vm');
const pac = process.argv[1];
const checks = JSON.parse(process.argv[2]);
const ctx = {
  isPlainHostName: h => h.indexOf('.') === -1,
  dnsDomainIs: (h, d) => h.length >= d.length && h.slice(h.length - d.length) === d,
  isInNet: (h, net, mask) => {
    const toNum = ip => ip.split('.').reduce((a, b) => ((a << 8) + Number(b)) >>> 0, 0);
    return (toNum(h) & toNum(mask)) === (toNum(net) & toNum(mask));
  },
};
vm.createContext(ctx);
vm.runInContext(pac, ctx);
console.log(JSON.stringify(checks.map(([u, h]) => [h, ctx.FindProxyForURL(u, h)])));
`
		checksJSON, _ := json.Marshal(checks)
		out, err := exec.Command(nodeBin, "-e", harness, pac, string(checksJSON)).CombinedOutput()
		if err != nil {
			t.Fatalf("node PAC eval failed: %v (%s)", err, string(out))
		}
		var pairs [][]string
		if err := json.Unmarshal(out, &pairs); err != nil {
			t.Fatalf("parse node PAC results: %v (%s)", err, string(out))
		}
		got := map[string]string{}
		for _, p := range pairs {
			got[p[0]] = p[1]
		}
		return got
	}

	cfg := config.Default()
	pacDefault := RenderPAC(cfg, "claude")
	gotDefault := evalNode(pacDefault, [][2]string{
		{"https://fuck-claude.app/", "fuck-claude.app"},
		{"https://fuck-claude.app/", "fuck-claude.app..."},
		{"https://claude.ai/", "claude.ai..."},
		{"https://2689558538/", "2689558538"},
		{"https://0xa04f680a/", "0xa04f680a"},
		{"https://2690541578/", "2690541578"},
		{"http://2130706433:8080/", "2130706433"},
		{"http://0177.0.0.1:8080/", "0177.0.0.1"},
		{"https://example.com/", "example.com"},
	})
	for _, wantProxy := range []string{"fuck-claude.app", "fuck-claude.app...", "claude.ai...", "2689558538", "0xa04f680a"} {
		if !strings.HasPrefix(gotDefault[wantProxy], "PROXY ") {
			t.Fatalf("default PAC expected %s -> PROXY, got %q", wantProxy, gotDefault[wantProxy])
		}
	}
	for _, wantDirect := range []string{"2690541578", "2130706433", "0177.0.0.1", "example.com"} {
		if gotDefault[wantDirect] != "DIRECT" {
			t.Fatalf("default PAC expected %s -> DIRECT, got %q", wantDirect, gotDefault[wantDirect])
		}
	}

	pacAll := RenderPAC(cfg, "all")
	gotAll := evalNode(pacAll, [][2]string{
		{"https://fuck-claude.app/", "fuck-claude.app"},
		{"https://2689558538/", "2689558538"},
		{"https://2690541578/", "2690541578"},
		{"https://0xa04f680a/", "0xa04f680a"},
		{"https://[2607:6bc0:0:0::1]/", "[2607:6bc0:0:0::1]"},
		{"http://127.0.0.2:8080/", "127.0.0.2"},
		{"http://10.0.0.1/", "10.0.0.1"},
		{"http://172.16.0.1/", "172.16.0.1"},
		{"http://172.31.255.254/", "172.31.255.254"},
		{"http://192.168.1.1/", "192.168.1.1"},
		{"http://169.254.169.254/", "169.254.169.254"},
		{"http://[0:0:0:0:0:0:0:1]:8080/", "0:0:0:0:0:0:0:1"},
		{"http://[::1%lo0]:8080/", "[::1%lo0]"},
		{"http://[fe80::1]/", "fe80::1"},
		{"http://[fe80::1%en0]/", "[fe80::1%en0]"},
		{"http://[fc00::1]/", "fc00::1"},
		{"http://[fd12:3456::1]/", "fd12:3456::1"},
		{"http://[::ffff:10.0.0.1]/", "::ffff:10.0.0.1"},
		{"http://[::ffff:192.168.1.5]/", "::ffff:192.168.1.5"},
		{"http://[::ffff:172.16.0.1]/", "::ffff:172.16.0.1"},
		{"http://[::ffff:169.254.169.254]/", "::ffff:169.254.169.254"},
		{"http://2130706433:8080/", "2130706433"},
		{"http://0177.0.0.1:8080/", "0177.0.0.1"},
		{"http://127.1:8080/", "127.1"},
		{"https://example.com/", "example.com"},
	})
	for _, wantProxy := range []string{"fuck-claude.app", "2689558538", "2690541578", "0xa04f680a", "[2607:6bc0:0:0::1]", "example.com"} {
		if !strings.HasPrefix(gotAll[wantProxy], "PROXY ") {
			t.Fatalf("mode=all PAC expected %s -> PROXY, got %q", wantProxy, gotAll[wantProxy])
		}
	}
	for _, wantDirect := range []string{
		"127.0.0.2", "10.0.0.1", "172.16.0.1", "172.31.255.254", "192.168.1.1", "169.254.169.254",
		"0:0:0:0:0:0:0:1", "[::1%lo0]", "fe80::1", "[fe80::1%en0]", "fc00::1", "fd12:3456::1",
		"::ffff:10.0.0.1", "::ffff:192.168.1.5", "::ffff:172.16.0.1", "::ffff:169.254.169.254",
		"2130706433", "0177.0.0.1", "127.1",
	} {
		if gotAll[wantDirect] != "DIRECT" {
			t.Fatalf("mode=all PAC expected %s -> DIRECT, got %q", wantDirect, gotAll[wantDirect])
		}
	}
}

func TestGatewayMultiTrailingDotsAndHostHeaderSmuggling(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())

	var upstreamHits atomic.Int32
	var seenHost atomic.Value
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamHits.Add(1)
		seenHost.Store(r.Host)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer backend.Close()
	backendAddr := strings.TrimPrefix(backend.URL, "http://")

	upAddr, stopUp := startFakeUpstreamHTTPProxy(t, backendAddr)
	defer stopUp()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = upAddr
	cfg.Egress.ExpectedIP = "198.51.100.10"
	cfg.Shield.TelemetryShield = true
	cfg.Shield.AllowCorporateDirect = true
	cfg.Shield.CorporateDomains = []string{"corp.internal"}

	gate := egress.NewGate(cfg)
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)

	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(true, 50))
	httpSrv := httptest.NewServer(gw)
	defer httpSrv.Close()
	proxyAddr := strings.TrimPrefix(httpSrv.URL, "http://")

	socksLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socksLn.Close()
	go func() { _ = gw.ServeSOCKS5(socksLn) }()

	// 1. Multi-trailing-dot telemetry host MUST be blocked across CONNECT, plain HTTP, and SOCKS5.
	conn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(conn, "CONNECT sentry.io...:443 HTTP/1.1\r\nHost: sentry.io...:443\r\n\r\n")
	cResp, err := http.ReadResponse(bufio.NewReader(conn), &http.Request{Method: http.MethodConnect})
	_ = conn.Close()
	if err != nil {
		t.Fatalf("read CONNECT response: %v", err)
	}
	_ = cResp.Body.Close()
	if cResp.StatusCode != http.StatusForbidden || cResp.Header.Get("X-PeaceGate-Block") != "block_telemetry" {
		t.Fatalf("expected 403 block_telemetry for CONNECT sentry.io...:443, got code=%d blk=%q", cResp.StatusCode, cResp.Header.Get("X-PeaceGate-Block"))
	}

	conn2, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(conn2, "GET http://sentry.io.../api/1/store/ HTTP/1.1\r\nHost: sentry.io...\r\nConnection: close\r\n\r\n")
	pResp, err := http.ReadResponse(bufio.NewReader(conn2), &http.Request{Method: http.MethodGet})
	_ = conn2.Close()
	if err != nil {
		t.Fatalf("read plain HTTP telemetry response: %v", err)
	}
	_ = pResp.Body.Close()
	if pResp.StatusCode != http.StatusForbidden || pResp.Header.Get("X-PeaceGate-Block") != "block_telemetry" {
		t.Fatalf("expected 403 block_telemetry for plain HTTP sentry.io..., got code=%d blk=%q", pResp.StatusCode, pResp.Header.Get("X-PeaceGate-Block"))
	}

	sDialer := &upstream.Dialer{Mode: "direct-socks5", Address: socksLn.Addr().String(), Timeout: 2 * time.Second}
	if _, err := sDialer.DialContext(context.Background(), "tcp", "sentry.io...:443"); err == nil {
		t.Fatal("SOCKS5 must reject sentry.io...:443")
	}

	// 2. Host Header Smuggling (direct request with mismatched r.Host / Header["Host"]) MUST be blocked before dial.
	smugReq1 := httptest.NewRequest(http.MethodGet, "http://example.com/test", nil)
	smugReq1.RemoteAddr = "127.0.0.1:50001"
	smugReq1.Host = "sentry.io"
	smugRec1 := httptest.NewRecorder()
	gw.ServeHTTP(smugRec1, smugReq1)
	if smugRec1.Code != http.StatusForbidden || smugRec1.Header().Get("X-PeaceGate-Block") != "block_telemetry" {
		t.Fatalf("expected 403 block_telemetry for Host smuggling to sentry.io, got code=%d blk=%q", smugRec1.Code, smugRec1.Header().Get("X-PeaceGate-Block"))
	}

	smugReq1b := httptest.NewRequest(http.MethodGet, "http://example.com/test", nil)
	smugReq1b.RemoteAddr = "127.0.0.1:50002"
	smugReq1b.Host = "example.com"
	smugReq1b.Header.Set("Host", "sentry.io")
	smugRec1b := httptest.NewRecorder()
	gw.ServeHTTP(smugRec1b, smugReq1b)
	if smugRec1b.Code != http.StatusForbidden || smugRec1b.Header().Get("X-PeaceGate-Block") != "block_telemetry" {
		t.Fatalf("expected 403 block_telemetry for Header[Host] smuggling to sentry.io, got code=%d blk=%q", smugRec1b.Code, smugRec1b.Header().Get("X-PeaceGate-Block"))
	}

	// 3. Host Header Smuggling: GET http://corp.internal/test + Host: api.anthropic.com MUST be rejected (400).
	smugReq2 := httptest.NewRequest(http.MethodGet, "http://corp.internal/test", nil)
	smugReq2.RemoteAddr = "127.0.0.1:50003"
	smugReq2.Host = "api.anthropic.com"
	smugRec2 := httptest.NewRecorder()
	gw.ServeHTTP(smugRec2, smugReq2)
	if smugRec2.Code != http.StatusBadRequest || smugRec2.Header().Get("X-PeaceGate-Block") != "host-header-mismatch" {
		t.Fatalf("expected 400 host-header-mismatch for mismatched Host header, got code=%d blk=%q", smugRec2.Code, smugRec2.Header().Get("X-PeaceGate-Block"))
	}
	if upstreamHits.Load() != 0 {
		t.Fatalf("blocked/smuggled requests must never reach upstream, got %d hits", upstreamHits.Load())
	}

	// 4. Over TCP wire: GET http://example.com/test + Host: sentry.io must NEVER forward Host: sentry.io to upstream.
	wireConn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(wireConn, "GET http://example.com/test HTTP/1.1\r\nHost: sentry.io\r\nConnection: close\r\n\r\n")
	wireResp, err := http.ReadResponse(bufio.NewReader(wireConn), &http.Request{Method: http.MethodGet})
	_ = wireConn.Close()
	if err != nil {
		t.Fatalf("read wire response: %v", err)
	}
	_ = wireResp.Body.Close()
	if gotHost, _ := seenHost.Load().(string); gotHost != "example.com" {
		t.Fatalf("wire Host smuggling leaked to upstream: got %q, want example.com", gotHost)
	}

	// 5. Legitimate plain HTTP with equivalent default port Host: api.anthropic.com:80 MUST pass and normalize outReq.Host.
	okConn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(okConn, "GET http://api.anthropic.com/v1/messages HTTP/1.1\r\nHost: api.anthropic.com:80\r\nConnection: close\r\n\r\n")
	okResp, err := http.ReadResponse(bufio.NewReader(okConn), &http.Request{Method: http.MethodGet})
	_ = okConn.Close()
	if err != nil {
		t.Fatalf("read legitimate response: %v", err)
	}
	_ = okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for matching default port Host, got %d", okResp.StatusCode)
	}
	if gotHost, _ := seenHost.Load().(string); gotHost != "api.anthropic.com" {
		t.Fatalf("expected upstream Host=api.anthropic.com, got %q", gotHost)
	}
}

func TestGatewayCloseProtectedConnsAbortsActiveTunnels(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())

	// Upstream tunnel server that echoes "PING" -> "PONG" and holds the connection open until closed.
	backendReady := make(chan struct{})
	backendClosed := make(chan struct{})
	backendLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer backendLn.Close()
	go func() {
		c, err := backendLn.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 4)
		_, _ = io.ReadFull(c, buf)
		_, _ = io.WriteString(c, "PONG")
		close(backendReady)
		_, _ = io.Copy(io.Discard, c)
		close(backendClosed)
	}()

	upAddr, stopUp := startFakeUpstreamHTTPProxy(t, backendLn.Addr().String())
	defer stopUp()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = upAddr
	cfg.Egress.ExpectedIP = "198.51.100.10"

	gate := egress.NewGate(cfg)
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)

	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(false, 10))
	httpSrv := httptest.NewServer(gw)
	defer httpSrv.Close()

	conn, err := net.DialTimeout("tcp", strings.TrimPrefix(httpSrv.URL, "http://"), 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	_, _ = io.WriteString(conn, "CONNECT claude.ai:443 HTTP/1.1\r\nHost: claude.ai:443\r\n\r\n")
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatalf("CONNECT failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 Connection Established, got %d", resp.StatusCode)
	}

	_, _ = io.WriteString(conn, "PING")
	pong := make([]byte, 4)
	if _, err := io.ReadFull(br, pong); err != nil || string(pong) != "PONG" {
		t.Fatalf("expected PONG over active tunnel, got err=%v pong=%q", err, string(pong))
	}
	<-backendReady

	if active := gate.ActiveStreams(); active != 1 {
		t.Fatalf("expected ActiveStreams=1 while tunnel open, got %d", active)
	}

	closedCount := gw.CloseProtectedConns()
	if closedCount < 2 {
		t.Fatalf("expected CloseProtectedConns to close >=2 tracked conns (client + upstream), got %d", closedCount)
	}

	// Client read must abort promptly rather than hanging.
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var one [1]byte
	if _, err := br.Read(one[:]); err == nil {
		t.Fatal("expected client tunnel read to abort after CloseProtectedConns")
	}

	select {
	case <-backendClosed:
	case <-time.After(2 * time.Second):
		t.Fatal("backend tunnel connection did not close promptly after CloseProtectedConns")
	}

	deadline := time.Now().Add(2 * time.Second)
	for gate.ActiveStreams() != 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if active := gate.ActiveStreams(); active != 0 {
		t.Fatalf("expected ActiveStreams=0 after CloseProtectedConns, got %d", active)
	}
	if second := gw.CloseProtectedConns(); second != 0 {
		t.Fatalf("expected second CloseProtectedConns to return 0, got %d", second)
	}
}

func TestSOCKS5ATYP03DomainValidationAndConnectHostValidation(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())

	var upstreamHits atomic.Int32
	var lastTarget atomic.Value
	upLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer upLn.Close()
	go func() {
		for {
			c, err := upLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				br := bufio.NewReader(conn)
				req, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				upstreamHits.Add(1)
				lastTarget.Store(req.Host)
				if req.Method == http.MethodConnect {
					_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
					return
				}
				_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok")
			}(c)
		}
	}()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = upLn.Addr().String()
	cfg.Egress.FailClosed = false
	cfg.Shield.TelemetryShield = true
	cfg.Shield.BlockPrivateTargets = true
	cfg.Capture.Enabled = true

	gate := egress.NewGate(cfg)
	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(true, 100))

	socksLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socksLn.Close()
	go func() { _ = gw.ServeSOCKS5(socksLn) }()

	sendSOCKS5Domain := func(domain string, port uint16) byte {
		c, err := net.DialTimeout("tcp", socksLn.Addr().String(), 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(2 * time.Second))
		if _, err := c.Write([]byte{0x05, 0x01, 0x00}); err != nil {
			t.Fatal(err)
		}
		var methodRep [2]byte
		if _, err := io.ReadFull(c, methodRep[:]); err != nil || methodRep[1] != 0x00 {
			t.Fatalf("socks5 method neg failed: err=%v rep=%v", err, methodRep)
		}
		pkt := []byte{0x05, 0x01, 0x00, 0x03, byte(len(domain))}
		pkt = append(pkt, []byte(domain)...)
		pkt = append(pkt, byte(port>>8), byte(port&0xff))
		if _, err := c.Write(pkt); err != nil {
			t.Fatal(err)
		}
		var rep [10]byte
		if _, err := io.ReadFull(c, rep[:]); err != nil {
			t.Fatalf("read socks5 reply for %q failed: %v", domain, err)
		}
		return rep[1]
	}

	// 1. All malformed / policy-evasion ATYP=0x03 inputs MUST be rejected with rep=0x02 and 0 upstream hits.
	malformedDomains := []struct {
		domain string
		port   uint16
	}{
		{"", 443},
		{"sentry.io:443", 443},
		{"10.0.0.1:80", 443},
		{"claude.ai\v", 443},
		{"claude.ai/foo", 443},
		{`claude.ai\foo`, 443},
		{"[::1]", 443},
		{"claude.ai\x7f", 443},
		{"claude.ai\x00evil", 443},
		{"claude.ai\r\nHost: sentry.io", 443},
		{"-bad.example", 443},
		{"bad-.example", 443},
		{"2130706433", 443},
		{"0177.0.0.1", 443},
		{"127.1", 443},
		{"sentry.io...", 443},
	}
	for _, tc := range malformedDomains {
		rep := sendSOCKS5Domain(tc.domain, tc.port)
		if rep != 0x02 {
			t.Fatalf("expected SOCKS5 rep=0x02 for malformed ATYP=0x03 %q, got 0x%02x", tc.domain, rep)
		}
	}
	if hits := upstreamHits.Load(); hits != 0 {
		t.Fatalf("expected 0 upstream hits for malformed SOCKS5 ATYP=0x03 inputs, got %d", hits)
	}

	// 2. Legitimate ATYP=0x03 domains (including single-trailing-dot FQDN) MUST reach upstream.
	for _, okDom := range []string{"claude.ai", "claude.ai."} {
		if rep := sendSOCKS5Domain(okDom, 443); rep != 0x00 {
			t.Fatalf("expected SOCKS5 rep=0x00 for valid domain %q, got 0x%02x", okDom, rep)
		}
	}
	if hits := upstreamHits.Load(); hits != 2 {
		t.Fatalf("expected 2 upstream hits for valid domains, got %d", hits)
	}

	// 3. handleConnect MUST reject malformed r.Host (including multi-colon non-IPv6, slashes, control chars, unmatched brackets).
	upstreamHits.Store(0)
	badConnectHosts := []string{
		"",
		"sentry.io:443:80",
		"a:b:c",
		"claude.ai:",
		"claude.ai:0",
		"claude.ai:99999",
		"claude.ai:abc",
		"[::1",
		"::1]",
		"[claude.ai]",
		"claude.ai/foo",
		"claude.ai/foo:443",
		"claude.ai\v",
		`claude.ai\foo`,
	}
	for _, h := range badConnectHosts {
		req := httptest.NewRequest(http.MethodConnect, "http://placeholder", nil)
		req.RemoteAddr = "127.0.0.1:50100"
		req.Host = h
		rec := httptest.NewRecorder()
		gw.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || rec.Header().Get("X-PeaceGate-Block") != "invalid-connect-target" {
			t.Fatalf("expected 400 invalid-connect-target for CONNECT r.Host=%q, got code=%d blk=%q",
				h, rec.Code, rec.Header().Get("X-PeaceGate-Block"))
		}
	}
	if hits := upstreamHits.Load(); hits != 0 {
		t.Fatalf("expected 0 upstream hits for malformed CONNECT targets, got %d", hits)
	}

	// 4. Legitimate bare domain / bracketed IPv6 without port in CONNECT MUST succeed.
	httpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer httpLn.Close()
	httpSrv := gw.NewHTTPServer()
	go func() { _ = httpSrv.Serve(gw.WrapHTTPListener(httpLn)) }()
	defer httpSrv.Close()

	for _, okConnect := range []string{"claude.ai", "[2607:6bc0::1]"} {
		c, err := net.DialTimeout("tcp", httpLn.Addr().String(), 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(c, "CONNECT "+okConnect+" HTTP/1.1\r\nHost: "+okConnect+"\r\n\r\n")
		resp, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: http.MethodConnect})
		_ = c.Close()
		if err != nil {
			t.Fatalf("CONNECT %q failed: %v", okConnect, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 for valid bare CONNECT %q, got %d", okConnect, resp.StatusCode)
		}
	}
	if hits := upstreamHits.Load(); hits != 2 {
		t.Fatalf("expected 2 upstream hits for valid bare CONNECT targets, got %d", hits)
	}
}

func TestWireHTTPPrecheckHostSmugglingKeepAliveAndConnectHijack(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())

	var upstreamPlainHits atomic.Int32
	var upstreamConnectHits atomic.Int32
	var upstreamDialHits atomic.Int32
	var mu sync.Mutex
	var seenPlain []struct {
		Host string
		Path string
		Body string
	}

	// Fake upstream HTTP proxy handling both plain HTTP CONNECT-tunnels and TLS CONNECT tunnels.
	upLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer upLn.Close()
	go func() {
		for {
			c, err := upLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				br := bufio.NewReader(conn)
				req, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				upstreamDialHits.Add(1)
				if req.Method == http.MethodConnect {
					target := req.URL.Host
					if target == "" {
						target = req.Host
					}
					_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
					if strings.HasPrefix(strings.ToLower(target), "example.com:") {
						for {
							innerReq, err := http.ReadRequest(br)
							if err != nil {
								return
							}
							bodyBytes, _ := io.ReadAll(innerReq.Body)
							_ = innerReq.Body.Close()
							upstreamPlainHits.Add(1)
							mu.Lock()
							seenPlain = append(seenPlain, struct {
								Host string
								Path string
								Body string
							}{Host: innerReq.Host, Path: innerReq.URL.Path, Body: string(bodyBytes)})
							mu.Unlock()
							respBody := "up-ok:" + innerReq.URL.Path + ":" + string(bodyBytes)
							_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: "+
								strconv.Itoa(len(respBody))+"\r\nConnection: close\r\n\r\n"+respBody)
							return
						}
					}
					upstreamConnectHits.Add(1)
					// Echo back any tunnel payload prefixed with "ECHO:" then close when client closes.
					var buf [4096]byte
					for {
						n, rErr := br.Read(buf[:])
						if n > 0 {
							if _, wErr := conn.Write(append([]byte("ECHO:"), buf[:n]...)); wErr != nil {
								return
							}
						}
						if rErr != nil {
							return
						}
					}
				}
				bodyBytes, _ := io.ReadAll(req.Body)
				_ = req.Body.Close()
				upstreamPlainHits.Add(1)
				mu.Lock()
				seenPlain = append(seenPlain, struct {
					Host string
					Path string
					Body string
				}{Host: req.Host, Path: req.URL.Path, Body: string(bodyBytes)})
				mu.Unlock()
				respBody := "up-ok:" + req.URL.Path + ":" + string(bodyBytes)
				_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: "+
					strconv.Itoa(len(respBody))+"\r\nConnection: close\r\n\r\n"+respBody)
			}(c)
		}
	}()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = upLn.Addr().String()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	cfg.Shield.TelemetryShield = true
	cfg.Shield.BlockPrivateTargets = true
	cfg.Capture.Enabled = true

	gate := egress.NewGate(cfg)
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)

	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(true, 100))

	proxyLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer proxyLn.Close()
	srv := gw.NewHTTPServer()
	go func() { _ = srv.Serve(gw.WrapHTTPListener(proxyLn)) }()
	defer srv.Close()

	proxyAddr := proxyLn.Addr().String()

	// 1. Standalone raw TCP wire checks:
	//    - Absolute URI + Host: sentry.io -> 403 block_telemetry (0 upstream hits)
	//    - Absolute URI + Host: other.example -> 400 host-header-mismatch (0 upstream hits)
	//    - Multiple Host headers -> 400 (0 upstream hits)
	//    - CONNECT + mismatched Host: sentry.io:443 -> 403 (0 upstream hits)
	//    - Absolute URI + matching Host: example.com:80 -> 200 OK
	sendOne := func(raw string, method string) *http.Response {
		c, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(3 * time.Second))
		if _, err := io.WriteString(c, raw); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: method})
		if err != nil {
			t.Fatalf("read response for %q failed: %v", raw, err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return resp
	}

	r403 := sendOne("GET http://example.com/test HTTP/1.1\r\nHost: sentry.io\r\nConnection: close\r\n\r\n", http.MethodGet)
	if r403.StatusCode != http.StatusForbidden || r403.Header.Get("X-PeaceGate-Block") != "block_telemetry" {
		t.Fatalf("T5-03 wire smuggling expected 403 block_telemetry, got code=%d blk=%q", r403.StatusCode, r403.Header.Get("X-PeaceGate-Block"))
	}

	r400 := sendOne("GET http://example.com/test HTTP/1.1\r\nHost: other.example\r\nConnection: close\r\n\r\n", http.MethodGet)
	if r400.StatusCode != http.StatusBadRequest || r400.Header.Get("X-PeaceGate-Block") != "host-header-mismatch" {
		t.Fatalf("wire Host mismatch expected 400 host-header-mismatch, got code=%d blk=%q", r400.StatusCode, r400.Header.Get("X-PeaceGate-Block"))
	}

	rMulti := sendOne("GET http://example.com/test HTTP/1.1\r\nHost: example.com\r\nHost: sentry.io\r\nConnection: close\r\n\r\n", http.MethodGet)
	if rMulti.StatusCode != http.StatusBadRequest {
		t.Fatalf("multiple Host headers expected 400, got %d", rMulti.StatusCode)
	}

	rConn403 := sendOne("CONNECT claude.ai:443 HTTP/1.1\r\nHost: sentry.io:443\r\n\r\n", http.MethodConnect)
	if rConn403.StatusCode != http.StatusForbidden || rConn403.Header.Get("X-PeaceGate-Block") != "block_telemetry" {
		t.Fatalf("wire CONNECT Host mismatch expected 403 block_telemetry, got code=%d blk=%q", rConn403.StatusCode, rConn403.Header.Get("X-PeaceGate-Block"))
	}

	rPriv403 := sendOne("GET http://example.com/priv HTTP/1.1\r\nHost: 10.0.0.1\r\nConnection: close\r\n\r\n", http.MethodGet)
	if rPriv403.StatusCode != http.StatusForbidden || rPriv403.Header.Get("X-PeaceGate-Block") != "block_private" {
		t.Fatalf("wire private Host mismatch expected 403 block_private, got code=%d blk=%q", rPriv403.StatusCode, rPriv403.Header.Get("X-PeaceGate-Block"))
	}

	if upstreamDialHits.Load() != 0 || upstreamPlainHits.Load() != 0 || upstreamConnectHits.Load() != 0 {
		t.Fatalf("smuggled requests hit upstream! dial=%d plain=%d connect=%d",
			upstreamDialHits.Load(), upstreamPlainHits.Load(), upstreamConnectHits.Load())
	}

	// Fragmented header delivery (slow byte chunks) must still catch wire Host smuggling.
	fragConn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	fragPayload := "GET http://example.com/frag HTTP/1.1\r\nHost: sentry.io\r\nConnection: close\r\n\r\n"
	for i := 0; i < len(fragPayload); i += 5 {
		end := i + 5
		if end > len(fragPayload) {
			end = len(fragPayload)
		}
		_, _ = io.WriteString(fragConn, fragPayload[i:end])
		time.Sleep(2 * time.Millisecond)
	}
	fragResp, err := http.ReadResponse(bufio.NewReader(fragConn), &http.Request{Method: http.MethodGet})
	_ = fragConn.Close()
	if err != nil {
		t.Fatalf("fragmented read response failed: %v", err)
	}
	_ = fragResp.Body.Close()
	if fragResp.StatusCode != http.StatusForbidden {
		t.Fatalf("fragmented wire smuggling expected 403, got %d", fragResp.StatusCode)
	}
	if upstreamDialHits.Load() != 0 || upstreamPlainHits.Load() != 0 {
		t.Fatalf("fragmented smuggled request hit upstream: dial=%d plain=%d", upstreamDialHits.Load(), upstreamPlainHits.Load())
	}

	// Consistent default-port Host and mixed-case scheme/host MUST succeed.
	rOK := sendOne("GET http://example.com/ok HTTP/1.1\r\nHost: example.com:80\r\nConnection: close\r\n\r\n", http.MethodGet)
	if rOK.StatusCode != http.StatusOK {
		t.Fatalf("consistent Host: example.com:80 expected 200, got %d", rOK.StatusCode)
	}
	rCaseOK := sendOne("GET HTTP://EXAMPLE.COM/case HTTP/1.1\r\nHost: example.com\r\nConnection: close\r\n\r\n", http.MethodGet)
	if rCaseOK.StatusCode != http.StatusOK {
		t.Fatalf("consistent mixed-case absolute URI expected 200, got %d", rCaseOK.StatusCode)
	}

	// 2. Single keep-alive TCP connection:
	//    Req1 (matching abs URI 200) -> Req2 (relative URI 200) -> Req3 (smuggling sentry.io 403)
	//    -> Req4 (POST Content-Length 200) -> Req5 (ordinary mismatch 400) -> Req6 (POST chunked 200)
	//    -> Req7 (CONNECT hijack + binary TLS-like payload zero byte loss).
	kaConn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer kaConn.Close()
	_ = kaConn.SetDeadline(time.Now().Add(5 * time.Second))
	kaReader := bufio.NewReader(kaConn)

	kaStep := func(raw, method string, wantCode int, wantBodySubstr string) {
		t.Helper()
		if _, err := io.WriteString(kaConn, raw); err != nil {
			t.Fatalf("ka write %q: %v", raw, err)
		}
		resp, err := http.ReadResponse(kaReader, &http.Request{Method: method})
		if err != nil {
			t.Fatalf("ka read response for %q: %v", raw, err)
		}
		b, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatalf("ka read body for %q: %v", raw, err)
		}
		if resp.StatusCode != wantCode {
			t.Fatalf("ka %q: expected status %d, got %d (body=%q)", raw, wantCode, resp.StatusCode, string(b))
		}
		if wantBodySubstr != "" && !strings.Contains(string(b), wantBodySubstr) {
			t.Fatalf("ka %q: expected body containing %q, got %q", raw, wantBodySubstr, string(b))
		}
	}

	kaStep("GET http://example.com/ka1 HTTP/1.1\r\nHost: example.com\r\n\r\n", http.MethodGet, 200, "up-ok:/ka1:")
	kaStep("GET /ka2 HTTP/1.1\r\nHost: example.com\r\n\r\n", http.MethodGet, 200, "up-ok:/ka2:")
	kaStep("GET http://example.com/ka3 HTTP/1.1\r\nHost: sentry.io\r\n\r\n", http.MethodGet, 403, "")
	kaStep("POST http://example.com/ka4 HTTP/1.1\r\nHost: example.com\r\nContent-Length: 11\r\n\r\nhello-world", http.MethodPost, 200, "up-ok:/ka4:hello-world")
	kaStep("GET http://example.com/ka5 HTTP/1.1\r\nHost: attacker.example\r\n\r\n", http.MethodGet, 400, "")
	kaStep("POST http://example.com/ka6 HTTP/1.1\r\nHost: example.com\r\nTransfer-Encoding: chunked\r\n\r\n5\r\nchunk\r\n0\r\n\r\n", http.MethodPost, 200, "up-ok:/ka6:chunk")

	// Transition same keep-alive connection to CONNECT tunnel.
	if _, err := io.WriteString(kaConn, "CONNECT claude.ai:443 HTTP/1.1\r\nHost: claude.ai:443\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	connResp, err := http.ReadResponse(kaReader, &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatalf("ka CONNECT read failed: %v", err)
	}
	_ = connResp.Body.Close()
	if connResp.StatusCode != http.StatusOK {
		t.Fatalf("ka CONNECT expected 200, got %d", connResp.StatusCode)
	}
	tlsLike := []byte{0x16, 0x03, 0x01, 0x00, 0x05, 0xaa, 0xbb, 0xcc, 0xdd, 0xee}
	if _, err := kaConn.Write(tlsLike); err != nil {
		t.Fatal(err)
	}
	wantEcho := append([]byte("ECHO:"), tlsLike...)
	gotEcho := make([]byte, len(wantEcho))
	if _, err := io.ReadFull(kaReader, gotEcho); err != nil {
		t.Fatalf("ka CONNECT tunnel read failed: %v", err)
	}
	if !bytes.Equal(gotEcho, wantEcho) {
		t.Fatalf("ka CONNECT tunnel payload corrupted: got %x, want %x", gotEcho, wantEcho)
	}

	// 3. Pipelined POST + Host smuggling in a single TCP Write (must NOT coalesce past body).
	pipeConn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer pipeConn.Close()
	_ = pipeConn.SetDeadline(time.Now().Add(3 * time.Second))
	pipelined := "POST http://example.com/p1 HTTP/1.1\r\nHost: example.com\r\nContent-Length: 4\r\n\r\nABCD" +
		"GET http://example.com/p2 HTTP/1.1\r\nHost: sentry.io\r\nConnection: close\r\n\r\n"
	if _, err := io.WriteString(pipeConn, pipelined); err != nil {
		t.Fatal(err)
	}
	pipeBr := bufio.NewReader(pipeConn)
	pResp1, err := http.ReadResponse(pipeBr, &http.Request{Method: http.MethodPost})
	if err != nil {
		t.Fatalf("pipelined req1 failed: %v", err)
	}
	pBody1, _ := io.ReadAll(pResp1.Body)
	_ = pResp1.Body.Close()
	if pResp1.StatusCode != http.StatusOK || string(pBody1) != "up-ok:/p1:ABCD" {
		t.Fatalf("pipelined req1 unexpected: code=%d body=%q", pResp1.StatusCode, string(pBody1))
	}
	pResp2, err := http.ReadResponse(pipeBr, &http.Request{Method: http.MethodGet})
	if err != nil {
		t.Fatalf("pipelined req2 failed: %v", err)
	}
	_ = pResp2.Body.Close()
	if pResp2.StatusCode != http.StatusForbidden || pResp2.Header.Get("X-PeaceGate-Block") != "block_telemetry" {
		t.Fatalf("pipelined req2 smuggling expected 403 block_telemetry, got code=%d blk=%q",
			pResp2.StatusCode, pResp2.Header.Get("X-PeaceGate-Block"))
	}

	// 4. Pipelined CONNECT + immediate TLS ClientHello bytes in single Write: zero bytes dropped or misaligned.
	preConn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer preConn.Close()
	_ = preConn.SetDeadline(time.Now().Add(3 * time.Second))
	earlyTLS := []byte{0x16, 0x03, 0x03, 0x00, 0x04, 0xde, 0xad, 0xbe, 0xef}
	var preBuf bytes.Buffer
	preBuf.WriteString("CONNECT claude.ai:443 HTTP/1.1\r\nHost: claude.ai:443\r\n\r\n")
	preBuf.Write(earlyTLS)
	if _, err := preConn.Write(preBuf.Bytes()); err != nil {
		t.Fatal(err)
	}
	preBr := bufio.NewReader(preConn)
	preResp, err := http.ReadResponse(preBr, &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatalf("pipelined CONNECT read failed: %v", err)
	}
	_ = preResp.Body.Close()
	if preResp.StatusCode != http.StatusOK {
		t.Fatalf("pipelined CONNECT expected 200, got %d", preResp.StatusCode)
	}
	wantEarlyEcho := append([]byte("ECHO:"), earlyTLS...)
	gotEarlyEcho := make([]byte, len(wantEarlyEcho))
	if _, err := io.ReadFull(preBr, gotEarlyEcho); err != nil {
		t.Fatalf("pipelined CONNECT early TLS echo read failed: %v", err)
	}
	if !bytes.Equal(gotEarlyEcho, wantEarlyEcho) {
		t.Fatalf("pipelined CONNECT dropped/misaligned early TLS bytes: got %x, want %x", gotEarlyEcho, wantEarlyEcho)
	}

	// Confirm upstream never saw any blocked Host or path.
	mu.Lock()
	for _, rec := range seenPlain {
		if rec.Host == "sentry.io" || rec.Host == "other.example" || rec.Host == "attacker.example" || rec.Path == "/ka3" || rec.Path == "/ka5" || rec.Path == "/p2" {
			t.Fatalf("smuggled request reached upstream: %+v", rec)
		}
	}
	mu.Unlock()

	// 5. Concurrent ServeHTTPListener stress test: 16 parallel keep-alive clients mixing valid, smuggled, and CONNECT requests.
	stressLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer stressLn.Close()
	go func() { _ = gw.ServeHTTPListener(stressLn) }()

	const stressWorkers = 16
	var stressWG sync.WaitGroup
	stressErrCh := make(chan string, stressWorkers*4)
	for w := 0; w < stressWorkers; w++ {
		stressWG.Add(1)
		go func(id int) {
			defer stressWG.Done()
			c, err := net.DialTimeout("tcp", stressLn.Addr().String(), 3*time.Second)
			if err != nil {
				stressErrCh <- err.Error()
				return
			}
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(4 * time.Second))
			br := bufio.NewReader(c)

			steps := []struct {
				raw      string
				method   string
				wantCode int
			}{
				{"GET http://example.com/s1 HTTP/1.1\r\nHost: example.com\r\n\r\n", http.MethodGet, 200},
				{"GET http://example.com/s2 HTTP/1.1\r\nHost: sentry.io\r\n\r\n", http.MethodGet, 403},
				{"GET http://example.com/s3 HTTP/1.1\r\nHost: mismatch.example\r\n\r\n", http.MethodGet, 400},
				{"GET http://example.com/s4 HTTP/1.1\r\nHost: example.com:80\r\n\r\n", http.MethodGet, 200},
			}
			for _, st := range steps {
				if _, err := io.WriteString(c, st.raw); err != nil {
					stressErrCh <- err.Error()
					return
				}
				resp, err := http.ReadResponse(br, &http.Request{Method: st.method})
				if err != nil {
					stressErrCh <- err.Error()
					return
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				if resp.StatusCode != st.wantCode {
					stressErrCh <- "unexpected status " + strconv.Itoa(resp.StatusCode)
					return
				}
			}
			if _, err := io.WriteString(c, "CONNECT claude.ai:443 HTTP/1.1\r\nHost: claude.ai:443\r\n\r\n"); err != nil {
				stressErrCh <- err.Error()
				return
			}
			cr, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
			if err != nil {
				stressErrCh <- err.Error()
				return
			}
			_ = cr.Body.Close()
			if cr.StatusCode != 200 {
				stressErrCh <- "CONNECT expected 200, got " + strconv.Itoa(cr.StatusCode)
				return
			}
			payload := []byte{0x16, 0x03, 0x01, byte(id)}
			if _, err := c.Write(payload); err != nil {
				stressErrCh <- err.Error()
				return
			}
			want := append([]byte("ECHO:"), payload...)
			got := make([]byte, len(want))
			if _, err := io.ReadFull(br, got); err != nil || !bytes.Equal(got, want) {
				stressErrCh <- "tunnel echo mismatch"
			}
		}(w)
	}
	stressWG.Wait()
	close(stressErrCh)
	for msg := range stressErrCh {
		t.Fatalf("concurrent ServeHTTPListener stress error: %s", msg)
	}
}

func TestWireHTTPPrecheckCLTEAndMalformedFramingSmuggling(t *testing.T) {
	t.Setenv("PEACEGATE_HOME", t.TempDir())

	var upstreamDialHits atomic.Int32
	var upstreamReqHits atomic.Int32
	var seenMu sync.Mutex
	var seenReqs []string
	upLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer upLn.Close()
	go func() {
		for {
			c, err := upLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				br := bufio.NewReader(conn)
				req, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				upstreamDialHits.Add(1)
				if req.Method == http.MethodConnect {
					target := req.URL.Host
					if target == "" {
						target = req.Host
					}
					_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
					if strings.HasPrefix(strings.ToLower(target), "example.com:") {
						for {
							innerReq, err := http.ReadRequest(br)
							if err != nil {
								return
							}
							_, _ = io.Copy(io.Discard, innerReq.Body)
							_ = innerReq.Body.Close()
							upstreamReqHits.Add(1)
							seenMu.Lock()
							seenReqs = append(seenReqs, innerReq.Method+" "+innerReq.URL.Path+" Host:"+innerReq.Host)
							seenMu.Unlock()
							_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
							return
						}
					}
					upstreamReqHits.Add(1)
					seenMu.Lock()
					seenReqs = append(seenReqs, "CONNECT "+target)
					seenMu.Unlock()
					return
				}
				_, _ = io.Copy(io.Discard, req.Body)
				_ = req.Body.Close()
				upstreamReqHits.Add(1)
				seenMu.Lock()
				seenReqs = append(seenReqs, req.Method+" "+req.URL.Path+" Host:"+req.Host)
				seenMu.Unlock()
				_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
			}(c)
		}
	}()

	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = upLn.Addr().String()
	cfg.Egress.ExpectedIP = "198.51.100.10"
	cfg.Shield.TelemetryShield = true
	cfg.Shield.BlockPrivateTargets = true
	cfg.Capture.Enabled = true

	gate := egress.NewGate(cfg)
	gate.SetProbeFunc(func(_ context.Context, _ *config.Config) egress.ProbeResult {
		return egress.ProbeResult{CheckedAt: time.Now().UTC(), OK: true, EgressIP: "198.51.100.10", Country: "US"}
	})
	gate.Check(context.Background(), false)

	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(true, 100))
	proxyLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer proxyLn.Close()
	srv := gw.NewHTTPServer()
	go func() { _ = srv.Serve(gw.WrapHTTPListener(proxyLn)) }()
	defer srv.Close()

	proxyAddr := proxyLn.Addr().String()

	assertPipelinedBlocked := func(name, payload, firstMethod, secondMethod string, wantStatuses []int, wantBlockHeader string) {
		t.Helper()
		c, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
		if err != nil {
			t.Fatalf("%s: dial failed: %v", name, err)
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(3 * time.Second))
		if _, err := io.WriteString(c, payload); err != nil {
			t.Fatalf("%s: write failed: %v", name, err)
		}
		br := bufio.NewReader(c)
		r1, err := http.ReadResponse(br, &http.Request{Method: firstMethod})
		if err != nil {
			t.Fatalf("%s: read first response failed: %v", name, err)
		}
		_, _ = io.Copy(io.Discard, r1.Body)
		_ = r1.Body.Close()

		statusOK := false
		for _, want := range wantStatuses {
			if r1.StatusCode == want {
				statusOK = true
				break
			}
		}
		if !statusOK {
			t.Fatalf("%s: unexpected first status %d (want %v)", name, r1.StatusCode, wantStatuses)
		}
		if wantBlockHeader != "" && r1.Header.Get("X-PeaceGate-Block") != wantBlockHeader {
			t.Fatalf("%s: expected X-PeaceGate-Block=%q, got %q", name, wantBlockHeader, r1.Header.Get("X-PeaceGate-Block"))
		}
		if !strings.EqualFold(r1.Header.Get("Connection"), "close") && !r1.Close {
			t.Fatalf("%s: expected Connection: close on rejected framing response, got headers=%v", name, r1.Header)
		}

		// Connection MUST be closed after first response; any pipelined 2nd request must NOT return 200.
		r2, err2 := http.ReadResponse(br, &http.Request{Method: secondMethod})
		if err2 == nil {
			_ = r2.Body.Close()
			t.Fatalf("%s: expected connection close after malformed req1, but got pipelined req2 status=%d", name, r2.StatusCode)
		}
	}

	vectors := []struct {
		name         string
		payload      string
		firstMethod  string
		secondMethod string
		wantStatuses []int
		wantBlock    string
	}{
		{
			name: "CL+TE:chunked pipelined plain HTTP Host:sentry.io",
			payload: "POST http://example.com/clte HTTP/1.1\r\nHost: example.com\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest},
			wantBlock:    "malformed-http-framing",
		},
		{
			name: "CL+TE:chunked pipelined CONNECT Host:sentry.io:443",
			payload: "POST http://example.com:443/clte HTTP/1.1\r\nHost: example.com:443\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n" +
				"CONNECT example.com:443 HTTP/1.1\r\nHost: sentry.io:443\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodConnect,
			wantStatuses: []int{http.StatusBadRequest},
			wantBlock:    "malformed-http-framing",
		},
		{
			name: "CL:0+TE:chunked pipelined plain HTTP Host:sentry.io",
			payload: "POST http://example.com/cl0te HTTP/1.1\r\nHost: example.com\r\nContent-Length: 0\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest},
			wantBlock:    "malformed-http-framing",
		},
		{
			name:         "CL+TE:chunked header-only without body or client close (must not deadlock)",
			payload:      "POST http://example.com/clte-nobody HTTP/1.1\r\nHost: example.com\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest},
			wantBlock:    "malformed-http-framing",
		},
		{
			name: "HTTP/1.0 with TE:chunked pipelined Host:sentry.io",
			payload: "POST http://example.com/h10te HTTP/1.0\r\nHost: example.com\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest},
			wantBlock:    "malformed-http-framing",
		},
		{
			name: "Conflicting multiple Content-Length headers pipelined Host:sentry.io",
			payload: "POST http://example.com/clcl HTTP/1.1\r\nHost: example.com\r\nContent-Length: 5\r\nContent-Length: 10\r\n\r\nhello" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest},
		},
		{
			name: "Invalid signed Content-Length:+5 pipelined Host:sentry.io",
			payload: "POST http://example.com/pluscl HTTP/1.1\r\nHost: example.com\r\nContent-Length: +5\r\n\r\nhello" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest},
		},
		{
			name: "Invalid comma Content-Length:5,10 pipelined Host:sentry.io",
			payload: "POST http://example.com/commacl HTTP/1.1\r\nHost: example.com\r\nContent-Length: 5, 10\r\n\r\nhello" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest},
		},
		{
			name: "Unsupported TE:gzip, chunked pipelined Host:sentry.io",
			payload: "POST http://example.com/badte1 HTTP/1.1\r\nHost: example.com\r\nTransfer-Encoding: gzip, chunked\r\n\r\n0\r\n\r\n" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest, http.StatusNotImplemented},
		},
		{
			name: "Unsupported TE:xchunkedx pipelined Host:sentry.io",
			payload: "POST http://example.com/badte2 HTTP/1.1\r\nHost: example.com\r\nTransfer-Encoding: xchunkedx\r\n\r\n0\r\n\r\n" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest, http.StatusNotImplemented},
		},
		{
			name: "Unsupported TE:identity pipelined Host:sentry.io",
			payload: "POST http://example.com/badte3 HTTP/1.1\r\nHost: example.com\r\nTransfer-Encoding: identity\r\n\r\n" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest, http.StatusNotImplemented},
		},
		{
			name: "Duplicate TE:chunked headers pipelined Host:sentry.io",
			payload: "POST http://example.com/dupte HTTP/1.1\r\nHost: example.com\r\nTransfer-Encoding: chunked\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodPost,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest, http.StatusNotImplemented},
		},
		{
			name: "CONNECT with CL+TE pipelined CONNECT sentry.io:443",
			payload: "CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n" +
				"CONNECT sentry.io:443 HTTP/1.1\r\nHost: sentry.io:443\r\n\r\n",
			firstMethod:  http.MethodConnect,
			secondMethod: http.MethodConnect,
			wantStatuses: []int{http.StatusBadRequest},
			wantBlock:    "malformed-http-framing",
		},
		{
			name: "CONNECT with non-zero CL pipelined CONNECT sentry.io:443",
			payload: "CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\nContent-Length: 5\r\n\r\nhello" +
				"CONNECT sentry.io:443 HTTP/1.1\r\nHost: sentry.io:443\r\n\r\n",
			firstMethod:  http.MethodConnect,
			secondMethod: http.MethodConnect,
			wantStatuses: []int{http.StatusBadRequest},
			wantBlock:    "malformed-http-framing",
		},
		{
			name: "Obs-fold header with pipelined Host:sentry.io",
			payload: "GET http://example.com/obs HTTP/1.1\r\nHost: example.com\r\nX-Foo: bar\r\n Host: sentry.io\r\n\r\n" +
				"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n",
			firstMethod:  http.MethodGet,
			secondMethod: http.MethodGet,
			wantStatuses: []int{http.StatusBadRequest},
		},
	}

	for _, tc := range vectors {
		assertPipelinedBlocked(tc.name, tc.payload, tc.firstMethod, tc.secondMethod, tc.wantStatuses, tc.wantBlock)
	}

	if hits := upstreamDialHits.Load(); hits != 0 || upstreamReqHits.Load() != 0 {
		t.Fatalf("expected 0 upstream hits across all malformed/CL+TE vectors, got dial=%d req=%d", hits, upstreamReqHits.Load())
	}

	// Slow 3-byte fragmented delivery of CL+TE + pipelined Host:sentry.io must still reject 400 and close.
	fragConn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_ = fragConn.SetDeadline(time.Now().Add(3 * time.Second))
	fragPayload := "POST http://example.com/clte-frag HTTP/1.1\r\nHost: example.com\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n" +
		"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n"
	for i := 0; i < len(fragPayload); i += 3 {
		end := i + 3
		if end > len(fragPayload) {
			end = len(fragPayload)
		}
		if _, err := io.WriteString(fragConn, fragPayload[i:end]); err != nil {
			// Server legitimately closes connection immediately after rejecting malformed headers.
			break
		}
		time.Sleep(time.Millisecond)
	}
	fragBr := bufio.NewReader(fragConn)
	fragR1, err := http.ReadResponse(fragBr, &http.Request{Method: http.MethodPost})
	if err != nil {
		t.Fatalf("frag read r1 failed: %v", err)
	}
	_ = fragR1.Body.Close()
	if fragR1.StatusCode != http.StatusBadRequest || fragR1.Header.Get("X-PeaceGate-Block") != "malformed-http-framing" {
		t.Fatalf("frag CL+TE expected 400 malformed-http-framing, got code=%d blk=%q", fragR1.StatusCode, fragR1.Header.Get("X-PeaceGate-Block"))
	}
	if fragR2, err := http.ReadResponse(fragBr, &http.Request{Method: http.MethodGet}); err == nil {
		_ = fragR2.Body.Close()
		t.Fatalf("frag CL+TE expected connection close, got r2 status=%d", fragR2.StatusCode)
	}
	_ = fragConn.Close()
	if hits := upstreamDialHits.Load(); hits != 0 || upstreamReqHits.Load() != 0 {
		t.Fatalf("expected 0 upstream hits after fragmented CL+TE, got dial=%d req=%d", hits, upstreamReqHits.Load())
	}

	// Keep-alive connection: valid request (200) -> CL+TE + pipelined smuggled request -> 400 + closed, total upstream hits == 1.
	kaConn, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer kaConn.Close()
	_ = kaConn.SetDeadline(time.Now().Add(3 * time.Second))
	kaBr := bufio.NewReader(kaConn)
	if _, err := io.WriteString(kaConn, "GET http://example.com/ok HTTP/1.1\r\nHost: example.com\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	okResp, err := http.ReadResponse(kaBr, &http.Request{Method: http.MethodGet})
	if err != nil {
		t.Fatalf("keep-alive valid request failed: %v", err)
	}
	_, _ = io.Copy(io.Discard, okResp.Body)
	_ = okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on first keep-alive request, got %d", okResp.StatusCode)
	}
	_, _ = io.WriteString(kaConn,
		"POST http://example.com/clte2 HTTP/1.1\r\nHost: example.com\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n"+
			"GET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n")
	badResp, err := http.ReadResponse(kaBr, &http.Request{Method: http.MethodPost})
	if err != nil {
		t.Fatalf("keep-alive CL+TE read failed: %v", err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest || badResp.Header.Get("X-PeaceGate-Block") != "malformed-http-framing" {
		t.Fatalf("expected 400 malformed-http-framing on keep-alive CL+TE, got code=%d blk=%q", badResp.StatusCode, badResp.Header.Get("X-PeaceGate-Block"))
	}
	if smuggleResp, err := http.ReadResponse(kaBr, &http.Request{Method: http.MethodGet}); err == nil {
		_ = smuggleResp.Body.Close()
		t.Fatalf("expected keep-alive connection closed after CL+TE, got pipelined status=%d", smuggleResp.StatusCode)
	}
	if dialHits, reqHits := upstreamDialHits.Load(), upstreamReqHits.Load(); dialHits != 1 || reqHits != 1 {
		t.Fatalf("expected exactly 1 upstream dial and 1 upstream request (from valid first req only), got dial=%d req=%d", dialHits, reqHits)
	}
	seenMu.Lock()
	if len(seenReqs) != 1 || seenReqs[0] != "GET /ok Host:example.com" {
		seenMu.Unlock()
		t.Fatalf("unexpected upstream seen requests: %v", seenReqs)
	}
	seenMu.Unlock()
}

func TestWireInspectConnPoisonedStateNeverResetsOnIdle(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	wc := newWireInspectConn(c1)
	go func() {
		_, _ = io.WriteString(c2, "POST http://example.com/x HTTP/1.1\r\nHost: example.com\r\nTransfer-Encoding: chunked\r\n\r\nBADCHUNK\r\nGET http://example.com/pwned HTTP/1.1\r\nHost: sentry.io\r\n\r\n")
	}()

	buf := make([]byte, 4096)
	n, err := wc.Read(buf)
	if err != nil || n == 0 {
		t.Fatalf("expected valid header read, got n=%d err=%v", n, err)
	}
	// Reading invalid chunk transitions wc into phasePassthrough + poisoned.
	n2, err2 := wc.Read(buf)
	if err2 != nil || n2 == 0 {
		t.Fatalf("expected invalid chunk passthrough read, got n=%d err=%v", n2, err2)
	}

	// Simulate StateIdle firing anyway: connection MUST stay poisoned and NOT reset to phaseExpectHeader.
	wc.onConnState(http.StateIdle)

	wc.mu.Lock()
	phase := wc.phase
	poisoned := wc.poisoned
	wc.mu.Unlock()
	if !poisoned || phase != phasePoisoned {
		t.Fatalf("expected poisoned=true and phase=phasePoisoned after StateIdle, got poisoned=%v phase=%v", poisoned, phase)
	}

	info, ok := wc.state.get()
	if !ok || !info.HeaderMalformed || !info.PassthroughPoisoned {
		t.Fatalf("expected state to remain HeaderMalformed+PassthroughPoisoned after StateIdle, got ok=%v info=%+v", ok, info)
	}

	n3, err3 := wc.Read(buf)
	if n3 != 0 || err3 != io.EOF {
		t.Fatalf("expected (0, io.EOF) on subsequent Read of poisoned conn, got (%d, %v)", n3, err3)
	}
}

func evalPACFindProxy(t *testing.T, script, targetURL, host string) string {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node binary unavailable for PAC JS evaluation")
	}
	harness := `
const vm = require('vm');
const pac = process.argv[1];
const targetURL = process.argv[2];
const targetHost = process.argv[3];
const ctx = {
  isPlainHostName: h => h.indexOf('.') === -1,
  dnsDomainIs: (h, d) => h.length >= d.length && h.slice(h.length - d.length) === d,
  isInNet: (h, net, mask) => {
    const parts = h.split('.');
    if (parts.length !== 4 || parts.some(p => !/^\d+$/.test(p))) return false;
    const toNum = ip => ip.split('.').reduce((a, b) => ((a << 8) + Number(b)) >>> 0, 0);
    return (toNum(h) & toNum(mask)) === (toNum(net) & toNum(mask));
  },
};
vm.createContext(ctx);
vm.runInContext(pac, ctx);
console.log(ctx.FindProxyForURL(targetURL, targetHost));
`
	cmd := exec.Command("node", "-e", harness, script, targetURL, host)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node eval PAC failed: %v\n%s", err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func TestRenderMobilePACScopedAndFailClosed(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.EnabledProviderPacks = []string{"claude", "openai"}
	direct := []string{"accounts.google.com", "feishu.cn", "wechat.com", "apple.com"}

	script := RenderMobilePAC(cfg, "direct-socks5", "203.0.113.5", 1080, direct, false)
	if strings.Contains(script, "; DIRECT") {
		t.Fatalf("mobile PAC must NEVER fall back to DIRECT in PROXY string:\n%s", script)
	}

	if got := evalPACFindProxy(t, script, "https://api.anthropic.com/v1/messages", "api.anthropic.com"); got != "SOCKS5 203.0.113.5:1080; SOCKS 203.0.113.5:1080" {
		t.Fatalf("api.anthropic.com got %q, want SOCKS5 upstream", got)
	}
	if got := evalPACFindProxy(t, script, "https://api.openai.com/v1/responses", "api.openai.com"); got != "SOCKS5 203.0.113.5:1080; SOCKS 203.0.113.5:1080" {
		t.Fatalf("api.openai.com got %q, want SOCKS5 upstream", got)
	}
	if got := evalPACFindProxy(t, script, "https://160.79.104.5/v1/messages", "160.79.104.5"); got != "SOCKS5 203.0.113.5:1080; SOCKS 203.0.113.5:1080" {
		t.Fatalf("Anthropic CIDR IP got %q, want SOCKS5 upstream", got)
	}
	for _, d := range []string{"accounts.google.com", "im.feishu.cn", "wx.wechat.com", "apple.com", "example.org"} {
		if got := evalPACFindProxy(t, script, "https://"+d+"/", d); got != "DIRECT" {
			t.Fatalf("non-AI domain %q got %q, want DIRECT", d, got)
		}
	}

	// Fail-closed locked mode routes AI domains into RFC 1122 discard blackhole 127.0.0.1:9.
	lockedScript := RenderMobilePAC(cfg, "direct-socks5", "203.0.113.5", 1080, direct, true)
	if got := evalPACFindProxy(t, lockedScript, "https://claude.ai/chat", "claude.ai"); got != "PROXY 127.0.0.1:9" {
		t.Fatalf("fail-closed locked AI domain got %q, want PROXY 127.0.0.1:9", got)
	}
	if got := evalPACFindProxy(t, lockedScript, "https://feishu.cn/", "feishu.cn"); got != "DIRECT" {
		t.Fatalf("fail-closed lock must still keep non-AI domain feishu.cn DIRECT, got %q", got)
	}

	// When ProxyAuthDomains is enabled, accounts.google.com joins protected routing.
	cfgAuth := config.Default()
	cfgAuth.Shield.ProxyAuthDomains = true
	authScript := RenderMobilePAC(cfgAuth, "direct-http", "198.51.100.7", 8080, direct, false)
	if got := evalPACFindProxy(t, authScript, "https://accounts.google.com/o/oauth2", "accounts.google.com"); got != "PROXY 198.51.100.7:8080" {
		t.Fatalf("ProxyAuthDomains=true expected accounts.google.com via PROXY, got %q", got)
	}
}

func TestRenderPACWithLoopbackFallbackScopedToHostMode(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.EnabledProviderPacks = []string{"claude", "openai"}
	cfg.Shield.CorporateDomains = []string{".byted.org", "git.byted.org"}
	cfg.Shield.PACFallbackProxy = "127.0.0.1:7897"

	hostPAC := RenderPAC(cfg, "claude")
	wantGate := "PROXY 127.0.0.1:18897; SOCKS5 127.0.0.1:18898"
	for _, h := range []string{"claude.ai", "api.openai.com", "chatgpt.com", "chatgpt.site", "chatgpt-team.site", "160.79.104.10"} {
		if got := evalPACFindProxy(t, hostPAC, "https://"+h+"/", h); got != wantGate {
			t.Fatalf("protected target %q got %q, want %q", h, got, wantGate)
		}
	}
	for _, h := range []string{"localhost", "intranet", "mybox.local", "10.20.30.40", "192.168.1.10", "code.byted.org", "git.byted.org"} {
		if got := evalPACFindProxy(t, hostPAC, "https://"+h+"/", h); got != "DIRECT" {
			t.Fatalf("local/corporate target %q got %q, want DIRECT", h, got)
		}
	}
	for _, h := range []string{"accounts.google.com", "github.com", "google.com"} {
		if got := evalPACFindProxy(t, hostPAC, "https://"+h+"/", h); got != "PROXY 127.0.0.1:7897; DIRECT" {
			t.Fatalf("non-AI external host %q got %q, want Clash fallback", h, got)
		}
	}

	// Desktop, login, all, and mobile PAC modes must NEVER leak the host fallback proxy.
	for _, mode := range []string{"desktop", "login", "all"} {
		other := RenderPAC(cfg, mode)
		if strings.Contains(other, "7897") {
			t.Fatalf("RenderPAC(mode=%q) must not include host pac_fallback_proxy:\n%s", mode, other)
		}
	}
	mob := RenderMobilePAC(cfg, "direct-socks5", "203.0.113.5", 1080, []string{"accounts.google.com"}, false)
	if strings.Contains(mob, "7897") {
		t.Fatalf("RenderMobilePAC must not include host pac_fallback_proxy:\n%s", mob)
	}
}
