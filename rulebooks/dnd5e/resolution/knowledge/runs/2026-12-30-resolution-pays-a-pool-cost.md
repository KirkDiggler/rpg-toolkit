# Run — 2026-12-30 — one resource pool, the cleric's uses part 2: resolution pays a pool cost

Slice [rpg-project#2002](https://github.com/KirkDiggler/rpg-project/issues/2002) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`0ed638773`](https://github.com/KirkDiggler/rpg-toolkit/commit/0ed638773); `rulebooks/dnd5e` pinned at part 1's pushed [`566e388db`](https://github.com/KirkDiggler/rpg-toolkit/commit/566e388db45427f77a173e56b7bae578048cf9a2), then at its review-round head [`1b5f379c6`](https://github.com/KirkDiggler/rpg-toolkit/commit/1b5f379c683f71b0b6854f5fafdaccbb3d7dabac), then at its tag `rulebooks/dnd5e/v0.337.4` after part 1 merged ([rpg-toolkit#3185](https://github.com/KirkDiggler/rpg-toolkit/pull/3185)).

## Shipped

- `offerCost` puts an offer's turn part and its pool part (`status.PoolCost`) into one `SpendProfile`, non-nil when either is set; `canPay`, the door and `samePrice` see the pool with no new path — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).
- `siblingOffers` compares the turn part and the pool part — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).
- `OfferPoolCostSuite`, nine tests on drafted Light and Tempest clerics and two shapes; the cleric fixtures hold their uses as sheet pools — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).
- The status page's courier section gains the pricing paragraph and 8 proof rows; `draw -check` counts 153 names (143 at base) — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).

## Decided

- `TestTheActionDoorCarriesItsChooser` holds a shape `glare` with its own use in place of the rulebook's warding flare, because a monster can no longer pay the flare (issue step 3) and the test's subject is the door's chooser — [rpg-project#2002 step 3](https://github.com/KirkDiggler/rpg-project/issues/2002).
- `CostUsesTestSuite` is re-pointed at a shape `retort` that keeps two uses, and gains `TestATakenOfferPaysOneUseOnce`, so the held-status half stays tested — [gap](https://github.com/KirkDiggler/rpg-project/issues/2002#issuecomment-8238502277).
- The pricing rows go under the status page's "The courier's side", there being no resolution component page — [gap](https://github.com/KirkDiggler/rpg-project/issues/2002#issuecomment-8238502519).
- A chooser at 0 hit points pays nothing from its sheet, a pool-only price included (`downAt` already guarded any non-nil price) — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).
- Fixtures that assert "nothing spent" read the sheet pool with the same number the status's count had; `TestADeclinedStormDealsAndSpendsNothing` asserts "not 0", like its reaction line, since nothing writes the ally's sheet back — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).

## Found

- A world list's status (`WithWorld`) is not heard by a test holder the way a shape (`WithShapes`) is; the new suite's two shapes use `shapesGame` — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).
- The pin carries #3182's `OnlyItsPrice` (banked capacity); main ported resolution's gift test to it in parallel, and the merge took main's `gift_test.go` — [gap](https://github.com/KirkDiggler/rpg-project/issues/2002#issuecomment-8238502781).
- No rulebook offer names a held-status part at part 1's commit — [gap](https://github.com/KirkDiggler/rpg-project/issues/2002#issuecomment-8238502277).
- `combat.SpendProfile.Pools` godoc said "expressible and unexercised in v1" at `566e388db`; part 1's review round brought it to the code at `1b5f379c6` — [rpg-project#2002 step 8](https://github.com/KirkDiggler/rpg-project/issues/2002).
- Seven mutations of the production change, each killed and reverted: pool part dropped (`TestALightClericIsAskedAndAYesPaysTheReactionAndAUseAtTheDoor` and 10 more); nil price for a pool alone (`TestAnOfferThatCostsOnlyAPoolIsPricedAndPaid`); siblings blind to the pool (`TestOffersAtDifferentPoolsAreNotOneQuestion`); pool paid twice (`TestALightCleric…`, `TestATempestCleric…`, `TestASavedPause…`); payer at 0 uses asked (`TestAClericWhoCannotPayIsNotAsked/no_use_left`); pool paid on a decline (`TestADeclineSpendsNothing`); a monster's pool unchecked (`TestAMonsterHoldingTheStatusIsNotAsked`) — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).

## Mistaken

- The first sibling test held its status on a world list and was never heard; it read as a failing test for the wrong reason until it moved to a shape — [rpg-toolkit#3190](https://github.com/KirkDiggler/rpg-toolkit/pull/3190).
