// Package frames holds the exercises for Learn 03.
//
//	go test ./learn/03-bytes-and-formats/...
package frames

import "errors"

// Exercise 1: the PKT format (made up for this exercise).
//
//	offset  size  field
//	0       3     magic "PKT"
//	3       1     version, must be 2
//	4       2     n = payload length, big-endian
//	6       n     payload
//	6+n     4     checksum = sum of all payload bytes, as a big-endian uint32
//
// A valid packet is exactly 10+n bytes long.

// Packet is a parsed PKT.
type Packet struct {
	Version  uint8
	Payload  []byte
	Checksum uint32
}

// Errors ParsePKT should return (wrap or return them directly).
var (
	ErrShort    = errors.New("pkt: too short")
	ErrMagic    = errors.New("pkt: bad magic")
	ErrVersion  = errors.New("pkt: bad version")
	ErrLength   = errors.New("pkt: length does not match")
	ErrChecksum = errors.New("pkt: bad checksum")
)

// ErrNotImplemented is returned by the stubs until you write them.
var ErrNotImplemented = errors.New("not implemented yet")

// ParsePKT parses one packet and checks every field.
func ParsePKT(b []byte) (Packet, error) {
	// TODO
	return Packet{}, ErrNotImplemented
}

// Exercise 2: FrameCounter returns the counter part of a relay frame's
// nonce. Use the layout table in relay/wire/wire.go and the nonce layout in
// relay/seal/seal.go.
//
// Do it by hand with slicing and encoding/binary. Don't call the wire
// package; the test does that to check your answer.
func FrameCounter(frame []byte) (uint64, error) {
	// TODO
	return 0, ErrNotImplemented
}
