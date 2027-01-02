package upstream

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"peaceclaude/internal/config"
)

const (
	defaultMaxWarmIdle     = 4
	warmConnMaxAge         = 18 * time.Second
	bypassFallbackCooldown = 30 * time.Second
	bypassFallbackLogGap   = 5 * time.Second
	hedgeDelay             = 1200 * time.Millisecond
	dialAttemptTimeout     = 6 * time.Second
	maxDialsInFlight       = 4
)

type warmConn struct {
	conn      net.Conn
	createdAt time.Time
}

// RouteSnapshot summarizes how upstream connections currently choose the outbound network interface.
type RouteSnapshot struct {
	BypassEnabled   bool   `json:"bypass_enabled"`
	ConfiguredIface string `json:"configured_interface,omitempty"`
	ActiveInterface string `json:"active_interface,omitempty"`
	BoundPhysical   bool   `json:"bound_physical"`
	UsingFallback   bool   `json:"using_fallback,omitempty"`
	FallbackReason  string `json:"fallback_reason,omitempty"`
	SkippedReason   string `json:"skipped_reason,omitempty"`
}

// Dialer dials outbound target addresses strictly through the configured upstream proxy.
// It never falls back to direct host connections.
type Dialer struct {
	Mode              string // "local-proxy" | "direct-socks5" | "direct-http"
	Address           string
	Username          string
	Password          string
	BypassVPN         bool
	OutboundInterface string
	Timeout           time.Duration
	MaxWarmIdle       int

	poolMu        sync.Mutex
	warmPool      []warmConn
	poolEpoch     uint64
	refilling     atomic.Int32
	socks5Capable atomic.Int32 // 0=unknown, 1=supported, -1=unsupported

	protoMu     sync.RWMutex
	socks5Hosts map[string]bool

	routeMu             sync.RWMutex
	lastBoundInterface  string
	bypassFallbackUntil time.Time
	bypassFallbackErr   string
	bypassConsecFails   int
	lastFallbackLogAt   time.Time

	slowConnectLogged atomic.Int64
}

func FromConfig(cfg config.UpstreamConfig) *Dialer {
	return &Dialer{
		Mode:              cfg.Mode,
		Address:           cfg.Address,
		Username:          cfg.Username,
		Password:          cfg.Password,
		BypassVPN:         cfg.ShouldBypassVPN(),
		OutboundInterface: strings.TrimSpace(cfg.OutboundInterface),
		Timeout:           12 * time.Second,
		MaxWarmIdle:       defaultMaxWarmIdle,
	}
}

func BackupFromConfig(cfg config.UpstreamConfig) *Dialer {
	if strings.TrimSpace(cfg.BackupAddress) == "" {
		return nil
	}
	mode := cfg.BackupMode
	if mode == "" {
		mode = cfg.Mode
	}
	return &Dialer{
		Mode:              mode,
		Address:           cfg.BackupAddress,
		Username:          cfg.BackupUsername,
		Password:          cfg.BackupPassword,
		BypassVPN:         cfg.ShouldBypassVPN(),
		OutboundInterface: strings.TrimSpace(cfg.OutboundInterface),
		Timeout:           12 * time.Second,
		MaxWarmIdle:       defaultMaxWarmIdle,
	}
}

func (d *Dialer) RedactedString() string {
	auth := ""
	if d.Username != "" || d.Password != "" {
		auth = " (auth)"
	}
	return fmt.Sprintf("%s://%s%s", d.Mode, d.Address, auth)
}

func targetHostKey(targetAddr string) string {
	host, _, err := net.SplitHostPort(targetAddr)
	if err != nil {
		host = targetAddr
	}
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
}

func (d *Dialer) isSOCKS5Preferred(host string) bool {
	if host == "" {
		return false
	}
	d.protoMu.RLock()
	ok := d.socks5Hosts != nil && d.socks5Hosts[host]
	d.protoMu.RUnlock()
	return ok
}

func (d *Dialer) markSOCKS5Preferred(host string, yes bool) {
	if host == "" {
		return
	}
	d.protoMu.Lock()
	if yes {
		if d.socks5Hosts == nil {
			d.socks5Hosts = make(map[string]bool)
		}
		d.socks5Hosts[host] = true
	} else if d.socks5Hosts != nil {
		delete(d.socks5Hosts, host)
	}
	d.protoMu.Unlock()
}

