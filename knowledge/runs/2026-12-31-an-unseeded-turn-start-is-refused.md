# Run — 2026-12-31 — an unseeded turn start is refused; a refused hand says why

Base: `main` at `966eecb12`.

Issues [rpg-project#2039](https://github.com/KirkDiggler/rpg-project/issues/2039) (the CombatTurns trap) and [rpg-project#2053](https://github.com/KirkDiggler/rpg-project/issues/2053) (from the review of #3228).

## Shipped

- A `TurnStarted` for a character that holds an action economy but has no round in `CombatTurns` is refused with `ErrBadBoundary` at the boundary's Start. The words say the host did not seed this turn.
- On the projected equipment line, a refused hand says why in the refusal's words, and the other hand's part stays.
- The missing-number refusal now reads "Martial Arts cannot be used by this creature". The number is still on the error (`unreadableStatus.Err`) for logs.

## Decided

- A character with no economy is not in a fight, so its turn start needs no round.
- A resumed boundary is not checked again. It was checked when it first started.
- Both hands' refusals are worded the same way ("unavailable: …"), not only the main hand's.

## Found

- Seven places tests (through three boundary sites: the suite's `turnStart` helper and two inline) started the turn of a hero holding an economy without seeding `CombatTurns`. All rested on the trap. Seeded the way a host seeds, each passes with its assertions unchanged.
- Session at #3211's head passes with a local replace onto this resolution. Session seeds correctly today. The replace also moves session's `rulebooks/dnd5e` to v0.337.22.
- A sentence that names the number in words ("needs a monk level") waits on the rulebook giving the number's name as a field, as a typed missing-number error.

## Mistaken

- My first refusal test used `probeSheet`, which has no economy, so it could not show the trap. The precondition assertion caught it.
