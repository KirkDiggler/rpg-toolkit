# Run — 2026-12-04 — a cheat names how many times a seat may use it in a hand

Slice [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the `dungeonspec` PR.

## Shipped

- `CheatSpec.UsesPerHand` (`usesPerHand`) and `CompiledCheat.UsesPerHand` (`usesPerHand`), both left out when zero; the compile copies it as written; a negative value is refused at `games.<id>.cheats[i].usesPerHand` — [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530).
- Three tests in `table_games_test.go`: compile and read back, omitted when unwritten or zero, negative refused at its path. The unknown-key sentence for a cheat now lists `usesPerHand` — [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530).

## Decided

- Zero and unwritten are the same, and both mean no limit, as the issue says; the compiled picture omits the key for both — [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530).

## Found

- No hash pin moved: no committed site writes a game or a cheat, and the key is omitted when zero. The one test sentence that moved is the unknown-key list of a cheat in `table_games_test.go`, which gains `usesPerHand` — [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530).
- The `2` in the fixtures is the lead's placeholder on a test fixture only; no authored site names a limit — [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530).

## Mistaken

- none observed