func isHTTPTunnelResetError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "rejected connect") {
		return false
	}
	return strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "eof") ||
		strings.Contains(msg, "broken pipe")
}

// socks5Greeting returns an RFC 1928 method list.
// When authentication is configured, it advertises NO AUTH + GSSAPI + USERNAME/PASSWORD (matching libcurl)
// to avoid cross-border DPI random TCP RSTs triggered by 3/4-byte greetings while standard servers still select 0x02.
func socks5Greeting(useAuth bool) []byte {
	if useAuth {
		return []byte{0x05, 0x03, 0x00, 0x01, 0x02}
	}
	return []byte{0x05, 0x01, 0x00}
}

func isDualProtocolSOCKS5PreferredDomain(host string) bool {
	for _, dom := range []string{
		"google.com", "googleapis.com", "gstatic.com", "googleusercontent.com",
		"openai.com", "chatgpt.com", "oaistatic.com", "oaiusercontent.com", "chatgpt.site", "chatgpt-team.site",
	} {
		if host == dom || strings.HasSuffix(host, "."+dom) {
			return true
		}
	}
	return false
}

func isLoopbackOrPrivateHost(addr string) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(addr))
	if err != nil {
		host = strings.TrimSpace(addr)
	}
	host = strings.Trim(strings.ToLower(strings.TrimSuffix(host, ".")), "[]")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}

func (d *Dialer) resolveTargetInterface() string {
	if d == nil {
		return ""
	}
	if iface := strings.TrimSpace(d.OutboundInterface); iface != "" {
		return iface
	}
	return detectPhysicalOutboundInterface()
}

// RouteStatus reports the current outbound interface binding and VPN-bypass state.
func (d *Dialer) RouteStatus() RouteSnapshot {
	if d == nil {
		return RouteSnapshot{ActiveInterface: "system-default", SkippedReason: "nil dialer"}
	}
	snap := RouteSnapshot{
		BypassEnabled:   d.BypassVPN,
		ConfiguredIface: strings.TrimSpace(d.OutboundInterface),
	}
	if !d.BypassVPN {
		snap.ActiveInterface = "system-default"
		snap.SkippedReason = "bypass_vpn=false"
		return snap
	}
	if d.Mode != "direct-http" && d.Mode != "direct-socks5" {
		snap.ActiveInterface = "system-default"
		snap.SkippedReason = fmt.Sprintf("mode=%s uses local proxy routing", d.Mode)
		return snap
	}
	if isLoopbackOrPrivateHost(d.Address) {
		snap.ActiveInterface = "system-default"
		snap.SkippedReason = "loopback or private upstream address"
		return snap
	}

	d.routeMu.RLock()
	lastBound := d.lastBoundInterface
	fbUntil := d.bypassFallbackUntil
	fbErr := d.bypassFallbackErr
	d.routeMu.RUnlock()

	if !fbUntil.IsZero() && time.Now().Before(fbUntil) {
		snap.ActiveInterface = "system-default (fallback)"
		snap.UsingFallback = true
		snap.FallbackReason = fbErr
		return snap
	}

	iface := d.resolveTargetInterface()
	if iface == "" {
		snap.ActiveInterface = "system-default"
		snap.SkippedReason = "no usable physical interface detected"
		return snap
	}
	if lastBound != "" {
		iface = lastBound
	}
	snap.ActiveInterface = iface
	snap.BoundPhysical = true
	return snap
}

func isPhysicalBindStaleError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, needle := range []string{
		"can't assign requested address",
		"network is down",
		"host is down",
		"no route to host",
		"network is unreachable",
	} {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
}

func nextBypassFallbackCooldown(fails int) time.Duration {
	switch {
	case fails <= 1:
		return bypassFallbackCooldown
	case fails == 2:
		return 4 * bypassFallbackCooldown // 2m
	case fails == 3:
		return 10 * bypassFallbackCooldown // 5m
	default:
		return 20 * bypassFallbackCooldown // 10m cap
	}
}

