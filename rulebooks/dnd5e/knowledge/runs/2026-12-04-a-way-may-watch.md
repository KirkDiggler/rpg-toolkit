# Run — 2026-12-04 — a way may watch (tableplay)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 2, the tableplay half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Rests on the authored ways of [rpg-toolkit#2797](https://github.com/KirkDiggler/rpg-toolkit/pull/2797).

## Shipped

- `WayDef.Watch *WatchDef{Always, PotAtLeast}` (copper), omitted when nil; exactly one of always or a positive pot, each other shape refused with a reason at `NewSitting`; the built-in ways never watch — [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562).
- `Checker` on the five verbs that let guards play on (`Deal`, `Keep`, `FoldSeat`, `Leave`, `Unseat`); nil is fine unless a guard's way watches, which refuses the verb (`ErrNilInput`) before any roll.
- `work.guardWatches`: before a guard's FIRST roll of the hand (none kept yet; a guard keeps at least one die from every roll), if his way watches (always, or the pot then is at least the number, inclusive) his Perception is rolled through `Checker.RollSkill`, the seam a player's `Watch` uses, and stored as his watch score.

## Decided

- A guard who watches is scored by his roll; every other guard is scored by passive Perception through `Checker.Passive`, as before the change.
- The `watched` step of a guard is record only and told to nobody; a guard who beats a cheat stays in the record-only `compared` step and is never sent `spotted`, and the note follows `caughtTopic` as for any holder. Nothing a seat is told, or any view it can read, differs between a watching and a non-watching guard.
- The decision is once per hand: a way named only at a guard's second roll does not start a watch, and the next hand decides again. The pot cannot change inside one guard's turn, so the snapshot is the pot at the first roll.

## Found

- The golden hand and every existing test pass unedited; no built-in way watches.
- A seat's own view carries a `Watching` flag for that seat alone; a guard's own view would too, which no one reads.

## Mistaken

- none observed
