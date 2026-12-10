# Run — 2026-12-10 — Being given another can halve the turns a status has left

Slice: step 6 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1686](https://github.com/KirkDiggler/rpg-project/issues/1686). Low level only: nothing is wired through the session or rpg-api. The first use of the part machine's `scale` act (`mechanics/effects` v0.9.0, which `go.mod` now requires).

## Shipped

- The `duration` part takes an optional `halved_by` (ids). While it counts, being given one of those halves what is left (`scale` 1 over 2, rounding down: 8 to 4, 7 to 3, 2 to 1); with one left it ends the status, with the reason `given_<id>`, as `end_when_given` ends for the same name.
- An author's maintenance word `turns_halve_when_given: <id>`. It is not an ending: it adds no part and no maintenance entry, only the name on the giver's count of turns (left out when there is no count). Several names allowed, each once; a status cannot name itself; a status whose only maintenance is this word is refused as a status with no end is.
- It says itself: a sentence of its own in what the status is, and ", halved each time its holder is given <name>" in the count's ending.
- Six stories under `status/testdata/stories/`.

## Decided

- With `skip_first` the part refuses `halved_by`: in its grace state the count is held at its full number and inspect reads it so.
- It halves only the giver's count; the count an `ends_after_given` keeps is its own.

## Found

- A giving of a status is TWO `condition_given` events with one name: the coordinator's record, then the recipient's (both `ConditionAppliedTopic`, `resolution/give_status.go`). `end_when_given` and `end_after_given` do not mind hearing both; a halving does, and would halve twice (7 to 1, not 3). The part reads a new fact `given.coordinator_record` (true for a `LinkedCondition` in the coordinator role, through `IsCoordinatorRecord`) and hears only the recipient's record. A condition that does not say is one record and counts as one.
- Reading "7 left, coffee, 3 left" in a story is what showed it; a part test with a plain fake condition cannot.

## Mistaken

- None.
