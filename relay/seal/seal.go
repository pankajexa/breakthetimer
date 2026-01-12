// Package seal encrypts relay messages with AES-256-GCM.
package seal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"sync/atomic"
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
	ctr    atomic.Uint64 // nonces handed out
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

// nextNonce returns a fresh 96-bit nonce: the 4-byte node id followed by 8
// random bytes.
func (s *Sealer) nextNonce() [NonceSize]byte {
	var n [NonceSize]byte
	copy(n[:4], s.prefix[:])
	if _, err := rand.Read(n[4:]); err != nil {
		panic("seal: crypto/rand failed: " + err.Error())
	}
	s.ctr.Add(1)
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
