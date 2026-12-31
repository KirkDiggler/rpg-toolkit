# Run: 2026-12-31: Classes to level 3: the door measures a Dash

This run is slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It is resolution's half of "Dash reads the speed". The rulebook half is rpg-toolkit#3275: a Dash's price banks one of its payer's speed (`SpendProfile.GrantsInSpeeds`), and `combat.Pay` refuses a measure nobody filled. Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **`measuredAtSpeed`:** the door fills a character payer's measured price from `Participants.speed` (what her statuses give) before its one `combat.Pay`.
  - A monster's price is not filled: its movement is not on its sheet, and the gate refuses the measure.
  - A speed that cannot be read refuses the payment, with nothing paid.
- **The gift machine reports the feet banked.** It reports "40 feet of movement" for a level-2 monk unarmored, not "your speed in movement".
- **A closure commit from review 6576409123** carries three leftovers:
  - the give refusal names the status by its title ("Grog cannot hold Unarmored Movement");
  - a monster is refused a status it cannot answer (the Defense style), and is given one it can;
  - the landing guard says it watches calls, not writes to a held list.

## Evidence

- `TestADashBanksTheSpeedHerStatusesGive`: a level-2 monk banks 30 with no status, 40 with Unarmored Movement, and 20 with exhaustion 2 as well. Her movement and the reported words follow.
- `TestAMonsterIsRefusedAStatusItCannotAnswer` was checked against a mutant where only characters are asked at the give. That mutant fails the test.
- Mutants killed:
  - filling at the race's 30 (3 fails);
  - the gift reporting the unmeasured words (5 fails).

## Left

- **The rulebook pin is a pseudo-version** of #3275's head until it is tagged.
- **Session** reaches this door at its next bump.
- **The base Dash action** (`combatabilities.Dash`) still banks the race's speed.
