# Run — 2026-12-11 — Concentration can be kept on another saving throw

Slice: step 2 of 4 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1710](https://github.com/KirkDiggler/rpg-project/issues/1710). Rules level only.

## Shipped

- The `concentration` part takes one optional parameter, the ability (`{"ability":"wis"}`). Absent, it is Constitution, and the part, its saved state and every declaration without a parameter are what they were. The difficulty, the claim that makes it one at a time, the going-down ending and the cause (`SaveTriggerConcentration`) do not depend on the ability.
- An author's `concentration: <ability>` takes any of the six. `constitution` compiles to exactly the library step 1 made (no parameter).
- `concentration` and `end_on_save` build the question they append in one place, `effects/save_question.go` (`askForSave`). Nothing else in `effects` builds a follow-up.
- The part says the save it asks for ("when the one keeping it up is hurt and fails a Wisdom saving throw, or drops to zero hit points") and no longer says "lets go". One kind of line changes in the six step-1 stories; two stories are new.

## Decided

- Another save is still concentration: the same one-at-a-time claim.

## Found

- Two tests of step 1 held the word's single value (a refusal naming "constitution" alone, and the whole-table list of held-back values); they name the six now.

## Mistaken

- None.
