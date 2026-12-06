# Run — 2026-12-06 — a row carries a table move

Slice, PR 1 of ruling 21 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458).

## Shipped

- `Answer.Move *Move{Keep *Keep{Best, BestScores, Faces}, Turn string, Watch *bool}`, `ErrBadMove`: one outcome word however many parts it says; `Validate` refuses an empty move, a keep naming no rule or more than one, a count below 1, and an empty face list.
- `MoveSuite` in `move_test.go`.

## Decided

- The module carries the words and reads none: no die, face, score or cup is known here. `Watch` is a pointer because `false` is an answer.
- A move loads at 100 under any temperament and is never gated, as `play` is; a group refuses it like any word.
- No change was needed in `mind/machine`: a beat is a host word in the vocabulary, and `Facts.Numbers` already carries handed numbers through `Decide`.

## Found

- Every new field is omitted when nil, so no digest or golden moved.

## Mistaken

- none observed
