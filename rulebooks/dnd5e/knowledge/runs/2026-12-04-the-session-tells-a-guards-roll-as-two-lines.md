# Run — 2026-12-04 — the session tells a guard's roll as two lines (the cup)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562), of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Part B of two, on part A (the ways and the numbers). VISIBLE: the first session version where a guard's roll is told as two lines.

## Shipped

- `rulebooks/dnd5e` v0.278.0 to v0.280.0: every guard's roll goes under the cup (v0.279.0) and a way may turn (v0.280.0).
- \`rulebooks/dnd5e/encounter\` v0.320.0 to v0.321.0: \`CompiledWay.Turn\` (the word \`worst\`), mapped onto \`WayDef.Turn\`; \`TestAGuardWhoTurnsLooksLikeOneWhoDoesNot\` runs it through the dialect.
- `rulebooks/dnd5e/encounter` v0.320.0 to v0.321.0: `CompiledWay.Turn` (the word `worst`) is mapped onto `WayDef.Turn`, and `TestAGuardWhoTurnsLooksLikeOneWhoDoesNot` runs a turning guard through the dialect: with nobody beating the cheat every story is an honest guard's, and a player who beats it is told which guard.
- One becomes three through the session: a guard's `rolled` is told to the guard alone and followed by `cupped` and `shown`.

## Found

- Before and after, normalised, the player-path test's output differs in one way: for each human's acts each guard `rolled` is gone and a `cupped` and a `shown` are added; moves' returns and table reads are identical. A player's own `rolled` still reaches her; the record holds a guard's `rolled` with the guard alone as its audience.
- Edited existing tests, each only for that: `TestTurnedReachesOnlyTheTurner` (it took the first `shown` a member holds, now a guard's), `TestARecordEventCarriesItsAudience` (the first `cupped`/`shown` of the record, now a guard's), and the player-paths golden, regenerated after the diff above.
- A sitting saved mid-hand holds no steps and never a guard's cup, so it loads and the guards play on in the new shape; the record already written keeps a guard's old single public `rolled` as history.

## Mistaken

- none observed
