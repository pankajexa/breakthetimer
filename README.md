# Break the Timer

A weekend challenge. You'll learn enough Go and cryptography to read
encrypted traffic from a real-looking system without its key, then explain
how you did it.

**Start here → [`start-here/README.md`](start-here/README.md)**

| Phase | Folder | What's in it |
|---|---|---|
| 0. Start here | [`start-here/`](start-here/README.md) | What to expect, the rules, how we assess |
| 1. Learn | [`learn/`](learn/README.md) | Six short modules with exercises |
| 2. Challenge | [`challenge/`](challenge/README.md) | Two stages |
| 3. Explain | [`explain/`](explain/README.md) | Notes, a 5-minute recording, and submitting |

Check your progress at any time:

```
go run ./cmd/check
```

## What's where

| Path | What it is |
|---|---|
| `relay/`, `cmd/relayd/` | The system you'll be attacking. Read it; don't change it. |
| `challenge/` | Stage briefs, recorded traffic, and the locked stages |
| `learn/` | Learning modules and exercises |
| `solutions/` | Your code goes here |
| `cmd/unlock`, `cmd/check` | Tools for unlocking stages and checking progress |
| `kit/` | The code behind those tools |
| `course.json` | The list of modules, in order (used by `cmd/check`) |

You need Go 1.24 or newer, and git.
