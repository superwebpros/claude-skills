// Package exec is the single seam through which the server shells out to
// external commands (ssh, dolt, bd). Production uses OSRunner; tests use Fake.
package exec

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Result is the captured outcome of a command.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Runner runs a command and returns its captured output.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (Result, error)
}

// OSRunner runs commands via os/exec.
type OSRunner struct{}

// Run executes name+args, capturing stdout/stderr. A non-zero exit is returned
// as a non-nil error with ExitCode set; the Result is still populated.
func (OSRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	res := Result{Stdout: out.String(), Stderr: errb.String()}
	if ee, ok := err.(*exec.ExitError); ok {
		res.ExitCode = ee.ExitCode()
		return res, fmt.Errorf("%s exited %d: %s", name, res.ExitCode, strings.TrimSpace(errb.String()))
	}
	return res, err
}

type fakeResp struct {
	match string
	res   Result
	err   error
}

// Fake is a scripted Runner for tests.
type Fake struct {
	resps []fakeResp
	calls []string
}

// Push queues a response returned when a command line contains match as a
// substring. Responses are matched in insertion order; first match wins.
func (f *Fake) Push(match string, res Result, err error) {
	f.resps = append(f.resps, fakeResp{match, res, err})
}

// Calls returns the full command lines Run received, in order.
func (f *Fake) Calls() []string { return f.calls }

// Run records the call and returns the first queued response whose match is a
// substring of the command line. Unmatched calls return an error.
func (f *Fake) Run(ctx context.Context, name string, args ...string) (Result, error) {
	line := strings.TrimSpace(name + " " + strings.Join(args, " "))
	f.calls = append(f.calls, line)
	for _, r := range f.resps {
		if strings.Contains(line, r.match) {
			return r.res, r.err
		}
	}
	return Result{}, fmt.Errorf("exec.Fake: no scripted response for %q", line)
}
