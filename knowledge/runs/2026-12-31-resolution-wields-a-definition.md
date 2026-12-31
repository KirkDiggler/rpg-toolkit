# Run — 2026-12-31 — resolution wields a definition

Base: `main` at `766f8b45c`.

Issue [rpg-project#2061](https://github.com/KirkDiggler/rpg-project/issues/2061): the Attack row a client reads was described from the status-blind definition, while the strike rolls the wielded one. Also the four review items from rpg-toolkit#3231 ([rpg-project#2039](https://github.com/KirkDiggler/rpg-project/issues/2039), [rpg-project#2053](https://github.com/KirkDiggler/rpg-project/issues/2053)).

## Shipped

- `WieldAttacks(ctx, &WieldAttacksInput{Character, Game, Definitions})` returns one `WieldedAttack{Definition, Refused}` per definition, in order. It takes definitions, not slots, so a granted attack (the Martial Arts bonus strike, Frenzy's bonus attack, a capacity row) is wielded the same way as a hand's.
- A refused attack comes back with its reason on `Refused` (the strike's own words) and its definition unchanged. The call does not fail.
- One decision: `wieldOne` (over `wieldedAttack`) is what the door, the projection's actions and its weapon line read; the strike calls `wieldedAttack`. Mutating `wieldedAttack`'s die fails door, projection, line and strike tests together.
- `projectionCast` is the attach `ProjectCharacter` and `WieldAttacks` share. It is the truth-door entry in `TestOnlyTheDoorInstallsGameContext` in place of `projectCharacterOn`.
- A refused main hand's part now reads "main hand unavailable: …".
- Pinned: an empty main hand shows no line, even with an off-hand weapon.
- Pinned and written down: one unseeded turn start refuses the whole boundary, another subject's turn end and its endings included.
- The reseed's round is the crossing's own (`Boundary.Round`); `CombatTurns` only decides whether the reseed runs. Doc fixed in `boundary.go` and `ARCHITECTURE.md`.

## Found

- With a throwaway on #3211's head (`f1a1c3970`, local replace onto this resolution), session describing each attack offer from `WieldAttacks` turns every red case green: main hand at monk levels 1, 5, 17; the Martial Arts bonus strike at 1, 5, 17; an off-hand Shillelagh club; a main-hand Shillelagh club; Frenzy's bonus attack with a Shillelagh club. The level-1 dagger is green both ways (its own die is the Martial Arts d4).
- A session fixture that holds Shillelagh must give it after launch: launch's rest ends it.
- A monk with two daggers at level 5 gets the Martial Arts bonus row and no off-hand row, so session's off-hand case uses a fighter's Shillelagh club.

## Mistaken

- Factoring the attach out of `projectCharacterOn` moved the `installTruth` call, and the truth-door guard caught it. The guard's list names `projectionCast` now.
