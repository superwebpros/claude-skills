---
name: pr-hygiene
description: The checklist for opening or updating a pull request so it lands green, current and honest. Use whenever you are about to create a branch for a change, push commits, open a PR, mark a PR ready for review, or report a PR as done, including from an existing or older clone. Covers starting fresh from the default branch, finding and running the repo's own checks, updating (never deleting or skipping) tests a change intentionally breaks, keeping written records, mapping the issue's checklist, leaving human-only decisions to humans, and the PR body format.
metadata:
  author: superwebpros
  version: "1.0"
---

# PR hygiene

A PR is a claim: "this is current, it passes, and it does what the issue asked." Every step below exists because an agent once made that claim when it wasn't true. Follow them in order. They apply to any engine and any repo; where a repo's own docs say something more specific, the repo wins.

## 1. Start from the current default branch

- `git fetch origin`, then branch from `origin/<default>` (usually `main` or `master`): `git switch -c <branch> origin/<default>`, or a fresh worktree off it.
- An existing clone is never "fresh enough", even if it is minutes old. Fetch first. If you must keep an existing branch, rebase it onto `origin/<default>` before you change anything.
- Right before every push, check again: `git fetch origin && git rev-list --count HEAD..origin/<default>`. Anything above `0` means rebase, then re-run the checks.
- An old clone with uncommitted changes: don't carry them over silently. Start a fresh worktree or clone; if those changes belong in your PR, stash them, apply them on the new branch, and say so in the PR.
- Don't build in someone else's dirty checkout. Stage files by name, not `git add -A`.

## 2. Read the local rules before editing

Before touching a folder, read its `AGENTS.md` (or `CLAUDE.md`, `README.md`, `CONTRIBUTING.md`), any doc that describes the slot or file you are editing, and the header comment of the file itself. They tell you where facts live, what is generated, and what not to touch.

If the change alters a shared fact (a price, plan, seat count, term, name, date), also follow the `source-of-truth-first` skill: the canonical doc changes first and every consumer is changed or listed.

## 3. Find and run the repo's checks

Use the repo's own check command, in this order:
1. `scripts/pr-check` (or the check script the root docs name), if it exists.
2. Else the **Checks** section of the edited folder's `AGENTS.md` or `README.md`.
3. Else the package's own test and typecheck scripts (for example `test` and `typecheck` in `package.json`, or the equivalent for the language).

Run the whole thing, not just the tests near your change. Paste its summary (pass/fail counts, the final lines) into the PR body. Never write "tests pass" from memory or from a partial run.

If you cannot run the checks (tool missing and can't be installed, no network, no credentials), say so in the PR body and open it as a **draft**. Installing a missing tool from the repo's lockfile or version file is part of the job, not a reason to skip.

## 4. Tests your change breaks on purpose

A test that fails because the behavior changed *as intended* is part of your change. Update its assertion to the new behavior **in the same PR**, and say why in the PR body ("expected three plans; the issue reduces it to one"). Never delete it, comment it out, mark it skipped, or loosen it until it proves nothing.

A test that fails for a reason unrelated to your change: check whether it also fails on `origin/<default>`. Either way it stays red in your report. Name it in the PR, and don't call the PR ready. If you have proved it fails identically on the default branch, put that evidence (command and output on both) in the PR and ask the human whether to mark ready anyway. Don't decide silently either way.

## 5. Never delete records

Written records are append-only. Don't remove or rewrite records of ids, decisions or history: `_note` fields or comments that record them, changelogs, `log.md` files, decision notes, dated history lines, or any written record of a live identifier (payment links, product or price ids, webhook ids, account ids). If a record is out of date, add a new dated line saying what changed; keep the old one. If a record looks like clutter, it is still the only copy. Leave it. (Ordinary code comments that record none of these can be edited.)

## 6. The issue's checklist, item by item

Quote each item from the issue in the PR body and mark it **done**, **not done** (with why), or **needs a human**.

- An item the issue reserves for a person ("X to confirm", "decide", "approve", "needs sign-off") is not yours to answer. Don't pick an answer in code, copy, or config, and don't wire a default that quietly makes the choice. Leave the existing value untouched, list it as **needs a human**, ask on the issue, and keep the PR in draft until it is answered.
- If the request in chat and the issue disagree, follow the issue and state the difference in the PR.
- Use `Closes #n` only when every item is done. Otherwise write `Refs #n`, so merging doesn't close an issue with open items.

## 7. Stay in your lane

- Change only what the task needs. Other problems you notice become a new issue, not extra edits.
- A finding about **another** PR (a bug, a conflict, a stale branch) goes on that PR as a comment, not into yours and not into a fix of its files.

## 8. The PR body

```
Refs #<n>            (Closes #<n> only if every item below is done)

## Checklist (from the issue)
- "<item 1>": done (<file>)
- "<item 2>": not done, because ...
- "<item 3>": needs a human, I did not choose

## Checks
<command you ran>
<pasted summary: N passed, M failed, typecheck result>
Tests updated on purpose: <file>: <old expectation> -> <new>, because ...

## Live effects
<only if the change touches money, mail, auth, or a dated deadline:
what a real customer/user will see or be charged/sent/allowed once merged,
and anything outside the repo that must change first (a payment link, a
sending template, a scheduled send). Write "none" if none.>

## Not verified
<what you did not run or could not check>
```

## 9. Ready means green

Don't mark a PR ready, request review, or tell anyone it is done while any check is red (unless a human said yes to the proven-on-default case in step 4), any checklist item is unanswered, or the branch is behind the default branch. Report the state as it is: "draft, 2 tests failing, one item needs a human."

## Rationalizations to reject

| You think | Reality |
|---|---|
| "The clone is only a few hours old." | Other people merged in those hours. Fetch and rebase. |
| "The test expects the old behavior, so I'll skip/delete it." | Update the assertion and give the reason. A deleted test hides the next regression. |
| "That failure was there before me." | Maybe. Prove it against the default branch and report it. It is still red. |
| "I'll pick the obvious answer to the confirm item to keep moving." | The issue reserved it for a human. A guess on a live page is a wrong price or product. |
| "Keeping the existing value is not a choice." | Leaving it is fine; presenting it as settled is not. Mark it **needs a human**. |
| "This `_note` / old id is clutter." | It may be the only record of a live id. Append, never delete. |
| "Pre-existing failures are noise; the PR is basically ready." | Ready means green. Say what's red. |
| "No check script, so I'll just say it builds." | Find the folder's Checks or the package scripts. Paste the real output, or open as draft. |
