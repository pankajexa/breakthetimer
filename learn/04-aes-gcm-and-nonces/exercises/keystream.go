// Package keystream holds the exercises for Learn 04.
//
//	go test ./learn/04-aes-gcm-and-nonces/...
package keystream

// TagSize is the length of the AES-GCM authentication tag at the end of
// every sealed message.
const TagSize = 16

// Exercise 1: XOR returns a[i] ^ b[i] for every i up to the shorter length.
func XOR(a, b []byte) []byte {
	// TODO
	return nil
}

// Exercise 2: c1 and c2 are two AES-GCM outputs (ciphertext followed by the
// 16-byte tag) sealed with the SAME key and the SAME nonce. You know p1, the
// plaintext of c1. Return as much of p2, the plaintext of c2, as you can.
//
// You don't have the key, and you don't need it.
func Recover(c1, p1, c2 []byte) []byte {
	// TODO
	return nil
}
