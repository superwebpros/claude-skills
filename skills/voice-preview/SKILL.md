---
name: voice-preview
description: >
  Hear an avatar voiceover script in the presenter's cloned voice before paying for a HeyGen
  render. Use after drafting or editing a HOOK/BODY/CTA ear script (lesson, reel, ad), when
  someone asks to "preview the audio", "hear the script" or check delivery, or before any
  heygen-render of a new script. Returns a private link to an MP3; a re-run of unchanged text
  reuses the stored audio and costs nothing.
compatibility: >
  Requires a checkout of the private superwebpros/heygen-production repo (HEYGEN_PRODUCTION_DIR)
  and, in the environment: ELEVENLABS_API_KEY, R2_ACCOUNT_ID, R2_ACCESS_KEY_ID,
  R2_SECRET_ACCESS_KEY, R2_BUCKET. Never put their values in a file, bead or message.
metadata:
  canonical-source: "superwebpros/heygen-production (private): heygen_production/preview.py"
---

# Voice preview

The cheap check before the expensive render. It speaks exactly the text `heygen-render` would
send (HOOK + BODY + CTA, audio tags included) with the same `eleven_v3` settings, through
ElevenLabs directly, and stores the MP3 in private R2 storage.

```bash
"$HEYGEN_PRODUCTION_DIR/bin/voice-preview" <script.md> --track <track> --lesson <lesson> --dry-run   # spends nothing
"$HEYGEN_PRODUCTION_DIR/bin/voice-preview" <script.md> --track <track> --lesson <lesson> --json
```

- `--track` and `--lesson` name the storage folder: letters, digits, `.`, `_`, `-` only.
- Exit `0` ok (`reused: true` means nothing was spent), `2` refused (empty, over 6000
  characters, bad name, unreadable script), `1` API, network or credential error.
- Over 6000 spoken characters is refused: split the script or preview one section.

## How to use the result

1. Give the human the link (valid 7 days) **and the script**, and ask them to read along and
   mark where emphasis is missing. That read-along is the point; a link alone gets "sounds fine".
2. "Flat", "narrow", "nothing lands" means the script needs delivery markup, not a different
   voice setting: CAPS on the stressed word, short sentences, delivery tags, a beat before the
   punch line. See `heygen-compound`, *Writing for delivery*. Edit, then preview again.
3. Render with `heygen-render` only after the human approves the audio.

The preview predicts **where** emphasis lands well. HeyGen's timing is tighter: long pauses
come out at roughly half length, so a punch line that only just works in the preview needs a
stronger beat before rendering.