func (d *Dialer) dialBoundPhysicalTCP(ctx context.Context, iface string) (net.Conn, error) {
	ctrl := bindSocketToInterface(iface)
	if ctrl == nil {
		return nil, fmt.Errorf("interface %s unavailable", iface)
	}
	nd := &net.Dialer{KeepAlive: 15 * time.Second, Control: ctrl}
	return nd.DialContext(ctx, "tcp", d.Address)
}

// hedgedDial starts one attempt and adds another every delay, with at most limit in flight, until
// one connects or ctx ends. A healthy upstream answers before the first delay and so gets exactly
// one connection. During a stall each attempt is abandoned after life, because a fresh connection
// gets through sooner after recovery than an old one waiting for its next SYN retransmission.
func hedgedDial(ctx context.Context, limit int, delay, life time.Duration, dial func(ctx context.Context, n int) (net.Conn, error)) (net.Conn, error) {
	type result struct {
		conn net.Conn
		err  error
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan result, limit)
	started, pending := 0, 0
	launch := func() {
		n := started
		started++
		pending++
		go func() {
			attemptCtx, done := context.WithTimeout(ctx, life)
			defer done()
			conn, err := dial(attemptCtx, n)
			results <- result{conn, err}
		}()
	}
	closeLosers := func() {
		go func(losers int) {
			for ; losers > 0; losers-- {
				if late := <-results; late.conn != nil {
					_ = late.conn.Close()
				}
			}
		}(pending)
	}
	launch()
	ticker := time.NewTicker(delay)
	defer ticker.Stop()
	var lastErr error
	for {
		select {
		case r := <-results:
			pending--
			if r.err == nil {
				closeLosers()
				return r.conn, nil
			}
			lastErr = r.err
			if pending > 0 || isStallError(r.err) {
				continue
			}
			// A definite answer such as "refused" will not change by waiting: one more try only.
			if started >= 2 || ctx.Err() != nil {
				return nil, r.err
			}
			launch()
		case <-ticker.C:
			if pending < limit && ctx.Err() == nil {
				launch()
			}
		case <-ctx.Done():
			closeLosers()
			if lastErr == nil {
				lastErr = ctx.Err()
			}
			return nil, lastErr
		}
	}
}

// isStallError reports errors that a later attempt may not hit: no answer, or a network that is
// briefly away (for example while Wi-Fi reconnects).
func isStallError(err error) bool {
	var ne net.Error
	return (errors.As(err, &ne) && ne.Timeout()) || isPhysicalBindStaleError(err)
}

// dialUpstreamTCP connects to the configured upstream address and nothing else. With BypassVPN it
// prefers the physical interface and tries the system default route when that interface reports an
// error, or on every third attempt while the interface gives no answer.
func (d *Dialer) dialUpstreamTCP(ctx context.Context, timeout time.Duration) (net.Conn, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	d.routeMu.RLock()
	inFallback := !d.bypassFallbackUntil.IsZero() && time.Now().Before(d.bypassFallbackUntil)
	d.routeMu.RUnlock()
	canBind := d.BypassVPN && !inFallback &&
		(d.Mode == "direct-http" || d.Mode == "direct-socks5") &&
		!isLoopbackOrPrivateHost(d.Address)

	var mu sync.Mutex
	var boundErr error
	begin := time.Now()
	conn, err := hedgedDial(ctx, maxDialsInFlight, hedgeDelay, dialAttemptTimeout, func(ctx context.Context, n int) (net.Conn, error) {
		mu.Lock()
		bindErr := boundErr
		mu.Unlock()
		if canBind && bindErr == nil && n%3 != 2 {
			if iface := d.resolveTargetInterface(); iface != "" && bindSocketToInterface(iface) != nil {
				c, err := d.dialBoundPhysicalTCP(ctx, iface)
				if err != nil && ctx.Err() == nil && isPhysicalBindStaleError(err) && strings.TrimSpace(d.OutboundInterface) == "" {
					InvalidatePhysicalInterfaceCache()
					if fresh := d.resolveTargetInterface(); fresh != "" && fresh != iface {
						iface = fresh
						c, err = d.dialBoundPhysicalTCP(ctx, iface)
					}
				}
				if err != nil {
					err = fmt.Errorf("connect upstream %s via %s: %w", d.Address, iface, err)
					if ctx.Err() == nil {
						mu.Lock()
						boundErr = err
						mu.Unlock()
					}
					return nil, err
				}
				d.routeMu.Lock()
				d.lastBoundInterface = iface
				d.bypassFallbackUntil = time.Time{}
				d.bypassFallbackErr = ""
				d.bypassConsecFails = 0
				d.routeMu.Unlock()
				return c, nil
			}
		}
		nd := &net.Dialer{KeepAlive: 15 * time.Second}
		c, err := nd.DialContext(ctx, "tcp", d.Address)
		if err != nil {
			return nil, fmt.Errorf("connect upstream %s: %w", d.Address, err)
		}
		return c, nil
	})
	if err != nil {
		return nil, err
	}

	mu.Lock()
	bindErr := boundErr
	mu.Unlock()
	if bindErr != nil {
		d.noteBindFallback(bindErr)
	} else if waited := time.Since(begin); waited > 2*hedgeDelay {
		d.logSlowConnect(waited)
	}
	return conn, nil
}

