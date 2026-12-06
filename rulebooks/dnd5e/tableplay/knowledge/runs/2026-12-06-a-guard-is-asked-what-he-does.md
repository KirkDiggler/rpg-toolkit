# Run — 2026-12-06 — a guard is asked what he does

Slice, PR 3 of ruling 21 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), issue [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562). PR 2 is [#2832](https://github.com/KirkDiggler/rpg-toolkit/pull/2832) (`Encounter.TableTurn`).

## Shipped

- `Mover` (`Move(ctx, *MoveAsk) (*Move, error)`): a `Decider` that is also a `Mover` is asked what a guard does, so no verb's input changes. `Move{Watch *bool, Turn string, Keep *KeepRule{Best | BestScores | Faces}}`; `ErrBadMove`; the record-only `StepMoved` step (`Moment`, `Detail`).
- Two moments: `dealt`, once a hand before his first roll (a watch is decided here; a keep or turn is skipped, said in the record); `rolled`, after each roll under the cup. A turn alone is made and he is asked again with fresh numbers; a keep ends the roll and is evaluated on the dice AFTER the turn; a turn he cannot make (none allowed, none left, nothing to improve) is skipped with its reason and a keep on the same row is still made; asks are bounded at turns-left plus one, then the default keep (best-two) is made and the fall back is recorded.
- Numbers handed, a fresh map each ask: `showing.<face>` for every face, `kept`, `dice_left`, `roll` (0 before the first roll), `turns_left` (the cheat's count less those made; the dice when the table sets no limit; 0 when the table allows none), `best_showing`, `pot`, `stake`. `MoveNumberNames()` lists the fixed ones for the dialect's mirror.
- `best_scores: 2` is best-two, `best_scores: 3` careful, `best: <KeepAtLeast>` reckless, `faces` the authored way's keep: proved against the old ways on every hand of two games.

## Decided

- A Mover with no answer plays exactly as before (saved sitting and every step byte-identical), so the whole old path, Decider ways included, stays until it is removed.
- A move that answers replaces the way's own watch and turn for that guard; the Decider's `Way` is still asked first, as it always was, so the seeded stream's order does not move for a guard without a machine.
- Which roll of his hand an ask is on is counted in the loop, never saved: a guard's whole turn is one run of it.

## Mistaken

- none observed
