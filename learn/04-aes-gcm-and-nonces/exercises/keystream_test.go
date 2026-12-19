package keystream

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"testing"
)

func newGCM(t *testing.T) cipher.AEAD {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	return gcm
}

func TestXOR(t *testing.T) {
	got := XOR([]byte{0xff, 0x0f, 0xaa, 0x01}, []byte{0x0f, 0x0f, 0x55})
	want := []byte{0xf0, 0x00, 0xff}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestRecover(t *testing.T) {
	gcm := newGCM(t)
	nonce := make([]byte, gcm.NonceSize()) // the same nonce, used twice: the bug
	p1 := []byte(`{"status":"ok","note":"this message is completely predictable"}`)
	p2 := []byte(`meet at the usual place at nine`)
	c1 := gcm.Seal(nil, nonce, p1, nil)
	c2 := gcm.Seal(nil, nonce, p2, nil)

	if got := Recover(c1, p1, c2); !bytes.Equal(got, p2) {
		t.Fatalf("recovered %q, want %q", got, p2)
	}
}

func TestRecoverLongerSecret(t *testing.T) {
	gcm := newGCM(t)
	nonce := make([]byte, gcm.NonceSize())
	p1 := []byte(`short known text`)
	p2 := []byte(`a secret that is longer than the known text`)
	c1 := gcm.Seal(nil, nonce, p1, nil)
	c2 := gcm.Seal(nil, nonce, p2, nil)

	got := Recover(c1, p1, c2)
	if !bytes.Equal(got, p2[:len(p1)]) {
		t.Fatalf("recovered %q, want the first %d bytes: %q", got, len(p1), p2[:len(p1)])
	}
}

// This one already passes. Read it: it shows what the tag is for.
func TestTagCatchesTampering(t *testing.T) {
	gcm := newGCM(t)
	nonce := make([]byte, gcm.NonceSize())
	sealed := gcm.Seal(nil, nonce, []byte("pay alice 10"), []byte("header"))

	if _, err := gcm.Open(nil, nonce, sealed, []byte("header")); err != nil {
		t.Fatal("untouched message should open")
	}
	tampered := append([]byte{}, sealed...)
	tampered[0] ^= 1
	if _, err := gcm.Open(nil, nonce, tampered, []byte("header")); err == nil {
		t.Fatal("a changed ciphertext must be rejected")
	}
	if _, err := gcm.Open(nil, nonce, sealed, []byte("other header")); err == nil {
		t.Fatal("a changed header (additional data) must be rejected")
	}
}
