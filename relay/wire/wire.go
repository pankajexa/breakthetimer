// Package wire encodes sealed frames for the upstream link.
//
// Frame layout (all integers big-endian):
//
//	offset  size  field
//	0       2     magic "TK"
//	2       1     version (1)
//	3       1     flags (reserved, 0)
//	4       4     node id
//	8       12    nonce
//	20      2     n = length of sealed payload
//	22      n     sealed payload: ciphertext || 16-byte GCM tag
//
// The first 8 bytes (magic, version, flags, node id) are the frame header.
// The header is authenticated as GCM additional data but not encrypted.
package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Sizes of the fixed parts of a frame.
const (
	HeaderSize = 8
	NonceSize  = 12
	prefixSize = HeaderSize + NonceSize + 2
	MaxSealed  = 1<<16 - 1
	Version    = 1
)

var magic = [2]byte{'T', 'K'}

// Frame is a decoded frame.
type Frame struct {
	Version uint8
	Flags   uint8
	NodeID  uint32
	Nonce   [NonceSize]byte
	Sealed  []byte
}

// Header returns the 8-byte header for a frame from nodeID.
func Header(nodeID uint32) []byte {
	h := make([]byte, HeaderSize)
	h[0], h[1] = magic[0], magic[1]
	h[2] = Version
	h[3] = 0
	binary.BigEndian.PutUint32(h[4:8], nodeID)
	return h
}

// Header returns the frame's header bytes (used as additional data).
func (f Frame) Header() []byte {
	h := Header(f.NodeID)
	h[2] = f.Version
	h[3] = f.Flags
	return h
}

// Encode serializes f.
func Encode(f Frame) ([]byte, error) {
	if len(f.Sealed) > MaxSealed {
		return nil, fmt.Errorf("wire: sealed payload too large (%d bytes)", len(f.Sealed))
	}
	b := make([]byte, 0, prefixSize+len(f.Sealed))
	b = append(b, f.Header()...)
	b = append(b, f.Nonce[:]...)
	b = binary.BigEndian.AppendUint16(b, uint16(len(f.Sealed)))
	b = append(b, f.Sealed...)
	return b, nil
}

// Errors returned by Decode.
var (
	ErrShort   = errors.New("wire: frame too short")
	ErrMagic   = errors.New("wire: bad magic")
	ErrVersion = errors.New("wire: unsupported version")
	ErrLength  = errors.New("wire: length mismatch")
)

// Decode parses one frame. b must contain exactly one frame.
func Decode(b []byte) (Frame, error) {
	var f Frame
	if len(b) < prefixSize {
		return f, ErrShort
	}
	if b[0] != magic[0] || b[1] != magic[1] {
		return f, ErrMagic
	}
	f.Version = b[2]
	if f.Version != Version {
		return f, ErrVersion
	}
	f.Flags = b[3]
	f.NodeID = binary.BigEndian.Uint32(b[4:8])
	copy(f.Nonce[:], b[8:20])
	n := int(binary.BigEndian.Uint16(b[20:22]))
	if len(b)-prefixSize != n {
		return f, ErrLength
	}
	f.Sealed = append([]byte(nil), b[22:]...)
	return f, nil
}