// noteBindFallback keeps dials on the system default route for a while, longer each time the
// physical interface fails again. Requests that fail together count as one failure.
func (d *Dialer) noteBindFallback(bindErr error) {
	now := time.Now()
	d.routeMu.Lock()
	if now.Before(d.bypassFallbackUntil) {
		d.routeMu.Unlock()
		return
	}
	d.bypassConsecFails++
	fails := d.bypassConsecFails
	cooldown := nextBypassFallbackCooldown(fails)
	d.bypassFallbackUntil = now.Add(cooldown)
	d.bypassFallbackErr = bindErr.Error()
	shouldLog := now.Sub(d.lastFallbackLogAt) >= bypassFallbackLogGap
	if shouldLog {
		d.lastFallbackLogAt = now
	}
	d.routeMu.Unlock()
	if shouldLog {
		log.Printf("[upstream-route] %v; fell back to system default route for %s (consecutive=%d)", bindErr, cooldown, fails)
	}
}

// logSlowConnect leaves a trace of stalls that the extra attempts absorbed, at most every 10s.
func (d *Dialer) logSlowConnect(waited time.Duration) {
	now := time.Now().UnixNano()
	last := d.slowConnectLogged.Load()
	if now-last < int64(10*time.Second) || !d.slowConnectLogged.CompareAndSwap(last, now) {
		return
	}
	log.Printf("[upstream-dial] upstream answered only after %s", waited.Round(100*time.Millisecond))
}

// ProbeSOCKS5Support checks once whether a direct-http dual-protocol upstream also speaks SOCKS5
// so Google OAuth hosts can bypass plaintext HTTP CONNECT DPI from the very first request.
func (d *Dialer) ProbeSOCKS5Support(ctx context.Context) bool {
	if d == nil || d.Mode != "direct-http" || strings.TrimSpace(d.Address) == "" {
		return false
	}
	if cur := d.socks5Capable.Load(); cur != 0 {
		return cur == 1
	}
	pctx, cancel := context.WithTimeout(ctx, 2200*time.Millisecond)
	defer cancel()
	c, err := d.dialUpstreamTCP(pctx, 2200*time.Millisecond)
	if err != nil {
		return false
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	greeting := socks5Greeting(d.Username != "" || d.Password != "")
	if _, err := c.Write(greeting); err != nil {
		d.socks5Capable.Store(-1)
		return false
	}
	var resp [2]byte
	if _, err := io.ReadFull(c, resp[:]); err != nil || resp[0] != 0x05 || resp[1] == 0xFF {
		d.socks5Capable.Store(-1)
		return false
	}
	d.socks5Capable.Store(1)
	return true
}

// DialContext connects to targetAddr ("host:port") strictly via the upstream proxy.
// Hostnames are always sent verbatim to the upstream so DNS resolves remotely.
func (d *Dialer) DialContext(ctx context.Context, network, targetAddr string) (net.Conn, error) {
	if d == nil || strings.TrimSpace(d.Address) == "" {
		return nil, errors.New("upstream proxy address is empty")
	}
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return nil, fmt.Errorf("unsupported network %q (TCP only through upstream)", network)
	}
	switch d.Mode {
	case "direct-socks5":
		return d.dialSOCKS5(ctx, targetAddr)
	case "direct-http":
		host := targetHostKey(targetAddr)
		preferSOCKS := d.isSOCKS5Preferred(host) || (d.socks5Capable.Load() == 1 && isDualProtocolSOCKS5PreferredDomain(host))
		if preferSOCKS {
			conn, err := d.dialSOCKS5(ctx, targetAddr)
			if err == nil {
				return conn, nil
			}
			d.markSOCKS5Preferred(host, false)
			if ctx.Err() == nil {
				return d.dialHTTPConnect(ctx, targetAddr)
			}
			return nil, err
		}
		conn, err := d.dialHTTPConnect(ctx, targetAddr)
		if err == nil {
			return conn, nil
		}
		if ctx.Err() == nil && isHTTPTunnelResetError(err) && d.socks5Capable.Load() != -1 {
			if sc, serr := d.dialSOCKS5(ctx, targetAddr); serr == nil {
				d.socks5Capable.CompareAndSwap(0, 1)
				d.markSOCKS5Preferred(host, true)
				return sc, nil
			}
		}
		return nil, err
	case "local-proxy":
		return d.dialHTTPConnect(ctx, targetAddr)
	default:
		return nil, fmt.Errorf("unsupported upstream mode %q", d.Mode)
	}
}

