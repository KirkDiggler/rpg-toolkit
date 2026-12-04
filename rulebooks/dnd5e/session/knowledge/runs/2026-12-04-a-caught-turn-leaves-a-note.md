# Run — 2026-12-04 — a caught turn leaves the table's note with those who saw it

Slice [rpg-project#1527](https://github.com/KirkDiggler/rpg-project/issues/1527) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the session PR.

## Shipped

- The compiled table's `caughtTopic` maps into `tableplay.Settings.CaughtTopic` at launch, and `tableStepUnits` passes a step's `Note` into `TableStepDetail.Note` (`launch.go`, `table_move.go`). Nothing else: no reaction, no new move, no new sentence.
- Tests on a fixture guard whose machine wakes on `topic:cheated`, in `table_note_test.go`.

## Found

- A woken machine acts at the next world action, not inside the table move: the guard's state is read after one step.
- The topic is read from the run's stored holdings (`Perception.Intel.Holdings`); the public view of a member lists sight holdings only.
