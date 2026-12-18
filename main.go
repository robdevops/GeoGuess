// Command geoguess is GeoGuess, a geo guesser game for signalbot: the
// bot posts a street-level photo, players answer with a location, and when
// time is up the bot names the place and ranks players by how far off
// they were.
//
// It is an MCP server on stdio (protocol 2025-06-18, newline-delimited
// JSON-RPC) that speaks signalbot's addon extension: signalbot starts it as
// a child process, calls its tools for /geo and for each guess its watch
// catches, and reads its outbox for the results. Stdout carries nothing
// but the protocol. It keeps its state in GEO_STATE_DIR and sends logs to signalbot;
// the log never holds a guess, a coordinate, a name or message text.
//
// Every setting is a GEO_ variable, which signalbot passes to an addon
// server called geo; see README.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/robdevops/GeoGuess/geo"
	"github.com/robdevops/GeoGuess/internal/httpx"
)

func main() { os.Exit(run()) }

func run() int {
	// Stdout is the protocol's: anything else printed by mistake goes to
	// stderr, which signalbot counts but never logs.
	stdout := os.Stdout
	os.Stdout = os.Stderr
	cfg, err := loadConfig(os.Getenv)
	if err == nil {
		err = checkDir(cfg.StateDir)
	}
	if err != nil {
		protocolLog(stdout, "error", fmt.Sprintf("can't start: %v", err))
		return 1
	}
	debug.SetMemoryLimit(cfg.MemLimit)
	defaultRegion := cfg.Token == "" && cfg.Regions == ""
	if defaultRegion {
		// Panoramax alone is mostly France: world seeds would mostly search
		// empty boxes.
		cfg.Regions = "FR"
	}
	client := httpx.Client(4)
	var sources []geo.Source
	if cfg.Token != "" {
		sources = append(sources, geo.NewMapillary(cfg.Mapillary, cfg.Token, client))
	}
	sources = append(sources, geo.NewPanoramax(cfg.Panoramax, client))
	finder := &search{
		sources: sources, rules: geo.Rules{MinQuality: cfg.MinQuality, MaxAge: cfg.MaxAge},
		places: geo.NewNominatim(cfg.Nominatim, client), rand: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
		seeds: map[string]*geo.Seeds{}, regions: cfg.Regions,
	}
	s, err := newServer(cfg, realClock{}, finder, nil)
	if err != nil {
		protocolLog(stdout, "error", fmt.Sprintf("can't start: %v", err))
		return 1
	}
	finder.used = s.isUsed
	finder.log = s.log
	if defaultRegion {
		s.srv.Log("warning", "GEO_MAPILLARY_TOKEN is not set: Panoramax only, in France unless GEO_REGIONS says otherwise")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	go s.prefetch(ctx)
	err = s.srv.Run(ctx, os.Stdin, stdout)
	stop()
	s.save()
	if err != nil && !errors.Is(err, context.Canceled) {
		protocolLog(stdout, "error", fmt.Sprintf("stopped: %v", err))
		return 1
	}
	protocolLog(stdout, "info", "stopped")
	return 0
}

// protocolLog writes lifecycle diagnostics when the addon wire is not running.
func protocolLog(out io.Writer, level, text string) {
	json.NewEncoder(out).Encode(map[string]any{
		"jsonrpc": "2.0", "method": "notifications/message",
		"params": map[string]string{"level": level, "data": text},
	})
}
