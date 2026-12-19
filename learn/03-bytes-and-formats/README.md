# 03 Bytes and formats (40 min)

## Why this matters

The relay doesn't send JSON over the network. It sends *frames*: fixed-layout
binary messages. To attack the traffic, you have to be able to point at any
byte and say what it is.

## Concepts

### 1. Hex

A byte is 0–255, written as two hex digits: `0x00`–`0xff`. So the hex string
`544b01` is three bytes, `54 4b 01`, which as text is `T`, `K` and a byte with
value 1. In Go, `encoding/hex` converts both ways.

### 2. Endianness

A number bigger than one byte has to be split across bytes. **Big-endian**
puts the most significant byte first, which is also called network order:
`0x000003e9` is bytes `00 00 03 e9` and means 1001. Go does this for you:

```go
n := binary.BigEndian.Uint32(b[4:8])
```

### 3. Layout tables

Binary formats are usually documented as a table of offset, size and field.
Read one by slicing:

```
offset  size  field
0       2     magic "TK"
2       1     version
4       4     node id        →  b[4:8]
```

### 4. Length-prefixed fields

When a field has variable length, the format first stores how long it is.
Read the length, then slice exactly that many bytes, and check that the total
adds up.

## Ask your AI

- "Explain big-endian vs little-endian with a drawing."
- "Walk me through the frame layout in `relay/wire/wire.go`."

## Exercise

[`exercises/frames.go`](exercises/frames.go) has two TODOs:

1. Parse a made-up `PKT` format, checking every field.
2. Read the nonce counter out of a relay frame, by hand, without using the
   `wire` package. The test compares your answer with `wire.Decode`.

```
go test ./learn/03-bytes-and-formats/...
```

**By hand, no code:** take the first line of
`challenge/stage1/capture/relay-01.jsonl`. Using the table in
`relay/wire/wire.go`, find the node id and the nonce in the hex. What does
the last part of the nonce look like? Now look at the second line.

## Checkpoint

You can explain:

- Where the nonce sits inside a relay frame, and what its two parts are.
- What changes in the nonce from one frame to the next.
