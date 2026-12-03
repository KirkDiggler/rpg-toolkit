# Run — 2026-12-04 — Table games pass 2 S2 roll a skill for a score

Slice [rpg-project#1522](https://github.com/KirkDiggler/rpg-project/issues/1522) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`cd287c23`](https://github.com/KirkDiggler/rpg-toolkit/commit/cd287c23).

## Shipped

- `RollSkill`: a skill rolled for its total on the check chain, for a character or a monster, with no DC and no success, and no offers gathered — [rpg-project#1522](https://github.com/KirkDiggler/rpg-project/issues/1522).
- `WorsenSkillRoll`: re-makes a roll at disadvantage from the standing calculation alone — [rpg-project#1522](https://github.com/KirkDiggler/rpg-project/issues/1522).
- `attachChecker`: the attach and sheet-selection steps `makeCheckOn` and `RollSkill` share — [rpg-project#1522](https://github.com/KirkDiggler/rpg-project/issues/1522).

## Decided

- The door (`installTruth`) stays called once and unconditionally in each entry, not in the shared helper, and `truthEntries` gains one row for `RollSkill`; the lead's ruling on the gap — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1522#issuecomment-7393314782).
- `WorsenSkillRoll` runs no attached behaviour (it re-rolls one die on a standing output), so it has no row in `truthEntries` — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1522#issuecomment-7393314782).
- `RollSkill` refuses a bare ability id with `ErrBadCheck`, because the issue says a skill id and nothing else — [rpg-project#1522](https://github.com/KirkDiggler/rpg-project/issues/1522).

## Found

- `TestOnlyTheDoorInstallsGameContext` holds every function that runs attached behaviour to calling the door itself, so a shared helper cannot hold the call — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1522#issuecomment-7393314782).

## Mistaken

- The first cut put the door inside the helper, which broke the truth pin; the issue's file list did not name `truth_test.go`, and the gap was reported before the PR — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1522#issuecomment-7393314782).
