# Run — 2026-12-31 — the Attack action is a record, before Flurry's flip

This run fixes what rpg-toolkit#3239's review left before Flurry of Blows leaves the not-in-play list ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060), [the review's list](https://github.com/KirkDiggler/rpg-project/issues/2060)). It is part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), starts from `main` at [`080bfc878`](https://github.com/KirkDiggler/rpg-toolkit/commit/080bfc878), and touches the `rulebooks/dnd5e` module only.

## Shipped

- **`capacity.AttackActionTaken`, the record that the Attack action was taken this turn.** `CostOfAttack` banks one with every Attack action, nothing spends it, and the turn's end empties it. Two more rules go with it:
  - it is not action-banked;
  - a price's words do not say it (`capacity.IsRecord`, `combat.GrantedWords`).

  ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **Flurry's press reads that record,** not the Martial Arts bonus attack. A monk with darts, in armour or with a shield may flurry, and "comes right after you take the Attack action this turn" is said only when no Attack action was taken. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **A capacity shortfall at the gate is said in player words** from the capacity's nouns: "no flurry strike left", "15 feet of movement needed, 10 left". ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **`Definition.SpentCapacity` returns `(CapacityType, error)`:** no spent capacity is none, and two is an error naming both, never none. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **`internal/notinplay.Unlist` takes a feature off the list for a test only.** Three tests use it:
  - `TestAMonksWholeFlurryTurn` plays the whole unlisted turn at monk 2 and 3, through the doors resolution will use;
  - `TestAnArmouredMonkFlurriesAfterTheAttackAction`;
  - the cannot-act table, which gets its Deflect Missiles reaction row back, so the reaction refusal is pinned again.

  The monk encounter test now asserts the refusal's words. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))

## Decided

- **The record is a capacity, not a flag beside the ledger.** Every ledger already stores, saves and empties capacities with the turn, and a price can require one (`Requires`). It is marked a record, so it is neither said nor treated as something to spend. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The test-only unlisting lives in an internal package,** so only the rulebook's own tests reach it. `export_test.go` would not reach the `character` package's tests. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The Martial Arts and off-hand banks stay where they are** (branches of `CostOfAttack`). The record is the first piece of the bank side as data, but those two also need the fact of what the attack was made with. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))

## Found

- **Measured with replace probes:**
  - resolution's `TestBerserkerDoorsSuite/TestTheBonusAttackIsRefusedWhenItIsNotThere` pins the old gate words ("bonus_melee_attack: 1 needed, 0 left"). It fails against this branch, and its next bump updates the words;
  - session's integration branch: identical at base and head.

  ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The legacy `Attack` combat ability** (which session does not offer) banks neither the record nor the Martial Arts bonus attack. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))

## Mistaken

- **My first resolution probe compared against a newer `main` than my branch's base.** A failure that only main has (`TestFailClosedStepSuite`) looked like a fix. Merging main first and probing against the same base settled it. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
