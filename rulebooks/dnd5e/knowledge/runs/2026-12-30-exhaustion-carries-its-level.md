# Run — 2026-12-30 — Classes to level 3 S17 exhaustion is a status that carries its level

Slice [rpg-project#1991](https://github.com/KirkDiggler/rpg-project/issues/1991) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`6f535276e`](https://github.com/KirkDiggler/rpg-toolkit/commit/6f535276e).

## Shipped

- `refs.Statuses.Exhaustion()` (id `exhaustion`) and the rulebook status `exhaustion` in `status/rulebook_exhaustion.go`, its own family in `Rulebook()` after the standard conditions: one status with a `level` resource (Max 6, starting 1), `Again: ignore`, `EndsWhenEmpty: [level]` — [rpg-project#1991](https://github.com/KirkDiggler/rpg-project/issues/1991).
- Levels applied: 1 disadvantage on checks, 3 (`level: "3+"`) disadvantage on attacks and saves, 5 (`level: "5+"`) `Cannot CanMove`. A giving raises the held level by one up to 6, a long rest lowers it by one, a short rest leaves it — [rpg-project#1991](https://github.com/KirkDiggler/rpg-project/issues/1991).
- Gaps filed for the levels not applied: speed halved [rpg-toolkit#3175](https://github.com/KirkDiggler/rpg-toolkit/issues/3175), hit point maximum halved [rpg-toolkit#3176](https://github.com/KirkDiggler/rpg-toolkit/issues/3176), death [rpg-toolkit#3177](https://github.com/KirkDiggler/rpg-toolkit/issues/3177); named in `docs/status.md` "Known rough edges → dnd5e rulebook" and in the status's doc comment.

## Decided

- E0 needed no new word: `Again: ignore` plus an effect on `Given` (`FacetStatus: exhaustion`) that fills `level` by 1. The courier hears `Given` at the recipient before `take` applies the Again, so the held one hears an ignored giving — [courier_carry.go at base](https://github.com/KirkDiggler/rpg-toolkit/blob/6f535276e/rulebooks/dnd5e/resolution/courier_carry.go#L319-L333).
- A long rest at level 1 ends it with the reason `rested`, through an ending `{On: long_rest, When: {level: "1"}}` beside the drain. The issue's test asks for the rested reason, and `EndsWhenEmpty` alone would give `emptied`. An ending is judged on the counts before the event's drain, and its reason wins over `emptied` — [held.go at base](https://github.com/KirkDiggler/rpg-toolkit/blob/6f535276e/mechanics/effects/held.go#L98-L107).
- Exhaustion is its own family (`exhaustionStatuses`, `rulebookExhaustion` in the families test) rather than a ninth standard status, so its level rule and gaps sit in one file — [rpg-project#1991 Path](https://github.com/KirkDiggler/rpg-project/issues/1991).
- The status tests drive a giving in the courier's order (ask Given for a Stop, hear Given, take), because `resolution` is its own module; the walk through resolution's movement refusal is the reviewer's step — [rpg-project#1991 Tests](https://github.com/KirkDiggler/rpg-project/issues/1991).

## Found

- Every rests-on fact held at `6f535276e`, with two citation corrections (`pools.Change` is `pools.go:83`; `session/types.go`'s speed lines moved to `:1745-1751`), and `docs/status.md` has no status table — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1991#issuecomment-8235759835).
- `status.Cancel` of no modes is `normal`, not empty, so "a save answers nothing" is asserted as no `Mode` among the answers.
- The frenzy fixtures in `status/kinds_data_test.go` give a test-only `exhaustion` with `again: stack` in a site game with no rulebook statuses; unchanged — [kinds_data_test.go at base](https://github.com/KirkDiggler/rpg-toolkit/blob/6f535276e/rulebooks/dnd5e/status/kinds_data_test.go#L102-L110).
- Mutants, each tried on the working tree and restored:
  - Drop `deepens`: killed; `TestASecondExhaustionAddsALevel` expected 2, actual 1, and four more tests fail.
  - `"3+"` to `"2+"`: killed (`TestExhaustionAtTwoDoesNotTouchAttacksOrSaves`, `TestALongRestLowersExhaustionByOne`).
  - `"5+"` to `"4+"`: killed (`TestExhaustionAtFiveCannotMove`, "level 4 still moves").
  - Drop the rested ending: killed (`TestALongRestAtLevelOneEndsExhaustion`).

## Mistaken

- The first draft of the tests asserted "answers nothing" with `rollMode(...)` empty; `Cancel` of no modes is `normal`, so three tests failed on the test, not the status. They assert no `Mode` instead.
