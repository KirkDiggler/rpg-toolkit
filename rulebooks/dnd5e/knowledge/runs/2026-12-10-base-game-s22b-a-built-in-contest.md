# Run — 2026-12-10 — A built-in contest a site can name (tableplay, part 1 of 3)

Slice: S22b of [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605), slice issue [rpg-project#1658](https://github.com/KirkDiggler/rpg-project/issues/1658). Base: `rpg-toolkit` `main` at [`cd60230b`](https://github.com/KirkDiggler/rpg-toolkit/commit/cd60230b). Part 1: tableplay; parts 2 and 3 are the encounter compiler and the session launch.

## Shipped

- `tableplay.BuiltinGame(name, status) (Game, error)` and `BuiltinGames()`: the drinking contest moves from a test fixture into code under the word `drinking-contest`, a failed drink giving the status named (none when empty). An unknown word is `ErrBadSettings`, naming the word and the valid ones — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1658).

## Decided

- THE WORD (`drinking-contest`), THE GAME'S NAME, ITS BAR (12), ITS SCORE NAMES AND THE SITE KEYS `builtin:` AND `gives:` ARE PLACEHOLDERS OF OURS, not the author's spelling ([spelling.md](https://github.com/KirkDiggler/rpg-project/blob/main/ideas/base-game/spelling.md) stays open). They are removed when an author can write a game — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1658).
- The status goes into the effect's body through `json.Marshal`, so a status id never breaks the body.
