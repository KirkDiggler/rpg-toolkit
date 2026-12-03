# Run — 2026-12-06 — Table games S8 check situational advantage (resolution)

Slice [rpg-project#1508](https://github.com/KirkDiggler/rpg-project/issues/1508) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`5c8f80bd`](https://github.com/KirkDiggler/rpg-toolkit/commit/5c8f80bd), on PR 1's pushed head [`895551c5`](https://github.com/KirkDiggler/rpg-toolkit/commit/895551c5552856fc73b6d7b5a9d3af83779f4ef8).

## Shipped

- `resolution.CheckInput` gains `Granted` and `Imposed`, handed unchanged to `checks.MakeAbilityCheck`, so a check's situation folds beside the checker's conditions; a paused check keeps the situation on its frozen d20 with no new code — [https://github.com/KirkDiggler/rpg-project/issues/1508](https://github.com/KirkDiggler/rpg-project/issues/1508).

## Decided

- No copy is made in `MakeCheck`, because `checks` clones the sources — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1508).

## Found

- Pinning `rulebooks/dnd5e` moves `core` v0.12.1 to v0.12.2 and brings three upstream changes the module had not compiled against; the full resolution suite stays green — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1508).

## Mistaken

- none observed — [https://github.com/KirkDiggler/rpg-project/issues/1508](https://github.com/KirkDiggler/rpg-project/issues/1508).
