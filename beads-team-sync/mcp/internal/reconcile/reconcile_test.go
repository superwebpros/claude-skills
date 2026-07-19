package reconcile

import "testing"

func base() State {
	return State{
		KeyOK: true, TunnelUp: true, RemoteReachable: true,
		RemoteHasProject: true, LocalDBPresent: true, TrackerShared: true,
		ExistingOriginURL: "http://localhost:50051/aiprocesspros",
		LocalSchema:       "1.1.0",
	}
}

func TestDecide(t *testing.T) {
	tests := []struct {
		name string
		mut  func(*State)
		want Action
	}{
		{"no key", func(s *State) { s.KeyOK = false }, NeedKey},
		{"no tunnel", func(s *State) { s.TunnelUp = false }, NeedTunnel},
		{"remote unreachable", func(s *State) { s.RemoteReachable = false }, NeedRemoteUnreachable},
		{"origin points at git not tunnel", func(s *State) {
			s.ExistingOriginURL = "git+https://github.com/superwebpros/aiprocesspros.git"
		}, OriginConflict},
		{"brand new project (scenario C)", func(s *State) {
			s.RemoteHasProject = false
			s.ExistingOriginURL = ""
		}, ScenarioC_Create},
		{"existing local, remote missing, no origin -> C", func(s *State) {
			s.RemoteHasProject = false
			s.LocalDBPresent = true
			s.ExistingOriginURL = ""
		}, ScenarioC_Create},
		{"remote has it, no local db (fresh clone) -> B", func(s *State) {
			s.LocalDBPresent = false
			s.ExistingOriginURL = ""
		}, ScenarioB_Clone},
		{"remote has it, local db, no origin yet -> A seed", func(s *State) {
			s.ExistingOriginURL = ""
		}, ScenarioA_SeedPush},
		{"local-only tracker schema drift is safe to migrate", func(s *State) {
			s.TrackerShared = false
			s.RemoteHasProject = false
			s.ExistingOriginURL = ""
		}, LocalSafeMigrate},
		{"all good -> in sync", func(s *State) {}, InSync},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := base()
			tt.mut(&s)
			got := Decide(s)
			if got.Action != tt.want {
				t.Fatalf("Decide=%s, want %s (reason: %s)", got.Action, tt.want, got.Reason)
			}
		})
	}
}

func TestScenarioCNeedsNoConfirmButMigrateDoes(t *testing.T) {
	s := base()
	s.TrackerShared = false
	s.RemoteHasProject = false
	s.ExistingOriginURL = ""
	if d := Decide(s); d.Action != LocalSafeMigrate || d.RequiresConfirm {
		t.Fatalf("local-only migrate should not require confirm: %+v", d)
	}
}
