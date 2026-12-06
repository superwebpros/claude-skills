---
name: course-architect
description: "Take an online-course idea, or a pile of existing material to repackage, to a validated plan using the 30-day course-creator (30DCC) method. The stages run in order: foundation files (interview, expertise, target market, research punch list, competitors, differentiation statement with a quantifiable end result), market research ending in a proceed / refine / pivot verdict, the minimum viable course (MVPC) map of modules and lessons, then the offer and price recommendation. Use when someone says 'I have a course idea', 'scaffold a course', 'is this course worth making', 'research the market for', 'map the course', 'design the MVPC', 'price this course', 'turn these skills/scripts/prompts into a course', or compares two course ideas. Not for writing video scripts (course-scriptwriter), lesson pages or worksheets (course-builder), or slides (course-deck)."
---

# Course Architect

> **Setup.** Part of the `course-kit` plugin. The siblings are `course-scriptwriter`, `course-builder`
> and `course-deck`. You need:
> - **Course folder:** where this course's files live. Your project names it; the default is
>   `<product>/course/`.
> - **Method notes:** a folder of 30DCC notes (`foundations.md`, `research-and-verdict.md`,
>   `mvpc.md`). Your project context names it, or set `COURSE_METHOD_DIR`. If you can't find them,
>   say so and work from this file alone.

The point of this skill: **sell before you build, and build the smallest course that reaches one
specific, measurable result.** Every stage writes files that the next stage, and the other course-kit
skills, read.

## Stages and gates

| # | Stage | Writes (in the course folder) | Gate (a human approves) |
|---|---|---|---|
| 0 | Status card | `README.md` | n/a |
| 1 | Foundations | `foundations/00-interview-notes.md` ... `05-differentiation-statement.md` | target market + QER |
| 2 | Research + verdict | `research/verdict.md` (+ `research/sources.md`) | proceed / refine / pivot |
| 3 | MVPC map | `mvpc/course-map.md` | the map |
| 4 | Offer + price | `mvpc/offer.md` | offer and price, decided by the owner, never by you |

Do one stage per conversation where you can. Never start a stage before the previous gate is
approved. Record each approval in the status card (who approved, when).

### 0. Status card: `README.md`
Front matter: `type: Course`, `title`, `product`, `stage` (foundations | research | mvpc | offer |
scripting | production | launched), `updated`. Body sections:
- **Promise:** the QER, in one line.
- **Decisions:** a table with decision, value, who, and when.
- **Open questions**
- **Pipeline:** one line per skill: what's done and what's next.
- **Links**

Every course-kit skill reads it first and updates its own Pipeline line.

### 1. Foundations
Interview first; create files only once you have answers. Two paths:
- **Path A:** they don't know the topic. Mine their expertise (skills learned, goals reached for
  themselves and for others).
- **Path B:** they know the topic. Go straight to who it's for and the result.

The method notes (`foundations.md`) give each file's questions and template. What "done" looks like:
- **One** specific target market.
- A **QER**: a quantifiable end result with a timeframe. State 1 is where students start, State 2 is
  where they end up.
- A credible reason this creator can teach it.
- A differentiation statement covering the QER, timeframe, effort, experience, the pain removed, and price.

**Repackaging existing material:** before the interview, make an inventory. For each asset, give its
path, what it is, a count, and the result it already delivers. Then ask: what QER would these assets
reach if they were put in order? What's missing?

### 2. Research and verdict
Research the outside world, not the creator's opinion. Use the web, and cite every claim with a link.
- **Demand signals:** people buying (courses, books, paid communities), people asking (forums,
  Reddit, comments, Q&A), credible coverage. Quote the market's own words in `02-target-market-demand.md`.
- **Competitors and alternatives:** 5-10, including free, DIY and do-nothing. For each: price,
  promise, format, strengths and gaps. Write them in `04-competitive-analysis.md`.
- **Verdict** in `research/verdict.md`:
  - **Proceed:** the demand is there and you have a credible 10x angle.
  - **Refine:** the demand is real, but the market or the QER needs narrowing.
  - **Pivot:** weak demand, or no credible angle.

  Say what would change the verdict. Thresholds are in `research-and-verdict.md`.
- **Comparing two ideas:** run stages 1-2 lightly for each, and put a side-by-side table at the top of
  each verdict. Recommend one.
- **Credibility check:** if the course teaches a result the creator hasn't achieved yet (for example,
  profitable ads), flag it. Propose a narrower promise they can prove, or a "build it with me" founding
  cohort.

### 3. MVPC map: `mvpc/course-map.md`
Map **backward from State 2**. The Welcome module comes first, the State 2 bookend comes last, and
between them sits the straightest line of lessons. Cut anything that isn't on that line, and list it
under "Build after launch".
- Give each lesson a stable id `NN` (01, 02, ...), a slug, an outcome ("the student can ..."), and a
  type: concept, demo, exercise, or milestone. Other skills key off these ids, so never renumber them.
  Add new lessons with the next free id.
- Pick a **course shape**. Examples: modules of 10-20 minute videos, or a daily-practice shape
  (micro-lesson + prompt + timer + word target) across N weeks. Say why that shape fits this QER.
- **Before launch** you need only the value video, the welcome video, and the sales assets. Say so in
  the map, so the scriptwriter starts with the value video.

### 4. Offer and price: `mvpc/offer.md`
- **The offer:** core course, bonuses (ranked by how much each speeds up the QER), guarantee,
  community, and any pre-launch / early-adopter framing.
- **Price:** follow `mvpc.md`. Estimate the target value, start low for traction, and show the funnel
  math (average order profit must be greater than cost per acquisition). Give **one** recommended price
  with its reasons, and list the assumptions to test. The owner decides.

## Rules
- Never invent demand, numbers, testimonials, credentials or competitor facts. No source means it
  doesn't go in.
- Recommend one option at each gate, not a menu.
- Never touch the payment platform, LMS or ad account. Your output is files, and people act on them.
- Hand-off: when the map is approved, update the status card's Pipeline. Next step: `course-scriptwriter`
  writes the value video, then `course-builder` and `course-deck` follow the scripts.
