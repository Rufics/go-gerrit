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
//
// Admission is reservation-based: a caller takes its token immediately, which
// may drive the balance negative, and then sleeps until that token would have
// been refilled. Concurrent waiters therefore each get a distinct slot and wake
// once, in arrival order, instead of all waking together and racing for the
// same token (the thundering-herd problem of a check-then-sleep loop). A
// waiter whose context ends before its slot returns the token.
type rateLimiter struct {
	mu      sync.Mutex
	tokens  float64   // available tokens; negative means reserved ahead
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

// Wait blocks until the caller's reserved token is due or ctx is done. A nil
// limiter returns immediately.
func (r *rateLimiter) Wait(ctx context.Context) error {
	if r == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	wait := r.reserve()
	if wait <= 0 {
		return nil
	}
	if err := r.sleepFn(ctx, wait); err != nil {
		r.refund()
		return err
	}
	return nil
}

// reserve refills the bucket and takes one token. It returns 0 when the token
// was available, otherwise how long the caller must wait for it to be refilled.
func (r *rateLimiter) reserve() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.refillLocked()
	r.tokens--
	if r.tokens >= 0 {
		return 0
	}
	return time.Duration(-r.tokens / r.rate * float64(time.Second))
}

// refund returns a reserved token that will not be used (the waiter gave up).
func (r *rateLimiter) refund() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refillLocked()
	r.tokens++
	if r.tokens > r.burst {
		r.tokens = r.burst
	}
}

func (r *rateLimiter) refillLocked() {
	now := r.nowFn()
	if elapsed := now.Sub(r.last).Seconds(); elapsed > 0 {
		r.tokens += elapsed * r.rate
		if r.tokens > r.burst {
			r.tokens = r.burst
		}
		r.last = now
	}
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
