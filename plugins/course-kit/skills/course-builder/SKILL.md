---
name: course-builder
description: "Build the parts of an online course that students read or do rather than watch, from an approved course map (course-architect): lesson pages, daily prompts, worksheets, bonus material, and an LMS-ready module/lesson outline (for example GoHighLevel memberships) that a person loads by hand. Also repackages existing assets (prompt banks, skill libraries, old lesson scripts) into that structure, with every source tracked. Use when asked to 'build the lessons', 'write the daily prompts', 'make a worksheet for lesson 4', 'create the course outline for GHL', 'package the bonuses', or 'turn these prompts into the course'. Not for recorded scripts (course-scriptwriter), slides (course-deck) or course planning (course-architect)."
---

# Course Builder

> **Setup.** Part of the `course-kit` plugin. Your project names the course folder; the default is
> `<product>/course/`. It holds `README.md` (status card) and `mvpc/course-map.md` (lesson ids,
> outcomes and the course shape), both from `course-architect`, plus `scripts/` from
> `course-scriptwriter`.

Build only from an **approved** course map. The map's lesson ids (`NN`) are the keys: every file you
make carries one, and you never renumber.

## What you make

| File | One per | Contents |
|---|---|---|
| `lessons/NN-<slug>.md` | lesson | the student-facing lesson page (below) |
| `prompts/NN-<slug>.md` or `prompts/day-DDD.md` | lesson or day | exercise/prompt cards (below) |
| `worksheets/NN-<slug>.md` | lesson that needs one | fill-in worksheet: instructions, numbered fields, an example row |
| `bonuses/<slug>.md` | bonus in `mvpc/offer.md` | the bonus itself, or a pointer to the asset plus how to use it |
| `ghl-outline.md` | course | the outline a person loads into the LMS (below) |
| `sources.md` | course | where every repackaged item came from (path → used in) |

All files carry front matter: `type` (Lesson / Prompt / Worksheet / Bonus / Outline), `course`,
`lesson`, `status: draft | approved`, and `sources` when content was adapted.

### Lesson page
```markdown
# NN. <Lesson title>
**You'll be able to:** <outcome from the course map>
**Time:** <minutes>   **You'll need:** <worksheet / timer / tool>

<Video placeholder: scripts/NN-<slug>.md>

## The idea
<3-6 short paragraphs or bullets, drawn from the script or course map. Not new teaching.>

## Do this now
<the exercise: numbered steps; link the prompt or worksheet>

## Before the next lesson
<one line>
```

### Prompt card (the daily-practice shape)
`Micro-lesson` (2-4 sentences) → `Prompt` (one, concrete, sensory) → `Timer` (minutes) →
`Target` (word count) → `Stop + reset` (one grounding or wrap-up line). One card per day or per
exercise, numbered to match the map.

### `ghl-outline.md` (LMS outline, filled in by hand)
```markdown
# <Course title>: LMS outline
Product: <name>   Access: <offer / tag>   Drip: <none | N days per module>

## Category 1: <module name>      (course-map module)
- **Lesson NN: <title>**
  - Video: <file or "to record"> · Script: scripts/NN-<slug>.md · Deck: <path or none>
  - Body: lessons/NN-<slug>.md (paste)
  - Attachments: worksheets/NN-<slug>.md (export PDF)
  - Status: draft | ready
```
Use the LMS's own words (in GoHighLevel memberships: product → category → lesson; drip per category).
A checklist at the bottom lists what a person must do in the LMS, in order.

## Repackaging existing assets
1. Inventory the existing assets: path, kind, count. Map each one to a lesson id, or mark it unused.
2. Adapt; don't copy blind. Keep the original's meaning, fit the course's voice, and record the
   change in `sources.md`.
3. Gaps (a lesson with no material) go to the status card's Open questions. Don't pad.

## Rules
- Never create, edit or publish anything in the LMS, payment platform or email tool, even if a
  connector allows it. The outline is the hand-off.
- Teaching comes from the course map, the scripts or the owner's material. If something's missing,
  write `[PRESENTER: what's needed]`.
- No invented results, testimonials or clinical claims.
- When you're done, update your line in the status card's Pipeline.
