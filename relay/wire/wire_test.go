package wire

import (
	"bytes"
	"errors"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	f := Frame{Version: Version, NodeID: 0xA1B2C3D4, Sealed: []byte("sealed-bytes-and-a-tag-000000000")}
	copy(f.Nonce[:], []byte("0123456789ab"))
	b, err := Encode(f)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.NodeID != f.NodeID || got.Nonce != f.Nonce || !bytes.Equal(got.Sealed, f.Sealed) {
		t.Fatalf("round trip mismatch: %+v vs %+v", got, f)
	}
	if !bytes.Equal(got.Header(), Header(f.NodeID)) {
		t.Fatalf("header mismatch")
	}
}

func TestDecodeErrors(t *testing.T) {
	good, _ := Encode(Frame{Version: Version, NodeID: 7, Sealed: make([]byte, 20)})
	cases := []struct {
		name string
		b    []byte
		want error
	}{
		{"short", good[:5], ErrShort},
		{"magic", append([]byte("XX"), good[2:]...), ErrMagic},
		{"version", append(append([]byte{}, good[:2]...), append([]byte{9}, good[3:]...)...), ErrVersion},
		{"length", good[:len(good)-1], ErrLength},
	}
	for _, c := range cases {
		if _, err := Decode(c.b); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}
