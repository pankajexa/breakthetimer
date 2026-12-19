package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"breakthetimer/kit/stagecrypt"
)

// challengeDomain marks the commits that came with the challenge itself.
const challengeDomain = "@tickwork.example"

func runCmd(timeout time.Duration, name string, args ...string) (stdout, stderr string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var o, e bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		err = fmt.Errorf("timed out after %v", timeout)
	}
	return o.String(), e.String(), err
}

// --- setup ---

func checkSetup() result {
	var missing, more []string

	v := runtime.Version() // the Go that is running this check
	more = append(more, "Go: "+v)
	if !goAtLeast(v, 1, 24) {
		missing = append(missing, "Go 1.24+ (you have "+v+")")
	}

	if _, err := exec.LookPath("git"); err != nil {
		return result{mark: " ", detail: "git is not installed"}
	}
	if out, _, err := runCmd(10*time.Second, "git", "rev-parse", "--is-inside-work-tree"); err != nil || strings.TrimSpace(out) != "true" {
		return result{mark: " ", detail: "this folder is not a git clone of the challenge repo"}
	}
	if out, _, _ := runCmd(10*time.Second, "git", "remote"); strings.TrimSpace(out) == "" {
		missing = append(missing, "a git remote (clone the repo from GitHub)")
	}
	out, _, _ := runCmd(10*time.Second, "git", "log", "--format=%ae")
	mine := 0
	for _, e := range strings.Fields(out) {
		if !strings.HasSuffix(e, challengeDomain) {
			mine++
		}
	}
	more = append(more, fmt.Sprintf("commits of yours: %d", mine))
	if mine == 0 {
		missing = append(missing, "a commit of your own")
	}

	if len(missing) > 0 {
		return result{mark: " ", detail: "missing: " + strings.Join(missing, ", "), more: more}
	}
	return result{mark: "x", detail: fmt.Sprintf("%s, git ok, %d %s of yours", v, mine, plural(mine, "commit")), more: more}
}

func goAtLeast(v string, major, minor int) bool {
	m := regexp.MustCompile(`^go(\d+)\.(\d+)`).FindStringSubmatch(v)
	if m == nil {
		return true // a development build; don't block on it
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	return a > major || (a == major && b >= minor)
}

// --- exercises ---

func checkExercises(pkg string) result {
	out, errOut, err := runCmd(3*time.Minute, "go", "test", "-count=1", pkg)
	if err == nil {
		return result{mark: "x", detail: "all exercises pass"}
	}
	failing := strings.Count(out, "--- FAIL")
	detail := "exercises not passing yet"
	if failing > 0 {
		detail = fmt.Sprintf("%d failing: go test %s", failing, pkg)
	} else if strings.Contains(errOut+out, "build failed") || strings.Contains(errOut+out, "[setup failed]") {
		detail = "doesn't compile yet: go test " + pkg
	}
	return result{mark: " ", detail: detail, more: lastLines(out+errOut, 15)}
}

// --- notes ---

const notesTemplate = "explain/NOTES.template.md"

// sectionLines returns the lines under "## <name>" up to the next "## "
// heading, with HTML comments removed.
func sectionLines(doc, name string) ([]string, bool) {
	doc = regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(doc, "")
	lines := strings.Split(doc, "\n")
	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "## "+name {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return nil, false
	}
	var out []string
	for _, l := range lines[start:] {
		if strings.HasPrefix(l, "## ") {
			break
		}
		out = append(out, l)
	}
	return out, true
}

// written returns the lines of a NOTES.md section that the candidate wrote:
// everything that isn't blank or copied unchanged from the template.
func written(notes, name string) ([]string, bool) {
	lines, ok := sectionLines(notes, name)
	if !ok {
		return nil, false
	}
	tmpl := map[string]bool{}
	if t, err := os.ReadFile(notesTemplate); err == nil {
		tl, _ := sectionLines(string(t), name)
		for _, l := range tl {
			tmpl[strings.TrimSpace(l)] = true
		}
	}
	var out []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || tmpl[l] || regexp.MustCompile(`^\|[\s|:-]*\|$`).MatchString(l) {
			continue
		}
		out = append(out, l)
	}
	return out, true
}

