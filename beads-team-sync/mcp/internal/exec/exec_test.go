package exec

import (
	"context"
	"testing"
)

func TestOSRunnerCapturesStdout(t *testing.T) {
	r := OSRunner{}
	res, err := r.Run(context.Background(), "echo", "hello")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res.Stdout != "hello\n" {
		t.Fatalf("stdout = %q, want %q", res.Stdout, "hello\n")
	}
	if res.ExitCode != 0 {
		t.Fatalf("exit = %d, want 0", res.ExitCode)
	}
}

func TestFakeMatchesBySubstringAndRecordsCalls(t *testing.T) {
	f := &Fake{}
	f.Push("info --schema", Result{Stdout: "Schema Version: 1.1.0\n"}, nil)

	res, err := f.Run(context.Background(), "bd", "info", "--schema")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res.Stdout != "Schema Version: 1.1.0\n" {
		t.Fatalf("stdout = %q", res.Stdout)
	}
	if got := f.Calls(); len(got) != 1 || got[0] != "bd info --schema" {
		t.Fatalf("calls = %v", got)
	}
}

func TestFakeUnmatchedReturnsError(t *testing.T) {
	f := &Fake{}
	if _, err := f.Run(context.Background(), "bd", "nope"); err == nil {
		t.Fatal("expected error for unmatched command")
	}
}
