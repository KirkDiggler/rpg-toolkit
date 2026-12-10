# Run — 2026-12-10 — The table's view carries the game's own scores (tableplay)

Slice: S22a of [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605), slice issue [rpg-project#1657](https://github.com/KirkDiggler/rpg-project/issues/1657). Base: `rpg-toolkit` `main` at [`e353c21e`](https://github.com/KirkDiggler/rpg-toolkit/commit/e353c21e).

## Shipped

- `View.Scores []ScoreView` (`scores`, omitted when empty) and `ScoreView{Name, Member, Value}`: an authored game's declared scores at their value now, in declaration order, a per-player score once per seat still in the open hand, the pot left out (it is `Hand.Pot`) — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1657).
- `handplay.Table.ScoreDefs()` (internal): a copy of the declared scores.

## Decided

- A game's scores are public: every seat and a bystander read the same list; hiding one is a later `seen` on the score — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1657).
- The dice game lists none: its scores are the table's bookkeeping.
- Between hands the list is empty (our reading: a per-hand score lingers there until the next deal, and there is no seat list to read per-player scores for) — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1657).

## Found

- `View` is a read and is not saved: no `SittingData` field moved, and the golden-hand and save tests pass unchanged.
- `rpg-api`'s `tableconv` reads `View`; a new field changes nothing there until it draws it.
