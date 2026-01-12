// Command relayd runs one relay node.
package main

import (
	"context"
	"flag"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"breakthetimer/relay/config"
	"breakthetimer/relay/logx"
	"breakthetimer/relay/metrics"
	"breakthetimer/relay/node"
	"breakthetimer/relay/ratelimit"
	"breakthetimer/relay/seal"
	"breakthetimer/relay/server"
)

// build is set at link time: -ldflags "-X main.build=$(git rev-parse --short HEAD)"
var build = "dev"

func main() {
	cfgPath := flag.String("config", "/etc/relay/relay.json", "path to the node config")
	flag.Parse()

	log := logx.New(os.Stderr, time.Now)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}
	log.Info("relay starting", "node", cfg.Node, "build", build, "listen", cfg.Listen)

	key, err := cfg.Key()
	if err != nil {
		log.Error("key", "err", err)
		os.Exit(1)
	}
	sealer, err := seal.New(key, cfg.NodeID)
	if err != nil {
		log.Error("seal", "err", err)
		os.Exit(1)
	}

	up, err := net.DialTimeout("tcp", cfg.Upstream, 10*time.Second)
	if err != nil {
		log.Error("upstream", "addr", cfg.Upstream, "err", err)
		os.Exit(1)
	}
	defer up.Close()

	m := metrics.NewRegistry()
	n := node.New(node.Options{
		Config:  cfg,
		Build:   build,
		Sealer:  sealer,
		Sink:    &node.ConnSink{W: up},
		Log:     log,
		Metrics: m,
		Now:     time.Now,
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go n.Run(ctx)

	srv := server.New(cfg.Listen, n, ratelimit.New(cfg.RateLimit.PerSecond, cfg.RateLimit.Burst), log, m)
	if err := srv.ListenAndServe(ctx); err != nil {
		log.Error("listen", "err", err)
		os.Exit(1)
	}
	log.Warn("shutting down", "reason", "signal")
}
