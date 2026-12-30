# Run — 2026-12-30 — Player Bodies S3 roster

Slice [rpg-project#1978](https://github.com/KirkDiggler/rpg-project/issues/1978) of [rpg-project#1971](https://github.com/KirkDiggler/rpg-project/issues/1971). Base: `rpg-toolkit` `main` at [9118532c9](https://github.com/KirkDiggler/rpg-toolkit/commit/9118532c9).

## Shipped

- Project the player's opaque body choice on the public roster, including after a manager restart from copied persistence — [projection and regression](https://github.com/KirkDiggler/rpg-toolkit/commit/c7f671be215e).

## Decided

- Keep legacy players and NPCs empty rather than inferring a model or conflating body choice with NPC appearance — [player identity](https://github.com/KirkDiggler/rpg-project/issues/1978).

## Found

- Updating dnd5e from v0.332.0 to v0.335.0 also adopts class-row pools: loading a level-three fighter without pools supplies hit dice, Second Wind and Action Surge — [pool change](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).

## Mistaken

- Two tests compared saved sheets with synthetic pre-launch resource maps. Keep launch pools when restoring rage and compare every pre-cast pool after stabilization, preserving the no-clobber assertions — [gate evidence](https://github.com/KirkDiggler/rpg-project/issues/1971#issuecomment-8234220330).
