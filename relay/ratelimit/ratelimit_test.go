package ratelimit

import (
	"testing"
	"time"
)

func TestBurstThenRefill(t *testing.T) {
	l := New(2, 3)
	t0 := time.Unix(1_700_000_000, 0)
	for i := 0; i < 3; i++ {
		if !l.Allow("c", t0) {
			t.Fatalf("event %d should be allowed", i)
		}
	}
	if l.Allow("c", t0) {
		t.Fatal("4th event at t0 should be limited")
	}
	if !l.Allow("c", t0.Add(600*time.Millisecond)) {
		t.Fatal("should refill ~1.2 tokens after 600ms")
	}
}

func TestClockBackwards(t *testing.T) {
	l := New(1, 1)
	t0 := time.Unix(1_700_000_000, 0)
	if !l.Allow("c", t0) {
		t.Fatal("first event should be allowed")
	}
	if l.Allow("c", t0.Add(-time.Hour)) {
		t.Fatal("clock going backwards must not grant tokens")
	}
	if !l.Allow("c", t0.Add(-time.Hour+time.Second)) {
		t.Fatal("should refill normally after the step")
	}
}

func TestForget(t *testing.T) {
	l := New(1, 1)
	t0 := time.Unix(1_700_000_000, 0)
	l.Allow("a", t0)
	l.Allow("b", t0.Add(time.Minute))
	if n := l.Forget(t0.Add(30 * time.Second)); n != 1 {
		t.Fatalf("forgot %d keys, want 1", n)
	}
}
