# Stage 1: relay-01

On 9 February 2026 we recorded four hours of traffic from relay-01 to HQ.
Everything is in this folder, and every timestamp is in UTC:

- `capture/relay-01.jsonl`: every frame relay-01 sent upstream, one per line,
  as seen on the wire
- `logs/relay-01.log`: relay-01's own log for the same period. Each frame in
  the capture has a matching log line a few milliseconds earlier.
- `deploy/relay-01.json` and `deploy/relay-01.env`: how relay-01 was
  deployed (the key is redacted)

## Your goal

At about **10:02 UTC**, ops sent a note through relay-01. In the log it's the
line that says `note relayed`. The note contains your Stage 1 answer
(`tock-…`).

We never had the key. Decrypt the note anyway.

## Where to start

Two questions get you most of the way:

1. How does the relay choose the nonce for each frame? (`relay/seal`)
2. What happened to relay-01 during the recording? (the log)

Learn modules 04 and 06 cover the ideas you'll need.

## Deliverable

`solutions/stage1/`, so that `go run ./solutions/stage1` prints the answer.
