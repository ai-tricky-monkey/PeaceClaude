package proxy

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxHeaderInspectBytes = (1 << 20) + 8192

type wireConnCtxKey struct{}

type wireRequestInfo struct {
	Method              string
	RequestTarget       string
	Proto               string
	HasAbsoluteURI      bool
	AbsScheme           string
	AbsHost             string
	RawHosts            []string
	HeaderMalformed     bool
	TooLarge            bool
	PassthroughPoisoned bool
}

type wireConnState struct {
	mu      sync.Mutex
	current wireRequestInfo
	hasInfo bool
}

func (s *wireConnState) set(info wireRequestInfo) {
	s.mu.Lock()
	s.current = info
	s.hasInfo = true
	s.mu.Unlock()
}

func (s *wireConnState) clear() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.current = wireRequestInfo{}
	s.hasInfo = false
	s.mu.Unlock()
}

func (s *wireConnState) markPoisoned() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.current.HeaderMalformed = true
	s.current.PassthroughPoisoned = true
	s.hasInfo = true
	s.mu.Unlock()
}

func (s *wireConnState) get() (wireRequestInfo, bool) {
	if s == nil {
		return wireRequestInfo{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current, s.hasInfo
}

func wireReqInfoFromContext(ctx context.Context) (wireRequestInfo, bool) {
	if ctx == nil {
		return wireRequestInfo{}, false
	}
	st, _ := ctx.Value(wireConnCtxKey{}).(*wireConnState)
	if st == nil {
		return wireRequestInfo{}, false
	}
	return st.get()
}

type connReadPhase int

const (
	phaseExpectHeader connReadPhase = iota
	phaseFixedBody
	phaseChunkedBody
	phaseBodyDone
	phasePassthrough
	phasePoisoned
	phaseHijacked
)

type bodyKind int

const (
	bodyNone bodyKind = iota
	bodyFixed
	bodyChunked
	bodyUnknownPassthrough
	bodyPoisoned
)

type chunkParseState int

const (
	chunkExpectSizeLine chunkParseState = iota
	chunkInData
	chunkExpectDataCR
	chunkExpectDataLF
	chunkInTrailers
	chunkCompleted
	chunkInvalid
)

type chunkFrameTracker struct {
	state     chunkParseState
	lineBuf   []byte
	dataRem   int64
	trailerNL bool
}

// advance consumes bytes from b until the end of the chunked body (0\r\n...\r\n).
// It returns (consumed, done, invalid).
func (ct *chunkFrameTracker) advance(b []byte) (int, bool, bool) {
	for i := 0; i < len(b); i++ {
		ch := b[i]
		switch ct.state {
		case chunkExpectSizeLine:
			if len(ct.lineBuf) > 1024 {
				ct.state = chunkInvalid
				return i, false, true
			}
			ct.lineBuf = append(ct.lineBuf, ch)
			if ch == '\n' {
				line := strings.TrimRight(string(ct.lineBuf), "\r\n")
				ct.lineBuf = ct.lineBuf[:0]
				if semi := strings.IndexByte(line, ';'); semi >= 0 {
					line = line[:semi]
				}
				line = strings.TrimSpace(line)
				if line == "" {
					ct.state = chunkInvalid
					return i, false, true
				}
				sz, err := strconv.ParseInt(line, 16, 64)
				if err != nil || sz < 0 {
					ct.state = chunkInvalid
					return i, false, true
				}
				if sz == 0 {
					ct.state = chunkInTrailers
					ct.trailerNL = true // at start of trailer line
				} else {
					ct.dataRem = sz
					ct.state = chunkInData
				}
			}
		case chunkInData:
			avail := int64(len(b) - i)
			if avail < ct.dataRem {
				ct.dataRem -= avail
				return len(b), false, false
			}
			i += int(ct.dataRem) - 1
			ct.dataRem = 0
			ct.state = chunkExpectDataCR
		case chunkExpectDataCR:
			if ch == '\r' {
				ct.state = chunkExpectDataLF
			} else if ch == '\n' {
				ct.state = chunkExpectSizeLine
			} else {
				ct.state = chunkInvalid
				return i, false, true
			}
		case chunkExpectDataLF:
			if ch != '\n' {
				ct.state = chunkInvalid
				return i, false, true
			}
			ct.state = chunkExpectSizeLine
		case chunkInTrailers:
			if len(ct.lineBuf) > 8192 {
				ct.state = chunkInvalid
				return i, false, true
			}
			if ch == '\r' {
				continue
			}
			if ch == '\n' {
				if ct.trailerNL && len(ct.lineBuf) == 0 {
					ct.state = chunkCompleted
					return i + 1, true, false
				}
				ct.lineBuf = ct.lineBuf[:0]
				ct.trailerNL = true
				continue
			}
			ct.trailerNL = false
			ct.lineBuf = append(ct.lineBuf, ch)
		case chunkCompleted:
			return i, true, false
		case chunkInvalid:
			return i, false, true
		}
	}
	return len(b), false, false
}

type wireInspectConn struct {
	net.Conn
	state *wireConnState

	mu            sync.Mutex
	phase         connReadPhase
	poisoned      bool
	closed        bool
	readDeadline  time.Time
	wakeCh        chan struct{}
	unread        []byte
	readErr       error
	hdrAccum      []byte
	hdrOutQueue   []byte
	bodyRemaining int64
	chunks        chunkFrameTracker
}

func newWireInspectConn(c net.Conn) *wireInspectConn {
	return &wireInspectConn{
		Conn:   c,
		state:  &wireConnState{},
		phase:  phaseExpectHeader,
		wakeCh: make(chan struct{}),
	}
}

func (c *wireInspectConn) broadcastLocked() {
	close(c.wakeCh)
	c.wakeCh = make(chan struct{})
}

func (c *wireInspectConn) onConnState(st http.ConnState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch st {
	case http.StateIdle:
		if c.phase != phaseHijacked {
			if c.poisoned || c.phase == phasePassthrough || c.phase == phasePoisoned {
				// Never re-enable wire inspection or reuse state after passthrough/malformed framing.
				c.poisoned = true
				c.phase = phasePoisoned
				c.hdrAccum = nil
				c.unread = nil
				c.bodyRemaining = 0
				c.state.markPoisoned()
				c.broadcastLocked()
				return
			}
			c.phase = phaseExpectHeader
			c.hdrAccum = nil
			c.bodyRemaining = 0
			c.state.clear()
			c.broadcastLocked()
		}
	case http.StateHijacked:
		c.phase = phaseHijacked
		c.hdrAccum = nil
		c.bodyRemaining = 0
		c.broadcastLocked()
	}
}

func (c *wireInspectConn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	c.readDeadline = t
	c.broadcastLocked()
	c.mu.Unlock()
	return c.Conn.SetReadDeadline(t)
}

func (c *wireInspectConn) SetDeadline(t time.Time) error {
	c.mu.Lock()
	c.readDeadline = t
	c.broadcastLocked()
	c.mu.Unlock()
	return c.Conn.SetDeadline(t)
}

func (c *wireInspectConn) Close() error {
	c.mu.Lock()
	c.closed = true
	c.broadcastLocked()
	c.mu.Unlock()
	return c.Conn.Close()
}

func (c *wireInspectConn) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	for {
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return 0, net.ErrClosed
		}

		// Always drain already-approved header bytes first.
		if len(c.hdrOutQueue) > 0 {
			n := copy(p, c.hdrOutQueue)
			c.hdrOutQueue = c.hdrOutQueue[n:]
			if len(c.hdrOutQueue) == 0 {
				c.hdrOutQueue = nil
			}
			c.mu.Unlock()
			return n, nil
		}

		switch c.phase {
		case phasePoisoned:
			c.unread = nil
			c.mu.Unlock()
			return 0, io.EOF

		case phaseHijacked, phasePassthrough:
			if len(c.unread) > 0 {
				n := copy(p, c.unread)
				c.unread = c.unread[n:]
				if len(c.unread) == 0 {
					c.unread = nil
				}
				c.mu.Unlock()
				return n, nil
			}
			if c.readErr != nil {
				err := c.readErr
				c.readErr = nil
				c.mu.Unlock()
				return 0, err
			}
			c.mu.Unlock()
			return c.Conn.Read(p)

		case phaseExpectHeader:
			if len(c.unread) > 0 {
				n, done := c.processHeaderBytesLocked(p)
				if done {
					c.mu.Unlock()
					return n, nil
				}
				if n > 0 {
					c.mu.Unlock()
					return n, nil
				}
			}
			if c.readErr != nil {
				err := c.readErr
				c.readErr = nil
				c.mu.Unlock()
				return 0, err
			}
			c.mu.Unlock()
			if err := c.fillUnread(); err != nil {
				return 0, err
			}

		case phaseFixedBody:
			if len(c.unread) > 0 {
				limit := len(p)
				if int64(limit) > c.bodyRemaining {
					limit = int(c.bodyRemaining)
				}
				n := copy(p[:limit], c.unread)
				c.unread = c.unread[n:]
				if len(c.unread) == 0 {
					c.unread = nil
				}
				c.bodyRemaining -= int64(n)
				if c.bodyRemaining <= 0 {
					c.bodyRemaining = 0
					c.phase = phaseBodyDone
				}
				c.mu.Unlock()
				return n, nil
			}
			if c.readErr != nil {
				err := c.readErr
				c.readErr = nil
				c.mu.Unlock()
				return 0, err
			}
			c.mu.Unlock()
			if err := c.fillUnread(); err != nil {
				return 0, err
			}

		case phaseChunkedBody:
			if len(c.unread) > 0 {
				limit := len(p)
				if limit > len(c.unread) {
					limit = len(c.unread)
				}
				consumed, done, invalid := c.chunks.advance(c.unread[:limit])
				if invalid {
					// Malformed chunk framing; poison connection and switch to passthrough so http.Server emits 400 and closes.
					c.poisoned = true
					c.state.markPoisoned()
					c.phase = phasePassthrough
					n := copy(p, c.unread)
					c.unread = c.unread[n:]
					if len(c.unread) == 0 {
						c.unread = nil
					}
					c.mu.Unlock()
					return n, nil
				}
				n := copy(p, c.unread[:consumed])
				c.unread = c.unread[n:]
				if len(c.unread) == 0 {
					c.unread = nil
				}
				if done {
					c.phase = phaseBodyDone
				}
				c.mu.Unlock()
				return n, nil
			}
			if c.readErr != nil {
				err := c.readErr
				c.readErr = nil
				c.mu.Unlock()
				return 0, err
			}
			c.mu.Unlock()
			if err := c.fillUnread(); err != nil {
				return 0, err
			}

		case phaseBodyDone:
			// Hold any pipelined next-request / post-CONNECT bytes in c.unread until
			// StateIdle or StateHijacked, while still honoring ReadDeadlines (e.g.
			// http.Server abortPendingRead) and EOF detection if unread is empty.
			dl := c.readDeadline
			if !dl.IsZero() && !time.Now().Before(dl) {
				c.mu.Unlock()
				return 0, os.ErrDeadlineExceeded
			}
			if len(c.unread) == 0 {
				if c.readErr != nil {
					err := c.readErr
					c.readErr = nil
					c.mu.Unlock()
					return 0, err
				}
				ch := c.wakeCh
				c.mu.Unlock()
				var tmp [4096]byte
				nr, err := c.Conn.Read(tmp[:])
				if nr > 0 {
					c.mu.Lock()
					c.unread = append(c.unread, tmp[:nr]...)
					if err != nil {
						c.readErr = err
					}
					c.mu.Unlock()
					continue
				}
				if err != nil {
					return 0, err
				}
				// Rare zero-byte read without error; avoid busy loop.
				select {
				case <-ch:
				default:
				}
				continue
			}
			ch := c.wakeCh
			c.mu.Unlock()
			if dl.IsZero() {
				<-ch
			} else {
				wait := time.Until(dl)
				if wait <= 0 {
					return 0, os.ErrDeadlineExceeded
				}
				timer := time.NewTimer(wait)
				select {
				case <-ch:
					timer.Stop()
				case <-timer.C:
					return 0, os.ErrDeadlineExceeded
				}
			}
		}
	}
}

