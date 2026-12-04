# Run — 2026-12-06 — How many dice a seat may turn in one hand is the author's to write (tableplay)

Slice: the tableplay part of [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at `bd5fcea8`.

## Shipped

- `Cheat.UsesPerHand` (`uses_per_hand`, omitted when 0): the most times one seat may use the cheat in one hand; 0 is no limit, and a negative number is `ErrBadSettings` — [rpg-project#1530](https://github.com/KirkDiggler/rpg-project/issues/1530).
- `SittingData.Turns` (seat to turns this hand) replaces the list of seats as the thing written; `SittingData.Turned` stays as a read-only shape that every load folds into `Turns` (one turn each) and empties.
- Every turn is its own cheat roll, compare, spotted steps and note; the same die may be turned again; `ErrAlreadyTurned` (same name, new doc) comes only when a written limit is reached, before any roll.
- `HandSeatView.TurnsLeft *int` (`turns_left`), set only by `ViewFor`, only on the viewer's own seat, only when a limit is written; `Turned` stays true once one die is turned.

## Decided

- The watch score is re-made (Worsen) on the first turn of the hand only, and each cheat roll of a watching seat is at disadvantage; a watch after any turn is at disadvantage once — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1530).
- A limit reached shows `TurnsLeft` as zero (not absent), so "no limit" and "none left" differ — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1530).
- Every viewer sees their own `TurnsLeft` when a limit is written, turned or not; no one sees another seat's, and neither `ViewOf` nor any public step view carries one — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1530).

## Found

- `ViewFor` and the step views read the sitting directly, not through `load`, so the old-list fold also runs where a view is built — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1530).
