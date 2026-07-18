# beads-team-sync plugin — design (2026-07-16, rev. 2026-07-17)

> Status: **design locked, build starting.** Open questions from the original
> capture were resolved with Jesse on 2026-07-17 (see Resolved decisions). The
> tool boundary changed from scripts-first to a **Go MCP server** during that
> session. **Plugin's eventual home is the `superwebpros/claude-skills`
> marketplace repo, NOT `aiprocesspros`** — this spec lives here as the capture
> point and moves into `claude-skills` as build phase 1.

## Motivation
Implement the SWP KB guide **"Beads Remote Sync: Team Setup Guide V2"**
(kb.superwebpros.com topic **1518**; companion "Claim-Before-Work" topic **1519**)
as a reusable Claude Code **plugin** so every teammate/agent gets the beads↔Dolt
sync workflow as an automated guardrail instead of tribal knowledge.

Direct trigger: this session hit the exact failure the guide *doesn't* cover — a
`bd` v49→v53 schema-migration block — and `aiprocesspros` isn't even in the remote
project list. A plugin that automates setup + daily sync + doctor would have
prevented the stall. Building it is also dogfooding APP's own thesis.

## Resolved decisions (locked with Jesse 2026-07-17)
- **Scope: full lifecycle** — one-time setup + daily guardrail + doctor.
- **Skill shape: three skills** (`beads-setup`, `beads-sync`, `beads-doctor`) over
  one mega-skill. Cleaner triggering, smaller per-skill context; matches KB 1519.
- **Tool boundary: MCP server** (overrides the original scripts-first lean). The
  skills call MCP tools rather than bash helpers.
- **MCP runtime: Go, single static binary.** No node/python runtime required on
  teammate machines (mac + windows); matches the beads/dolt ecosystem (both Go).
- **Binary delivery: GitHub Release + download-on-setup.** `goreleaser` publishes
  per-platform binaries; a version-pinned launcher downloads the right one on first
  run. `superwebpros/claude-skills` is **public**, so downloads need no auth.
- **Cross-platform launcher: POSIX `sh`**, relying on **Git Bash on Windows** (a
  documented prereq — teammates already clone repos and use SSH). No committed
  bootstrapper binary.
- **Version pinning:** the launcher reads the target binary version from
  `plugin.json` (single source of truth) so plugin and binary versions move together.
- **Home: the SuperWebPros marketplace** = GitHub repo **`superwebpros/claude-skills`**
  (registered locally as marketplace name `director-kit`; remote
  `git@github.com:superwebpros/claude-skills.git`; default branch `main`). Each
  plugin is a top-level dir with `.claude-plugin/` + `skills/`, registered in the
  root `.claude-plugin/marketplace.json`.
- **Dev working copy:** fresh clone at **`~/projects/claude-skills`** (NOT the
  managed marketplace cache at `~/.claude/plugins/marketplaces/director-kit`).
- **Spec home:** move this spec into `claude-skills/beads-team-sync/` at build
  start; leave a pointer stub in `aiprocesspros`.

## Design

### Plugin layout (`superwebpros/claude-skills/beads-team-sync/`)
```
beads-team-sync/
  .claude-plugin/plugin.json    # name, version (== target binary version)
  .mcp.json                     # invokes scripts/launch.sh (stdio)
  mcp/                          # Go module — the MCP server
    go.mod
    main.go                     # stdio MCP server; tool registration
    internal/
      tunnel/                   # ensure tunnel (launchd | ssh -fNL | win task)
      remote/                   # ssh + dolt remote inspection
      reconcile/                # schema drift: shared-vs-local fork decision
      bd/                       # wrappers around the bd CLI
  scripts/
    launch.sh                   # detect os/arch, download+cache binary, exec (Git Bash on win)
  .goreleaser.yaml              # darwin arm64/amd64, windows amd64, linux amd64
  skills/
    beads-setup/SKILL.md        # one-time onboarding per machine/project
    beads-sync/SKILL.md         # daily guardrail (the everyday one)
    beads-doctor/SKILL.md       # diagnose + fix
  reference/
    projects.md                 # remote db-name map
    server.md                   # host/user/port/key-path (NON-secret)
  docs/design.md                # this spec (moved here at phase 1)
```

### MCP tools (exposed by the Go binary, stdio)
- **`beads_doctor`** (read-only) — tunnel listening on `127.0.0.1:50051`? remote
  reachable? remote has this project? schema matches local? local db present?
  Returns structured status + exact remediation for each KB failure mode plus the
  migration-fork case.
- **`beads_setup`** — verify SSH key → ensure tunnel → auto-detect scenario A/B/C →
  **reconcile schema** (shared vs local-only) → verify `bd list`. Returns what it
  did + next steps.
