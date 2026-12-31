# Run: 2026-12-31: Classes to level 3: a Dash banks its payer's speed

Slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), the rulebook half of "Dash reads the speed". It builds [the shape on the issue](https://github.com/KirkDiggler/rpg-project/issues/2072#issuecomment-8253760788): "a Dash's grant is measured in speeds, filled by whoever prices the spend". No ruling was made on that shape beyond it. Branched from `main` 2de638325. Module `rulebooks/dnd5e` only.

## Shipped

- **`SpendProfile.GrantsInSpeeds`:** keyed capacity banked in its payer's speed, `{movement: 1}` for a Dash. Movement is the only capacity measured so (`Validate`).
- **`SpendProfile.AtSpeed(feet)`:** whoever prices the spend fills the measure with the payer's speed now, added to the feet the price banks. A speed of 0 banks nothing, and the price is still paid.
- **`combat.Pay` refuses a price still measured in speeds**, before anything moves. `CanPay` still answers yes, and its doc says so.
- **Words:** `GrantedWords` and `Differs` say "your speed in movement". `CloneSpendProfile` and `OnlyItsPrice` carry the measure.
- **Step of the Wind and Cunning Action:** their Dash writes `GrantsInSpeeds{movement: 1}` and no longer reads `GetSpeed`. The "dash needs its owner's speed" refusal is gone: the description reads no speed.
- **A doc was wrong and is corrected:** "Dash banks the owner's BASE speed … as the 2014 Dash does". 2014 says the increase "equals your speed, after applying any modifiers".

## Evidence

- A monk 2 unarmored (race 30, Unarmored Movement 40) Dashes and banks 40, her speed as `HeldStatusView` reads it.
- A rogue at exhaustion 2 banks 15. At exhaustion 5 she banks 0, and the bonus action is spent.
- A price nobody measured is refused at the gate, and nothing is spent.
- **Mutants:** 4, all killed (the fourth after a test was added):
  - Pay ignoring the measure;
  - the fill overwriting rather than adding;
  - any capacity allowed to be measured;
  - the fill sharing the described price's map.

## Left

- **Resolution's half:** its door fills the measure from `Participants.speed`, in its own PR pinned to this tag. Until then, a Dash paid through resolution is refused at the gate (it fails closed).
- **The base Dash action** (`combatabilities.Dash`, the old activation path) still adds `GetSpeed`, the race's speed. It moves to a measured price when it moves to a description.
