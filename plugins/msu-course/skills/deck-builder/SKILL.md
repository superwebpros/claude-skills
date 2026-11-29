---
name: deck-builder
description: "Build or revise one reveal.js class deck for MSU SSC 490-005 in the msu-slides repo from its session plan: markdown slides + HTML wrapper + course index card + assets, previewed locally, committed, and published (push to master = live on GitHub Pages) only on the instructor's word. Use when asked to build, make, draft, update or fix the slides/deck for a session ('build the S21 deck', 'slides for Thursday', 'the deck needs the new timeline'), when a deck request bead is waiting, or after publishing to put the deck link back in the course calendar and plan. Not for writing the session plan itself (lesson-planning) or student handouts (course-student-docs)."
---

# Deck Builder — SSC 490-005

> **Setup.** Part of the `msu-course` plugin with `lesson-planning`, `lesson-retrospective` and
> `course-student-docs`. Run from the slides repo root (`msu-slides`) or set `SLIDES_REPO`. Set
> `COURSE_ROOT` to the course vault folder holding `course-calendar.md`. Optional: `PILOT_DECKS`
> (a previous offering's decks, read-only, e.g. `ssc-493/`).

A deck is the **projected outline of a plan someone already approved**. The plan's *Roadmap (deck
outline)* section is the content; you turn it into slides that match the course's look. The
instructor's rule, from lesson planning: *"ABSOLUTELY NONE of your prose should make it into the deck."*
Slides carry the outline, the vocabulary the plan lists, the dates and the links: nothing you wrote.

## Ground rules

- **Plan first.** No plan, or a plan without a Roadmap section → stop and say what's missing. Never
  invent an activity, a timing, a date or a definition the plan doesn't give.
- **The calendar decides** session number and date (`$COURSE_ROOT/course-calendar.md`). Old filenames
  may carry pilot numbering; the calendar wins.
- **Decks are big (25-35 KB).** Read 50-70 lines at a time around what you need; never a whole deck.
- **Pilot decks are frozen.** Copy a slide into the Fall deck; never edit the pilot file.
- **No student names, grades or transcript quotes** on a slide unless the plan puts them there.
- **Publishing is live.** Pages builds from `master`; a push is public within minutes. Push only after
  the instructor says "publish" for this deck, after he has seen the preview.

## Step 1 — Locate the session

```bash
ROOT="${SLIDES_REPO:-$PWD}"; COURSE="${COURSE_ROOT:?set COURSE_ROOT}"
grep -nE '^\|' "$COURSE/course-calendar.md" | grep -E "\| *0?$N *\|"     # N = session number
ls "$ROOT/ssc-490/markdown" | grep -E "session-0?$N-"                      # existing deck?
```

If a deck request bead exists, it names the plan path and due date: claim it before building
(`bd update <id> --claim`).

## Step 2 — Read the inputs (in this order)

1. The session plan (`units/<NN-unit>/<NN>-<slug>.md`): **Outcome**, **Roadmap (deck outline)**,
   vocabulary to define, dates table, and any `NN-deck-beats.md` beside it.
2. The previous Fall deck's wrapper and first 60 lines of its markdown: the current look.
3. `CLAUDE.md` in the slides repo: separators and structure.
4. Only if the plan asks for one: a pilot slide to adapt, or a real example (course transcript search).

## Step 3 — Write the files

Slug = the plan's slug. Files, all under `ssc-490/`:

| File | How |
|---|---|
| `markdown/session-NN-<slug>.md` | Slides. Starts with slide content (no front matter: no deck has it). |
| `session-NN-<slug>.html` | Copy the most recent Fall wrapper; change `<title>`, the title slide (course line, `Session NN: <Title>`, weekday + date, instructor) and `data-markdown`. Keep its `Reveal.initialize` (1280x720, slideNumber, plugins). Keep per-deck CSS in its `<style>` block. |
| `index.html` | Find the session's `session-card slot` in its week section; add `ready` to its class and a `<a href="session-NN-<slug>.html" class="session-link">View slides</a>`; set the title from the calendar. |
| `assets/` | Images, SVGs, QR codes. One folder per deck when there are many (`assets/flow-design/`). Prefer SVG; keep PNGs small. |

Slide markdown:

- `---` on its own line between horizontal slides, `;;;` between vertical ones, `Note:` starts
  speaker notes. Blank lines around separators.
- `##` per slide title. The plan's dates table usually opens the deck.
- Layouts are inline HTML in the markdown (flex/grid `<div>`s, the course's blue `#e7f5ff`/`#1971c2`
  boxes, orange `#ffd8a8`/`#e8590c` for "now"). Reuse the previous deck's patterns; don't invent new ones.
- Vocabulary from the plan gets a slide or a `.vocab` line where it's first used.
- Speaker notes may carry the plan's steering cues for the instructor. They're still not your prose:
  quote the plan.

## Step 4 — Check

```bash
cd "$ROOT"
grep -nE '^(---|;;;)$' ssc-490/markdown/session-NN-<slug>.md | wc -l      # slide count sane?
grep -noE '(src|href)="[^"#:]+"' ssc-490/session-NN-<slug>.html ssc-490/markdown/session-NN-<slug>.md \
  | while IFS='"' read -r _ p _; do [ -e "ssc-490/$p" ] || echo "missing: $p"; done
git status -s ssc-490
```

Then give the instructor the preview: `npm start`, then
`http://localhost:8000/ssc-490/session-NN-<slug>.html` (`S` = speaker notes, `?print-pdf` = PDF). The
server runs until stopped: hand over the command; don't leave one running.

## Step 5 — Commit, then publish on his word

```bash
git add ssc-490/markdown/session-NN-<slug>.md ssc-490/session-NN-<slug>.html ssc-490/index.html ssc-490/assets/<new files>
git commit -m "feat(deck): add Session NN deck for <topic>"     # "fix(deck): ..." for revisions
```

Exact paths only: never `git add -A` / `.`, never `.beads/` or `.claude/`. When he says publish:
`git push origin master`. Rejected → `git pull --rebase` once; a conflict → stop and report. Never
`--force`. CI runs spellcheck and tests on push; check the run (`gh run list -L 2`) and report it.

## Step 6 — Close the loop in the vault

After the push is live (`https://msu-slides.superwebpros.com/ssc-490/session-NN-<slug>.html`):

1. Put the URL in the Slides column of that session's row in `course-calendar.md`.
2. Add it to the session plan (its Prep/Slides line).
3. Close the deck bead with the URL (`bd close <id> --reason="published <url>"`).

Those two vault edits are the only vault writes this skill makes.
