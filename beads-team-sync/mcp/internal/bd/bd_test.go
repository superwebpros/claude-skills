package bd

import (
	"context"
	"testing"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/exec"
)

func TestSchemaVersionParsesText(t *testing.T) {
	f := &exec.Fake{}
	// Verified real output shape (2026-07-17): human text, not JSON.
	f.Push("info --schema", exec.Result{Stdout: "Beads Database Information\n  Schema Version: 1.1.0\n  Detected Prefix: aiprocesspros\n"}, nil)
	c := New(f, "/proj")
	got, err := c.SchemaVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.1.0" {
		t.Fatalf("schema = %q, want 1.1.0", got)
	}
	if calls := f.Calls(); calls[0] != "bd -C /proj info --schema" {
		t.Fatalf("call = %q", calls[0])
	}
}

func TestReadyParsesJSON(t *testing.T) {
	f := &exec.Fake{}
	f.Push("ready --json", exec.Result{Stdout: `[{"id":"x-1","title":"t","status":"open","assignee":""}]`}, nil)
	c := New(f, "/proj")
	got, err := c.Ready(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "x-1" {
		t.Fatalf("ready = %+v", got)
	}
}

func TestDoltRemotesParsesTable(t *testing.T) {
	f := &exec.Fake{}
	// Verified real output shape (2026-07-17): "<name><spaces><url>".
	f.Push("dolt remote list", exec.Result{Stdout: "origin               git+https://github.com/superwebpros/aiprocesspros.git\n"}, nil)
	c := New(f, "/proj")
	got, err := c.DoltRemotes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got["origin"] != "git+https://github.com/superwebpros/aiprocesspros.git" {
		t.Fatalf("remotes = %+v", got)
	}
}

func TestDoltPushForceAddsFlag(t *testing.T) {
	f := &exec.Fake{}
	f.Push("dolt push", exec.Result{}, nil)
	c := New(f, "/proj")
	if err := c.DoltPush(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if calls := f.Calls(); calls[0] != "bd -C /proj dolt push --force" {
		t.Fatalf("call = %q", calls[0])
	}
}

func TestProjectNameFromPrefix(t *testing.T) {
	f := &exec.Fake{}
	f.Push("info --schema", exec.Result{Stdout: "  Detected Prefix: aiprocesspros\n"}, nil)
	if got := ProjectName(f, "/tmp/whatever"); got != "aiprocesspros" {
		t.Fatalf("ProjectName = %q", got)
	}
}
