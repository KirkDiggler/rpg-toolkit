# Run — 2026-12-04 — the table hands a guard's decision the pot and the stake (tableplay)

Slice [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569) (ruling 19 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851)), the tableplay half of PR 3, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458).

## Shipped

- `WayAsk.Numbers map[string]int`, filled at every ask of the Decider with the numbers in the open at that moment, in copper; `NumberPot` ("pot", the hand's pot) and `NumberStake` ("stake", `Settings.Stake`); `HandedNumbers()`, the sorted names — [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569).

## Decided

- The seam was already an input struct (`WayAsk`), so a field was added; `Decider`, `DefaultDecider` and every caller and test compile unchanged.
- "stake" is the table's own word (`Settings.Stake`, the stake per hand), not the game's: a game names no stake.
- A fresh map per ask, read at the ask: a pot that grew since the last ask is seen grown, and a decider scribbling on it changes nothing at the table or in the next ask.
- Nothing a guard could not see is handed: no unshown dice, no purse. Nothing new is stored, no step and no view changed.

## Found

- The pot cannot change inside one guard's turn, so a pot-growth test needs two verbs: a fine to the pot between the deal and the keep that lets the guard after the player ask.
- A "pot captured once per verb" mutant survives, because the asks that differ sit in different verbs; "captured once per hand" is the mutant the test kills.

## Mistaken

- none observed
