// Package node ties a relay node together: it seals messages and ships
// frames upstream, and it emits a heartbeat on a fixed interval.
package node

import (
	"context"
	"encoding/binary"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"breakthetimer/relay/config"
	"breakthetimer/relay/logx"
	"breakthetimer/relay/metrics"
	"breakthetimer/relay/msg"
	"breakthetimer/relay/seal"
	"breakthetimer/relay/wire"
)

// Sink receives encoded frames.
type Sink interface {
	Send(frame []byte) error
}

// Options configures a Node.
type Options struct {
	Config  config.Config
	Build   string
	Sealer  *seal.Sealer
	Sink    Sink
	Log     *logx.Logger
	Metrics *metrics.Registry
	Now     func() time.Time
}

// Node is one running relay.
type Node struct {
	cfg     config.Config
	build   string
	sealer  *seal.Sealer
	sink    Sink
	log     *logx.Logger
	m       *metrics.Registry
	now     func() time.Time
	started time.Time
	hbSeq   atomic.Uint64

	// sendMu keeps seal+send atomic so frames leave in nonce order.
	sendMu sync.Mutex
}

// New returns a Node. The node's uptime is measured from this call.
func New(o Options) *Node {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Metrics == nil {
		o.Metrics = metrics.NewRegistry()
	}
	return &Node{
		cfg:     o.Config,
		build:   o.Build,
		sealer:  o.Sealer,
		sink:    o.Sink,
		log:     o.Log,
		m:       o.Metrics,
		now:     o.Now,
		started: o.Now(),
	}
}

// Run emits heartbeats until ctx is done.
func (n *Node) Run(ctx context.Context) {
	t := time.NewTicker(n.cfg.Heartbeat.Duration)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := n.Heartbeat(); err != nil {
				n.log.Error("hb failed", "err", err)
			}
		}
	}
}

// Heartbeat sends one heartbeat upstream.
func (n *Node) Heartbeat() error {
	now := n.now()
	seq := n.hbSeq.Add(1)
	hb := msg.Heartbeat{
		Type:   msg.KindHeartbeat,
		Node:   n.cfg.Node,
		Build:  n.build,
		Motd:   n.cfg.Motd,
		Seq:    seq,
		At:     now.Unix(),
		Uptime: int64(now.Sub(n.started) / time.Second),
		Status: n.status(),
		Caps:   n.cfg.Caps,
	}
	size, err := n.send(hb)
	if err != nil {
		return err
	}
	n.m.Inc("hb_sent")
	n.log.Info("hb sent", "seq", seq, "bytes", size)
	return nil
}

// RelayTimer forwards a timer event from a candidate's app.
func (n *Node) RelayTimer(ev msg.TimerEvent) error {
	ev.Type = msg.KindTimer
	size, err := n.send(ev)
	if err != nil {
		return err
	}
	n.m.Inc("timer_relayed")
	n.log.Info("timer relayed", "candidate", ev.Candidate, "event", ev.Event, "bytes", size)
	return nil
}

// RelayNote forwards an operator note.
func (n *Node) RelayNote(nt msg.Note) error {
	nt.Type = msg.KindNote
	if nt.At == 0 {
		nt.At = n.now().Unix()
	}
	size, err := n.send(nt)
	if err != nil {
		return err
	}
	n.m.Inc("notes_relayed")
	n.log.Info("note relayed", "from", nt.From, "to", nt.To, "bytes", size)
	return nil
}

func (n *Node) status() string {
	if n.m.Get("send_errors") > 0 {
		return "degraded"
	}
	return "ok"
}

// send seals v and writes one frame to the sink. It returns the frame size.
func (n *Node) send(v any) (int, error) {
	pt, err := msg.Marshal(v)
	if err != nil {
		return 0, err
	}

	n.sendMu.Lock()
	defer n.sendMu.Unlock()

	hdr := wire.Header(n.cfg.NodeID)
	nonce, sealed := n.sealer.Seal(hdr, pt)
	frame, err := wire.Encode(wire.Frame{
		Version: wire.Version,
		NodeID:  n.cfg.NodeID,
		Nonce:   nonce,
		Sealed:  sealed,
	})
	if err != nil {
		return 0, err
	}
	if err := n.sink.Send(frame); err != nil {
		n.m.Inc("send_errors")
		return 0, err
	}
	n.m.Inc("frames_sent")
	n.m.Add("bytes_sent", uint64(len(frame)))
	return len(frame), nil
}

// ConnSink writes length-prefixed frames to an upstream connection.
type ConnSink struct {
	mu sync.Mutex
	W  io.Writer
}

// Send implements Sink.
func (c *ConnSink) Send(frame []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var lp [4]byte
	binary.BigEndian.PutUint32(lp[:], uint32(len(frame)))
	if _, err := c.W.Write(lp[:]); err != nil {
		return err
	}
	_, err := c.W.Write(frame)
	return err
}
