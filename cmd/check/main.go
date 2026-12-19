// Command check shows your progress through the course.
//
//	go run ./cmd/check            # every module
//	go run ./cmd/check stage1     # one module, with more detail
//
// The modules, their order and how each is checked all come from
// course.json. Run it from the repo root.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"breakthetimer/kit/course"
)

// result is the outcome of one module's check.
type result struct {
	mark   string // "x" done, " " not done, "-" nothing to check, "~" locked
	detail string
	more   []string // extra lines, shown when checking a single module
}

func main() {
	c, err := course.Load("course.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "check: run this from the repo root:", err)
		os.Exit(2)
	}

	only := ""
	if len(os.Args) > 1 {
		only = os.Args[1]
	}

	fmt.Printf("%s (%s)\n", c.Title, c.Build)
	phase := ""
	found := false
	for _, m := range c.Modules {
		if only != "" && m.ID != only {
			continue
		}
		found = true
		if m.Phase != phase {
			phase = m.Phase
			fmt.Printf("\n%s\n", phase)
		}
		r := run(m)
		title := m.Title
		if m.Optional {
			title += " (optional)"
		}
		fmt.Printf("  [%s] %-28s %s\n", r.mark, title, r.detail)
		if only != "" {
			for _, l := range r.more {
				fmt.Println("        " + l)
			}
		}
	}
	if !found {
		fmt.Fprintf(os.Stderr, "check: no module called %q (see course.json)\n", only)
		os.Exit(2)
	}
	fmt.Println("\n[x] done   [ ] not yet   [-] nothing to check, just read it   [~] locked")
}

func run(m course.Module) result {
	if m.LockedUntil != "" {
		if _, err := os.Stat(filepath.Join("challenge", m.LockedUntil)); err != nil {
			return result{mark: "~", detail: "locked: unlock it with the previous stage's answer"}
		}
	}
	switch m.Check.Kind {
	case "read":
		return result{mark: "-", detail: "read " + m.Path}
	case "setup":
		return checkSetup()
	case "exercises":
		return checkExercises(m.Check.Pkg)
	case "notes":
		return checkNotesSection(m.Check.Section)
	case "solution":
		return checkSolution(m.Check.Solution, m.Check.Opens)
	case "explain":
		return checkExplain()
	}
	return result{mark: " ", detail: "unknown check " + m.Check.Kind}
}
