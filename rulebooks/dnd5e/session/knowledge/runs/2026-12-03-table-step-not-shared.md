# Run — 2026-12-03 — a table step only a friend was told is not shown through the party

Slice [rpg-project#1510](https://github.com/KirkDiggler/rpg-project/issues/1510) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), PR 2 of 2 (session). Beside [rpg-toolkit#940](https://github.com/KirkDiggler/rpg-toolkit/issues/940), not part of it.

## Shipped

- `sharedStory` skips a `table_step` entry only a friend holds (call C-b); one both hold folds as any held entry (`sharing.go`).
- Three fold tests in `ActFoldSuite`, and an end-to-end internal test, `TestANarrowedTableStepReachesOnlyItsSeat`, that records a step with `Told` through the verb's own scope and reads each member's acts — no exported door added.
- The encounter pin moves from the PR 1 pseudo-version to its tag when PR 1 has one.
