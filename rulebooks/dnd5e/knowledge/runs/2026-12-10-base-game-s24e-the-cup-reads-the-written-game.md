# Run — 2026-12-10 — S24e (dnd5e, 1 of 2) the cup code reads the written game

Slice [rpg-project#1682](https://github.com/KirkDiggler/rpg-project/issues/1682). Base: `rpg-toolkit` `main` at `94dd239f`. Module `rulebooks/dnd5e` (`tableplay`). The read switch before the dice settings are deleted.

## Shipped

- `gameFacts` (`factsOf(Game)`): the dice, faces' values, keep floor, winning end and face-turning moves (as cheats) derived from `Game.Authored` for a written game of pieces; the dice settings are the fallback, deleted in part 2 — [rpg-project#1682](https://github.com/KirkDiggler/rpg-project/issues/1682).
- The guards' best-two default and resumed go, the roll's dice and sides, the keep floor, a telling's numbers, the watch's bad-face words, the make check, `allowedCheats`, the view's cheats and the settings' validation read it.

## Decided

- Not switched, by the 1701 lane's ownership: `NoticesFor` and `rulesForNumbers` (they read `Game.Rules.Sides` and `Game.Cheats` stored beside the written game, which hold the same numbers, pinned). Part 2 switches them.
- The test helpers (`messHall`, `ladysFavor`) stay the dice settings in this part: flipping them makes every table-allows-a-cheat test (`Settings.Cheats` lists, "a table that allows none", an unknown cheat in a list) lose its premise, and those are deleted in part 2 with the allow list.

## Found

- A written game is played by what is written: the same seeded hands on the written game and on a copy with wrong stored dice, faces, winning end and cheats are equal (draws, steps, results, wallets, Door payments, every view bar the saved game).

## Mistaken

- none observed.