func (c *wireInspectConn) fillUnread() error {
	var tmp [4096]byte
	n, err := c.Conn.Read(tmp[:])
	if n > 0 {
		c.mu.Lock()
		c.unread = append(c.unread, tmp[:n]...)
		if err != nil {
			c.readErr = err
		}
		c.mu.Unlock()
		return nil
	}
	if err != nil {
		return err
	}
	return nil
}

// processHeaderBytesLocked inspects bytes from c.unread up to the end of the
// HTTP header block (if found) and copies up to len(p) header bytes into p.
// Any remaining header bytes beyond len(p) are placed in c.hdrOutQueue, while
// post-header bytes remain untouched in c.unread.
func (c *wireInspectConn) processHeaderBytesLocked(p []byte) (int, bool) {
	if len(c.hdrAccum)+len(c.unread) > maxHeaderInspectBytes {
		c.hdrAccum = nil
		c.poisoned = true
		c.state.set(wireRequestInfo{TooLarge: true, HeaderMalformed: true, PassthroughPoisoned: true})
		c.phase = phasePassthrough
		n := copy(p, c.unread)
		c.unread = c.unread[n:]
		if len(c.unread) == 0 {
			c.unread = nil
		}
		return n, true
	}

	prevLen := len(c.hdrAccum)
	c.hdrAccum = append(c.hdrAccum, c.unread...)
	endIdx := findHTTPHeaderEnd(c.hdrAccum)
	if endIdx < 0 {
		// Entire c.unread belongs to the incomplete header; deliver up to len(p).
		consumed := len(c.unread)
		c.unread = nil
		n := copy(p, c.hdrAccum[prevLen:prevLen+consumed])
		if n < consumed {
			c.hdrOutQueue = append(c.hdrOutQueue[:0], c.hdrAccum[prevLen+n:prevLen+consumed]...)
		}
		return n, false
	}

	// Found complete header in c.hdrAccum[:endIdx].
	rawHead := c.hdrAccum[:endIdx]
	info, bKind, bLen := parseWireRequestHead(rawHead)
	if info.HeaderMalformed || bKind == bodyPoisoned || bKind == bodyUnknownPassthrough {
		info.HeaderMalformed = true
		info.PassthroughPoisoned = true
	}
	c.state.set(info)

	// How many bytes of c.unread belonged to this header?
	hdrFromUnread := endIdx - prevLen
	if hdrFromUnread < 0 {
		hdrFromUnread = 0
	}
	if hdrFromUnread > len(c.unread) {
		hdrFromUnread = len(c.unread)
	}
	deliver := c.unread[:hdrFromUnread]
	c.unread = c.unread[hdrFromUnread:]
	if len(c.unread) == 0 {
		c.unread = nil
	}

	c.hdrAccum = nil
	if info.HeaderMalformed {
		c.poisoned = true
		c.phase = phasePoisoned
		c.unread = nil
	} else {
		switch bKind {
		case bodyFixed:
			c.phase = phaseFixedBody
			c.bodyRemaining = bLen
		case bodyChunked:
			c.phase = phaseChunkedBody
			c.chunks = chunkFrameTracker{state: chunkExpectSizeLine}
		case bodyUnknownPassthrough, bodyPoisoned:
			c.poisoned = true
			c.phase = phasePoisoned
			c.unread = nil
		default:
			c.phase = phaseBodyDone
		}
	}

	n := copy(p, deliver)
	if n < len(deliver) {
		c.hdrOutQueue = append(c.hdrOutQueue[:0], deliver[n:]...)
	}
	return n, true
}

