# Run — 2026-12-02 — the session hands equip the roster

Slice [rpg-project#1429](https://github.com/KirkDiggler/rpg-project/issues/1429) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`5e1bfdb5`](https://github.com/KirkDiggler/rpg-toolkit/commit/5e1bfdb5).

## Shipped

- The session pins resolution `v0.91.2`; tidy moved only go.sum — [rpg-project#1429](https://github.com/KirkDiggler/rpg-project/issues/1429).
- A seated equip or unequip hands the run's other members to `resolution.Equip` as `Others` and saves every sheet in `DirtyCharacters` — [rpg-project#1429](https://github.com/KirkDiggler/rpg-project/issues/1429).
- Two tests: the cleric who keeps Guidance up equips and unequips, then the fighter acts and both leave — [rpg-project#1429](https://github.com/KirkDiggler/rpg-project/issues/1429).

## Decided

- Equip and Unequip share one door, so one change covers both and a fight and free roam; the unseated equip has no run and no roster, and stays as it is — [rpg-project#1429](https://github.com/KirkDiggler/rpg-project/issues/1429).

## Found

- Before the change both tests failed with `requires missing holder "alice"`; the equip by the member the cast is on passed throughout — [rpg-project#1429](https://github.com/KirkDiggler/rpg-project/issues/1429).
- No other session call hands the resolution one character where others exist; `ProjectCharacter` and `ReadyForTurn` take one by design — [facts comment on rpg-project#1429](https://github.com/KirkDiggler/rpg-project/issues/1429#issuecomment-7335170237).

## Mistaken

- none observed
