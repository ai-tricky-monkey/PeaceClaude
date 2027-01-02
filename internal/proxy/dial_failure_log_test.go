package proxy

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"peaceclaude/internal/audit"
	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/policy"
	"peaceclaude/internal/upstream"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) dialLines() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for _, l := range strings.Split(b.buf.String(), "\n") {
		if strings.Contains(l, "[upstream-dial]") {
			out = append(out, l)
		}
	}
	return out
}

func captureLog(t *testing.T) *syncBuffer {
	t.Helper()
	b := &syncBuffer{}
	prev := log.Writer()
	log.SetOutput(b)
	t.Cleanup(func() { log.SetOutput(prev) })
	return b
}

func deadAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

// gatewayWithUpstream starts a gateway whose unprobed gate lets traffic through (FailClosed=false).
func gatewayWithUpstream(t *testing.T, upstreamAddr string) (*Gateway, *egress.Gate, string) {
	t.Helper()
	t.Setenv("PEACECLAUDE_HOME", t.TempDir())
	cfg := config.Default()
	cfg.Upstream.Mode = "direct-http"
	cfg.Upstream.Address = upstreamAddr
	cfg.Egress.FailClosed = false
	gate := egress.NewGate(cfg)
	gw := NewGateway(cfg, policy.NewEngine(cfg), gate, audit.NewStore(false, 10))
	srv := httptest.NewServer(gw)
	t.Cleanup(srv.Close)
	return gw, gate, srv.Listener.Addr().String()
}

func connectStatus(t *testing.T, gwAddr string) int {
	t.Helper()
	c, err := net.DialTimeout("tcp", gwAddr, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(60 * time.Second))
	_, _ = io.WriteString(c, "CONNECT api.anthropic.com:443 HTTP/1.1\r\nHost: api.anthropic.com:443\r\n\r\n")
	resp, err := http.ReadResponse(bufio.NewReader(c), &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

func requireOneDialLine(t *testing.T, logs *syncBuffer, want string) {
	t.Helper()
	lines := logs.dialLines()
	if len(lines) != 1 {
		t.Fatalf("want exactly 1 [upstream-dial] line, got %d: %q", len(lines), lines)
	}
	if !strings.Contains(lines[0], want) {
		t.Fatalf("line %q does not contain %q", lines[0], want)
	}
	if strings.Contains(lines[0], "anthropic") {
		t.Fatalf("line must not reveal the target host: %q", lines[0])
	}
}

func TestUpstreamDialFailureIsLogged(t *testing.T) {
	t.Run("CONNECT", func(t *testing.T) {
		logs := captureLog(t)
		_, _, addr := gatewayWithUpstream(t, deadAddr(t))
		if code := connectStatus(t, addr); code != http.StatusBadGateway {
			t.Fatalf("want 502, got %d", code)
		}
		requireOneDialLine(t, logs, "connect upstream")
	})
	t.Run("plain HTTP", func(t *testing.T) {
		logs := captureLog(t)
		_, _, addr := gatewayWithUpstream(t, deadAddr(t))
		client := &http.Client{Transport: &http.Transport{
			Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: addr}), DisableKeepAlives: true,
		}, Timeout: 60 * time.Second}
		resp, err := client.Get("http://api.anthropic.com/v1/test")
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		requireOneDialLine(t, logs, "connect upstream")
	})
	t.Run("SOCKS5", func(t *testing.T) {
		logs := captureLog(t)
		gw, _, _ := gatewayWithUpstream(t, deadAddr(t))
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		go func() { _ = gw.ServeSOCKS5(ln) }()
		d := &upstream.Dialer{Mode: "direct-socks5", Address: ln.Addr().String(), Timeout: 60 * time.Second}
		if _, err := d.DialContext(context.Background(), "tcp", "api.anthropic.com:443"); err == nil {
			t.Fatal("dial must fail when the upstream is down")
		}
		requireOneDialLine(t, logs, "connect upstream")
	})
	t.Run("upstream error that names the target", func(t *testing.T) {
		logs := captureLog(t)
		up, stop := startFakeUpstreamHTTPProxy(t, deadAddr(t))
		defer stop()
		_, _, addr := gatewayWithUpstream(t, up)
		if code := connectStatus(t, addr); code != http.StatusBadGateway {
			t.Fatalf("want 502, got %d", code)
		}
		requireOneDialLine(t, logs, "HTTP 502")
	})
}

