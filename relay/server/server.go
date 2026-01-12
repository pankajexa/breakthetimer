// Package server accepts newline-delimited JSON events from timer apps.
//
// TLS is terminated at the load balancer; this listener only sees plain TCP
// from the LB and from ops tooling on the box itself.
package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"time"

	"breakthetimer/relay/logx"
	"breakthetimer/relay/metrics"
	"breakthetimer/relay/msg"
	"breakthetimer/relay/node"
	"breakthetimer/relay/ratelimit"
)

// maxLine bounds a single client line.
const maxLine = 4096

// Server reads events and hands them to a Node.
type Server struct {
	addr  string
	node  *node.Node
	limit *ratelimit.Limiter
	log   *logx.Logger
	m     *metrics.Registry
}

// New returns a Server listening on addr.
func New(addr string, n *node.Node, l *ratelimit.Limiter, log *logx.Logger, m *metrics.Registry) *Server {
	return &Server{addr: addr, node: n, limit: l, log: log, m: m}
}

// ListenAndServe blocks until ctx is done or the listener fails.
func (s *Server) ListenAndServe(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()
	go s.janitor(ctx)
	for {
		c, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		go s.handle(c)
	}
}

func (s *Server) janitor(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			s.limit.Forget(now.Add(-10 * time.Minute))
		}
	}
}

func (s *Server) handle(c net.Conn) {
	defer c.Close()
	host, _, _ := net.SplitHostPort(c.RemoteAddr().String())
	local := isLoopback(host)

	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 0, 512), maxLine)
	for sc.Scan() {
		line := sc.Bytes()
		if !s.limit.Allow(host, time.Now()) {
			s.m.Inc("rate_limited")
			continue
		}
		kind, err := msg.KindOf(line)
		if err != nil {
			s.m.Inc("bad_input")
			continue
		}
		switch kind {
		case msg.KindTimer:
			var ev msg.TimerEvent
			if err := json.Unmarshal(line, &ev); err != nil {
				s.m.Inc("bad_input")
				continue
			}
			if err := s.node.RelayTimer(ev); err != nil {
				s.log.Error("relay timer", "err", err)
			}
		case msg.KindNote:
			// Notes only come from ops tooling running on the node.
			if !local {
				s.m.Inc("note_rejected")
				continue
			}
			var nt msg.Note
			if err := json.Unmarshal(line, &nt); err != nil {
				s.m.Inc("bad_input")
				continue
			}
			if err := s.node.RelayNote(nt); err != nil {
				s.log.Error("relay note", "err", err)
			}
		default:
			s.m.Inc("bad_input")
		}
	}
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
