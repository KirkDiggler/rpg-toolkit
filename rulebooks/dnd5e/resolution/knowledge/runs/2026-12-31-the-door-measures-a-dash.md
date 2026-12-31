# Run: 2026-12-31: Classes to level 3: the door measures a Dash

This run is slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It is resolution's half of "Dash reads the speed". The rulebook half is rpg-toolkit#3275: a Dash's price banks one of its payer's speed (`SpendProfile.GrantsInSpeeds`), and `combat.Pay` refuses a measure nobody filled. Module `rulebooks/dnd5e/resolution` only. Pinned to `rulebooks/dnd5e` v0.339.29, which holds #3275, #3274 and #3277; the bump turned nothing red.

## Shipped

- **`measuredAtSpeed`:** the door fills a character payer's measured price from `Participants.speed` (what her statuses give) before its one `combat.Pay`.
  - A monster's price is not filled: its movement is not on its sheet, and the gate refuses the measure.
  - A speed that cannot be read refuses the payment, with nothing paid.
- **The gift machine reports the feet banked.** It reports "40 feet of movement" for a level-2 monk unarmored, not "your speed in movement". It reads the price the door charged (`Participants.paid`), so the speed is read once, by the door.
- **A closure commit from review 6576409123** carries three leftovers:
  - the give refusal names the status by its title ("Grog cannot hold Unarmored Movement");
  - a monster is refused a status it cannot answer (the Defense style), and is given one it can;
  - the landing guard says it watches calls, not writes to a held list.

- **A rider its target cannot hold is told as not landing, and the blow lands** ([design note](https://github.com/KirkDiggler/rpg-project/issues/2072#issuecomment-8260614423); m4 of the same review).
  - Before, a monster whose strike carried such a rider failed its whole resolution with `ErrGivingRefused`. Every retry drove the same strike, so the fight could never pass its turn.
  - Now `courier.riderNotHeld` asks `status.Holdable` before a riding giving begins, at three doors: a strike's `OnHitStatuses`, an attack cast's hit statuses, and a failed save's statuses. A rider that cannot be held is told as a `RefusedStep` on `Output.Refused`, holder = the receiver, "cannot be held: …", and on the strike's outcome as `Given: false`.
  - A gated hit whose every rider its target cannot hold asks no save: no d20 and no pause for what could never land (`strikeMachine.anyRiderHeld`).
  - The rule is #1932's, for a second giving: a give that is the POINT of an action refuses it whole; a give that RIDES an outcome is told as not landing. Point gives and a status's own giving step still refuse at the landing.

## Evidence

- `TestADashBanksTheSpeedHerStatusesGive`: a level-2 monk banks 30 with no status, 40 with Unarmored Movement, and 20 with exhaustion 2 as well. Her movement and the reported words follow.
- `TestAMonsterIsRefusedAStatusItCannotAnswer` was checked against a mutant where only characters are asked at the give. That mutant fails the test.
- `TestARiderItsTargetCannotHoldIsToldAndTheBlowLands`, `TestAnAttackCastsHitStatusItsTargetCannotHoldIsToldAndTheHitLands`, `TestAFailedSavesStatusItsSaverCannotHoldIsToldAndTheRestLands`: the blow, hit or failed save lands, a holdable rider beside the refused one lands, and the refusal is told to the receiver. Each failed first with `ErrGivingRefused`.
- `TestADashPriceClonedOnItsWayStillBanksHerSpeed`: the description and its price, cloned the way session clones them, still fill and bank 40. A payment that lost the measure alone is refused as other than its price. A clone that dropped it from both is the silent case (ki spent, 0 banked); with the rulebook in a replace and `CloneSpendProfile` dropping `GrantsInSpeeds`, this test and the Dash table go red.
- `TestAGatedHitWhoseRidersCannotBeHeldAsksNoSave`: no save die for a rider that cannot be held; the save is still asked when a rider beside it can be.
- Mutants killed:
  - the save asked anyway (1 fail); "any held" inverted (8 fails);
  - the gift's words from the description, or the door keeping the unmeasured price (6 fails each);
  - each of the three doors not asking (1 fail each);
  - the refusal not told, or told to the giver (3 fails each);
  - filling at the race's 30 (3 fails);
  - the gift reporting the unmeasured words (5 fails).

## Left

- **The rulebook's own pin of the clone:** a reflect walk of `CloneSpendProfile` over every `SpendProfile` field (review 6576947869's SHOULD) belongs in the next rulebook PR.
- **Session** reaches this door at its next bump.
- **A cast's effects on a holder who cannot hold them** still refuse the whole cast (a point give). #1932's per-holder skip would extend to them. That waits on its own use case.
- **Session's driven-turn test** (a monster's strike with such a rider passes `EndTurn`) is session's, at its bump.
- **The base Dash action** (`combatabilities.Dash`) still banks the race's speed.
