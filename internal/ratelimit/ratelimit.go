package ratelimit

import (
	"sync"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/hook"
)

// Limiter is a per-key token bucket. Keys are typically user IDs or client IPs.
type Limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64 // tokens refilled per second
	burst   int     // bucket capacity (and initial tokens)
	now     func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

// New creates a limiter allowing `events` per `per` duration, with a burst
// capacity of `burst` events. For a strict window, set burst == events.
func New(events int, per time.Duration, burst int) *Limiter {
	if events <= 0 || per <= 0 || burst <= 0 {
		panic("ratelimit: events, per and burst must be positive")
	}
	return &Limiter{
		buckets: make(map[string]*bucket),
		rate:    float64(events) / per.Seconds(),
		burst:   burst,
		now:     time.Now,
	}
}

// Allow consumes one token for key, reporting whether the action is permitted.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= 10000 {
			l.pruneLocked(now)
		}
		b = &bucket{tokens: float64(l.burst), last: now}
		l.buckets[key] = b
	}

	elapsed := now.Sub(b.last).Seconds()
	b.tokens = min(float64(l.burst), b.tokens+elapsed*l.rate)
	b.last = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (l *Limiter) pruneLocked(now time.Time) {
	idleLimit := time.Duration(float64(l.burst)/l.rate*float64(time.Second)) * 10
	for k, b := range l.buckets {
		if now.Sub(b.last) > idleLimit {
			delete(l.buckets, k)
		}
	}
}

// Middleware returns a PocketBase route middleware that rate-limits per
// authenticated user (falling back to client IP).
func Middleware(l *Limiter) *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id: "rateLimit",
		Func: func(e *core.RequestEvent) error {
			key := e.RealIP()
			if e.Auth != nil {
				key = "user:" + e.Auth.Id
			}
			if !l.Allow(key) {
				return e.TooManyRequestsError("Too many requests - slow down.", nil)
			}
			return e.Next()
		},
	}
}
