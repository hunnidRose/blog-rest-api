package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"blog-rest-api/internal/logger"
)

func TestDelayedEventsAndShutdown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs.txt")
	events, err := logger.NewEventLogger(path)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	events.Start()
	t.Cleanup(events.Stop)
	const count = 150
	for i := 1; i <= count; i++ {
		events.LogEvent(fmt.Sprintf("user 1 created post %d", i))
	}
	if data, err := os.ReadFile(path); err != nil || len(data) != 0 {
		t.Fatalf("expected empty log before delay, error %v", err)
	}
	events.Stop()
	if time.Since(start) < time.Second {
		t.Fatal("events were written too early")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != count {
		t.Fatalf("got %d events, want %d", len(lines), count)
	}
	for i, line := range lines {
		if !strings.HasSuffix(line, fmt.Sprintf("user 1 created post %d", i+1)) {
			t.Fatalf("unexpected event: %q", line)
		}
	}
}
