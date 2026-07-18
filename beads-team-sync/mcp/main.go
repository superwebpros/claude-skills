// Command beads-team-sync-mcp is a stdio MCP server that automates the SWP
// beads<->Dolt team-sync workflow (KB V2 topic 1518, claim-before-work 1519).
package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/superwebpros/claude-skills/beads-team-sync/mcp/internal/version"
)

type versionOutput struct {
	Version string `json:"version" jsonschema:"the running server version"`
}

func handleVersion(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, versionOutput, error) {
	return &mcp.CallToolResult{}, versionOutput{Version: version.Version}, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "beads-team-sync", Version: version.Version}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "beads_version", Description: "Report the beads-team-sync server version."}, handleVersion)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("beads-team-sync-mcp: %v", err)
	}
}
