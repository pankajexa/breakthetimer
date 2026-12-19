# 06 Code, logs and history (40 min)

## Why this matters

Real security work is mostly reading: code someone else wrote, logs a system
left behind, and the git history that explains how it got that way. The
challenge gives you all three. Learning to use them is more useful than any
single trick.

## Concepts

### 1. Reading an unfamiliar codebase

Don't read files top to bottom. Start where the program starts
(`cmd/relayd/main.go`) and **follow one piece of data** from where it's
created to where it leaves the system. Draw it as boxes and arrows as you go.

### 2. Logs are evidence

A log tells you what *actually happened*, which isn't always what the code
suggests. For every log, ask:

- **What time zone are the timestamps in?** Look for `TZ` in the environment
  or config. Two sources in different zones can look hours apart when they're
  describing the same moment.
- **When did the program start, stop or crash?** Restarts matter a lot for
  anything that keeps state in memory.
- **What links a log line to other evidence?** Byte counts, sequence numbers
  and timestamps.

### 3. Git is a time machine

```
git log --oneline                     # every commit, newest first
git log --oneline -- relay/seal       # only commits that touched relay/seal
git show <hash>                       # what one commit changed, and why
git show <hash>:relay/seal/seal.go    # a file exactly as it was at that commit
git blame relay/seal/seal.go          # who last changed each line
```

### 4. Build IDs

Programs are often stamped with the commit they were built from (see the
`-ldflags` comment in `cmd/relayd/main.go`). A build id in a log tells you
**exactly which code was running**, and that may not be the code you're
looking at now.

### 5. Passing tests aren't proof

A test checks what its author thought to check. Read `relay/seal/seal_test.go`
and ask what it does *not* test.

## Ask your AI

- "Help me draw how a heartbeat travels from `node.Heartbeat` to the bytes on
  the wire."
- "Explain `git show <hash>:path` and when I'd use it."

## Warm-up

Answer these in the **Warm-up** section of your `NOTES.md`, in your own words.
They aren't checked automatically, but they set you up for the challenge.

1. Which functions does a heartbeat pass through on its way to the wire, in
   order?
2. How does the relay pick each frame's nonce? What happens to that when the
   process restarts?
3. How many commits changed `relay/seal/seal.go`? In one line each, what did
   each change do?
4. What time zone is relay-01's log in, and how do you know?
5. What does `TestNonceUnique` prove, and what doesn't it prove?

## Checkpoint

You can explain:

- How to find out exactly which code a running node was built from.
- Why the time zone of a log matters.