// NewHTTPClient returns an http.Client whose transport dials exclusively through this upstream
// and ignores ambient process HTTP_PROXY/HTTPS_PROXY environment variables.
func (d *Dialer) NewHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	tr := &http.Transport{
		Proxy:                 nil, // Never read ambient env proxies
		DialContext:           d.DialContext,
		ForceAttemptHTTP2:     false,
		DisableKeepAlives:     true,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
		ExpectContinueTimeout: 2 * time.Second,
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}
}

func hasCRLFOrSpace(s string) bool {
	return strings.ContainsAny(s, "\r\n\t \x00")
}

func (d *Dialer) shouldPool() bool {
	if d == nil || d.MaxWarmIdle <= 0 || strings.TrimSpace(d.Address) == "" {
		return false
	}
	return d.Mode == "direct-http" || d.Mode == "direct-socks5"
}

func (d *Dialer) applyConnDeadline(ctx context.Context, conn net.Conn) {
	timeout := d.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else if timeout > 0 {
		_ = conn.SetDeadline(time.Now().Add(timeout))
	}
}

func (d *Dialer) dialRawProxyFresh(ctx context.Context) (net.Conn, error) {
	timeout := d.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	conn, err := d.dialUpstreamTCP(ctx, timeout)
	if err != nil {
		return nil, err
	}
	if tc, ok := conn.(*net.TCPConn); ok {
		// Disable Nagle so proxy CONNECT / SOCKS5 greeting + TLS ClientHello flush immediately over high-RTT links.
		_ = tc.SetNoDelay(true)
		_ = tc.SetKeepAlive(true)
		_ = tc.SetKeepAlivePeriod(15 * time.Second)
	}
	d.applyConnDeadline(ctx, conn)
	return conn, nil
}

// OnNetworkChange clears interface caches, fallback cooldowns, and zombie pre-warmed connections
// when host networking changes (e.g., VPN connect/disconnect or Wi-Fi DHCP renewal).
func (d *Dialer) OnNetworkChange(reason string) {
	InvalidatePhysicalInterfaceCache()
	if d == nil {
		return
	}
	d.routeMu.Lock()
	d.lastBoundInterface = ""
	d.bypassFallbackUntil = time.Time{}
	d.bypassFallbackErr = ""
	d.bypassConsecFails = 0
	d.lastFallbackLogAt = time.Time{}
	d.routeMu.Unlock()
	d.DrainPool()
}

// DrainPool immediately closes and clears all pre-warmed idle TCP connections
// (used on fail-closed lock or config rotation).
func (d *Dialer) DrainPool() {
	if d == nil {
		return
	}
	d.poolMu.Lock()
	d.poolEpoch++
	conns := d.warmPool
	d.warmPool = nil
	d.poolMu.Unlock()
	d.protoMu.Lock()
	d.socks5Hosts = nil
	d.protoMu.Unlock()
	d.routeMu.Lock()
	d.bypassFallbackUntil = time.Time{}
	d.bypassFallbackErr = ""
	d.routeMu.Unlock()
	for _, wc := range conns {
		_ = wc.conn.Close()
	}
}

