package service

import (
	"context"
	"testing"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/bd"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/exec"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/remote"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/tunnel"
)

func svc(f *exec.Fake) *Service {
	cfg := tunnel.DefaultConfig()
	cfg.GOOS = "linux"
	return &Service{
		BD:      bd.New(f, "/proj"),
		Remote:  remote.New(f, cfg),
		Cfg:     cfg,
		Project: "aiprocesspros",
		IsUp:    func(int) bool { return true }, // tunnel up in tests
	}
}

func TestDoctorHealthyWhenAllPass(t *testing.T) {
	f := &exec.Fake{}
	f.Push("hostname", exec.Result{Stdout: "claude-agent-team\n"}, nil)
	f.Push("ls /home/swp/dolt-remote-server", exec.Result{Stdout: "aiprocesspros\n"}, nil)
	f.Push("ping", exec.Result{}, nil)
	f.Push("info --schema", exec.Result{Stdout: "Schema Version: 1.1.0\n"}, nil)
	f.Push("dolt remote list", exec.Result{Stdout: "origin http://localhost:50051/aiprocesspros\n"}, nil)

	out, err := svc(f).Doctor(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !out.Healthy {
		t.Fatalf("expected healthy, got checks: %+v remediation: %v", out.Checks, out.Remediation)
	}
}

func TestSetupOriginConflictNeedsConfirm(t *testing.T) {
	f := &exec.Fake{}
	f.Push("hostname", exec.Result{Stdout: "claude-agent-team\n"}, nil)
	f.Push("ls /home/swp/dolt-remote-server", exec.Result{Stdout: "aiprocesspros\n"}, nil)
	f.Push("ping", exec.Result{}, nil)
	f.Push("info --schema", exec.Result{Stdout: "Schema Version: 1.1.0\n"}, nil)
	// origin points at git+https -> conflict
	f.Push("dolt remote list", exec.Result{Stdout: "origin git+https://github.com/superwebpros/aiprocesspros.git\n"}, nil)

	out, err := svc(f).Setup(context.Background(), SetupInput{Confirm: false})
	if err != nil {
		t.Fatal(err)
	}
	if out.Action != "origin_conflict" || !out.NeedsConfirm {
		t.Fatalf("expected origin_conflict needing confirm, got %+v", out)
	}
	if len(out.Performed) != 0 {
		t.Fatalf("must not perform mutations on conflict: %v", out.Performed)
	}
}

func TestSyncPullClaimPush(t *testing.T) {
	f := &exec.Fake{}
	f.Push("dolt pull", exec.Result{}, nil)
	f.Push("ready --json", exec.Result{Stdout: `[{"id":"aiprocesspros-x","title":"t","status":"open","assignee":""}]`}, nil)
	f.Push("update aiprocesspros-x --claim", exec.Result{}, nil)
	f.Push("dolt push", exec.Result{}, nil)

	out, err := svc(f).Sync(context.Background(), SyncInput{ClaimID: "aiprocesspros-x"})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Pulled || out.Claimed != "aiprocesspros-x" || !out.Pushed {
		t.Fatalf("sync out = %+v", out)
	}
}
