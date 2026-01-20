// Package ratelimit implements a per-key token bucket.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter allows up to Burst events at once and refills at PerSecond.
type Limiter struct {
	mu        sync.Mutex
	perSecond float64
	burst     float64
	buckets   map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

// New returns a Limiter.
func New(perSecond float64, burst int) *Limiter {
	return &Limiter{
		perSecond: perSecond,
		burst:     float64(burst),
		buckets:   make(map[string]*bucket),
	}
}

// Allow reports whether key may send one more event at time now.
func (l *Limiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	if elapsed < 0 {
		// Wall clock stepped backwards (NTP). Don't refill, and don't let
		// a negative elapsed drain the bucket either.
		elapsed = 0
	}
	b.tokens += elapsed * l.perSecond
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Forget drops state for keys idle since before cutoff.
func (l *Limiter) Forget(cutoff time.Time) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for k, b := range l.buckets {
		if b.last.Before(cutoff) {
			delete(l.buckets, k)
			n++
		}
	}
	return n
}