// WarmPool pre-warms up to target idle TCP connections to the configured remote proxy.
func (d *Dialer) WarmPool(ctx context.Context, target int) {
	if !d.shouldPool() {
		return
	}
	if target <= 0 {
		target = 2
	}
	if target > d.MaxWarmIdle {
		target = d.MaxWarmIdle
	}

	now := time.Now()
	var expired []net.Conn
	d.poolMu.Lock()
	kept := d.warmPool[:0]
	for _, wc := range d.warmPool {
		if now.Sub(wc.createdAt) < warmConnMaxAge {
			kept = append(kept, wc)
		} else {
			expired = append(expired, wc.conn)
		}
	}
	d.warmPool = kept
	epoch := d.poolEpoch
	need := target - len(d.warmPool)
	d.poolMu.Unlock()

	for _, c := range expired {
		_ = c.Close()
	}
	if need <= 0 {
		return
	}

	for i := 0; i < need; i++ {
		if ctx != nil && ctx.Err() != nil {
			return
		}
		if d.refilling.Add(1) > 4 {
			d.refilling.Add(-1)
			return
		}
		go func() {
			defer d.refilling.Add(-1)
			dialCtx, cancel := context.WithTimeout(context.Background(), 4500*time.Millisecond)
			defer cancel()
			conn, err := d.dialRawProxyFresh(dialCtx)
			if err != nil {
				return
			}
			_ = conn.SetDeadline(time.Time{})

			d.poolMu.Lock()
			if d.poolEpoch != epoch || len(d.warmPool) >= d.MaxWarmIdle {
				d.poolMu.Unlock()
				_ = conn.Close()
				return
			}
			d.warmPool = append(d.warmPool, warmConn{
				conn:      conn,
				createdAt: time.Now(),
			})
			d.poolMu.Unlock()
		}()
	}
}

func (d *Dialer) acquireRawProxy(ctx context.Context) (net.Conn, bool, error) {
	if d.shouldPool() {
		now := time.Now()
		var popped net.Conn
		var stale []net.Conn

		d.poolMu.Lock()
		for len(d.warmPool) > 0 {
			lastIdx := len(d.warmPool) - 1
			wc := d.warmPool[lastIdx]
			d.warmPool = d.warmPool[:lastIdx]
			if now.Sub(wc.createdAt) < warmConnMaxAge {
				popped = wc.conn
				break
			}
			stale = append(stale, wc.conn)
		}
		d.poolMu.Unlock()

		for _, c := range stale {
			_ = c.Close()
		}
		if popped != nil {
			d.applyConnDeadline(ctx, popped)
			// Top up asynchronously so subsequent bursts skip cross-Pacific SYN RTT.
			d.WarmPool(context.Background(), 2)
			return popped, true, nil
		}
	}

	conn, err := d.dialRawProxyFresh(ctx)
	if err != nil {
		return nil, false, err
	}
	if d.shouldPool() {
		d.WarmPool(context.Background(), 2)
	}
	return conn, false, nil
}

func (d *Dialer) dialHTTPConnect(ctx context.Context, targetAddr string) (net.Conn, error) {
	if hasCRLFOrSpace(targetAddr) {
		return nil, fmt.Errorf("invalid CONNECT target %q", targetAddr)
	}
	conn, fromPool, err := d.acquireRawProxy(ctx)
	if err != nil {
		return nil, err
	}
	tun, retryable, err := d.tryHTTPConnect(conn, targetAddr)
	if err == nil {
		return tun, nil
	}
	if fromPool && retryable && ctx.Err() == nil {
		freshConn, ferr := d.dialRawProxyFresh(ctx)
		if ferr != nil {
			return nil, ferr
		}
		tun2, _, err2 := d.tryHTTPConnect(freshConn, targetAddr)
		return tun2, err2
	}
	return nil, err
}

