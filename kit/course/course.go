// Package course loads course.json: the ordered list of modules that makes
// up the challenge. Adding, removing or reordering a module is a change to
// course.json alone.
package course

import (
	"encoding/json"
	"fmt"
	"os"
)

// Check describes how cmd/check decides whether a module is done.
//
// Kinds:
//
//	read       nothing to check; just read the module
//	setup      Go and git are installed, this is a git repo with a remote,
//	           and you have made at least one commit of your own
//	exercises  `go test Pkg` passes
//	notes      NOTES.md has a filled-in section called Section
//	solution   `go run Solution` prints an answer that opens stage Opens
//	explain    NOTES.md and SUBMISSION.md are filled in
type Check struct {
	Kind     string `json:"kind"`
	Pkg      string `json:"pkg,omitempty"`
	Section  string `json:"section,omitempty"`
	Solution string `json:"solution,omitempty"`
	Opens    string `json:"opens,omitempty"`
}

// Module is one step of the course.
type Module struct {
	ID       string `json:"id"`
	Phase    string `json:"phase"`
	Title    string `json:"title"`
	Path     string `json:"path"`
	Minutes  int    `json:"minutes,omitempty"`
	Optional bool   `json:"optional,omitempty"`
	// LockedUntil names a stage that must be unlocked (challenge/<stage>/
	// exists) before this module can be worked on.
	LockedUntil string `json:"locked_until,omitempty"`
	Check       Check  `json:"check"`
}

// Course is the whole manifest.
type Course struct {
	Title   string   `json:"title"`
	Build   string   `json:"build"`
	Modules []Module `json:"modules"`
}

// Load reads and validates a course manifest.
func Load(path string) (Course, error) {
	var c Course
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, m := range c.Modules {
		if m.ID == "" || seen[m.ID] {
			return c, fmt.Errorf("%s: missing or duplicate module id %q", path, m.ID)
		}
		seen[m.ID] = true
		switch m.Check.Kind {
		case "read", "setup", "exercises", "notes", "solution", "explain":
		default:
			return c, fmt.Errorf("%s: module %s: unknown check kind %q", path, m.ID, m.Check.Kind)
		}
	}
	return c, nil
}