func TestUpstreamDialFailureLogSkipsOtherOutcomes(t *testing.T) {
	t.Run("locked gate", func(t *testing.T) {
		logs := captureLog(t)
		_, gate, addr := gatewayWithUpstream(t, deadAddr(t))
		gate.SetManualLock(true, "test")
		if code := connectStatus(t, addr); code != http.StatusServiceUnavailable {
			t.Fatalf("want 503, got %d", code)
		}
		if lines := logs.dialLines(); len(lines) != 0 {
			t.Fatalf("a locked gate is not an upstream failure: %q", lines)
		}
	})
	t.Run("successful dial", func(t *testing.T) {
		logs := captureLog(t)
		backend := httptest.NewServer(http.NotFoundHandler())
		defer backend.Close()
		up, stop := startFakeUpstreamHTTPProxy(t, backend.Listener.Addr().String())
		defer stop()
		_, _, addr := gatewayWithUpstream(t, up)
		if code := connectStatus(t, addr); code != http.StatusOK {
			t.Fatalf("want 200, got %d", code)
		}
		if lines := logs.dialLines(); len(lines) != 0 {
			t.Fatalf("unexpected lines: %q", lines)
		}
	})
}

func TestUpstreamDialFailureLogCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	logs := captureLog(t)
	(&Gateway{}).logDialFailure(ctx, "h:443", 100*time.Millisecond, context.Canceled)
	if lines := logs.dialLines(); len(lines) != 0 {
		t.Fatalf("a client that leaves at once says nothing about the upstream: %q", lines)
	}

	(&Gateway{}).logDialFailure(ctx, "h:443", 10*time.Second, context.Canceled)
	requireOneDialLine(t, logs, "client gave up")
}

func TestUpstreamDialFailureLogIsThrottled(t *testing.T) {
	logs := captureLog(t)
	gw := &Gateway{}
	fail := func() {
		gw.logDialFailure(context.Background(), "h:443", time.Second, errors.New("i/o timeout"))
	}
	fail()
	fail()
	fail()
	requireOneDialLine(t, logs, "i/o timeout")

	gw.dialFailLast = gw.dialFailLast.Add(-dialFailureLogInterval)
	fail()
	lines := logs.dialLines()
	if len(lines) != 2 || !strings.Contains(lines[1], "2 more") {
		t.Fatalf("want a second line counting the 2 suppressed failures, got %q", lines)
	}
}

// Antigravity retries a broken connection but gives up on a 502; every other client keeps the 502.
func TestUpstreamDialFailureResetsAntigravityOnly(t *testing.T) {
	logs := captureLog(t)
	_, _, addr := gatewayWithUpstream(t, deadAddr(t))
	client := &http.Client{Transport: &http.Transport{
		Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: addr}), DisableKeepAlives: true,
	}, Timeout: 60 * time.Second}
	for target, wantReset := range map[string]bool{
		"https://daily-cloudcode-pa.googleapis.com/": true,
		"https://api.anthropic.com/":                 false,
		"https://example.com/":                       false,
	} {
		resp, err := client.Get(target)
		if err == nil {
			_ = resp.Body.Close()
			t.Fatalf("%s: a dead upstream must never yield a response, got %d", target, resp.StatusCode)
		}
		if reset := errors.Is(err, syscall.ECONNRESET); reset != wantReset {
			t.Errorf("%s: connection reset = %v, want %v (%v)", target, reset, wantReset, err)
		}
		if bad := strings.Contains(err.Error(), "Bad Gateway"); bad == wantReset {
			t.Errorf("%s: 502 reported = %v, want %v (%v)", target, bad, !wantReset, err)
		}
	}
	if len(logs.dialLines()) == 0 {
		t.Error("the reset must still leave a log line")
	}
}