func (d *Dialer) tryHTTPConnect(conn net.Conn, targetAddr string) (tun net.Conn, retryable bool, err error) {
	var sb strings.Builder
	sb.WriteString("CONNECT ")
	sb.WriteString(targetAddr)
	sb.WriteString(" HTTP/1.1\r\nHost: ")
	sb.WriteString(targetAddr)
	sb.WriteString("\r\nProxy-Connection: Keep-Alive\r\n")
	if d.Username != "" || d.Password != "" {
		cred := base64.StdEncoding.EncodeToString([]byte(d.Username + ":" + d.Password))
		sb.WriteString("Proxy-Authorization: Basic ")
		sb.WriteString(cred)
		sb.WriteString("\r\n")
	}
	sb.WriteString("\r\n")

	if _, err := io.WriteString(conn, sb.String()); err != nil {
		_ = conn.Close()
		return nil, true, fmt.Errorf("write CONNECT to %s: %w", d.Address, err)
	}

	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		_ = conn.Close()
		return nil, true, fmt.Errorf("read CONNECT response from %s: %w", d.Address, err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_ = conn.Close()
		return nil, false, fmt.Errorf("upstream %s rejected CONNECT %s: HTTP %d", d.Address, targetAddr, resp.StatusCode)
	}
	// Clear handshake deadline for tunnel phase.
	_ = conn.SetDeadline(time.Time{})
	if br.Buffered() > 0 {
		return &bufferedConn{Conn: conn, br: br}, false, nil
	}
	return conn, false, nil
}

func (d *Dialer) dialSOCKS5(ctx context.Context, targetAddr string) (net.Conn, error) {
	host, portStr, err := net.SplitHostPort(targetAddr)
	if err != nil {
		return nil, fmt.Errorf("invalid target %q: %w", targetAddr, err)
	}
	if hasCRLFOrSpace(host) || host == "" {
		return nil, fmt.Errorf("invalid target host %q", host)
	}
	portNum, err := strconv.Atoi(portStr)
	if err != nil || portNum < 1 || portNum > 65535 {
		return nil, fmt.Errorf("invalid port %q", portStr)
	}

	conn, fromPool, err := d.acquireRawProxy(ctx)
	if err != nil {
		return nil, err
	}
	tun, retryable, err := d.trySOCKS5Handshake(ctx, conn, host, portNum, targetAddr)
	if err == nil {
		return tun, nil
	}
	if fromPool && retryable && ctx.Err() == nil && d.socks5Capable.Load() != -1 {
		freshConn, ferr := d.dialRawProxyFresh(ctx)
		if ferr != nil {
			return nil, ferr
		}
		tun2, _, err2 := d.trySOCKS5Handshake(ctx, freshConn, host, portNum, targetAddr)
		return tun2, err2
	}
	return nil, err
}

