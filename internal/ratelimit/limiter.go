package ratelimit

import (
	"context"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type Limiter struct {
	mu      sync.Mutex
	visitor map[string]*visitor
	limit   rate.Limit
	burst   int
}

func New(limit rate.Limit, burst int) *Limiter {
	return &Limiter{
		visitor: make(map[string]*visitor),
		limit:   limit,
		burst:   burst,
	}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	v, exitsts := l.visitor[key]

	if !exitsts {
		v = &visitor{
			limiter: rate.NewLimiter(l.limit, l.burst),
		}

		l.visitor[key] = v
	}

	v.lastSeen = time.Now()

	return v.limiter.Allow()
}

func (l *Limiter) Cleanup() {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	for key, v := range l.visitor {
		if now.Sub(v.lastSeen) > 10*time.Minute {
			delete(l.visitor, key)
		}
	}
}

func (l *Limiter) RunCleanup(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			l.Cleanup()
		}
	}
}
