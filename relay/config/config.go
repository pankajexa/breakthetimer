// Package config loads the relay's JSON configuration.
package config

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// Config is loaded from a JSON file at startup (see deploy/ for examples).
type Config struct {
	// Node is the human-readable node name, e.g. "relay-01".
	Node string `json:"node"`
	// NodeID identifies the node on the wire. It is unique per node and
	// never changes for the lifetime of a node.
	NodeID uint32 `json:"node_id"`
	// Listen is the address clients connect to.
	Listen string `json:"listen"`
	// Upstream is the HQ collector that receives sealed frames.
	Upstream string `json:"upstream"`
	// KeyHex is the AES-256 key shared with HQ, hex encoded (64 chars).
	// It is injected at deploy time; the copies in this repo are redacted.
	KeyHex string `json:"key_hex"`
	// Heartbeat is how often the node reports liveness upstream.
	Heartbeat Duration `json:"heartbeat"`
	// Caps lists the features this node has enabled.
	Caps []string `json:"caps"`
	// Motd is an operator message included in heartbeats.
	Motd string `json:"motd"`
	// RateLimit bounds how fast a single client may send events.
	RateLimit RateLimit `json:"rate_limit"`
}

// RateLimit configures the per-client token bucket.
type RateLimit struct {
	PerSecond float64 `json:"per_second"`
	Burst     int     `json:"burst"`
}

// Duration is a time.Duration that unmarshals from strings like "30s".
type Duration struct {
	time.Duration
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("duration must be a string: %w", err)
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	d.Duration = v
	return nil
}

// MarshalJSON implements json.Marshaler.
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Duration.String())
}

// Load reads and validates a config file.
func Load(path string) (Config, error) {
	var c Config
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("parse %s: %w", path, err)
	}
	c.applyDefaults()
	if err := c.Validate(); err != nil {
		return c, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return c, nil
}

func (c *Config) applyDefaults() {
	if c.Heartbeat.Duration == 0 {
		c.Heartbeat.Duration = 30 * time.Second
	}
	if c.Listen == "" {
		c.Listen = ":7443"
	}
	if c.RateLimit.PerSecond == 0 {
		c.RateLimit.PerSecond = 5
	}
	if c.RateLimit.Burst == 0 {
		c.RateLimit.Burst = 20
	}
}

// Validate checks fields that are required on every node.
func (c Config) Validate() error {
	var errs []error
	if c.Node == "" {
		errs = append(errs, errors.New("node is required"))
	}
	if c.NodeID == 0 {
		errs = append(errs, errors.New("node_id is required"))
	}
	if c.Upstream == "" {
		errs = append(errs, errors.New("upstream is required"))
	}
	if c.Heartbeat.Duration < time.Second {
		errs = append(errs, errors.New("heartbeat must be at least 1s"))
	}
	return errors.Join(errs...)
}

// Key decodes KeyHex.
func (c Config) Key() ([]byte, error) {
	if c.KeyHex == "" {
		return nil, errors.New("key_hex is not set")
	}
	k, err := hex.DecodeString(c.KeyHex)
	if err != nil {
		return nil, fmt.Errorf("key_hex: %w", err)
	}
	if len(k) != 32 {
		return nil, fmt.Errorf("key_hex: want 32 bytes, got %d", len(k))
	}
	return k, nil
}
