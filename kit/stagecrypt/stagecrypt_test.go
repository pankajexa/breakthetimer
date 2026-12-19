package stagecrypt

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSealOpen(t *testing.T) {
	files := map[string]string{"BRIEF.md": "# hi\n", "data/x.txt": "x"}
	raw, err := Seal("stage9", "stage 8", "tock-abc", files)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "stage9.enc")
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.Open("  tock-abc\n")
	if err != nil {
		t.Fatal(err)
	}
	if got["data/x.txt"] != "x" || got["BRIEF.md"] != "# hi\n" {
		t.Fatalf("got %v", got)
	}
	if _, err := f.Open("tock-abd"); err != ErrWrongAnswer {
		t.Fatalf("wrong answer: got %v", err)
	}
}

func TestWriteFilesRefusesEscape(t *testing.T) {
	if _, err := WriteFiles(t.TempDir(), map[string]string{"../evil": "x"}); err == nil {
		t.Fatal("expected refusal")
	}
}