// findHTTPHeaderEnd scans raw for the end of the HTTP/1.x request header block,
// skipping up to 4 leading CR/LF bytes (per RFC 7230 §3 tolerance).
// Returns the byte index immediately after the terminating blank line, or -1.
func findHTTPHeaderEnd(raw []byte) int {
	start := 0
	for start < len(raw) && start < 4 && (raw[start] == '\r' || raw[start] == '\n') {
		start++
	}
	if start >= len(raw) {
		return -1
	}
	// Scan line by line starting at `start`.
	i := start
	lineCount := 0
	for i < len(raw) {
		nl := bytes.IndexByte(raw[i:], '\n')
		if nl < 0 {
			return -1
		}
		line := raw[i : i+nl]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		i += nl + 1
		if len(line) == 0 {
			if lineCount > 0 {
				return i
			}
			continue
		}
		lineCount++
	}
	return -1
}

func isHTTP11OrAboveProto(proto string) bool {
	if !strings.HasPrefix(proto, "HTTP/") {
		return false
	}
	ver := strings.TrimPrefix(proto, "HTTP/")
	dot := strings.IndexByte(ver, '.')
	if dot <= 0 || dot >= len(ver)-1 {
		return false
	}
	majStr := ver[:dot]
	minStr := ver[dot+1:]
	if !isAllASCIIBytesDigits(majStr) || !isAllASCIIBytesDigits(minStr) {
		return false
	}
	maj, err1 := strconv.Atoi(majStr)
	minor, err2 := strconv.Atoi(minStr)
	if err1 != nil || err2 != nil {
		return false
	}
	return maj > 1 || (maj == 1 && minor >= 1)
}

