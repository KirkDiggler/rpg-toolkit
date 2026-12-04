# Run — 2026-12-04 — Table tools S1 the pot verbs and call off (play/tablegame)

Leaf PR of [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`e17236e5`](https://github.com/KirkDiggler/rpg-toolkit/commit/e17236e5).

## Shipped

- `AddToPot`, `TakeFromPot` and `CallOff` on `play/tablegame`, with `ErrBadAmount`, the milestones `PotAdded`, `PotTaken` and `HandCalledOff`, and `HandData.Dealt` — [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528).
- R6 in the tablegame design and doc.go now name the five verbs that change the pot or carry — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1528#issuecomment-7396753639).

## Decided

- The pot and carry change only in `OpenHand`, `Settle`, `AddToPot`, `TakeFromPot` and `CallOff`, each conserving coins, as the lead ruled — [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528).
- `LoadTable` rejects a pot below zero, not below the stake, because `TakeFromPot` may leave a pot below the stake; a take is refused only below one or above the pot — [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528).
- `CallOff` returns each dealt-in seat `min(stake, pot / seats dealt in)` rounded down, and the rest becomes the carry — [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528).
- `AddToPot` needs an open hand; the carry is not added to from outside — [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528).
- `LoadTable` also refuses a zero or repeated `Dealt` seat, and a seat still in that is not in a present `Dealt`; this was not named by the issue and is the loader's own consistency check (R9) — [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528).

## Found

- R6 as written forbade the new verbs and the loader's pot-below-stake bound would have refused a hand a take could produce — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1528#issuecomment-7396753639).
- R6's old text also read wrongly for a `Fold` that empties the hand, which moves the pot to carry; the amended R6 names it — [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528).

## Mistaken

- A hand-break run left one edit in place after a failed restore and the module stopped compiling; it was re-edited by hand and the tests re-run green — [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528).
