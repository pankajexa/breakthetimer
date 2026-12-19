# Challenge

## The situation

Tickwork runs timed coding assessments. Every candidate's timer app reports
to a relay node, and the relay encrypts everything with AES-256-GCM before
sending it on to HQ. The relay's source code is in this repo (`relay/` and
`cmd/relayd/`).

We recorded some of that encrypted traffic. Your job is to read it anyway.

## Stages

| Stage | Folder | Opens with | Suggested time |
|---|---|---|---|
| 1 | [`stage1/`](stage1/BRIEF.md) | already open | Saturday, ~2 h |
| 2 | `stage2/` | your Stage 1 answer | Sunday, ~2–3 h |
| Bonus | `bonus/` | your Stage 2 answer | if you get there |

Every answer looks like `tock-xxxxx-xxxxx-xxxxx-xxxxx-xxxxx`.

## Unlocking a stage

Run this from the repo root:

```
go run ./cmd/unlock 2 "<your stage 1 answer>"
```

It decrypts `challenge/stage2.enc` into `challenge/stage2/`. There is no key
anywhere in this repo; the answer is the only way in. You may commit the
unlocked folders.

## What to hand in for each stage

- **`solutions/stageN/`**: a Go program (standard library only) so that
  `go run ./solutions/stageN` prints the answer, working only from files in
  this repo. You can import the relay's own packages.
- **Your notes** in `NOTES.md`: what you tried first, what worked, what
  didn't, and why.

`go run ./cmd/check` tells you whether your solution's output actually opens
the next stage.

## If you get stuck

Getting stuck is part of it; Stage 2 is meant to be hard. Write down what you
tried and what you think is going on, commit, and keep going. A clear account
of where you got stuck, and why, counts in your favour.