func validateContentLengthValues(clVals []string) (int64, bool, bool) {
	if len(clVals) == 0 {
		return 0, false, true
	}
	var parsedLen int64 = -1
	var firstNorm string
	for _, raw := range clVals {
		v := strings.TrimSpace(raw)
		if !isAllASCIIBytesDigits(v) {
			return 0, true, false
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return 0, true, false
		}
		if parsedLen >= 0 && (parsedLen != n || firstNorm != v) {
			return 0, true, false
		}
		if parsedLen < 0 {
			parsedLen = n
			firstNorm = v
		}
	}
	return parsedLen, true, true
}

func parseWireRequestHead(raw []byte) (wireRequestInfo, bodyKind, int64) {
	var info wireRequestInfo
	if bytes.IndexByte(raw, 0) >= 0 {
		info.HeaderMalformed = true
	}
	s := string(raw)
	lines := strings.Split(s, "\n")

	idx := 0
	foundReqLine := false
	for idx < len(lines) {
		line := strings.TrimSuffix(lines[idx], "\r")
		idx++
		if line == "" {
			continue
		}
		foundReqLine = true
		if strings.ContainsAny(line, "\r\x00") {
			info.HeaderMalformed = true
		}
		parts := strings.SplitN(line, " ", 3)
		if len(parts) == 3 && parts[0] != "" && parts[1] != "" && parts[2] != "" &&
			!strings.ContainsAny(parts[0], " \t") && !strings.ContainsAny(parts[1], " \t") &&
			!strings.ContainsAny(parts[2], " \t") && strings.HasPrefix(parts[2], "HTTP/") {
			info.Method = parts[0]
			info.RequestTarget = parts[1]
			info.Proto = parts[2]
		} else {
			info.HeaderMalformed = true
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				info.Method = fields[0]
				info.RequestTarget = fields[1]
				if len(fields) >= 3 {
					info.Proto = fields[2]
				}
			}
		}
		if info.Method != "" && info.Method != http.MethodConnect &&
			!strings.HasPrefix(info.RequestTarget, "/") &&
			strings.Contains(info.RequestTarget, "://") {
			if u, err := url.ParseRequestURI(info.RequestTarget); err == nil && u.Scheme != "" && u.Host != "" {
				info.HasAbsoluteURI = true
				info.AbsScheme = strings.ToLower(u.Scheme)
				info.AbsHost = u.Host
			} else {
				info.HeaderMalformed = true
			}
		}
		break
	}
	if !foundReqLine {
		info.HeaderMalformed = true
	}

	var teVals []string
	var clVals []string
	for ; idx < len(lines); idx++ {
		line := strings.TrimSuffix(lines[idx], "\r")
		if line == "" {
			break
		}
		if strings.ContainsAny(line, "\r\x00") {
			info.HeaderMalformed = true
		}
		colon := strings.IndexByte(line, ':')
		if colon <= 0 {
			info.HeaderMalformed = true
			continue
		}
		rawName := line[:colon]
		trimName := strings.TrimSpace(rawName)
		if rawName != trimName || strings.ContainsAny(rawName, " \t\r\n\v\f") {
			info.HeaderMalformed = true
		}
		val := strings.Trim(line[colon+1:], " \t")
		if strings.EqualFold(trimName, "Host") {
			info.RawHosts = append(info.RawHosts, val)
		} else if strings.EqualFold(trimName, "Transfer-Encoding") {
			teVals = append(teVals, val)
		} else if strings.EqualFold(trimName, "Content-Length") {
			clVals = append(clVals, val)
		}
	}

	hasTE := len(teVals) > 0
	clLen, hasCL, clValid := validateContentLengthValues(clVals)
	if !clValid {
		info.HeaderMalformed = true
	}

	if info.Method == http.MethodConnect {
		if hasTE || (hasCL && (!clValid || clLen > 0)) {
			info.HeaderMalformed = true
		}
		if info.HeaderMalformed {
			return info, bodyPoisoned, 0
		}
		return info, bodyNone, 0
	}

	if hasTE {
		teIsSingleChunked := len(teVals) == 1 && strings.EqualFold(strings.TrimSpace(teVals[0]), "chunked")
		if hasCL || !teIsSingleChunked || !isHTTP11OrAboveProto(info.Proto) {
			info.HeaderMalformed = true
			return info, bodyPoisoned, 0
		}
		if info.HeaderMalformed {
			return info, bodyPoisoned, 0
		}
		return info, bodyChunked, 0
	}

	if info.HeaderMalformed {
		return info, bodyPoisoned, 0
	}
	if hasCL && clLen > 0 {
		return info, bodyFixed, clLen
	}
	return info, bodyNone, 0
}