func chars(lines []string) int {
	n := 0
	for _, l := range lines {
		n += len(strings.Join(strings.Fields(l), ""))
	}
	return n
}

func readNotes() (string, error) {
	b, err := os.ReadFile("NOTES.md")
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("no NOTES.md yet (copy explain/NOTES.template.md)")
	}
	return string(b), err
}

func checkNotesSection(name string) result {
	notes, err := readNotes()
	if err != nil {
		return result{mark: " ", detail: err.Error()}
	}
	w, ok := written(notes, name)
	if !ok {
		return result{mark: " ", detail: fmt.Sprintf(`NOTES.md has no "## %s" section`, name)}
	}
	if chars(w) < 80 {
		return result{mark: " ", detail: fmt.Sprintf(`fill in "## %s" in NOTES.md`, name)}
	}
	return result{mark: "x", detail: fmt.Sprintf(`"## %s" written in NOTES.md`, name)}
}

// --- solutions ---

func checkSolution(solution, opens string) result {
	dir := filepath.Clean(solution)
	gofiles, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	if len(gofiles) == 0 {
		return result{mark: " ", detail: "no solution yet in " + dir + "/"}
	}
	out, errOut, err := runCmd(3*time.Minute, "go", "run", solution)
	if err != nil {
		return result{mark: " ", detail: "go run " + solution + " failed: " + firstLine(err.Error()),
			more: lastLines(errOut, 15)}
	}
	answer := lastNonEmpty(out)
	if answer == "" {
		return result{mark: " ", detail: "go run " + solution + " printed nothing"}
	}
	f, err := stagecrypt.Load(stagecrypt.Path(".", opens))
	if err != nil {
		return result{mark: " ", detail: "can't read the locked stage: " + err.Error()}
	}
	if _, err := f.Open(answer); err != nil {
		return result{mark: " ", detail: fmt.Sprintf("prints %q, which doesn't open %s", short(answer), opens)}
	}
	return result{mark: "x", detail: "prints an answer that opens " + opens}
}

// --- explain ---

func checkExplain() result {
	var missing []string
	notes, err := readNotes()
	if err != nil {
		missing = append(missing, "NOTES.md")
	} else {
		need := []struct {
			name string
			min  int
		}{{"Time log", 20}, {"Stage 1", 60}, {"Stage 2", 60}}
		for _, n := range need {
			if w, ok := written(notes, n.name); !ok || chars(w) < n.min {
				missing = append(missing, `NOTES.md "`+n.name+`"`)
			}
		}
		if w, ok := written(notes, "Three times my AI was wrong"); !ok || tableRows(w) < 3 {
			missing = append(missing, "NOTES.md: three AI mistakes")
		}
	}
	sub, err := os.ReadFile("SUBMISSION.md")
	if err != nil {
		missing = append(missing, "SUBMISSION.md (copy explain/SUBMISSION.template.md)")
	} else if !regexp.MustCompile(`(?mi)^\s*-\s*\*\*Recording:\*\*\s*\S*https?://`).Match(sub) {
		missing = append(missing, "recording link in SUBMISSION.md")
	}
	if len(missing) > 0 {
		return result{mark: " ", detail: "missing: " + strings.Join(missing, ", ")}
	}
	return result{mark: "x", detail: "notes and submission filled in; commit, then bundle and email it (see explain/README.md)"}
}

// tableRows counts filled-in markdown table rows (the header row and the
// template's empty rows are already gone by the time this is called).
func tableRows(lines []string) int {
	n := 0
	for _, l := range lines {
		cells := strings.Split(strings.Trim(l, "|"), "|")
		if len(cells) >= 2 && strings.TrimSpace(cells[0]) != "" {
			n++
		}
	}
	return n
}

// --- small helpers ---

func lastNonEmpty(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func lastLines(s string, n int) []string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

func firstLine(s string) string { return strings.SplitN(s, "\n", 2)[0] }

func short(s string) string {
	if len(s) > 40 {
		return s[:40] + "…"
	}
	return s
}
