# Run — 2026-12-11 — The site check asks the sender whether a moment picks for a creature (encounter)

Slice 27b of [rpg-project#1717](https://github.com/KirkDiggler/rpg-project/issues/1717).

## Shipped

- `MomentPickers`, an optional hook of a `Sender`, the shape of `RetiredNumbers`: `MomentPicks(moment string, creature MemberID) (picks bool, why string)`. `checkPickBeats` and `pickRefusal` ask it when the sender implements it and the creature is known (a runtime made `newBehaviorRuntimeFor` a creature); otherwise `BeatWord.Picks` answers, as before.
- When the hook says no, the refusal names the moment, the creature and the sender's reason: `the moment "dealt" does not pick for guard-a: <the sender's reason>`. When it says yes, the list must still answer to that sender.

## Found

- A sender without the hook, and a check with no creature (a save is read), behave as before; every existing test passes untouched.
- The encounter knows no table: it only asks. `tableSender` implements the hook in the session slice.
