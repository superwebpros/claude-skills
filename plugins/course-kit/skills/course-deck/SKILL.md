---
name: course-deck
description: "Build or revise a branded reveal.js slide deck for one course video from its script (course-scriptwriter): turn each [SLIDE: ...] cue into one slide in the deck repo's locked theme layouts, put the narration in speaker notes, check, preview locally for recording, and commit. Use when asked to 'make the deck for lesson 3', 'slides for the value video', 'build the decks that are waiting', 'shorten slide 4', 'split that slide', or 'swap the image'. Not for changing the theme or design system, writing the script, or class decks for a university course (deck-builder)."
---

# Course Deck

> **Setup.** Part of the `course-kit` plugin. Run it from a deck repo that has:
> - `AGENTS.md`, which lists the layouts with their exact slide comments.
> - `scripts/new-deck.sh <course> <NN-slug> "Title"`, `scripts/check.sh [deck.md]` and
>   `scripts/serve.sh`.
> - A locked `theme/` and `templates/deck.html`.
>
> Scripts come from the course folder your project names (`<product>/course/scripts/`).

**The design is locked.** A deck is markdown and nothing else. Each slide's look comes from one slide
comment from the repo's layout list. You never write HTML or CSS, never add a class, and never edit the
theme, the template or a deck's `.html` wrapper. If content doesn't fit a layout, split or simplify the
slide. If the owner wants a new look, write down what they asked for and pass it to whoever owns the
theme.

## 1. Find the work
```bash
grep -l '^deck: needed' <course-folder>/scripts/*.md        # waiting
```
Build only from a script that has `[SLIDE: ...]` cues. If the script's `status` isn't `approved`, say
so and ask before building. One cue makes one slide, and a missing cue means no slide.

## 2. Make the deck
```bash
scripts/new-deck.sh <course-slug> <NN-slug> "<Video title>"   # NN-slug = the script's file name
```
Edit only `decks/<course>/<NN-slug>.md`.
- **Slide 1** uses the title layout: the course name, the video title, `Module N · Lesson N`, and the
  presenter's name as the layout specifies.
- **For each cue** `[SLIDE: <title> | <hint>]`, pick the layout the hint names:
  - `bullets: a; b; c` → the default layout
  - `quote` → quote
  - `prompt` → prompt
  - `steps` → steps
  - `statement` → statement
  - a module break → section
  - an image → image

  Without a hint, use the default bullet layout with the title only. Slide text is the cue's words, cut
  short: 3-5 bullets at most, about 8 words each.
- **Speaker notes:** the narration between this cue and the next goes under `Note:`, unchanged.
- `[SCREEN: ...]`, `[B-ROLL: ...]` and `[GRAPHIC: ...]` aren't slides. Leave them out of the deck, and
  list them for the editor in the final message.
- **Images:** copy them into `decks/<course>/assets/` (small webp, png or svg). Never link to an outside
  drive path.
- **Quotes:** copy them exactly as the script gives them. Never invent attribution.

## 3. Check and preview
```bash
scripts/check.sh decks/<course>/<NN-slug>.md     # must pass: layout rules, images, wrapper, slide count
```
Compare the slide count with the cue count. Then give the presenter the preview: `scripts/serve.sh`,
then `http://localhost:8000/decks/<course>/<NN-slug>.html`.
- `S` opens speaker notes, `F` goes fullscreen for recording, and `?print-pdf` gives a PDF.
- Hand over the command; don't leave a server running.

## 4. Commit and close the loop
```bash
git add decks/<course>/<NN-slug>.md decks/<course>/<NN-slug>.html decks/<course>/assets/<new files> index.html
git commit -m "deck(<course>): <NN-slug>"
```
- Use exact paths only, never `-A`.
- Add or update the deck's line in `index.html`, under the course heading, in lesson order.
- In the script's front matter, set `deck: needed` → `deck: built decks/<course>/<NN-slug>.html`. That
  is the only edit you make to the script.
- Pushing or publishing happens only when the owner asks.

## Revisions
When asked "shorter", "split", "swap" or "reorder": edit the deck's markdown, run the check again, and
say which slides changed. If the change alters what's said aloud, tell them the script needs the same
change; the scriptwriter owns the words.
