package seal

import (
	"bytes"
	"testing"
)

func testKey() []byte {
	k := make([]byte, KeySize)
	for i := range k {
		k[i] = byte(i * 7)
	}
	return k
}

func TestSealOpen(t *testing.T) {
	s, err := New(testKey(), 42)
	if err != nil {
		t.Fatal(err)
	}
	hdr := []byte("TK\x01\x00\x00\x00\x00\x2a")
	pt := []byte(`{"type":"hb"}`)
	nonce, sealed := s.Seal(hdr, pt)
	if len(sealed) != len(pt)+TagSize {
		t.Fatalf("sealed length %d, want %d", len(sealed), len(pt)+TagSize)
	}
	got, err := s.Open(nonce, hdr, sealed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, pt) {
		t.Fatalf("got %q", got)
	}
}

func TestOpenRejectsTamperedHeader(t *testing.T) {
	s, _ := New(testKey(), 42)
	nonce, sealed := s.Seal([]byte("header-a"), []byte("hello"))
	if _, err := s.Open(nonce, []byte("header-b"), sealed); err == nil {
		t.Fatal("expected authentication failure")
	}
}

// Nonces must never repeat for a given key.
func TestNonceUnique(t *testing.T) {
	s, _ := New(testKey(), 42)
	seen := make(map[[NonceSize]byte]bool)
	for i := 0; i < 100_000; i++ {
		n := s.nextNonce()
		if seen[n] {
			t.Fatalf("nonce repeated after %d calls", i)
		}
		seen[n] = true
	}
}

func TestNodePrefix(t *testing.T) {
	a, _ := New(testKey(), 1)
	b, _ := New(testKey(), 2)
	if a.nextNonce() == b.nextNonce() {
		t.Fatal("different nodes produced the same nonce")
	}
}
