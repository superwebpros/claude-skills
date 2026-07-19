// Package reconcile decides the setup path for a project from observed state.
// It encodes KB V2 Scenarios A/B/C plus two cases the KB does not cover:
// the origin-points-at-git conflict, and the shared-vs-local migration fork.
package reconcile

// Action is a setup decision.
type Action string

const (
	NeedKey               Action = "need_key"                // SSH key missing/rejected
	NeedTunnel            Action = "need_tunnel"             // tunnel not listening
	NeedRemoteUnreachable Action = "need_remote_unreachable" // tunnel up but remotesapi not answering
	OriginConflict        Action = "origin_conflict"         // origin remote exists but points elsewhere (e.g. git+https)
	ScenarioC_Create      Action = "scenario_c_create"       // project not on remote -> create + seed
	ScenarioA_SeedPush    Action = "scenario_a_seed_push"    // local db, remote has project, no origin -> add remote + push --force
	ScenarioB_Clone       Action = "scenario_b_clone"        // remote has project, no local db -> clone
	LocalSafeMigrate      Action = "local_safe_migrate"      // local-only tracker; local bd migrate is safe (no shared schema)
	InSync                Action = "in_sync"                 // nothing to do
)

// State is the observed situation. Booleans are checked cheaply upstream by the
// tunnel/remote/bd packages; strings are raw values.
type State struct {
	KeyOK             bool
	TunnelUp          bool
	RemoteReachable   bool
	RemoteHasProject  bool
	LocalDBPresent    bool
	TrackerShared     bool   // is the beads Dolt db shared with a team (vs local-only)?
	ExistingOriginURL string // "" if no origin remote configured
	LocalSchema       string
	RemoteBdVersion   string
}

// Decision is the outcome plus human-readable rationale.
type Decision struct {
	Action          Action
	Reason          string
	RequiresConfirm bool
}

const tunnelURLPrefix = "http://localhost:50051/"

// Decide returns the setup path. Precedence runs prerequisites first, then the
// origin-conflict guard, then the project-existence branch.
func Decide(s State) Decision {
	switch {
	case !s.KeyOK:
		return Decision{NeedKey, "SSH key ~/.ssh/swp_agent_team is missing or not authorized", false}
	case !s.TunnelUp:
		return Decision{NeedTunnel, "SSH tunnel to 127.0.0.1:50051 is not listening", false}
	case !s.RemoteReachable:
		return Decision{NeedRemoteUnreachable, "tunnel is up but the Dolt remotesapi is not answering", false}
	}

	// An origin that exists but is NOT the team tunnel URL must be resolved by a
	// human (aiprocesspros currently has origin=git+https). Do not clobber it.
	if s.ExistingOriginURL != "" && !hasPrefix(s.ExistingOriginURL, tunnelURLPrefix) {
		return Decision{OriginConflict,
			"origin remote already exists and points at " + s.ExistingOriginURL +
				" (not the team tunnel); resolve before adding the team remote", true}
	}

	if !s.RemoteHasProject {
		if !s.TrackerShared {
			return Decision{LocalSafeMigrate,
				"tracker is local-only and not on the remote; a local bd migrate is safe (no shared schema to fork)", false}
		}
		return Decision{ScenarioC_Create,
			"project is not on the remote; create the remote db and seed it (Scenario C)", false}
	}

	// Remote has the project.
	if !s.LocalDBPresent {
		return Decision{ScenarioB_Clone,
			"remote has the project but there is no local db; clone it (Scenario B)", false}
	}
	if s.ExistingOriginURL == "" {
		return Decision{ScenarioA_SeedPush,
			"local db exists and remote has the project but no origin is configured; add the remote and push --force (Scenario A)", false}
	}
	return Decision{InSync, "origin is the team tunnel and both sides have the project", false}
}

func hasPrefix(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }
