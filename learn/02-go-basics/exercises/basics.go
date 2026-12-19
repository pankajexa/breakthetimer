// Package basics holds the exercises for Learn 02.
//
// Fill in the TODOs, then run:
//
//	go test ./learn/02-go-basics/...
package basics

import "errors"

// Note is shaped like the messages the relay sends.
type Note struct {
	Type string `json:"type"`
	From string `json:"from"`
	Body string `json:"body"`
	At   int64  `json:"at,omitempty"`
}

// Exercise 1: predict.
//
// Replace TODO with exactly what json.Marshal produces for:
//
//	Note{Type: "note", From: "ops", Body: "fish & chips <3"}
//
// Work it out from the Concepts section first. Don't run any code until you
// have written your prediction down.
const PredictedJSON = `TODO`

// ErrNotImplemented is returned by the stubs below until you write them.
var ErrNotImplemented = errors.New("not implemented yet")

// Exercise 2: ParseNote decodes b into a Note. It returns an error if b is
// not valid JSON, or if the note's Type is not "note".
func ParseNote(b []byte) (Note, error) {
	// TODO
	return Note{}, ErrNotImplemented
}

// Exercise 3: EncodeRaw encodes n exactly as json.Marshal would, except
// that it does NOT escape <, > and &. The result has no trailing newline.
func EncodeRaw(n Note) ([]byte, error) {
	// TODO
	return nil, ErrNotImplemented
}
