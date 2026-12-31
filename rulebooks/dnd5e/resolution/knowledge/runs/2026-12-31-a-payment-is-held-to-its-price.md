# Run — 2026-12-31 — A payment is held to its price

The resolution half of [rpg-project#2011](https://github.com/KirkDiggler/rpg-project/issues/2011), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. The pin moves to `rulebooks/dnd5e` v0.337.8, the first tag carrying `SpendProfile.Differs` (rpg-toolkit#3198).

## Shipped

- `Input.validateDescribedPrice` holds the payment of every machine `NewAction` builds from a description whose cost is the whole price: the gift, an ability with an effect, and a cast. It asks `price.Differs(paid)`.
- The machines answer `describedPrice()`. A cast rebuilt from a pause is not held; it was paid at its first door.
- The gift machine's own six-field list (`priceDiffers`) and its gift-words comparison are gone. Gift-only refusals stay: no cost, charges nothing, another payer.
- Tests, each failing first through the real door:
  - Step of the Wind's Disengage paid with no ki: `TestStepOfTheWindsDisengagePaidWithNoKiIsRefused`.
  - Step of the Wind's Disengage paid with the action: `TestStepOfTheWindsDisengagePaidWithTheActionIsRefused`.
  - Cunning Action's Disengage plus a ki point: `TestCunningActionsDisengagePaidWithAKiPointIsRefused`.
  - Rage paid with a cost whose profile is nil: `TestADescribedAbilityPaidWithNothingIsRefused`.
  - Healing Word without its slot: `TestACastPaidWithoutItsSlotIsRefused`.
  - A zero entry, refused in the cost's words: `TestADescribedPaymentWithAZeroEntryIsRefusedInTheCostsWords`.
  - Each is refused with nothing paid.
- Every described ability each class's fixture holds, found by walking the sheet's features, is accepted when paid with its own price: `TestEveryClassesDescribedAbilitiesArePaidWithTheirOwnPrice`. That is Rage, Second Wind, Action Surge, Step of the Wind's Dash and Disengage, and Cunning Action's Dash and Disengage.
- Gift tests are re-pointed to the error kind plus one part's word (`bonus action`, `ki`, `attack`, `movement`, `2 actions`), never the rulebook's sentence.
- ARCHITECTURE.md has a table of every kind of machine, its reference price and where it comes from.

## Decided

- **The reference is per kind of machine.** Gift, effect and cast hold the description's price at `NewAction`, so those are held. Two kinds have another reference and are named, not built:
  - A character's swing is priced from the sheet (`CostOfSwing`).
  - A monster's action with no stated cost is one action (`CostOfAction`).
- **A nil `Input.Cost` stays the door's free action.** That is the documented contract of `Input.Cost` ("NIL IS A FREE ACTION … only a caller that compiled a price passes one"). It is pinned by `TestADescribedAbilityRunWithNoCostIsNotHeld`.
  - Holding nil too would refuse about 95 existing tests that run casts and activations unpaid.
  - Fixing them would need spell slots and economies on their fixtures.
  - No production door sends nil for a described machine.

  It is named to the lead as the one payment not held.
- **Two cast tests had a hand price unlike their description's.**
  - Fog Cloud was paid with one action and no slot, so its description is now priced the same way.
  - Healing Word's "free spell" and reaction legs now carry a description priced as they are paid.

  Neither test's point was the price.

## Found

- Session (`rulebooks/dnd5e/session` at main) sends exactly the description's cost for every described machine: `cast.go`, `activate.go`, `activate_npc.go`. Each copies `definition.Cost` from the definition it builds the machine from. So nothing session sends is newly refused. rpg-api (`dev`) builds no `resolution.Cost`.

## Mutants

- Killed:
  - never held;
  - effect not priced;
  - cast not priced;
  - gift not held;
  - the cost check skipped;
  - nil cost held (95 tests).
- Equivalent: a resumed cast marked priced. The resume path does not pass through `Input.Validate` with the rebuilt machine.

## Mistaken

- Nothing in this slice.
