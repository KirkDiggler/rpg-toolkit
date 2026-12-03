# Run — 2026-12-04 — a game names how long a roll stays under the cup

Slice [rpg-project#1523](https://github.com/KirkDiggler/rpg-project/issues/1523) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the `dungeonspec` PR.

## Shipped

- `GameSpec.RollBeatSeconds` (`rollBeatSeconds`) and `CompiledGame.RollBeatSeconds`, both left out when zero; the compile copies it as written; a negative value is refused at `games.<id>.rollBeatSeconds` (`game_tables.go`).
- Five tests in `table_games_test.go`, including a write, compile and read-back of the compiled picture. The unknown-key sentence now lists `rollBeatSeconds`.

## Found

- No hash pin moved: `ContentHash` walks compiled fields by reflection, and no committed site declares a game, so the new field is never reached (`castleContentHash` and the committed compiled pictures pass unchanged).
- No authored site names a beat; the `3` in the tests is the lead's placeholder on a test fixture only.
