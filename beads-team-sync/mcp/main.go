// Command beads-team-sync-mcp is a stdio MCP server that automates the SWP
// beads<->Dolt team-sync workflow (KB V2 topic 1518, claim-before-work 1519).
package main

import (
	"context"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/bd"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/exec"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/remote"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/service"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/tunnel"
	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/version"
)

type versionOutput struct {
	Version string `json:"version" jsonschema:"the running server version"`
}

func handleVersion(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, versionOutput, error) {
	return &mcp.CallToolResult{}, versionOutput{Version: version.Version}, nil
}

func newService() *service.Service {
	cfg := tunnel.DefaultConfig()
	r := exec.OSRunner{}
	dir, _ := os.Getwd() // the project dir the agent is working in
	return &service.Service{
		BD:      bd.New(r, dir),
		Remote:  remote.New(r, cfg),
		Cfg:     cfg,
		Project: bd.ProjectName(r, dir), // detected prefix; see note
		IsUp:    tunnel.IsUp,
	}
}

func main() {
	svc := newService()
	server := mcp.NewServer(&mcp.Implementation{Name: "beads-team-sync", Version: version.Version}, nil)

	mcp.AddTool(server, &mcp.Tool{Name: "beads_version", Description: "Report the beads-team-sync server version."}, handleVersion)

	mcp.AddTool(server, &mcp.Tool{Name: "beads_doctor",
		Description: "Diagnose the beads<->Dolt team-sync setup for this project: SSH key, tunnel, remote reachability, remote project existence, local db, and origin remote. Returns checks + remediation."},
		func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, service.DoctorOutput, error) {
			out, err := svc.Doctor(ctx)
			return &mcp.CallToolResult{}, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "beads_setup",
		Description: "One-time onboarding for this project: detect the scenario (A/B/C), handle origin conflicts and migration forks, and perform the safe path. Pass confirm=true to authorize ambiguous/destructive steps."},
		func(ctx context.Context, req *mcp.CallToolRequest, in service.SetupInput) (*mcp.CallToolResult, service.SetupOutput, error) {
			out, err := svc.Setup(ctx, in)
			return &mcp.CallToolResult{}, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "beads_sync",
		Description: "Daily guardrail: pull the shared beads db, list ready work, optionally claim an issue, then push (claim-before-work, KB 1519)."},
		func(ctx context.Context, req *mcp.CallToolRequest, in service.SyncInput) (*mcp.CallToolResult, service.SyncOutput, error) {
			out, err := svc.Sync(ctx, in)
			return &mcp.CallToolResult{}, out, err
		})

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("beads-team-sync-mcp: %v", err)
	}
}
