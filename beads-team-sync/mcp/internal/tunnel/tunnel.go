// Package tunnel detects and ensures the SSH tunnel to the shared Dolt remote
// (local 127.0.0.1:50051 -> claude-agent-team:50051). Commands mirror KB V2.
package tunnel

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/exec"
)

// Config holds the tunnel target.
type Config struct {
	Port    int
	Host    string
	User    string
	KeyPath string
	GOOS    string // injectable; defaults to runtime.GOOS
}

// DefaultConfig returns the SWP team defaults (KB V2 remote facts).
func DefaultConfig() Config {
	home, _ := os.UserHomeDir()
	return Config{
		Port:    50051,
		Host:    "165.227.117.251",
		User:    "swp",
		KeyPath: filepath.Join(home, ".ssh", "swp_agent_team"),
		GOOS:    runtime.GOOS,
	}
}

// IsUp reports whether something is listening on 127.0.0.1:port.
func IsUp(port int) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 500*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// Ensure makes the tunnel available. Returns started=false if it was already
// up. isUp is injected for testability (pass tunnel.IsUp in production).
func Ensure(ctx context.Context, r exec.Runner, cfg Config, isUp func(int) bool) (started bool, err error) {
	if isUp(cfg.Port) {
		return false, nil
	}
	// brought tracks whether a platform-specific bring-up already succeeded;
	// only recheck isUp when such an attempt was actually made, so the
	// ssh -fNL fallback (used everywhere, including when no platform
	// mechanism exists) always runs unconditionally.
	brought := false
	switch cfg.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		plist := filepath.Join(home, "Library", "LaunchAgents", "com.superwebpros.dolt-tunnel.plist")
		// Best-effort launchd load; fall through to ssh if it doesn't come up.
		_, _ = r.Run(ctx, "launchctl", "load", plist)
		brought = isUp(cfg.Port)
	case "windows":
		// Scheduled task "DoltTunnel" (KB V2).
		_, _ = r.Run(ctx, "schtasks", "/Run", "/TN", "DoltTunnel")
		brought = isUp(cfg.Port)
	}
	if !brought {
		fwd := fmt.Sprintf("%d:127.0.0.1:%d", cfg.Port, cfg.Port)
		dest := fmt.Sprintf("%s@%s", cfg.User, cfg.Host)
		if _, e := r.Run(ctx, "ssh", "-fNL", fwd, "-i", cfg.KeyPath, dest); e != nil {
			return false, fmt.Errorf("tunnel: ssh -fNL failed: %w", e)
		}
	}
	if !isUp(cfg.Port) {
		return false, fmt.Errorf("tunnel: port %d still not listening after bring-up", cfg.Port)
	}
	return true, nil
}
