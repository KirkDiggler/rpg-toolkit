# Run — 2026-12-05 — items, coins and keys: a status that runs out is told to its holder, in the session

Slice [rpg-project#1574](https://github.com/KirkDiggler/rpg-project/issues/1574) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`f8fd777e`](https://github.com/KirkDiggler/rpg-toolkit/commit/f8fd777e).

## Shipped

- The announcer reads `BoundaryOutcome.Ended` and tells each ended status once, in the landing's `Record` after the concentration telling, through `(*Encounter).TellEnded`; the resolution line moved to `v0.99.0` and nothing else; a site and six tests — [rpg-project#1574](https://github.com/KirkDiggler/rpg-project/issues/1574).

## Decided

- The session tells exactly the entries the resolution hands it and never counts crossings: the resolution says an ended status once per holder, so a second telling per crossing would be the session's own doing — [rpg-project#1574 Decided before filing](https://github.com/KirkDiggler/rpg-project/issues/1574).
- The telling goes in `Record`, so it comes after the boundary's sheets are saved and nothing is told for a boundary whose interaction failed — [rpg-project#1574 Decided before filing](https://github.com/KirkDiggler/rpg-project/issues/1574).

## Found

- The encounter had no door for a condition-removed entry at a boundary; it was built first as `TellEnded` ([rpg-project#1576](https://github.com/KirkDiggler/rpg-project/issues/1576)) after the gap was reported — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1574#issuecomment-7427292171).
- A boundary's ended status reaches the page through the same act a rest's ending does (a `StateChange` of `condition_removed`, `ConditionLifted{Ref, Name, SourceID, Reason}`); only the reason differs: `rounds_passed`, `fight_ended`, `next_turn` — [rpg-project#1574](https://github.com/KirkDiggler/rpg-project/issues/1574).

## Mistaken

- The first build of the slice began before the second facts comment was posted; nothing was pushed until the comment was up — [rpg-project#1574](https://github.com/KirkDiggler/rpg-project/issues/1574).
