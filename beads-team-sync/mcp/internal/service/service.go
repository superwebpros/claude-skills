// Package service holds the tool logic shared by the MCP handlers. It composes
// the bd/tunnel/remote/reconcile packages and is unit-tested with exec.Fake.
package service

import (
	"context"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/bd"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/reconcile"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/remote"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/tunnel"
)

// Service wires the internal packages for a single project.
type Service struct {
	BD      *bd.Client
	Remote  *remote.Server
	Cfg     tunnel.Config
	Project string
	IsUp    func(int) bool // defaults to tunnel.IsUp in production
}

// Check is one doctor diagnostic.
type Check struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Info string `json:"info"`
}

// Observe gathers current state for the reconcile decision.
func (s *Service) Observe(ctx context.Context) (reconcile.State, error) {
	st := reconcile.State{TrackerShared: true}
	st.TunnelUp = s.IsUp(s.Cfg.Port)
	if st.TunnelUp {
		if err := s.Remote.CheckAccess(ctx); err == nil {
			st.KeyOK = true
			st.RemoteReachable = true
			if has, err := s.Remote.HasProject(ctx, s.Project); err == nil {
				st.RemoteHasProject = has
			}
		}
	}
	if err := s.BD.Ping(ctx); err == nil {
		st.LocalDBPresent = true
	}
	if v, err := s.BD.SchemaVersion(ctx); err == nil {
		st.LocalSchema = v
	}
	if remotes, err := s.BD.DoltRemotes(ctx); err == nil {
		st.ExistingOriginURL = remotes["origin"]
	}
	return st, nil
}

// DoctorOutput is the doctor report.
type DoctorOutput struct {
	Healthy     bool     `json:"healthy"`
	Checks      []Check  `json:"checks"`
	Remediation []string `json:"remediation"`
}

// Doctor runs all diagnostics.
func (s *Service) Doctor(ctx context.Context) (DoctorOutput, error) {
	st, _ := s.Observe(ctx)
	var out DoctorOutput
	add := func(name string, ok bool, info string) { out.Checks = append(out.Checks, Check{name, ok, info}) }
	add("ssh_key", st.KeyOK, "~/.ssh/swp_agent_team reaches claude-agent-team")
	add("tunnel", st.TunnelUp, "127.0.0.1:50051 listening")
	add("remote_reachable", st.RemoteReachable, "Dolt remotesapi answering")
	add("remote_has_project", st.RemoteHasProject, s.Project+" exists on remote")
	add("local_db", st.LocalDBPresent, "local beads db present (bd ping)")
	add("origin_is_tunnel", st.ExistingOriginURL == "" || hasTunnelPrefix(st.ExistingOriginURL),
		"origin remote = "+st.ExistingOriginURL)

	d := reconcile.Decide(st)
	out.Healthy = d.Action == reconcile.InSync
	if !out.Healthy {
		out.Remediation = remediationFor(d, s.Project)
	}
	return out, nil
}

// SetupInput/SetupOutput drive one-time onboarding.
type SetupInput struct {
	Confirm bool `json:"confirm" jsonschema:"required to perform destructive/ambiguous steps (origin conflict, remote migrate)"`
}
type SetupOutput struct {
	Action       string   `json:"action"`
	Reason       string   `json:"reason"`
	Performed    []string `json:"performed"`
	NeedsConfirm bool     `json:"needs_confirm"`
}

