// Package metrics keeps a few process-wide counters and renders them in a
// Prometheus-ish text format.
package metrics

import (
	"fmt"
	"io"
	"sort"
	"sync"
	"sync/atomic"
)

// Registry holds named counters.
type Registry struct {
	mu       sync.RWMutex
	counters map[string]*atomic.Uint64
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{counters: make(map[string]*atomic.Uint64)}
}

// Add increments counter name by delta, creating it if needed.
func (r *Registry) Add(name string, delta uint64) {
	r.mu.RLock()
	c, ok := r.counters[name]
	r.mu.RUnlock()
	if !ok {
		r.mu.Lock()
		if c, ok = r.counters[name]; !ok {
			c = new(atomic.Uint64)
			r.counters[name] = c
		}
		r.mu.Unlock()
	}
	c.Add(delta)
}

// Inc increments counter name by one.
func (r *Registry) Inc(name string) { r.Add(name, 1) }

// Get returns the current value of counter name.
func (r *Registry) Get(name string) uint64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if c, ok := r.counters[name]; ok {
		return c.Load()
	}
	return 0
}

// WriteTo renders all counters, sorted by name.
func (r *Registry) WriteTo(w io.Writer) (int64, error) {
	r.mu.RLock()
	names := make([]string, 0, len(r.counters))
	for n := range r.counters {
		names = append(names, n)
	}
	r.mu.RUnlock()
	sort.Strings(names)

	var total int64
	for _, n := range names {
		k, err := fmt.Fprintf(w, "relay_%s %d\n", n, r.Get(n))
		total += int64(k)
		if err != nil {
			return total, err
		}
	}
	return total, nil
}
