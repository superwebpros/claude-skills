// Package bd wraps the beads (bd) CLI. Output shapes were verified against
// bd 1.1.0 on 2026-07-17: schema version is text (Schema Version: X.Y.Z),
// list/ready are JSON, and dolt remote list is a "name<spaces>url" table.
package bd

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/exec"
)

// Client runs bd against a project directory (via bd -C <dir>).
type Client struct {
	R   exec.Runner
	Dir string
}

// New returns a Client.
func New(r exec.Runner, dir string) *Client { return &Client{R: r, Dir: dir} }

func (c *Client) run(ctx context.Context, args ...string) (exec.Result, error) {
	full := append([]string{"-C", c.Dir}, args...)
	return c.R.Run(ctx, "bd", full...)
}

var schemaRe = regexp.MustCompile(`Schema Version:\s*([0-9]+\.[0-9]+\.[0-9]+)`)

// SchemaVersion returns the local database schema version (e.g. "1.1.0").
func (c *Client) SchemaVersion(ctx context.Context) (string, error) {
	res, err := c.run(ctx, "info", "--schema")
	if err != nil {
		return "", err
	}
	m := schemaRe.FindStringSubmatch(res.Stdout)
	if m == nil {
		return "", fmt.Errorf("bd: could not parse schema version from: %q", res.Stdout)
	}
	return m[1], nil
}

// Issue is a minimal issue projection.
type Issue struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Assignee string `json:"assignee"`
}

// Ready returns issues with no active blockers (bd ready).
func (c *Client) Ready(ctx context.Context) ([]Issue, error) {
	res, err := c.run(ctx, "ready", "--json")
	if err != nil {
		return nil, err
	}
	var out []Issue
	if err := json.Unmarshal([]byte(res.Stdout), &out); err != nil {
		return nil, fmt.Errorf("bd ready: bad json: %w", err)
	}
	return out, nil
}

var remoteRe = regexp.MustCompile(`^(\S+)\s+(\S+)$`)

// DoltRemotes returns configured dolt remotes as name->url.
func (c *Client) DoltRemotes(ctx context.Context) (map[string]string, error) {
	res, err := c.run(ctx, "dolt", "remote", "list")
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(res.Stdout), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "(") { // "(none)"
			continue
		}
		if m := remoteRe.FindStringSubmatch(line); m != nil {
			out[m[1]] = m[2]
		}
	}
	return out, nil
}

// DoltRemoteAdd adds a dolt remote.
func (c *Client) DoltRemoteAdd(ctx context.Context, name, url string) error {
	_, err := c.run(ctx, "dolt", "remote", "add", name, url)
	return err
}

// DoltPush pushes; force adds --force (needed to seed a new remote).
func (c *Client) DoltPush(ctx context.Context, force bool) error {
	args := []string{"dolt", "push"}
	if force {
		args = append(args, "--force")
	}
	_, err := c.run(ctx, args...)
	return err
}

// DoltPull pulls from the remote.
func (c *Client) DoltPull(ctx context.Context) error {
	_, err := c.run(ctx, "dolt", "pull")
	return err
}

// Ping checks database connectivity.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.run(ctx, "ping")
	return err
}

// Init initializes bd in the project dir.
func (c *Client) Init(ctx context.Context) error {
	_, err := c.run(ctx, "init")
	return err
}

// Bootstrap runs non-destructive setup/recovery (adopts remote when authoritative).
func (c *Client) Bootstrap(ctx context.Context) error {
	_, err := c.run(ctx, "bootstrap")
	return err
}

// Claim assigns an issue to the current actor.
func (c *Client) Claim(ctx context.Context, id string) error {
	_, err := c.run(ctx, "update", id, "--claim")
	return err
}

var prefixRe = regexp.MustCompile(`Detected Prefix:\s*(\S+)`)

// ProjectName returns the detected issue prefix (used as the remote db name),
// falling back to the directory's base name if detection fails.
func ProjectName(r exec.Runner, dir string) string {
	res, err := r.Run(context.Background(), "bd", "-C", dir, "info", "--schema")
	if err == nil {
		if m := prefixRe.FindStringSubmatch(res.Stdout); m != nil {
			return m[1]
		}
	}
	return filepath.Base(dir)
}
