# Run — 2026-12-04 — Table games table tools (tableplay)

Slice: the tableplay PR of [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`8fa7775e`](https://github.com/KirkDiggler/rpg-toolkit/commit/8fa7775e), on the leaf tag `play/tablegame/v0.2.0`.

## Shipped

- `FoldSeat`, `Unseat`, `Bar`, `Unbar`, `Award`, `Fine`, `CallOff`, `Close`, `Reopen`; `SittingData.Barred` and `Closed`; six public step kinds; four sentinels; `Sit` and `Deal` refuse a barred member and a closed table. Nothing in the package calls a tool — [https://github.com/KirkDiggler/rpg-project/issues/1528](https://github.com/KirkDiggler/rpg-project/issues/1528).

## Decided

- The payee of a `fined` step is `Step.Payee`, because `Step.To` is already the turned face — [gap](https://github.com/KirkDiggler/rpg-project/issues/1528#issuecomment-7397028937).
- Bar, Unbar, Close and Reopen on the state already held change nothing and return no step, as SitOut does — [gap](https://github.com/KirkDiggler/rpg-project/issues/1528#issuecomment-7397028937).
- A fine takes a player's coins from `FineInput.Wallets` (a missing entry is `ErrCannotCover`) and a guard's from its purse — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1528).
- A cup goes with its hand when the hand is called off or settles, through the one clear in `save`; a fold or an unseat of the cup's seat clears it at once — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1528).
- Watch scores and turned marks clear only when the hand closes, as before; folding or unseating a seat does not clear them — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1528).

## Found

- A guard is a guard by `Settings.Seats`, not by being seated, so an unseated guard's purse is still recorded and a return or a fine still lands in it — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1528).

## Mistaken

- Two of my first mutants did not compile (an unused variable and an unused import) and proved nothing until rewritten — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1528).
