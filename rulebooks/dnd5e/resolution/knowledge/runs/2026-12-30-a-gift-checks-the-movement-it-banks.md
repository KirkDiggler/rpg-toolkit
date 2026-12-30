# Run — 2026-12-30 — A gift checks the movement it banks

[rpg-project#1986](https://github.com/KirkDiggler/rpg-project/issues/1986), of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. It is stacked on rpg-toolkit#3186.

## Shipped

- Resolution pins `rulebooks/dnd5e` v0.337.2, the first tag that carries rpg-toolkit#3182 (a price may bank movement; Step of the Wind gains Dash). This is the only place that pin moves — [binding rule](https://github.com/KirkDiggler/rpg-project/issues/1986#issuecomment-8237842789).
- The gift machine keeps the description's `Grants`, and `Input.Validate` refuses a payment whose banked capacity differs — `TestAGiftPaymentWithoutItsMovementIsRefused`, `TestAGiftPaymentBankingOtherCapacityIsRefused`.
- Step of the Wind's Dash at the door: ki and the bonus action are spent, movement goes 30 to 60, and it reports "30 feet of movement" — `TestAGiftThatBanksMovementReportsIt`. Action Surge is unchanged — `TestActionSurgeGiftIsUnchanged`.

## Decided

- `TestOnlyAGiftOfASlotMakesADescriptionWithNoProfileLegal` became `TestOnlyAPriceThatGivesMakesADescriptionWithNoProfileLegal`. On the new pin a cost that only banks capacity is a gift, so `NewAction` builds it, and `Input.Validate` refuses its payment because it charges nothing. No assertion was dropped — [rests-on](https://github.com/KirkDiggler/rpg-project/issues/1986#issuecomment-8237991321).

## Found

- The issue's F4 ("a re-pin reports nothing") was out of date. The words come from the description's cost, and v0.337.2's `GrantedWords` words `Grants`, so `TestAGiftThatBanksMovementReportsIt` passed on the bare pin. The two wrong payments failed, as the review of rpg-toolkit#3182 measured — [handoff](https://github.com/KirkDiggler/rpg-project/issues/1986#issuecomment-8237547414).

## Mistaken

- Nothing in this slice.
