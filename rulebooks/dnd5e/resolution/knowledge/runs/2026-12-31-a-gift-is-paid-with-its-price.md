# Run — 2026-12-31 — A gift is paid with its price

[rpg-project#2005](https://github.com/KirkDiggler/rpg-project/issues/2005), of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`, on the pin main already has (`rulebooks/dnd5e v0.337.4`).

## Shipped

- The gift machine keeps the description's whole price. `Input.validateOnlyItsPrice` refuses a payment that charges otherwise. It checks slots, capacity, pools and requirements, in that order; with the two gifts these are every field of a `SpendProfile`. The words name the part that differs, for example "charges pools map[ki:1] and its payment charges pools map[]".
  - The Dash: `TestAGiftPaidWithTheActionInsteadOfTheBonusActionIsRefused` and `TestAGiftPaidWithNoKiIsRefused`.
  - Capacity spent or required beside the Dash: `TestAGiftPaidWithMoreThanItChargesIsRefused`.
  - The test surge: `TestActionSurgeIsHeldToWhatItCharges`, with cases for two uses, a bonus action instead of its use, and its use plus a bonus action.
- The cost's own check (`Cost.validate`, that is `combat.SpendProfile.Validate`) runs first. A payment with an entry at 0 is refused in its words, not as a match: `TestAGiftPaymentWithAZeroEntryIsRefusedInTheCostsWords`.
- Every right payment is unchanged. The real Dash, Action Surge, the captain's surge, and every existing gift test pass as before.

## Decided

- **The rule lives in resolution.** The door below has no description to compare with:
  - `combat.Pay(ledger, profile)` and `combat.CanPay` charge whatever profile they are handed.
  - `SpendProfile.Validate` checks only that a profile is well formed.
  - The rulebook has no "a payment is this description's cost" function: a grep of `combat`, `combat/actions` and `features` at v0.337.4 found no Same, Equal or Matches.

  The gift machine is the one place that holds the description, so it compares. For well-formedness it asks the door below.

## Found

- Before this change, "two uses against one" was refused only by accident, as "cost cannot be paid". It was refused as an unpayable price, not as the wrong price. A captain with two uses would have paid both.

## Mistaken

- My first version had a whole-profile JSON backstop for fields added later. No test could reach it, and mutant M5 survived, so I deleted it. The doc names the five fields instead.

## Mutants

- 7 run: charges not compared, slots, pools, capacity, requirements, cost check skipped; all killed. The backstop mutant (M5) is gone with the backstop.
