# 01 Setup (20 min)

## Why this matters

You'll spend the weekend running Go programs and committing often. Get the
tools working first, so you don't lose time to them later.

## Steps

1. **Install Go 1.24 or newer** from <https://go.dev/dl/>. Check it:
   ```
   go version
   ```
2. **Fork this repo** on GitHub, then clone *your fork*:
   ```
   git clone https://github.com/<you>/<your-fork>.git
   cd <your-fork>
   ```
3. **Run the progress checker:**
   ```
   go run ./cmd/check
   ```
   It lists every module and what's done. Most of it shows as not done yet,
   which is expected.
4. **Run your first exercise test.** It should fail, because that's your next
   module:
   ```
   go test ./learn/02-go-basics/...
   ```
5. **Make your first commit.** Copy the notes template and commit it:
   ```
   cp explain/NOTES.template.md NOTES.md
   git add NOTES.md
   git commit -m "start notes"
   git push
   ```

## Git habits for this weekend

- Commit whenever something works, or when you're about to try something new.
- Write commit messages a stranger could understand: `stage1: parse frames`,
  not `wip`.
- Push at least every hour.
- Never rewrite history (`git rebase`, `git push --force`). We read it.

## Ask your AI

- "What's the difference between `go run`, `go build` and `go test`?"
- "What does `./...` mean in a Go command?"

## Checkpoint

- `go run ./cmd/check` shows **Setup** as done.
- You have pushed at least one commit to your fork.
