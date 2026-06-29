package gerrit

import (
	"context"
	"sync"
	"time"
)

// rateLimiter is a context-aware token bucket. It is safe for concurrent use.
//
// We implement it here (rather than depend on golang.org/x/time/rate) to keep
// the package free of external dependencies. A nil *rateLimiter is a valid
// "unlimited" limiter whose Wait is a no-op.
type rateLimiter struct {
	mu      sync.Mutex
	tokens  float64   // currently available tokens
	burst   float64   // maximum tokens (bucket size)
	rate    float64   // tokens added per second
	last    time.Time // last time the bucket was refilled
	nowFn   func() time.Time
	sleepFn func(ctx context.Context, d time.Duration) error
}

// newRateLimiter returns a limiter that admits up to rate requests per second
// with the given burst. A rate <= 0 yields a nil limiter (unlimited).
func newRateLimiter(rate float64, burst int) *rateLimiter {
	if rate <= 0 {
		return nil
	}
	if burst < 1 {
		burst = 1
	}
	return &rateLimiter{
		tokens:  float64(burst),
		burst:   float64(burst),
		rate:    rate,
		last:    time.Now(),
		nowFn:   time.Now,
		sleepFn: sleepCtx,
	}
}

// Wait blocks until a token is available or ctx is done. A nil limiter returns
// immediately.
func (r *rateLimiter) Wait(ctx context.Context) error {
	if r == nil {
		return nil
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		wait := r.reserve()
		if wait <= 0 {
			return nil
		}
		if err := r.sleepFn(ctx, wait); err != nil {
			return err
		}
	}
}

// reserve refills the bucket, and if a token is available consumes it and
// returns 0. Otherwise it returns how long the caller should wait before a
// token becomes available.
func (r *rateLimiter) reserve() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.nowFn()
	if elapsed := now.Sub(r.last).Seconds(); elapsed > 0 {
		r.tokens += elapsed * r.rate
		if r.tokens > r.burst {
			r.tokens = r.burst
		}
		r.last = now
	}

	if r.tokens >= 1 {
		r.tokens--
		return 0
	}

	deficit := 1 - r.tokens
	return time.Duration(deficit / r.rate * float64(time.Second))
}

// sleepCtx sleeps for d or until ctx is done, whichever comes first.
func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
