package upstream

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// scriptedAttempts answers the n-th attempt with the n-th step; "stall" never completes.
func scriptedAttempts(t *testing.T, steps ...string) (func(context.Context, int) (net.Conn, error), *atomic.Int32, *atomic.Int32) {
	t.Helper()
	var started, closed atomic.Int32
	return func(ctx context.Context, n int) (net.Conn, error) {
		started.Add(1)
		switch steps[min(n, len(steps)-1)] {
		case "ok":
			c, _ := net.Pipe()
			return &closeCounter{Conn: c, n: &closed}, nil
		case "refused":
			return nil, errors.New("connection refused")
		case "late-ok":
			<-ctx.Done()
			c, _ := net.Pipe()
			return &closeCounter{Conn: c, n: &closed}, nil
		default:
			<-ctx.Done()
			return nil, ctx.Err()
		}
	}, &started, &closed
}

type closeCounter struct {
	net.Conn
	n *atomic.Int32
}

func (c *closeCounter) Close() error { c.n.Add(1); return c.Conn.Close() }

func TestHedgedDialHealthyPathOpensOneConnection(t *testing.T) {
	dial, started, _ := scriptedAttempts(t, "ok")
	conn, err := hedgedDial(context.Background(), 4, 50*time.Millisecond, time.Minute, dial)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	time.Sleep(120 * time.Millisecond)
	if n := started.Load(); n != 1 {
		t.Fatalf("a healthy upstream must get exactly 1 connection, got %d", n)
	}
}

func TestHedgedDialSurvivesStalledAttempts(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dial, started, _ := scriptedAttempts(t, "stall", "stall", "ok")
	begin := time.Now()
	conn, err := hedgedDial(ctx, 4, 50*time.Millisecond, time.Minute, dial)
	if err != nil {
		t.Fatalf("third attempt was reachable, got %v", err)
	}
	defer conn.Close()
	if n := started.Load(); n != 3 {
		t.Fatalf("want 3 attempts, got %d", n)
	}
	if took := time.Since(begin); took > 15*time.Second {
		t.Fatalf("must not wait for the stalled attempts to time out, took %s", took)
	}
}

func TestHedgedDialClosesLateWinners(t *testing.T) {
	dial, _, closed := scriptedAttempts(t, "late-ok", "ok")
	conn, err := hedgedDial(context.Background(), 4, 20*time.Millisecond, time.Minute, dial)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for i := 0; i < 500 && closed.Load() == 0; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if closed.Load() != 1 {
		t.Fatalf("the losing connection must be closed, closed=%d", closed.Load())
	}
}

func TestHedgedDialStopsEarlyWhenRefused(t *testing.T) {
	dial, started, _ := scriptedAttempts(t, "refused")
	if _, err := hedgedDial(context.Background(), 4, time.Minute, time.Minute, dial); err == nil {
		t.Fatal("want an error")
	}
	if n := started.Load(); n != 2 {
		t.Fatalf("a refused upstream gets one immediate second try, got %d attempts", n)
	}
}

func TestHedgedDialHonoursDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	dial, started, _ := scriptedAttempts(t, "stall")
	if _, err := hedgedDial(ctx, 3, 20*time.Millisecond, time.Minute, dial); err == nil {
		t.Fatal("want an error once the deadline passes")
	}
	if n := started.Load(); n > 3 {
		t.Fatalf("attempts must be capped at 3, got %d", n)
	}
}

func TestHedgedDialKeepsTryingUntilUpstreamRecovers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var inFlight, peak atomic.Int32
	recovered := time.Now().Add(600 * time.Millisecond)
	conn, err := hedgedDial(ctx, 3, 20*time.Millisecond, 100*time.Millisecond, func(ctx context.Context, n int) (net.Conn, error) {
		if now := inFlight.Add(1); now > peak.Load() {
			peak.Store(now)
		}
		defer inFlight.Add(-1)
		// Only connections opened after the recovery get through.
		if time.Now().After(recovered) {
			c, _ := net.Pipe()
			return c, nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if err != nil {
		t.Fatalf("the upstream recovered well before the deadline, got %v", err)
	}
	_ = conn.Close()
	if p := peak.Load(); p > 3 {
		t.Fatalf("at most 3 attempts may be in flight, got %d", p)
	}
}

func TestHedgedDialWaitsOutNetworkLoss(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := hedgedDial(ctx, 4, 20*time.Millisecond, time.Minute, func(_ context.Context, n int) (net.Conn, error) {
		if n < 5 {
			return nil, errors.New("connect: network is unreachable")
		}
		c, _ := net.Pipe()
		return c, nil
	})
	if err != nil {
		t.Fatalf("the network came back on the sixth attempt, got %v", err)
	}
	_ = conn.Close()
}
