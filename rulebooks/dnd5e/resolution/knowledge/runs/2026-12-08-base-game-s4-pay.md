# Run — 2026-12-08 — base game S4 resolution.Pay and CanPay

Slice [rpg-project#1612](https://github.com/KirkDiggler/rpg-project/issues/1612) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`cdfc006a`](https://github.com/KirkDiggler/rpg-toolkit/commit/cdfc006a16fed3dc71b9a104c3dd97315cf73d0e).

One line per entry. Every line ends with a link.

## Shipped

- `resolution/go.mod` pin moved `rulebooks/dnd5e` v0.275.0 to v0.283.2 alone, whole suite `ok` before any new code — [commit bac1349a](https://github.com/KirkDiggler/rpg-toolkit/commit/bac1349a).
- `PayOutput.UsedUp`, filled by the door's `usedUpItems`; and `checkBudgetHasCost`, the one refusal of a budget with no cost, shared by `Resolve` and `Pay`/`CanPay` — [review of PR 2867](https://github.com/KirkDiggler/rpg-toolkit/pull/2867).
- `resolution.Pay` and `resolution.CanPay` with `PayInput` and `PayOutput`, charging through the door's own `payAtTheDoorFrom` — [rpg-project#1612](https://github.com/KirkDiggler/rpg-project/issues/1612).

## Decided

- `CanPay` runs `Pay` on a throwaway load of the sheet against a shadow of the budget, so one code path answers and the caller's budget is never debited, rather than a separate read — [rpg-project#1612](https://github.com/KirkDiggler/rpg-project/issues/1612).
- A refused payment returns a nil output with the error, so no dirty sheet can come back from a refusal — [rpg-project#1612](https://github.com/KirkDiggler/rpg-project/issues/1612).
- Test characters carry an `ActionEconomy` ONLY because of the gate's rule that a sheet outside a fight pays nothing; that rule is not changed here and goes to the operator as its own slice — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1612#issuecomment-7505275828).

## Found

- F4 as worded is false: `combat.CoinPool` is absent at v0.275.0 and present at v0.283.2, which is why the pin moves — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1612#issuecomment-7505204008).
- A character out of combat cannot pay coin or any pool: `combat.check` refuses on `!InCombat()` and `TestASheetOutOfCombatCannotPay` pins it; a monster is always in combat — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1612#issuecomment-7505275828).

## Mistaken

- None observed after the first run; the first test run failed on the not-in-combat refusal, which is the gap above — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1612#issuecomment-7505275828).
