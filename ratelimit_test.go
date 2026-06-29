package gerrit

import (
	"context"
	"errors"
	"testing"
)

func TestRateLimiter_BurstThenThrottle(t *testing.T) {
	rl := newRateLimiter(10, 2) // 10/s, burst 2
	if d := rl.reserve(); d != 0 {
		t.Errorf("first reserve waited %v, want 0", d)
	}
	if d := rl.reserve(); d != 0 {
		t.Errorf("second reserve waited %v, want 0", d)
	}
	if d := rl.reserve(); d <= 0 {
		t.Errorf("third reserve = %v, want positive wait", d)
	}
}

func TestRateLimiter_NilIsUnlimited(t *testing.T) {
	var rl *rateLimiter
	if err := rl.Wait(context.Background()); err != nil {
		t.Errorf("nil limiter Wait = %v", err)
	}
}

func TestRateLimiter_WaitRespectsContext(t *testing.T) {
	rl := newRateLimiter(1, 1)
	rl.reserve() // drain the only token
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := rl.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Wait = %v, want context.Canceled", err)
	}
}

func TestNewRateLimiter_DisabledForNonPositiveRate(t *testing.T) {
	if rl := newRateLimiter(0, 5); rl != nil {
		t.Error("expected nil limiter for rate 0")
	}
}
