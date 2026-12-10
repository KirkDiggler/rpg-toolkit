# Run — 2026-12-10 — S24d (dnd5e half) the table plays a written game

Slice [rpg-project#1681](https://github.com/KirkDiggler/rpg-project/issues/1681) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605); ruling 39 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851#issuecomment-7575195911). Base: `rpg-toolkit` `main` at `fadc66ba` (`rulebooks/dnd5e/encounter/v0.332.8`). Module `rulebooks/dnd5e` (`tableplay`); the session half is not in this run.

## Shipped

- `tableplay.WrittenGame(*WrittenGameInput{ID, Name, Written})` builds the game a table plays from the compiled written game, read as JSON (this package imports no `dungeonspec`), refusing an unknown key and a game the engine refuses by its reason — [rpg-project#1681](https://github.com/KirkDiggler/rpg-project/issues/1681).
- A game with no pieces is played by its own steps (as the built-in contest is); a game of pieces is marked `Game.Cup` and played by the table's cup rules, which read from it the dice, the faces' values, the slots, the beat and each face-turning move as a cheat, and the table adds its own scores (`rolls`, `watch-next`, `watch-marked`, and `<move>-made` for each face-turning move).
- A table that plays a written game lists no cheat: it allows each face-turning move the game has, and a table that lists one is refused.

## Decided

- The reserved names are `rolls`, `watch-next`, `watch-marked` and `<move>-made` for every move whose `does` is a `turn`; a game that writes one is refused by name. A palm's uses are the score `<move>-uses` that its `pays` names.
- `Game.Cup` keeps the earlier rule that an authored game that keeps pieces is refused: only `WrittenGame` earns it.
- A written game's places, moves and scores are ordered by first mention (compiled maps lose the author's order), so Lady's Favor builds exactly the rules the dice settings built.

## Found

- Played from the same seeded streams, Lady's Favor written in keys and the dice settings draw, tell, pay and settle identically; the only differences are the written game's scores in its views and hand results and its saved form.
- The contest written in keys builds the built-in contest's rules exactly, and plays the same scripted hand.
- A sitting saved with a game in the old shape is not yet refused by name: every dice test in this module builds exactly that shape, so the refusal belongs with the slice that deletes the dice settings (S24e).

## Mistaken

- none observed.
