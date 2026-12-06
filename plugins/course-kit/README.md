# Course Kit

Four linked skills for creating, or repackaging, an online course with the 30-day course-creator
(30DCC) method: **sell before you build, and build the smallest course that reaches one measurable
result.**

| Skill | Does |
|-------|------|
| `course-architect` | Idea, or existing material → foundations → research and a proceed/refine/pivot verdict → MVPC course map → offer and price recommendation. Keeps the course's status card. |
| `course-scriptwriter` | Every recorded script, in order: value video, welcome video, lessons, upsells, VSL. Each gets a scripting approach and slide cues, plus an avatar (HOOK/BODY/CTA) version when needed. |
| `course-builder` | Lesson pages, daily prompts, worksheets, bonuses, and an LMS outline (for example GoHighLevel) that a person loads by hand. |
| `course-deck` | Turns a script's `[SLIDE: ...]` cues into a reveal.js deck in a repo whose theme is locked, then previews and commits it. |

The loop: **course-architect** writes `course/README.md` and `course/mvpc/course-map.md`. Lesson ids
in the map key every later file. **course-scriptwriter** writes `course/scripts/<id>.md` and marks
`deck: needed`. **course-deck** builds those decks. **course-builder** makes everything students read
or do.

## Setup

- **Course folder:** one per course. The default is `<product>/course/`. Your project's instructions
  name it.
- **Method notes** (`COURSE_METHOD_DIR`, or the path your project context names): your own notes on the
  30DCC method. The architect uses `foundations.md`, `research-and-verdict.md` and `mvpc.md`. The
  scriptwriter uses `approaches.md`, `value-video.md`, `course-videos.md` and `recording.md`. They aren't
  shipped here; the skills work without them, with less detail.
- **Deck repo** (course-deck): a repo that holds an `AGENTS.md` layout list, `scripts/new-deck.sh`,
  `scripts/check.sh`, `scripts/serve.sh`, a locked `theme/`, and `templates/deck.html`.

## Install

```bash
claude plugin install course-kit@superwebpros
# or one skill:
npx skills add superwebpros/claude-skills --skill course-architect -a claude-code
```
