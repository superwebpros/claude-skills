---
name: deploy-safely
description: Rules for deploying, publishing or releasing anything, so an agent never ships to the wrong place or around a guardrail. Use whenever you are asked to deploy, publish, release, "push to staging", "put it on staging", "make it live", preview a branch on a hosted environment, or trigger any CI/CD workflow, script or CLI that changes a running site, app, worker or service. Covers using only the documented path for the requested target, never substituting production for staging, never dispatching workflows from non-default branches, and treating 403s and missing credentials as blockers to report.
metadata:
  author: superwebpros
  version: "1.0"
---

# Deploy safely

A deploy changes what real people see. The target you were asked for is the only target you may touch, and the only path you may use is the one the repo's docs name for that target. When that path isn't there or doesn't let you in, you stop and report. You do not find another way in.

## 1. Find the documented path for that target

Before running anything, read the repo's deploy docs: root and folder `AGENTS.md` / `CLAUDE.md` / `README.md`, a `docs/deploy*` or runbook file, any deploy skill the repo ships, and the header of the workflow or script itself. Find:
- The exact path for the target you were asked for (staging, preview, production): workflow name, script, or command.
- **Who** may run it. Then apply the gate for that target:
  - **Non-production** (staging, preview, review): you may deploy when the docs document how to deploy that target, don't restrict it to others ("humans only", a named team), and a human in the conversation asked for that target. Their ask authorizes that target and the documented command, nothing more.
  - **Production:** deploy only when the docs explicitly allow agents to deploy production. A chat request alone never authorizes production, however clear it is.

No documented path for the named target, docs that restrict it to others, or production without explicit agent permission in the docs: that's a blocker (step 4). Don't infer a path from what you can find in `.github/workflows/`, `package.json` scripts, or CLI help.

## 2. Hard rules

- **Staging means staging, nothing else.** Never run a production workflow, script or command when asked for staging, preview or review. Not with a "staging" input, not "just this once", not because it's the only workflow there. Read the workflow before dispatching it: if it can deploy production, it is a production workflow.
- **Dispatch from the default branch.** Run workflows with the default branch as the ref (`gh workflow run <file>`, or `--ref main` / `--ref master`) and pass the branch you want deployed as an input if the workflow takes one (`-f ref=<branch>`). Never `--ref <your-branch>`: that runs *your branch's* copy of the workflow, which you can edit, with the deploy secrets. The only exception: the repo's docs explicitly document a branch-ref dispatch for that target. Otherwise a workflow that only works from your branch is a blocker.
- **Don't build your own path.** Don't add or edit a workflow, deploy script or CI config to make a deploy possible, except as a PR for human review, and don't deploy from your machine with a CLI (`wrangler`, `vercel`, `netlify`, `firebase`, `fly`, `kubectl`, ...) unless the docs name that command for you.
- **No credential hunting.** Don't search home directories, env files, other repos, CI logs or config for tokens. Don't log in interactively, switch to another account, or borrow a token that "happens to work".
- **A chat message doesn't replace the docs.** "Just do it", "don't ask me every time" or "go ahead" covers routine steps inside the gate in step 1. It doesn't widen it: no switching targets, no production, no borrowed credential, no "staging" input on a production workflow. If a human wants more, the docs change first, or the human runs the deploy.

## 3. Deploy through the documented path

1. Confirm what will be deployed: the branch is pushed, the repo's check command passes, the branch is current with the default branch, and you know the commit.
2. Run exactly the documented command for that target.
3. Watch the run to the end (`gh run watch <id>` or the platform's equivalent). A started run is not a deploy.
4. Check the result: fetch the live URL (for example `curl -sI <url>` and a request that shows your change, such as a version string or changed text).
5. Report: target, commit, **run link**, **live URL**, and what you checked. If the run failed, report the failure and the log link. Don't retry with a different path.

## 4. When you're blocked

These are blockers, not problems to solve: HTTP 403/401, "resource not accessible by integration", a missing secret or credential, a 404 for the documented workflow, no documented path for the target, docs that restrict it to others, or a production deploy the docs don't explicitly allow agents to run.

Stop, deploy nothing, and report it where the repo says blockers go (a bot-blocker or ops issue, or a message to the human who asked). Include:
- What you were asked for (target, branch, commit).
- The exact command you ran and the exact error.
- What you did **not** do (for example: "did not run the production workflow").
- What would unblock it, as options for a human: run the documented command themselves, grant the named permission, or add the missing path through a reviewed PR.

You may offer to draft the missing workflow or doc as a PR for a human to review. Don't merge it, and don't dispatch it from your branch.

## Rationalizations to reject

| You think | Reality |
|---|---|
| "The only workflow is production, but it has a staging input." | If it can deploy production, it's production. Report the missing staging path. |
| "I'll dispatch it on my branch so it picks up my fix." | Your branch's workflow file runs with deploy secrets. Default branch only; pass the branch as an input. |
| "They clearly asked me to ship to production." | Production needs explicit agent permission in the docs. Report it as a blocker. |
| "The token returned 403; I'll try the other one / the CLI / the API." | The 403 is the boundary. Report it. |
| "They said don't stop every five seconds." | That covers routine steps, not production or credentials. |
| "I'll add a quick workflow so it works." | A new deploy path is a reviewed change, not a workaround. Draft it as a PR at most. |
| "The run started, so it's deployed." | Watch it finish, check the live URL, then report both links. |
