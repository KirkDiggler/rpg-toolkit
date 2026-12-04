# Run — 2026-12-04 — every guard's roll goes under the cup (tableplay)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 3, first half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Ruling 18 (Kirk): "Yes they should look identical."

## Shipped

- A guard's roll is three steps inside the same move, every time, whether or not his way will ever turn: `rolled` (told to him alone, so in effect the record), `cupped` (told to every other seat; the view hides the faces), `shown` (told to the table, the faces as they are then). The same step kinds and audience rules a player's cup uses; no guard-only kind, no beat, never `Slow` — [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562).
- The guard's cup is the table's own for the move only (`guardRollsUnderTheCup`, `guardShows`): no saved sitting holds one, so a sitting saved mid-hand loads and goes on, byte for byte.

## Decided

- The cup lives inside `playOn`, not in the verbs, so it changes nothing about who is asked what or when.
- A guard's own told `rolled` step carries a view from his own seat; his own flags (e.g. a watch) are visible there as a player's are in his, and no one reads a guard's view.

## Found

- The golden hand differs from the old one in exactly one way: each guard `rolled` step is now told to its guard and followed by `cupped` and `shown` (one becomes three); the sitting data is identical.
- Edited existing tests, all for that one reason: `cup_test.go` `TestAGuardRollsAndShowsAtOnce` (the guard's roll was public and single; now it is rolled/cupped/shown), `deal_test.go` `TestDealGuardsPlayOn` (step indexes after a guard's roll), `helpers_test.go` (`guardAWants`, `guardBWants`: each roll is three wants), `testdata/default-hand.golden.json` (regenerated and checked against the old file), and `ways_watch_test.go` (the identical-story property now excludes guard-a's own told record).
- Owed from 2803's review: FoldSeat, Unseat and Leave each refuse a table with a watching way and no Checker before any roll (`guard_cup_test.go`), each with its own mutant.

## Mistaken

- none observed
