package remote

import (
	"context"
	"testing"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/exec"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/tunnel"
)

func TestCheckAccessOK(t *testing.T) {
	f := &exec.Fake{}
	f.Push("hostname", exec.Result{Stdout: "claude-agent-team\n"}, nil)
	s := New(f, tunnel.DefaultConfig())
	if err := s.CheckAccess(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCheckAccessWrongHost(t *testing.T) {
	f := &exec.Fake{}
	f.Push("hostname", exec.Result{Stdout: "someone-else\n"}, nil)
	s := New(f, tunnel.DefaultConfig())
	if err := s.CheckAccess(context.Background()); err == nil {
		t.Fatal("expected error for unexpected hostname")
	}
}

func TestHasProject(t *testing.T) {
	f := &exec.Fake{}
	f.Push("ls /home/swp/dolt-remote-server", exec.Result{Stdout: "oneclickai\nevolate\nai-lms\nswp-next\n"}, nil)
	s := New(f, tunnel.DefaultConfig())
	has, err := s.HasProject(context.Background(), "evolate")
	if err != nil || !has {
		t.Fatalf("evolate: has=%v err=%v", has, err)
	}
	has, _ = s.HasProject(context.Background(), "aiprocesspros")
	if has {
		t.Fatal("aiprocesspros should not be present")
	}
}

func TestCreateProjectRunsInitAndRestart(t *testing.T) {
	f := &exec.Fake{}
	f.Push("dolt init", exec.Result{}, nil)
	f.Push("systemctl --user restart dolt-remote", exec.Result{}, nil)
	s := New(f, tunnel.DefaultConfig())
	if err := s.CreateProject(context.Background(), "aiprocesspros"); err != nil {
		t.Fatal(err)
	}
	joined := ""
	for _, c := range f.Calls() {
		joined += c + "\n"
	}
	for _, want := range []string{"mkdir", "aiprocesspros", "/usr/local/bin/dolt init", "systemctl --user restart dolt-remote"} {
		if !containsStr(joined, want) {
			t.Fatalf("calls missing %q:\n%s", want, joined)
		}
	}
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
