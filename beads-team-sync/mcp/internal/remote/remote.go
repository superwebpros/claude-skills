// Package remote inspects and mutates the shared Dolt server over SSH,
// mirroring the KB V2 "Adding a New Project" (Scenario C) commands.
package remote

import (
	"context"
	"fmt"
	"strings"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/exec"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/tunnel"
)

// Server represents the shared Dolt host reachable via SSH.
type Server struct {
	R       exec.Runner
	User    string
	Host    string
	KeyPath string
	DBDir   string
	DoltBin string
}

// New builds a Server from tunnel config + KB V2 server-side paths.
func New(r exec.Runner, cfg tunnel.Config) *Server {
	return &Server{
		R:       r,
		User:    cfg.User,
		Host:    cfg.Host,
		KeyPath: cfg.KeyPath,
		DBDir:   "/home/swp/dolt-remote-server",
		DoltBin: "/usr/local/bin/dolt",
	}
}

// ssh runs a remote command string over the keyed SSH connection.
func (s *Server) ssh(ctx context.Context, remoteCmd string) (exec.Result, error) {
	return s.R.Run(ctx, "ssh", "-i", s.KeyPath, fmt.Sprintf("%s@%s", s.User, s.Host), remoteCmd)
}

// CheckAccess verifies the SSH key reaches the expected host.
func (s *Server) CheckAccess(ctx context.Context) error {
	res, err := s.ssh(ctx, "hostname")
	if err != nil {
		return fmt.Errorf("remote: ssh access failed (check ~/.ssh/swp_agent_team): %w", err)
	}
	if got := strings.TrimSpace(res.Stdout); got != "claude-agent-team" {
		return fmt.Errorf("remote: unexpected hostname %q (want claude-agent-team)", got)
	}
	return nil
}

// ListProjects returns the database directories on the remote.
func (s *Server) ListProjects(ctx context.Context) ([]string, error) {
	res, err := s.ssh(ctx, "ls "+s.DBDir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, l := range strings.Fields(res.Stdout) {
		out = append(out, l)
	}
	return out, nil
}

// HasProject reports whether name exists as a remote database.
func (s *Server) HasProject(ctx context.Context, name string) (bool, error) {
	names, err := s.ListProjects(ctx)
	if err != nil {
		return false, err
	}
	for _, n := range names {
		if n == name {
			return true, nil
		}
	}
	return false, nil
}

// CreateProject creates a new remote database (Scenario C) and restarts the
// remote service so it is served. Idempotency is the caller's responsibility
// (check HasProject first).
func (s *Server) CreateProject(ctx context.Context, name string) error {
	create := fmt.Sprintf("cd %s && mkdir %s && cd %s && %s init", s.DBDir, name, name, s.DoltBin)
	if _, err := s.ssh(ctx, create); err != nil {
		return fmt.Errorf("remote: create %q failed: %w", name, err)
	}
	if _, err := s.ssh(ctx, "systemctl --user restart dolt-remote"); err != nil {
		return fmt.Errorf("remote: restart dolt-remote failed: %w", err)
	}
	return nil
}