type wirePrecheckListener struct {
	net.Listener
}

func (l *wirePrecheckListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return newWireInspectConn(c), nil
}

// WrapHTTPListener wraps ln so incoming TCP connections undergo non-destructive
// HTTP/1.x wire-level request-line and raw Host header inspection before Go's
// net/http parser normalizes absolute-form requests.
func (g *Gateway) WrapHTTPListener(ln net.Listener) net.Listener {
	if ln == nil {
		return nil
	}
	if _, ok := ln.(*wirePrecheckListener); ok {
		return ln
	}
	return &wirePrecheckListener{Listener: ln}
}

// ConfigureHTTPServer attaches Gateway's ConnContext and ConnState hooks to srv
// so wire-level Host header smuggling inspection operates seamlessly across
// keep-alive connections and CONNECT Hijack transitions.
func (g *Gateway) ConfigureHTTPServer(srv *http.Server) {
	if srv == nil {
		return
	}
	if srv.Handler == nil {
		srv.Handler = g
	}
	prevConnContext := srv.ConnContext
	srv.ConnContext = func(ctx context.Context, c net.Conn) context.Context {
		if prevConnContext != nil {
			ctx = prevConnContext(ctx, c)
		}
		if wc, ok := c.(*wireInspectConn); ok {
			ctx = context.WithValue(ctx, wireConnCtxKey{}, wc.state)
		}
		return ctx
	}
	prevConnState := srv.ConnState
	srv.ConnState = func(c net.Conn, st http.ConnState) {
		if wc, ok := c.(*wireInspectConn); ok {
			wc.onConnState(st)
		}
		if prevConnState != nil {
			prevConnState(c, st)
		}
	}
}

// NewHTTPServer creates an *http.Server pre-configured with Gateway as Handler
// and wire-level Host smuggling inspection hooks.
func (g *Gateway) NewHTTPServer() *http.Server {
	srv := &http.Server{
		Handler:           g,
		ReadHeaderTimeout: 15 * time.Second,
	}
	g.ConfigureHTTPServer(srv)
	return srv
}

// ServeHTTPListener serves HTTP/CONNECT proxy traffic on ln with wire-level
// Host smuggling pre-inspection enabled.
func (g *Gateway) ServeHTTPListener(ln net.Listener) error {
	return g.NewHTTPServer().Serve(g.WrapHTTPListener(ln))
}
