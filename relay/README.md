# relay

The relay runs on each edge node. Timer apps send events to it over the
load balancer; the relay seals every event with AES-256-GCM and forwards
the sealed frames to HQ over a single upstream connection.

```
timer app ──TLS──▶ LB ──TCP──▶ relayd ──sealed frames──▶ HQ collector
```

## Layout

| Package            | What it does                                        |
|--------------------|-----------------------------------------------------|
| `relay/config`     | JSON config, loaded once at startup                 |
| `relay/seal`       | AES-256-GCM sealing; owns the nonce scheme          |
| `relay/wire`       | Frame encoding for the upstream link                |
| `relay/msg`        | Message types (heartbeat, timer event, note)        |
| `relay/node`       | Glue: seal + send, heartbeat loop                   |
| `relay/server`     | Accepts newline-delimited JSON from clients         |
| `relay/ratelimit`  | Per-client token bucket                             |
| `relay/metrics`    | Counters                                            |
| `relay/logx`       | Leveled key=value logs (local time, see `TZ`)       |

## Frames

See the package comment in `relay/wire/wire.go` for the byte layout. In
short: an 8-byte header (magic `TK`, version, flags, node id), a 12-byte
nonce, a 2-byte length, then the GCM output (ciphertext followed by the
16-byte tag). The header is authenticated as additional data.

Upstream, each frame is prefixed with its 4-byte big-endian length.

## Keys

Every node shares one AES-256 key with HQ. It is injected into the node
config at deploy time (`key_hex`). Configs committed to this repo are
redacted.

## Building

```
go build -ldflags "-X main.build=$(git rev-parse --short HEAD)" ./cmd/relayd
```

Always build from a clean checkout so the build id matches a commit.
