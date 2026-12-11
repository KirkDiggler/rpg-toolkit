# Run — 2026-12-12 — Status and effects wiring step 2 a status that ends twice in one interaction is ended once

Slice [rpg-project#1740](https://github.com/KirkDiggler/rpg-project/issues/1740) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`004a58f4`](https://github.com/KirkDiggler/rpg-toolkit/commit/004a58f41).

## Shipped

- The pin moves to `rulebooks/dnd5e` v0.307.0 (the author's word `hurt` is `damaged`) and four test files follow it — [rpg-project#1740](https://github.com/KirkDiggler/rpg-project/issues/1740).
- An answer that names an ending for a status that already ended inside the same interaction changes nothing and refuses nothing: the question is still rolled, the first ending is told once — [rpg-project#1740](https://github.com/KirkDiggler/rpg-project/issues/1740).

## Decided

- "Already ended here" is a status whose removal the interaction heard (`endedHere`, from the removals `endingsHeard` collects), not a guess from a name, so a status never held, or one that only lost its name, keeps refusing by name — [rpg-project#1740](https://github.com/KirkDiggler/rpg-project/issues/1740).
- The first ending is told where it was already told (`Output.Ended`, or the concentration break), and the second answer adds no removal to a contest's `Imposed`, so an ending is handed back in one place — [rpg-project#1740](https://github.com/KirkDiggler/rpg-project/issues/1740).

## Found

- The refusal needs the authored order question first, then `ends_on: damaged`; with `ends_on: damaged` first no question is asked and nothing refuses (pinned) — [rpg-project#1740](https://github.com/KirkDiggler/rpg-project/issues/1740).
- A status kept by a giver that is not a concentration is two holders' entries, so a damage ending of it is two entries in `Output.Ended`, one per holder; a concentration it ends is told as the break and `Ended` is empty — [rpg-project#1740](https://github.com/KirkDiggler/rpg-project/issues/1740).

## Mistaken

- none observed — [rpg-project#1740](https://github.com/KirkDiggler/rpg-project/issues/1740).