- **`beads_sync`** — daily: pull → report claimed/available/mine → enforce
  claim-then-push → end-of-session push. (KB 1519's proposed skill.)

The binary shells out to `ssh` / `dolt` / `bd` (all existing prereqs) and manages
the tunnel subprocess natively.

### Three skills (thin drivers over the MCP tools)
- **beads-setup** — drives `beads_setup`, walks the user through onboarding + any
  reconcile confirmation.
- **beads-sync** — drives `beads_sync`; the everyday guardrail at session start/end.
- **beads-doctor** — drives `beads_doctor`; prints diagnosis + remediation.

### Distribution / data flow
- `goreleaser` builds `darwin-arm64/amd64`, `windows-amd64`, `linux-amd64`; publishes
  to GitHub Releases under a namespaced tag (`beads-team-sync/vX.Y.Z`) on the public
  repo, with a `checksums.txt`.
- `.mcp.json` invokes `scripts/launch.sh`. On first run the launcher: reads the pinned
  version from `plugin.json` → detects OS/arch → downloads the matching binary into a
  cache dir (`${XDG_CACHE_HOME:-~/.cache}/beads-team-sync/<version>/`; `%LOCALAPPDATA%`
  on Windows) → verifies against `checksums.txt` → `chmod +x` → `exec`s it (stdio).
  Subsequent runs reuse the cached binary. Zero toolchain required.

### Migration-reconcile logic (net-new beyond KB V2 — the thing that stranded us)
Detect schema drift → check whether the **remote** is already migrated → decide
**bootstrap** (remote ahead) vs **designated-migrate** (remote behind, only with
explicit single-migrator confirmation). Encodes the "don't fork the schema" rule
(`#4259`) as a guardrail. Local-only nuance we found: when the Dolt runtime is
gitignored and the tracker is empty, a local `bd migrate` is safe (no shared schema
to fork) — the reconciler must distinguish shared vs local-only.

### Secrets
SSH key stays at `~/.ssh/swp_agent_team`, referenced by path — never copied into the
plugin (per `~/.credentials` rule). Only non-secret host/port/project data in `reference/`.

## Remote facts (from KB 1518)
- Server: `claude-agent-team` (165.227.117.251), DigitalOcean; Dolt 1.83.8; systemd
  `dolt-remote.service` under user `swp`; port **50051** firewalled (SSH-tunnel only,
  key-based, no remotesapi auth).
- Tunnel: `ssh -fNL 50051:127.0.0.1:50051 -i ~/.ssh/swp_agent_team swp@165.227.117.251`
  (launchd `com.superwebpros.dolt-tunnel.plist` on mac; scheduled task on Windows).
- Remote project DBs: `oneclickai`, `evolate`, `ai-lms`, `swp-next`. **`aiprocesspros`
  is NOT yet on the remote** → needs Scenario C (ssh-create db + init + push).
- Prereqs: `bd` v1.0.0+, `dolt` CLI, repo clone, SSH key. (Local tooling confirmed
  2026-07-17: `bd` 1.1.0, `dolt` 2.1.10.)

## Validation / dogfood
First real use = run `beads-setup` against **`aiprocesspros`**: registers the missing
remote DB (Scenario C) and validates the whole flow end-to-end. (Local `bd` was
already unblocked this session via a safe local `bd migrate` to v1.1.0.)

## Execution phases (→ beads children under aiprocesspros-c7h)
1. **Scaffold** — clone `claude-skills` to `~/projects/claude-skills`; create
   `beads-team-sync/` with `plugin.json`, Go module skeleton, `.mcp.json`,
   `.goreleaser.yaml`, `scripts/launch.sh`; register in `marketplace.json`; move this
   spec into the plugin dir + leave a pointer stub in `aiprocesspros`.
2. **Build the MCP server (Go)** — implement `beads_doctor`, `beads_setup`,
   `beads_sync`; tunnel management; remote inspection; reconcile (shared-vs-local).
   Wire the release pipeline (`goreleaser`) + the download-on-run launcher.
3. **Author the 3 skills** — thin SKILL.md drivers over the MCP tools.
4. **Author `reference/` docs** — projects, server (non-secret).
5. **Dogfood** — `beads-setup` on `aiprocesspros` (Scenario C) + validate end-to-end.
6. **Publish** — cut the first `beads-team-sync/vX.Y.Z` release, push, bump
   `marketplace.json`, verify install from the marketplace.

Related: KB 1518/1519; [[jfl-42-web-page-team]] (portable-teams strategy); this
session's `bd` migration reconciliation.
