# Run — 2026-12-31 — one key for a granted capacity

Session's flurry proof found that `character.GrantedActionKey(combat.CapacityFlurryStrike)` is "flurry_strike", while the ledger filed that capacity as "flurry_strikes". A probe found six capacities filed under another key ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060), [rpg-toolkit#3258](https://github.com/KirkDiggler/rpg-toolkit/pull/3258)).

This entry is part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949) and touches the `rulebooks/dnd5e` module only.

## Shipped

- **Each capacity is filed under its own name.** The translation table (`grantedKeyFor`) is deleted. The `Granted*` names stay, written `GrantedActionKey(combat.CapacityX)`. `TestEveryCapacityIsFiledUnderItsOwnName` holds the ledger to every capacity. ([rpg-toolkit#3258](https://github.com/KirkDiggler/rpg-toolkit/pull/3258))
- **Every `Granted*` constant is pinned to its capacity.** `TestEveryGrantedKeyIsItsCapacitysKey` reads the package's own files. Every `GrantedActionKey` constant must be written as a capacity's conversion, never as a string, and no two may name the same capacity. Before this, respelling `GrantedOffHandStrikes`, `GrantedFlurryStrikes` or `GrantedMartialArtsBonus` failed no test, and those constants are what the ability bridge reads and writes (`action_economy.go`). ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))

## Decided

- **Rename, not translate.** No migration is written, because characters are created new and a release wipes data. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))

## Found

- **The true cost of the rename.** A sheet saved mid-turn before it loads with no error. Its banked capacities sit under the old keys, which nothing reads, so for the rest of that one turn the gate says "no attack left" when one was banked: a false "none left". The next turn reseeds the whole map. The death-save tally (`death_save_state`) is not renamed. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The old keys outlive the rulebook elsewhere.**
  - The protos still document them (`v1alpha2/encounter/types.proto:604/:612`, `events.proto:302/:310`).
  - The web's playtest EconomyBar shows raw keys.
  - Session's `economy_test.go:376` reads the literal "attacks", and should read `character.GrantedAttacks` at its bump.

  Nothing breaks today; these are for the integration list. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