// Setup runs the reconcile decision and performs the safe path.
func (s *Service) Setup(ctx context.Context, in SetupInput) (SetupOutput, error) {
	st, _ := s.Observe(ctx)
	d := reconcile.Decide(st)
	out := SetupOutput{Action: string(d.Action), Reason: d.Reason, NeedsConfirm: d.RequiresConfirm && !in.Confirm}
	if out.NeedsConfirm {
		return out, nil // never mutate when confirmation is required and absent
	}
	url := "http://localhost:50051/" + s.Project
	switch d.Action {
	case reconcile.ScenarioC_Create:
		if err := s.Remote.CreateProject(ctx, s.Project); err != nil {
			return out, err
		}
		out.Performed = append(out.Performed, "created remote db "+s.Project)
		if err := s.BD.DoltRemoteAdd(ctx, "origin", url); err != nil {
			return out, err
		}
		if err := s.BD.DoltPush(ctx, true); err != nil {
			return out, err
		}
		out.Performed = append(out.Performed, "added origin + pushed --force")
	case reconcile.ScenarioA_SeedPush:
		if err := s.BD.DoltRemoteAdd(ctx, "origin", url); err != nil {
			return out, err
		}
		if err := s.BD.DoltPush(ctx, true); err != nil {
			return out, err
		}
		out.Performed = append(out.Performed, "added origin + pushed --force")
	case reconcile.ScenarioB_Clone:
		// Cloning the dolt db is done via the beads/dolt CLI dance (KB V2). This
		// is surfaced as guidance rather than auto-run because it stops/starts the
		// dolt server; keep it explicit for the operator.
		out.Performed = append(out.Performed, "guidance: run bd dolt stop; (cd .beads/dolt && dolt clone "+url+"); bd dolt start")
	case reconcile.LocalSafeMigrate:
		out.Performed = append(out.Performed, "guidance: local-only tracker — bd migrate schema --yes is safe")
	case reconcile.InSync:
		out.Performed = append(out.Performed, "already in sync — nothing to do")
	}
	return out, nil
}

// SyncInput/SyncOutput drive the daily guardrail.
type SyncInput struct {
	ClaimID string `json:"claim_id" jsonschema:"optional issue id to claim before working"`
}
type SyncOutput struct {
	Pulled  bool       `json:"pulled"`
	Ready   []bd.Issue `json:"ready"`
	Claimed string     `json:"claimed"`
	Pushed  bool       `json:"pushed"`
}

// Sync enforces pull -> (claim) -> push (KB 1519 claim-before-work).
func (s *Service) Sync(ctx context.Context, in SyncInput) (SyncOutput, error) {
	var out SyncOutput
	if err := s.BD.DoltPull(ctx); err != nil {
		return out, err
	}
	out.Pulled = true
	ready, err := s.BD.Ready(ctx)
	if err != nil {
		return out, err
	}
	out.Ready = ready
	if in.ClaimID != "" {
		if err := s.BD.Claim(ctx, in.ClaimID); err != nil {
			return out, err
		}
		out.Claimed = in.ClaimID
	}
	if err := s.BD.DoltPush(ctx, false); err != nil {
		return out, err
	}
	out.Pushed = true
	return out, nil
}

func hasTunnelPrefix(u string) bool {
	const p = "http://localhost:50051/"
	return len(u) >= len(p) && u[:len(p)] == p
}

func remediationFor(d reconcile.Decision, project string) []string {
	switch d.Action {
	case reconcile.NeedKey:
		return []string{"Install the SSH key: chmod 600 ~/.ssh/swp_agent_team; test: ssh -i ~/.ssh/swp_agent_team swp@165.227.117.251 hostname"}
	case reconcile.NeedTunnel:
		return []string{"Start the tunnel: ssh -fNL 50051:127.0.0.1:50051 -i ~/.ssh/swp_agent_team swp@165.227.117.251"}
	case reconcile.NeedRemoteUnreachable:
		return []string{"Tunnel is up but remotesapi is silent — ask Jesse to check dolt-remote.service on claude-agent-team"}
	case reconcile.OriginConflict:
		return []string{"origin remote points elsewhere (" + d.Reason + "). Decide whether to re-home it to http://localhost:50051/" + project + " (run beads_setup with confirm=true) or keep git-backed sync."}
	case reconcile.ScenarioC_Create, reconcile.ScenarioA_SeedPush, reconcile.ScenarioB_Clone, reconcile.LocalSafeMigrate:
		return []string{"Run beads_setup to complete: " + d.Reason}
	}
	return nil
}
