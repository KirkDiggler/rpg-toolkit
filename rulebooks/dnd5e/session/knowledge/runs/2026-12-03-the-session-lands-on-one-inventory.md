# Run — 2026-12-03 — the session lands loot on the one inventory, stamped

Slice [rpg-project#1455](https://github.com/KirkDiggler/rpg-project/issues/1455) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`0f2e6715`](https://github.com/KirkDiggler/rpg-toolkit/commit/0f2e6715).

## Shipped

- The session pins `rulebooks/dnd5e` `v0.260.0` and resolution `v0.92.0`; tidy moved only go.sum — [rpg-project#1455](https://github.com/KirkDiggler/rpg-project/issues/1455).
- Loot lands an authored row on the one inventory list, stamped with the site key, the item id and the site's content hash; `leaveFor` reads the authored rows of that list — [rpg-project#1455](https://github.com/KirkDiggler/rpg-project/issues/1455).
- Six tests pin it, with a sheet that holds both row shapes through buy, sell, unpack and a given status — [rpg-project#1455](https://github.com/KirkDiggler/rpg-project/issues/1455).

## Decided

- The stamp's version is the compiled site's content hash (`scope.enc.Site().Hash()`, recorded at launch as `EncounterData.SiteHash`), not `SessionData.Dungeon`, which is a mutable key — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1455#issuecomment-7359078156).

## Found

- A run launched with no dungeon key now refuses to land an authored item: the rulebook refuses a stamp with an empty site, where an empty key used to be its own site; fixtures that launched without a key now name one — [fixtures comment](https://github.com/KirkDiggler/rpg-project/issues/1455#issuecomment-7359168129).

## Mistaken

- none observed
