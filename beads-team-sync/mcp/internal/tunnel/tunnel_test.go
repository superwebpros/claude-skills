package tunnel

import (
	"context"
	"net"
	"testing"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/exec"
)

func TestIsUpTrueForOpenPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	if !IsUp(port) {
		t.Fatalf("IsUp(%d) = false, want true", port)
	}
}

func TestIsUpFalseForClosedPort(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close() // now closed
	if IsUp(port) {
		t.Fatalf("IsUp(%d) = true, want false", port)
	}
}

func TestEnsureNoopWhenUp(t *testing.T) {
	f := &exec.Fake{}
	started, err := Ensure(context.Background(), f, DefaultConfig(), func(int) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	if started {
		t.Fatal("started = true, want false (already up)")
	}
	if len(f.Calls()) != 0 {
		t.Fatalf("ran commands when already up: %v", f.Calls())
	}
}

func TestEnsureFallbackSpawnsSSH(t *testing.T) {
	f := &exec.Fake{}
	f.Push("ssh", exec.Result{}, nil)
	cfg := DefaultConfig()
	cfg.GOOS = "linux" // forces ssh -fNL fallback
	// isUp: false first (triggers bring-up), true after.
	n := 0
	isUp := func(int) bool { n++; return n > 1 }
	started, err := Ensure(context.Background(), f, cfg, isUp)
	if err != nil {
		t.Fatal(err)
	}
	if !started {
		t.Fatal("started = false, want true")
	}
	call := f.Calls()[0]
	for _, want := range []string{"ssh", "-fNL", "50051:127.0.0.1:50051", "swp@165.227.117.251"} {
		if !contains(call, want) {
			t.Fatalf("ssh call %q missing %q", call, want)
		}
	}
}

func contains(s, sub string) bool { return len(s) >= len(sub) && (indexOf(s, sub) >= 0) }
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
