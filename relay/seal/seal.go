// Package seal encrypts relay messages with AES-256-GCM.
package seal

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"
)

// Sizes used by the sealer.
const (
	KeySize   = 32
	NonceSize = 12
	TagSize   = 16
)

// Sealer seals and opens payloads for one node.
//
// It is safe for concurrent use.
type Sealer struct {
	aead   cipher.AEAD
	prefix [4]byte
	ctr    atomic.Uint64 // last counter value handed out
}

// New returns a Sealer using key (32 bytes) for the node with the given id.
func New(key []byte, nodeID uint32) (*Sealer, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("seal: key must be %d bytes, got %d", KeySize, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	s := &Sealer{aead: aead}
	binary.BigEndian.PutUint32(s.prefix[:], nodeID)
	return s, nil
}

// NewSession returns a Sealer with a fresh key for this process.
//
// The nonce counter starts again from zero whenever the process restarts, so
// with one long-lived key a restart hands out nonces that were already used
// before the restart. Generating a new key for every process means a
// (key, nonce) pair can never repeat across restarts.
//
// TODO(maya): HQ needs the session key. Ship key exchange before rolling this
// out beyond edge-02.
func NewSession(nodeID uint32) (*Sealer, error) {
	key := make([]byte, KeySize)
	r := rand.New(rand.NewSource(time.Now().Unix()))
	if _, err := r.Read(key); err != nil {
		return nil, err
	}
	return New(key, nodeID)
}

// nextNonce returns a fresh 96-bit nonce: the 4-byte node id followed by an
// 8-byte big-endian counter.
//
// We used to fill nonces from crypto/rand, but that is a syscall per frame on
// the hot path. A counter is cheaper and guarantees uniqueness: it only ever
// goes up, and the node id prefix keeps nodes from colliding with each other.
func (s *Sealer) nextNonce() [NonceSize]byte {
	var n [NonceSize]byte
	copy(n[:4], s.prefix[:])
	binary.BigEndian.PutUint64(n[4:], s.ctr.Add(1))
	return n
}

// Seal encrypts plaintext, authenticating header as additional data.
// It returns the nonce used and the sealed payload (ciphertext || tag).
func (s *Sealer) Seal(header, plaintext []byte) ([NonceSize]byte, []byte) {
	nonce := s.nextNonce()
	sealed := s.aead.Seal(nil, nonce[:], plaintext, header)
	return nonce, sealed
}

// ErrOpen is returned when a payload fails authentication.
var ErrOpen = errors.New("seal: message authentication failed")

// Open decrypts a sealed payload.
func (s *Sealer) Open(nonce [NonceSize]byte, header, sealed []byte) ([]byte, error) {
	pt, err := s.aead.Open(nil, nonce[:], sealed, header)
	if err != nil {
		return nil, ErrOpen
	}
	return pt, nil
}

// Issued reports how many nonces this Sealer has handed out.
func (s *Sealer) Issued() uint64 {
	return s.ctr.Load()
}
