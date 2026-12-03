# Run — 2026-12-06 — Table games S9 monster checker

Slice [rpg-project#1509](https://github.com/KirkDiggler/rpg-project/issues/1509) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`db5f1d20`](https://github.com/KirkDiggler/rpg-toolkit/commit/db5f1d20), on PR 1's pushed head [`1dae1db3`](https://github.com/KirkDiggler/rpg-toolkit/commit/1dae1db3be2bab711a9909c5edfec036ddaf0617).

## Shipped

- `resolution.CheckInput.Monster`: a monster checks with its stat block's modifier, on the same chain as a character, with its own conditions and the situation's sources folding; `CheckOutput.DirtyMonsters` carries changed monster sheets — [https://github.com/KirkDiggler/rpg-project/issues/1509](https://github.com/KirkDiggler/rpg-project/issues/1509).
- A monster checker is refused with `ErrNotOffered` when anything offers it a die (C-c) — [https://github.com/KirkDiggler/rpg-project/issues/1509](https://github.com/KirkDiggler/rpg-project/issues/1509).

## Decided

- `checkSheet` is the one small interface `bestApproach` and `approachModifier` read, satisfied by both sheet kinds — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1509).
- The pose path's one call to `checkDirty` passes the checker's id, the minimal change the new signature forces — [gap](https://github.com/KirkDiggler/rpg-project/issues/1509#issuecomment-7375614170).

## Found

- Raging attaches to a monster holder and Guidance loads onto a monster, so both of the brief's unverified fixtures work as written — [comment](https://github.com/KirkDiggler/rpg-project/issues/1509#issuecomment-7375615505).
- No fixture makes a monster checker's sheet dirty: the only sheet-changing check condition is Guidance, which a monster is refused; so the changed-sheet path of `DirtyMonsters` is untested and the test pins the untouched case — [gap](https://github.com/KirkDiggler/rpg-project/issues/1509#issuecomment-7375614820).
- The `rulebooks/dnd5e` pin moves `core` and brings no other resolution change; the full resolution suite stays green, `TestEntriesReturnAnswersNotSheets` included — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1509).

## Mistaken

- none observed — [https://github.com/KirkDiggler/rpg-project/issues/1509](https://github.com/KirkDiggler/rpg-project/issues/1509).
