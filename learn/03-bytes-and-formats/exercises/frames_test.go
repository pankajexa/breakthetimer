package frames

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"testing"

	"breakthetimer/relay/wire"
)

func TestParsePKT(t *testing.T) {
	// "PKT", version 2, length 3, payload "abc", checksum 0x61+0x62+0x63 = 0x126
	good, _ := hex.DecodeString("504b5402" + "0003" + "616263" + "00000126")
	p, err := ParsePKT(good)
	if err != nil {
		t.Fatalf("valid packet: %v", err)
	}
	if p.Version != 2 || string(p.Payload) != "abc" || p.Checksum != 0x126 {
		t.Fatalf("valid packet parsed wrong: %+v", p)
	}

	bad := func(h string) []byte { b, _ := hex.DecodeString(h); return b }
	cases := []struct {
		name string
		b    []byte
		want error
	}{
		{"short", good[:5], ErrShort},
		{"magic", bad("504b5502" + "0003" + "616263" + "00000126"), ErrMagic},
		{"version", bad("504b5401" + "0003" + "616263" + "00000126"), ErrVersion},
		{"length", bad("504b5402" + "0004" + "616263" + "00000126"), ErrLength},
		{"checksum", bad("504b5402" + "0003" + "616263" + "00000127"), ErrChecksum},
	}
	for _, c := range cases {
		if _, err := ParsePKT(c.b); !errors.Is(err, c.want) {
			t.Errorf("%s: got error %v, want %v", c.name, err, c.want)
		}
	}
}

func TestFrameCounter(t *testing.T) {
	for _, ctr := range []uint64{1, 7, 133, 1 << 40} {
		var nonce [wire.NonceSize]byte
		binary.BigEndian.PutUint32(nonce[:4], 1001)
		binary.BigEndian.PutUint64(nonce[4:], ctr)
		frame, err := wire.Encode(wire.Frame{Version: wire.Version, NodeID: 1001, Nonce: nonce, Sealed: make([]byte, 40)})
		if err != nil {
			t.Fatal(err)
		}
		got, err := FrameCounter(frame)
		if err != nil {
			t.Fatalf("counter %d: %v", ctr, err)
		}
		if got != ctr {
			t.Fatalf("got counter %d, want %d", got, ctr)
		}
	}
}
