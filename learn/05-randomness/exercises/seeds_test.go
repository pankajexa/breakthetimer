package seeds

import (
	"bytes"
	"math/rand"
	"testing"
	"time"
)

func TestSameSeed(t *testing.T) {
	a, b := SameSeed(42, 32)
	if len(a) != 32 || len(b) != 32 {
		t.Fatalf("want 32 bytes each, got %d and %d", len(a), len(b))
	}
	if !bytes.Equal(a, b) {
		t.Fatal("the same seed should give the same bytes")
	}
	c, _ := SameSeed(43, 32)
	if bytes.Equal(a, c) {
		t.Fatal("different seeds should give different bytes")
	}
}

func TestFindSeed(t *testing.T) {
	// A "key" made the classic wrong way, at some second in a 10-minute window.
	windowStart := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC).Unix()
	secret := windowStart + 377
	key := make([]byte, 32)
	rand.New(rand.NewSource(secret)).Read(key)

	start := time.Now()
	got, ok := FindSeed(key, windowStart, windowStart+600)
	if !ok || got != secret {
		t.Fatalf("got seed %d (found=%v), want %d", got, ok, secret)
	}
	t.Logf("found the seed in %v after trying at most 600 guesses", time.Since(start))

	if _, ok := FindSeed(key, windowStart+400, windowStart+600); ok {
		t.Fatal("seed is outside this range; FindSeed should return false")
	}
}
