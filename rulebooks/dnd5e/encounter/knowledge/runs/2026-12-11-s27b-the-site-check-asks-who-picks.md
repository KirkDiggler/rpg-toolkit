# Run — 2026-12-11 — The site check asks the sender whether a moment picks for a creature (encounter)

Slice 27b of [rpg-project#1717](https://github.com/KirkDiggler/rpg-project/issues/1717).

## Shipped

- `MomentPickers`, an optional hook of a `Sender`, the shape of `RetiredNumbers`: `MomentPicks(moment string, creature MemberID) (picks bool, why string)`. `checkPickBeats` and `pickRefusal` ask it, for a moment whose word picks, when the sender implements it and the creature is known; the hook may only NARROW (refuse the pick for a creature), never widen a word that does not pick, because `Land` decides by the word. Otherwise `BeatWord.Picks` answers, as before.
- When the hook says no, the refusal names the moment, the creature and the sender's reason: `the moment "dealt" does not pick for guard-a: <the sender's reason>`. When it says yes, the list must still answer to that sender.

## Found

- A sender without the hook behaves as before; every existing test passes untouched. A live saved run is judged again on load (`useBehaviors` passes the member), so a seat whose machine already picks on a moment a hook now refuses fails to load (`ErrBadMember`): the session slice must account for it.
- The encounter knows no table: it only asks. `tableSender` implements the hook in the session slice.
