// Package msg defines the JSON messages a relay node seals and sends upstream.
package msg

import (
	"encoding/json"
	"errors"
)

// Message kinds. Every message carries its kind in the "type" field.
const (
	KindHeartbeat = "hb"
	KindTimer     = "timer"
	KindNote      = "note"
)

// Heartbeat is sent every config.Heartbeat interval.
type Heartbeat struct {
	Type   string   `json:"type"`
	Node   string   `json:"node"`
	Build  string   `json:"build"`
	Motd   string   `json:"motd,omitempty"`
	Seq    uint64   `json:"seq"`
	At     int64    `json:"at"`
	Uptime int64    `json:"uptime_s"`
	Status string   `json:"status"`
	Caps   []string `json:"caps,omitempty"`
}

// TimerEvent is forwarded from a candidate's timer app.
type TimerEvent struct {
	Type      string `json:"type"`
	Candidate string `json:"candidate"`
	Event     string `json:"event"` // "start" or "complete"
	At        int64  `json:"at"`
	ElapsedMs int64  `json:"elapsed_ms,omitempty"`
}

// Note is a free-text operator message fanned out to every node.
type Note struct {
	Type string `json:"type"`
	From string `json:"from"`
	To   string `json:"to"`
	Body string `json:"body"`
	At   int64  `json:"at"`
}

// Marshal encodes a message for sealing.
func Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

// KindOf returns the "type" field of an encoded message.
func KindOf(b []byte) (string, error) {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return "", err
	}
	if probe.Type == "" {
		return "", errors.New("msg: missing type")
	}
	return probe.Type, nil
}
