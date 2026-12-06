# Run — 2026-12-05 — the folded read-back says a `play:` row (dungeonspec/readback)

From Kirk's screenshot of the studio's Behaviours page: a routine with play lists folded to "does nothing", so he could not see where the wild choice is.

## Shipped

- The folded wording of a row says its `play:`: "plays `careful`", "plays `reckless` (weight 3)", with its conditions folded as every row's are ("If the asker's `pot` is at least 40 → plays `watcher`").
- A routine state that names the list a game's ask is answered from now says so in the fold, in the words its full statement already has: "In `drunk`, when a game asks how it plays, it rolls the list `wild`."
- `TestEveryAnswerWordTheFullWordingSaysIsSaidInTheFoldToo` walks every field of `behavior.Answer` from one list: a field not listed (as a deed or a modifier) fails, and each deed must be said, in full and folded, as something other than "does nothing".

## Found

- The audit of the fold against the full wording found one word that fell through: `play`. Every other row word (say, activity, flee, hold, attack, toward, dash, away, activate, search, a group's rows) was already in the fold, and a `when` the fold has no short form for falls back to the full words.
- No existing golden moved: none of them has a play row or a state that names a list. New fixture: `readback/testdata/fold-play-site.yaml` (the states walk site with both gamblers).
