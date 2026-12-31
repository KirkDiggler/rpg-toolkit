# Run — 2026-12-31 — Classes to level 3: a flurry strike says it is one

Slice [rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060) (resolution's half) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949).

## Shipped

- **The fact on every event of a strike.** `spends` is the fact. It is read from the strike's definition's own price (`SpentCapacity`, the price the gate charges) and set on the events of the strike:
  - declares_attack, attack, attacked, attack_proceeds, hit, other_attacked;
  - the dealer's damage, and the target's damaged and hurt.

  Sources: `strikeMachine.spends` in [strike_status.go](../../strike_status.go); `setSpends` in [status_facts.go](../../status_facts.go).
- **The monk's flurry-strike row, through the strike door.** The row her sheet lists (`AttackCapacityRows`) is struck and paid at the cost door:
  - the strike spends one of two banked flurry strikes and leaves the Martial Arts bonus attack banked;
  - a status asking `spends: flurry_strike` answers it and not the Martial Arts bonus attack.

  Source: [flurry_strike_test.go](../../flurry_strike_test.go).
- **Pinned: the flurry strikes end with the turn.** At the monk's next turn start the bank is empty and no row is offered ([flurry_strike_test.go](../../flurry_strike_test.go)).

## Decided

- **An opportunity attack spends none, whatever its definition is priced at.** It spends the reaction, and `status.FacetSpends` names that case "none" ([strike_status.go](../../strike_status.go)).
- **A price that spends two banked capacities leaves the fact out.** `SpentCapacity` refuses to name one, so a status that asks is refused ("spends is missing") rather than told something false. The strike itself is still made and paid ([flurry_strike_test.go](../../flurry_strike_test.go)).
- **Damage no attack dealt spends none.** It sits beside the other weapon facts that blow already says "no" to ([status_facts.go](../../status_facts.go)).

## Found

- **The review's blocker, fixed at its cause in the rulebook.** The first swing of every Attack action said `spends: none`, because the merged price netted the strike's attack away. rpg-toolkit#3285 fixed that in the rulebook (rulebook v0.339.32), and this branch is re-pinned to it.
  - Through the real doors, the monk's first swing (priced by `CostOfSwing`, paid at the cost door) now deals 2 + 3 + 10 from `swing_edge`. On v0.339.29 the same test dealt 6, `spendless`'s 2 + 3 + 1.
  - The resolution reader did not change ([flurry_strike_test.go](../../flurry_strike_test.go)).
- **The attack preview (`InformAttack`) carries no definition, only a profile.** So `spends` is unknown there, and a status that asks it shows as "depends". Saying it would need the definition on the input. That is not built ([inform.go](../../inform.go)).
- **A sheet loaded without the game drops its turn's bank when it holds a world status.** `character.Load` reads a world status it does not know, and the sheet's `CapacityLeft` then reads 0. My first test held the world status on the sheet it priced rows from, and the row list was empty. The tests now hold world statuses only on the sheet handed to Resolve. Not chased further; it is the character module's ([flurry_strike_test.go](../../flurry_strike_test.go)).
- **Mutants: 14/14 killed.**
  - One mutant drops the fact from each of the strike's inputs (its attack input, the dealer's damage, its target step, `takeBlow`, `landBlow`).
  - Four survived the first round, because no status at the door asked on the attack, damaged or hurt events. A world status at the attacker (`flurry_aim`) and one at the target (`bonus_ward`) now ask there ([flurry_strike_test.go](../../flurry_strike_test.go)).
- **Session against this resolution** (`feat/1949-session-integration`): 4234 pass, 0 fail, identical to main's resolution ([status.md](../../../../../docs/status.md)).

## Mistaken

- **My first door test held its world statuses on the sheet that listed the rows,** which emptied the bank (Found, above). It failed for that reason before it could fail for the missing fact. The fix was the test's setup, not the code ([flurry_strike_test.go](../../flurry_strike_test.go)).
