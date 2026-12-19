# 02 Go basics (45 min)

## Why this matters

The system you'll attack is about 1,100 lines of Go, and your solutions must
be in Go. You don't need all of Go, just enough to read this repo and reuse
its code.

## Concepts

### 1. Modules and packages

`go.mod` says `module breakthetimer`. Every folder with `.go` files is a
*package*, and its import path is the module name plus the folder path:

```go
import "breakthetimer/relay/msg"   // the folder relay/msg
```

That means **your solutions can import the relay's own packages**, exactly
as the relay does. A folder whose files say `package main` is a program; you
run it with `go run ./solutions/stage1`.

### 2. Errors are values

Go has no exceptions. Functions return an error as their last value, and you
check it straight away:

```go
b, err := os.ReadFile("challenge/stage1/logs/relay-01.log")
if err != nil {
    return err
}
```

### 3. Slices and bytes

`[]byte` is a slice of bytes, and you'll handle them constantly. `b[8:20]` is
bytes 8 to 19, and `len(b)` is the length. `string(b)` and `[]byte(s)` convert
between text and bytes.

### 4. JSON and struct tags

```go
type Note struct {
    Type string `json:"type"`
    Body string `json:"body"`
    At   int64  `json:"at,omitempty"`
}
```

`encoding/json` has three defaults that surprise people:

- Fields come out **in the order the struct declares them**, not alphabetically.
- `omitempty` **leaves out** zero values (`0`, `""`, empty slices).
- `json.Marshal` **escapes `<`, `>` and `&`** as `\u003c`, `\u003e` and
  `\u0026`, so the output is safe to paste into HTML. `json.NewEncoder` with
  `SetEscapeHTML(false)` turns that off.

**Lesson:** if you ever need to reproduce someone's JSON *byte for byte*,
don't type it by hand. Run the same code that produced it.

### 5. Reading Go you didn't write

Start at `func main()` and follow one value through the program. Exported
names start with a capital letter (`seal.New`); lowercase names are private to
their package (`nextNonce`).

## Ask your AI

- "Walk me through `relay/msg/msg.go` line by line."
- "Why does Go return errors instead of throwing exceptions?"
- "Show me what `omitempty` does with a small example."

## Exercise

Open [`exercises/basics.go`](exercises/basics.go). There are three TODOs.
Do Exercise 1 **before** running anything: predict, then check.

```
go test ./learn/02-go-basics/...
```

## Checkpoint

You can explain:

- How your solution can use the relay's own `msg` package.
- Why `json.Marshal` might not produce the bytes you'd type by hand.
