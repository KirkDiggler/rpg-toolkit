# Run — 2026-12-07 — One view of what he knows, for every door (encounter)

Slice S4 of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1589](https://github.com/KirkDiggler/rpg-project/issues/1589). Base: `rpg-toolkit` `main` at `a09cbe17`.

## Shipped

- `Encounter.viewFacts(member, budgeted)`: the one projection. It builds the creature's `MonsterView` and projects it with `factsFromView`, so a verdict, an ask at a table, a guard's own fact read and a sender's landing read what a driven turn reads: hit points, threat, payable abilities, what a move buys and the enemy bands — [rpg-project#1589](https://github.com/KirkDiggler/rpg-project/issues/1589).
- `factsFor` is `viewFacts` unbudgeted; `Land` calls `viewFacts` with the moment's `BeatWord.Budgeted`; the old second projection is gone.

## Decided

- Budget gating is the asker's, not the view's. The social door forced `canAttack` and `canMove` true because nothing a verdict answers with is paid out of a turn (rpg-project#569 R11, the comment on the old `factsFor`). The same holds for a sender's answer, so a sender's moment is read unbudgeted unless it declares `Budgeted`, which reads his own budget on the world's clock as an opportunity does. The world's own turn and reactions never come through this door and are unchanged.
- An unbudgeted read uses a full turn's economy (a swing and a step), not the world clock's, because the world clock's view carries no action that reaches anybody.

## Found

- Existing content is unaffected. Of 61 yaml files in the module's testdata, castletest and rpg-deployment `content/`, 54 compile; 3 lists are asked at a table (`table` or a state's `answers.table`) and one row of them has a `when`, a `number` on the pot, which reads handed numbers and nothing the view changed. Verdict rows cannot carry `when`.
- The guard's `enemy` fact reads the reach and seen bands as one word, so a budget-aware reach band changes nothing it reads; it stays unbudgeted anyway.

## Mistaken

- None this run.
