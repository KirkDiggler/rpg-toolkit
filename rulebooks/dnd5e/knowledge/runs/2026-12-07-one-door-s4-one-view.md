# Run — 2026-12-07 — One view of what he knows, for every door (encounter)

Slice S4 of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1589](https://github.com/KirkDiggler/rpg-project/issues/1589). Base: `rpg-toolkit` `main` at `a09cbe17`.

## Shipped

- `Encounter.viewFacts(member)`: the one projection. It builds the creature's `MonsterView` and projects it with `factsFromView`, so a verdict, an ask at a table, a guard's own fact read and a sender's landing read what a driven turn reads: hit points, threat, payable abilities, what a move buys and the enemy bands — [rpg-project#1589](https://github.com/KirkDiggler/rpg-project/issues/1589).
- `factsFor` is `viewFacts` unbudgeted; `Land` calls `viewFacts`; the old second projection is gone.

## Decided

- Budget gating is the world's, not the view's. The social door forced `canAttack` and `canMove` true because nothing a verdict answers with is paid out of a turn (rpg-project#569 R11, the comment on the old `factsFor`); the same holds for a sender's answer. The view is built on his REAL clock and only its budget is raised to a swing and a step, so the host's reported turn (not read on the world's clock) cannot gate a verdict, an ask or a landing. The world's own turn and reactions never come through this door and are unchanged. There is no per-moment switch: nothing needed one.
- `CanDash` was false for these doors before and is true now, by the same reason: a run is not paid out of a verdict.
- Abilities are read on his real clock: none payable on the world's, which pays for none, as the world's own turn shows.
- A creature not on the map has no sightings, so a guard's own fact read of him still answers (it never could fail); a route search that fails is a real defect and surfaces.

## Found

- Existing content is unaffected. Of 61 yaml files in the module's testdata, castletest and rpg-deployment `content/`, 54 compile; 3 lists are asked at a table (`table` or a state's `answers.table`) and one row of them has a `when`, a `number` on the pot, which reads handed numbers and nothing the view changed. Verdict rows cannot carry `when`.
- The guard's `enemy` fact reads the reach and seen bands as one word, so a budget-aware reach band changes nothing it reads; it stays unbudgeted anyway.

## Mistaken

- None this run.
