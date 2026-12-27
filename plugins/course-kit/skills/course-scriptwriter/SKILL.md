---
name: course-scriptwriter
description: "Write the scripts that get recorded for an online course, in the 30-day course-creator (30DCC) order: value video first (the long-form marketing video, written before the course), then the welcome video (the only video needed to pre-launch), lesson videos, upsell videos and the VSL. Picks a scripting approach per video (full teleprompter script, bullet points, or slides plus free talking) and writes recording-ready files with slide cues for a deck builder and a HOOK/BODY/CTA version for avatar renders. Use when asked to 'write the value video', 'script the welcome video', 'script lesson 3', 'turn this lesson into a script', 'teleprompter version', 'upsell video', or 'VSL for the course'. Not for short-form ad scripts, sales-page or email copy, or the course plan itself (course-architect)."
---

# Course Scriptwriter

> **Setup.** Part of the `course-kit` plugin. You need:
> - **Course folder:** your project names it; the default is `<product>/course/`. It contains the
>   `README.md` status card and the `mvpc/` files from `course-architect`.
> - **Method notes:** `approaches.md`, `value-video.md`, `course-videos.md` and `recording.md` in the
>   folder your project context names (or `COURSE_METHOD_DIR`). Read the one for the video you're
>   writing, not all four.

## Order (don't skip ahead)
1. **Value video**: it sells the course, and it's written before the course exists. It fixes the
   promise, so the lessons have to deliver what it says.
2. **Welcome video**: welcome, a loose timeline, reaffirm the decision, first homework. It's the only
   video needed to pre-launch.
3. **Lesson videos**: in course-map order, by lesson id.
4. **Upsell videos** and the **VSL**: once the offer is settled.

Before writing, read the status card and `mvpc/course-map.md`. For the value video and the upsells,
also read `mvpc/offer.md`. If the map isn't approved, stop and say so.

## Pick the approach (per video)
| Approach | Use when | Edit cost |
|---|---|---|
| `full` (teleprompter) | marketing videos, dense or precise lessons, a nervous presenter | low (10-30% cut) |
| `bullets` | demos, walkthroughs, a confident talker | high (40-50% cut) |
| `slides` (slides + free talking) | concept lessons for motivated students | medium |

The value, welcome and upsell videos are `full` by default. Recommend an approach and give the
reason; the presenter decides.

## The file: `scripts/<id>-<slug>.md`
Ids: `00-value`, `00-welcome`, the lesson's `NN` from the course map, `90-upsell-<n>`, `95-vsl`.

```markdown
---
type: Script
course: <course slug>
lesson: <NN or value|welcome|upsell-n|vsl>
video: value | welcome | lesson | upsell | vsl
approach: full | bullets | slides
deck: none | needed | built <path>
status: draft | approved
target_minutes: <n>
words: <n>
---
# <Video title>

**Goal:** the one thing the viewer can do or believe afterwards.
**Conclusion:** the line the video lands on (write this first, then work backwards).

## Script
[SLIDE: <short slide title> | <layout hint, e.g. bullets: a; b; c / quote / prompt / steps / statement>]
Spoken words for that slide...
```

- **Write for the mouth.** Short sentences, contractions, one idea per paragraph. Read each paragraph
  aloud in your head. Pacing is about 145 words a minute, so check that `words` fits `target_minutes`.
- **Cues:** `[SLIDE: ...]` (needed for `approach: slides` and any deck), `[SCREEN: ...]`,
  `[B-ROLL: ...]`, `[GRAPHIC: ...]`. Each cue goes on its own line before the words it covers; aim for
  one every 25-50 words. Slide text stays short. Explaining is the script's job.
- **Unknown facts:** write `[PRESENTER: what's needed]`, never an invented story, number, student or
  quote.
- Set `deck: needed` when the video uses slides. That's the hand-off to `course-deck`.
- **Avatar version:** when it will be rendered with an avatar, add a `## Avatar` section in
  HOOK/BODY/CTA form. Move the cues into VISUAL NOTES. **Keep the CAPITALS emphasis** and mark
  delivery: a stressed word in CAPS, short sentences, an ellipsis before a term you name, delivery tags
  (`[rushed]`, `[slowly]`, `[pause]`, `[quietly]`, `[emphatic]`) and a real beat before the punch line.
  Mood tags alone read flat. Rules: `heygen-compound`, *Writing for delivery*. Then hear it with
  `voice-preview` before anyone spends HeyGen credits. Other details are in `recording.md`; where it says
  to drop capitals, this rule wins.

## Video-specific notes (full guidance in the method notes)
- **Value:** its one job is to make the value plainly greater than the price. It has a hook, a story or
  problem, real teaching value, the mechanism, and the offer after about 60% of the video. Length
  scales with price. Afterwards, list the lines worth repurposing into ads, the landing page and emails,
  but don't write those assets.
- **Welcome:** 2-4 minutes, warm. Keep the timeline loose, and give a homework task that gets students
  posting in the community.
- **Lesson:** 10-20 minutes (shorter for a daily-practice course). Start from the lesson's outcome
  in the course map and end on the exercise.
- **Upsell:** problem → solution, plus urgency in the first 30 seconds, why it complements the main
  course, the "I'm too much of a beginner" objection, and the guarantee.

## Rules
- Drafts only. `status: approved` is set by the presenter or the owner, not by you.
- No short-form ad scripts and no sales-page or email copy: those go to whoever owns marketing copy.
- No claims you can't source. No clinical or guaranteed-outcome claims.
- When you're done, update your line in the status card's Pipeline.
