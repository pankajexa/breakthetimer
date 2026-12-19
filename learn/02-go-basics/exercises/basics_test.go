package basics

import (
	"encoding/json"
	"testing"
)

func TestPredictedJSON(t *testing.T) {
	got, err := json.Marshal(Note{Type: "note", From: "ops", Body: "fish & chips <3"})
	if err != nil {
		t.Fatal(err)
	}
	if PredictedJSON == "TODO" {
		t.Fatal("write your prediction in PredictedJSON first")
	}
	if string(got) != PredictedJSON {
		t.Fatalf("\nyou predicted: %s\njson.Marshal:  %s\nWhere do they differ, and why? (Concepts, section 4)", PredictedJSON, got)
	}
}

func TestParseNote(t *testing.T) {
	n, err := ParseNote([]byte(`{"type":"note","from":"ops","body":"hi","at":42}`))
	if err != nil {
		t.Fatalf("valid note: unexpected error %v", err)
	}
	if n.From != "ops" || n.Body != "hi" || n.At != 42 {
		t.Fatalf("valid note: got %+v", n)
	}
	if _, err := ParseNote([]byte(`{"type":"hb","from":"ops"}`)); err == nil {
		t.Fatal(`type "hb" should be rejected`)
	}
	if _, err := ParseNote([]byte(`{"type":"note",`)); err == nil {
		t.Fatal("broken JSON should be rejected")
	}
}

func TestEncodeRaw(t *testing.T) {
	got, err := EncodeRaw(Note{Type: "note", From: "ops", Body: "fish & chips <3"})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":"note","from":"ops","body":"fish & chips <3"}`
	if string(got) != want {
		t.Fatalf("\ngot:  %q\nwant: %q", got, want)
	}
}
