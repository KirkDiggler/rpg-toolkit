# Run — 2026-12-31 — A priced description is never free

[rpg-project#2035](https://github.com/KirkDiggler/rpg-project/issues/2035), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. This picks up what the review of rpg-toolkit#3202 left open.

## Shipped

- **A nil cost is refused for a price that charges something.** `Input.validateDescribedPrice` refuses a machine held to a description's price that charges something when it is sent no cost (`ErrBadAction`, "has a price and was sent no payment"). A description whose price charges nothing still runs with a nil cost. `chargesSomething` now answers false for a nil profile.
- **An effect is paid by the one who uses it.** `Input.validateEffectPayer` holds the effect machine to the same rule a gift (`validateOnlyItsPrice`) and a cast (`payForMachine`) already follow.
- **One fixture pays for scenes about something else.** `paidHonestly` and `resolvePaid` in `honest_cost_test.go` handle a priced description sent no cost:
  - the actor pays the description's own price;
  - a cast names the actor's first turn;
  - an actor out of a fight gets a fresh first-turn economy;
  - a pool the price spends is topped up to exactly what it needs.

  A scene's own economy and resources are kept where they suffice. The fixture is wired into three resolve helpers: `courierScenes.resolveWith`, `PlacesTestSuite.run` and `SaveSeenTestSuite.resolveSeen`. Scenes that test the payment build their cost by hand and are left alone.
- **Tests:**
  - `TestADescribedAbilityRunWithNoCostIsRefused` replaces `TestADescribedAbilityRunWithNoCostIsNotHeld`. The rule is inverted on purpose, as #2035 rules, and the new test also asserts that the bonus action is kept.
  - `TestAFreeDescriptionRunsWithNoCost`.
  - `TestADescribedAbilityPaidByAnotherIsRefused`: the ally is a barbarian in the fight, with uses and a bonus action, named to pay Rage's exact price. It fails on main, where the ally pays.
  - `TestACastPaidWithAnotherSlotLevelIsRefused`: Healing Word paid with a level-2 slot. This is a second case on the cast arm.
  - `TestPaidHonestlyPaysOnlyAPriceNobodyPaid` pins the fixture itself.

## Decided

- **Fixtures go through the helper, not 116 hand edits.** The narrow rule failed 116 tests plus 24 subtests. With three helpers routed through `resolvePaid`, all of them pass, and no assertion changed.
- **Four scenes had another member pay an effect.** Three had the wolf pay a character's Second Wind or ring (`TestAMonsterAsPayerOfAnEffectsCostIsRefused` and two `TestCostBudget` subtests). Under the payer rule, the wolf now uses the effect in those scenes. Their assertions are unchanged: the budget, the wolf's own bonus action, and `ErrCannotPay` naming the wolf.

## Found

- With a nil cost, a scene's caster often had no action economy and no slots. The scenes cast for free, so they never showed that the caster could not pay. The fixture gives the caster exactly what the price needs.

## Mutants

All killed:
- the nil-cost refusal removed;
- the effect payer check removed;
- the fixture paying for a call that carries its own cost;
- the fixture paying for a free description.

## Mistaken

- None this run.
