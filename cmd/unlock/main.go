// Command unlock opens a locked stage of the challenge.
//
//	go run ./cmd/unlock <stage> "<answer>"
//	go run ./cmd/unlock 2 "tock-..."
//
// It decrypts challenge/<stage>.enc into challenge/<stage>/. Each stage is
// encrypted with a key derived from an earlier answer, and no key exists
// anywhere in this repository: the answer is the only way in.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"breakthetimer/kit/stagecrypt"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, `usage: go run ./cmd/unlock <stage> "<answer>"`)
		fmt.Fprintln(os.Stderr, `   eg: go run ./cmd/unlock 2 "tock-..."`)
		os.Exit(2)
	}
	stage := normalizeStage(os.Args[1])
	if err := unlock(stage, os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "unlock:", err)
		os.Exit(1)
	}
}

func normalizeStage(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "bonus" || strings.HasPrefix(s, "stage") {
		return s
	}
	return "stage" + s
}

func unlock(stage, answer string) error {
	f, err := stagecrypt.Load(stagecrypt.Path(".", stage))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no locked stage called %q (run this from the repo root)", stage)
	}
	if err != nil {
		return err
	}
	files, err := f.Open(answer)
	if errors.Is(err, stagecrypt.ErrWrongAnswer) {
		return fmt.Errorf("that answer does not open %s (it needs your %s answer)", f.Stage, f.Needs)
	}
	if err != nil {
		return err
	}
	dir := stagecrypt.Dir(".", f.Stage)
	written, err := stagecrypt.WriteFiles(dir, files)
	if err != nil {
		return err
	}
	fmt.Printf("Unlocked %s. Wrote %d files to %s/:\n", f.Stage, len(written), dir)
	for _, p := range written {
		fmt.Println("  " + p)
	}
	return nil
}
