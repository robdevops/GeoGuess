package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddonLogsToSignalbot(t *testing.T) {
	dir := t.TempDir()
	cfg, err := loadConfig(func(k string) string {
		if k == "GEO_STATE_DIR" {
			return dir
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := newServer(cfg, realClock{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.log.Printf("test diagnostic %d", 1)
	var wire bytes.Buffer
	if err := s.srv.Run(context.Background(), strings.NewReader(""), &wire); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(wire.String(), `"method":"notifications/message"`) ||
		!strings.Contains(wire.String(), `"data":"test diagnostic 1"`) {
		t.Fatalf("no diagnostic in bot log: %s", wire.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "geoguess.log")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unexpected local log: %v", err)
	}
	protocolLog(&wire, "error", "can't start")
	if !strings.Contains(wire.String(), `"level":"error"`) ||
		!strings.Contains(wire.String(), `"data":"can't start"`) {
		t.Fatalf("no lifecycle diagnostic in bot log: %s", wire.String())
	}
}
