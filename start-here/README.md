# Start here

Read this whole page before you touch any code. It takes about 10 minutes.

## What this is

A weekend challenge in four phases:

| Phase | What you do | Time |
|---|---|---|
| **0. Start here** | Read this page | 10 min |
| **1. Learn** | Six short modules: Go, bytes, AES-GCM, randomness, reading a codebase | ~3½ h |
| **2. Challenge** | Two stages: decrypt traffic from a real-looking system without the key | ~4 h |
| **3. Explain** | Write your notes, record a 5-minute walkthrough, submit | ~45 min |

**Suggested schedule**

- **Saturday:** Start here, Learn 01–04, then Stage 1.
- **Sunday:** Learn 05–06, Stage 2, then Explain.

Plan on **4–5 hours a day, and no more.** If you run out of time, stop and
explain where you got to. That is a fine outcome.

**Deadline: Monday 10 PM IST.** You submit by emailing your repo as a single
file (details in [`explain/`](../explain/README.md)).

## You don't need to know Go or cryptography

The Learn modules teach what you need. Each one ends with a small exercise you
can check yourself. The exercises aren't graded; they're there so you can see
whether something clicked.

## Use AI as much as you like

Use any AI tools you want, as much as you want. We assume you will.

Here is the catch: **what we assess is you, not your AI.** At the end you will
record a 5-minute walkthrough explaining what you did, how your solution works
and why, in your own words, without AI help. If you're shortlisted, expect to
be asked about it again.

So treat your AI as a tutor and a pair programmer, not a ghostwriter. Make it
explain anything you don't understand. Before you move on from a piece of
code, make sure you could explain it to a friend.

## What we look at

| What | Weight | How |
|---|---|---|
| Your walkthrough recording | 35% | Can you explain the bug, your solution and your decisions? |
| Stage 1 solution | 15% | `go run ./solutions/stage1` prints the right answer |
| Stage 2 solution | 20% | `go run ./solutions/stage2` prints the right answer |
| Notes and commit history | 20% | Does `NOTES.md` match what you actually did? |
| Code | 10% | Readable Go, standard library only, runs from a clean clone |

## Rules

1. **Work alone.** Don't share answers or code with other candidates.
2. **Go, standard library only** for your solutions.
3. **Commit as you go.** Don't squash or rewrite history. We read it.
4. **Keep your work private.** Clone this repo; don't fork it. Never push your
   work anywhere public.
5. **Be honest in your notes.** "I got stuck here, and this is what I tried" is
   worth more than a solution you can't explain.

## Before you start

- [ ] Clone this repo (don't fork it).
- [ ] Open the repo in your editor and your AI tool.
- [ ] Go to [`learn/01-setup`](../learn/01-setup/README.md).

You can check your progress at any point with:

```
go run ./cmd/check
```
