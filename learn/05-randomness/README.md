# 05 Randomness (30 min)

## Why this matters

Keys and nonces have to be unpredictable. Go has two random number packages,
and only one of them is safe for secrets. Mixing them up is one of the most
common crypto bugs in real code.

## Concepts

### 1. Two packages

| Package | What it is | Use it for |
|---|---|---|
| `crypto/rand` | Unpredictable bytes from the operating system | Keys, nonces, tokens, passwords: anything secret |
| `math/rand` | A **pseudo**-random generator: a formula that produces a sequence from a starting number, the **seed** | Simulations, games, shuffling, jitter. Never secrets. |

### 2. Same seed, same sequence

```go
r := rand.New(rand.NewSource(42))
```

Every program, on every machine, forever, that seeds `math/rand` with 42 gets
exactly the same "random" bytes. That's useful for reproducible simulations,
and fatal for keys. **If you know the seed, you know everything the generator
will ever produce.**

### 3. Guessable seeds

A classic mistake is seeding with the clock:

```go
rand.New(rand.NewSource(time.Now().Unix()))
```

`time.Now().Unix()` is the number of seconds since 1970. If you know roughly
when a program started, you know the seed to within a few seconds. A day only
has 86,400 seconds, and a laptop can try millions of seeds per second.

### 4. Spotting it

Security scanners such as `gosec` flag `math/rand` in security code (rule
G404). In code review, any key that doesn't come from `crypto/rand` should
make you suspicious.

## Ask your AI

- "Why is `math/rand` predictable even though its output looks random?"
- "If a key came from `math/rand` seeded with the current second, sometime
  today, how many guesses would it take to find it?"

## Exercise

[`exercises/seeds.go`](exercises/seeds.go) has two TODOs: show that the same
seed gives the same bytes, then find an unknown seed when you know roughly
when it was chosen.

```
go test ./learn/05-randomness/...
```

## Checkpoint

You can explain:

- Why `math/rand.New(rand.NewSource(time.Now().Unix()))` must never be used to
  make a key.
- How you'd find such a key, and how you'd know you'd found the right one.
  (Hint: look back at what `Open` does in module 04.)
