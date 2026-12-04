# Run — 2026-12-04 — how many dice a seat may turn in one hand

Slice [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the session PR.

## Shipped

- The compiled cheat's `UsesPerHand` maps into `tableplay.Cheat` at launch (`launch.go`).
- `ErrAlreadyTurned` now names the written limit: "You have turned N dice this hand, the most this table's game allows." (`turnLimitWords`, `table_move.go`).
- `TurnsLeft` rides through table reads and move returns on the mover's own seat only; the no-flag check also requires no other seat to carry it.
- Both no-tell pins have a second-turn case (`TestASecondTurnLeavesNothingAnotherSeatCanSee`, `TestTheTurnerCannotTellACatchOnTheSecondTurn`), and a sitting saved with the old `turned` list loads and plays on.

## Found

- The move helper compared a move's return with `ViewOf`; with a limit written the mover's own seat carries `TurnsLeft`, so it now compares with `ViewFor` for the mover.
