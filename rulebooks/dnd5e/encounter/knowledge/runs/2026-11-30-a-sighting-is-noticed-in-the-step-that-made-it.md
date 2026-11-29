# Run — 2026-11-30 — a sighting is noticed in the step that made it

Slice [rpg-project#1356](https://github.com/KirkDiggler/rpg-project/issues/1356) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`b8eda26d`](https://github.com/KirkDiggler/rpg-toolkit/commit/b8eda26d).

## Shipped

- One call in `Step`, after the sight refresh: `wakePass(false, false)` when something landed, the encounter is open and the mover is on the world's clock, so a creature's machine steps on a sighting in that step with no round raised — [rpg-project#1356](https://github.com/KirkDiggler/rpg-project/issues/1356).
- Production files changed: 2, `step.go` and the comment at `encounter.go` that said "at the next raise" — [rpg-project#1356](https://github.com/KirkDiggler/rpg-project/issues/1356).
- Tests: `sighting_in_the_step_test.go`, Tests 1 to 6 written; Test 7 is the existing `TestOwnHailHailsWhoCrossesIn` and its neighbours, unedited — [rpg-project#1356](https://github.com/KirkDiggler/rpg-project/issues/1356).

## Decided

- The mover's clock is asked of the clock itself after the refresh (`onWorldClock`), not read from the `bubble` taken at the top of `Step`, which is stale once the refresh forms a fight — [issue Design 2](https://github.com/KirkDiggler/rpg-project/issues/1356).
- The tests use the guard's sight range in place of a wall: a cell beyond his range is a cell he cannot see — [issue Tests](https://github.com/KirkDiggler/rpg-project/issues/1356).
- Test 6 stands the world thinking by hand (`worldThinking` true), since no existing test walks a patrol into someone's sight in a pass — [issue Tests](https://github.com/KirkDiggler/rpg-project/issues/1356).

## Found

- F1 to F6 hold; the suite passed before any change (1m20s) — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1356#issuecomment-7261564306).
- No existing test needed an edit — [rpg-project#1356](https://github.com/KirkDiggler/rpg-project/issues/1356).
- `wakePass` hands back no `Formed` or intel deltas, so a fight its refresh forms is not on `StepOutput`, as with a round a step pays today — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1356).
- Proof (a), call removed: Tests 1, 2, 3 failed; (b), `wake()`: Tests 1 (tick beat) and 3 (two ticks) failed; (c), no clock condition: Test 5 failed — [rpg-project#1356](https://github.com/KirkDiggler/rpg-project/issues/1356).

## Mistaken

- none observed — [rpg-project#1356](https://github.com/KirkDiggler/rpg-project/issues/1356).
