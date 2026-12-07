# Run — 2026-12-08 — a seat that cannot act sits out or folds; the sender is built from its tables

Slice S6a2 of the one-door plan, part of [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice [rpg-project#1592](https://github.com/KirkDiggler/rpg-project/issues/1592); on top of [rpg-toolkit#2842](https://github.com/KirkDiggler/rpg-toolkit/pull/2842).

## Shipped

- `MomentDealing` (told to each guard before his stake is taken) and `MomentTurn` (told before every roll he makes), `Told.CannotAct`, `StepNotDealt`. A creature that cannot act sits the hand out at the deal (no stake, no dice, told to every seat) or folds through the path FoldSeat uses (nothing rolled, the turn passes, his stake stays in the pot). He keeps his seat and purse and is dealt in again at the next deal where he can act.
- `tableplay.Words`, `NewWords(*NewWordsInput{Tables []WordsTable{ID, Game, Members}})`: `Notices()` exactly (fixed names plus `showing.1` to `showing.<most sides on any game>`), `Decode`, `CheckRow(raw, creature)` at two levels (no creature or seated nowhere: possible on some game the site has; seated: legal at every game he is seated at), `Open`, `Kind` (none: a way of playing is no disposition), `Words`.

## Decided

- `CannotAct` is read at `dealing`, `dealt` and `turn` only. A deal the table can see is short of seats is refused with `ErrNotEnoughSeats` before anyone is told. When the guards' own answers leave too few seats the deal is NOT refused (the guards were told, and a telling can step a machine, so a refusal would change NPC state for a hand that never started): no hand opens, each seat that sat out gets a `not_dealt` step and the deal ends with one `no_hand` step whose detail says why ("only 1 seat could play the hand, and a hand needs two; no stake was taken"), told to every seat, so a caller never sees a deal that silently did nothing; no coin moves.
- A member seated at two tables is judged at both.

## Found

- none observed

## Mistaken

- none observed