func (d *Dialer) trySOCKS5Handshake(ctx context.Context, conn net.Conn, host string, portNum int, targetAddr string) (net.Conn, bool, error) {
	// Cap initial method-selection read when SOCKS5 capability is unprobed so an
	// HTTP-only proxy waiting on \r\n\r\n fails fast instead of hanging the whole timeout.
	probingGreeting := d.socks5Capable.Load() == 0 && d.Mode == "direct-http"
	if probingGreeting {
		shortDL := time.Now().Add(600 * time.Millisecond)
		if ctxDL, ok := ctx.Deadline(); ok && ctxDL.Before(shortDL) {
			shortDL = ctxDL
		}
		_ = conn.SetDeadline(shortDL)
	}

	// 1. Greeting
	useAuth := d.Username != "" || d.Password != ""
	greeting := socks5Greeting(useAuth)
	if _, err := conn.Write(greeting); err != nil {
		_ = conn.Close()
		return nil, true, fmt.Errorf("socks5 greeting write: %w", err)
	}
	var methodResp [2]byte
	if _, err := io.ReadFull(conn, methodResp[:]); err != nil {
		_ = conn.Close()
		if probingGreeting && ctx.Err() == nil {
			d.socks5Capable.CompareAndSwap(0, -1)
		}
		return nil, true, fmt.Errorf("socks5 greeting read: %w", err)
	}
	if methodResp[0] != 0x05 {
		_ = conn.Close()
		if probingGreeting {
			d.socks5Capable.CompareAndSwap(0, -1)
		}
		return nil, false, fmt.Errorf("socks5 invalid version 0x%02x", methodResp[0])
	}
	if probingGreeting {
		d.socks5Capable.CompareAndSwap(0, 1)
		d.applyConnDeadline(ctx, conn)
	}
	switch methodResp[1] {
	case 0x00:
		// No auth required
	case 0x02:
		if !useAuth {
			_ = conn.Close()
			return nil, false, errors.New("socks5 upstream requires username/password authentication")
		}
		if len(d.Username) > 255 || len(d.Password) > 255 {
			_ = conn.Close()
			return nil, false, errors.New("socks5 credentials exceed 255 bytes")
		}
		authReq := make([]byte, 0, 3+len(d.Username)+len(d.Password))
		authReq = append(authReq, 0x01, byte(len(d.Username)))
		authReq = append(authReq, []byte(d.Username)...)
		authReq = append(authReq, byte(len(d.Password)))
		authReq = append(authReq, []byte(d.Password)...)
		if _, err := conn.Write(authReq); err != nil {
			_ = conn.Close()
			return nil, true, fmt.Errorf("socks5 auth write: %w", err)
		}
		var authResp [2]byte
		if _, err := io.ReadFull(conn, authResp[:]); err != nil {
			_ = conn.Close()
			return nil, true, fmt.Errorf("socks5 auth read: %w", err)
		}
		if authResp[1] != 0x00 {
			_ = conn.Close()
			return nil, false, fmt.Errorf("socks5 authentication rejected by %s (code=0x%02x)", d.Address, authResp[1])
		}
	case 0xFF:
		_ = conn.Close()
		return nil, false, fmt.Errorf("socks5 upstream %s offered no acceptable auth method", d.Address)
	default:
		_ = conn.Close()
		return nil, false, fmt.Errorf("socks5 unsupported auth method 0x%02x", methodResp[1])
	}

	// 2. CONNECT request (always ATYP=DOMAIN for hostnames -> zero local DNS leak)
	req := make([]byte, 0, 7+len(host))
	req = append(req, 0x05, 0x01, 0x00)
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			req = append(req, 0x01)
			req = append(req, ip4...)
		} else {
			req = append(req, 0x04)
			req = append(req, ip.To16()...)
		}
	} else {
		if len(host) > 255 {
			_ = conn.Close()
			return nil, false, fmt.Errorf("hostname too long for socks5: %s", host)
		}
		req = append(req, 0x03, byte(len(host)))
		req = append(req, []byte(host)...)
	}
	var portBuf [2]byte
	binary.BigEndian.PutUint16(portBuf[:], uint16(portNum))
	req = append(req, portBuf[:]...)

	if _, err := conn.Write(req); err != nil {
		_ = conn.Close()
		return nil, true, fmt.Errorf("socks5 connect write: %w", err)
	}

	var hdr [4]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		_ = conn.Close()
		return nil, true, fmt.Errorf("socks5 connect reply header: %w", err)
	}
	if hdr[0] != 0x05 {
		_ = conn.Close()
		return nil, false, fmt.Errorf("socks5 invalid reply version 0x%02x", hdr[0])
	}
	if hdr[1] != 0x00 {
		_ = conn.Close()
		return nil, false, fmt.Errorf("socks5 upstream %s connect %s failed (rep=0x%02x)", d.Address, targetAddr, hdr[1])
	}
	// Consume BND.ADDR + BND.PORT
	switch hdr[3] {
	case 0x01:
		var skip [6]byte
		if _, err := io.ReadFull(conn, skip[:]); err != nil {
			_ = conn.Close()
			return nil, false, err
		}
	case 0x03:
		var l [1]byte
		if _, err := io.ReadFull(conn, l[:]); err != nil {
			_ = conn.Close()
			return nil, false, err
		}
		skip := make([]byte, int(l[0])+2)
		if _, err := io.ReadFull(conn, skip); err != nil {
			_ = conn.Close()
			return nil, false, err
		}
	case 0x04:
		var skip [18]byte
		if _, err := io.ReadFull(conn, skip[:]); err != nil {
			_ = conn.Close()
			return nil, false, err
		}
	default:
		_ = conn.Close()
		return nil, false, fmt.Errorf("socks5 unknown bound atyp 0x%02x", hdr[3])
	}

	_ = conn.SetDeadline(time.Time{})
	return conn, false, nil
}

type bufferedConn struct {
	net.Conn
	br *bufio.Reader
}

func (b *bufferedConn) Read(p []byte) (int, error) {
	return b.br.Read(p)
}
