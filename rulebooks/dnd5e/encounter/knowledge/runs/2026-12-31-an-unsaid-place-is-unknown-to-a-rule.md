# Run — 2026-12-31 — Classes to level 3 S59: a place the host says nothing about is unknown to a rule (encounter half)

Slice [rpg-project#2050](https://github.com/KirkDiggler/rpg-project/issues/2050) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), found by the review of rpg-toolkit#3214 (answer 5). Base: `rpg-toolkit` `main` at [`6cf1216b2`](https://github.com/KirkDiggler/rpg-toolkit/commit/6cf1216b2). Module `rulebooks/dnd5e/encounter` only. The session half is its own PR.

## Shipped

- `PlaceVeil.Unsaid`: the host's "I have no say about this place". A Sight with no `Veils` has no say about any place.
- An unsaid place is read two ways:
  - **What an observer is shown** (percepts, visible cells, every sight pass) is unchanged. The place veils everyone entirely, the reading that hides most.
  - **`SeesWithin`** (whether one creature sees another for a rule) answers unknown (`known == false`) when the unsaid place decides the answer. The pair is read twice: once with each unsaid place veiling everyone, once with it veiling no one. If the two readings differ, the answer is unknown.
- `veilsOf` refuses an unsaid answer that names feet (`ErrInvalidData`).

## Decided

- **Two readings, not one flipped default.** The same default served two questions:
  - For what an observer is shown, "hides most" is safe, and a sighting cannot be held as unknown.
  - For a rule it is a guess. It refuses a heal (safe), but it passes a Hide with no watchers and gives an attacker inside the place advantage (permissive).

  So nobody is shown more than before, and the guess is gone from the rule answer.
- **Unknown only where it decides.** An unsaid place off the lane, or a lane blocked anyway, leaves the answer known. Otherwise a fog anywhere would make every rule question unknown.
- **An explicit field, not omission.** A place left out of the answer is still a refused defect: a host that forgot a place must not become a silent unknown.

## Found

- The callers at their heads, and what each does with unknown, are tabled on the issue ([comment](https://github.com/KirkDiggler/rpg-project/issues/2050#issuecomment-8244727716)).
- The visible behaviour change, once a host answers `Unsaid`: an attack across an unsaid place is refused (R13, `ErrRuleCannotAnswer`), not rolled at disadvantage. The session half must weigh that for legacy-opened areas.
- Mutants, each tried and restored:
  - killed:
    - the second reading dropped;
    - unknown answered as known;
    - a seen pair re-read;
    - unsaid read as not veiled for perception;
    - a no-say host read as said;
    - unsaid kept in the hides-least reading;
    - the feet refusal dropped.
  - Equivalent: the empty-places guard in `anyUnsaid`. It only skips a second read that gives the same answer.
