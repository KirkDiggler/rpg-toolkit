# Run — 2026-12-10 — S20e (rules half) a status that is only a name and an end is held as a mark

Slice [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653). Base: `rpg-toolkit` `main` at `b6e96293`.

## Shipped

- `status.Compile`: a status with `name` and `maintenance` and no `changes`/`when_given` compiles to a library and `DefinitionID` with no benefits, `HoldsNothing` false, its end kept — [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653).
- `conditions.CompileDefinitions`: a definition may have no benefits; maintenance is still required — [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653).
- `status.Say` says a mark: "changes nothing while it is held".
- Production files changed: 3, `status/compile.go`, `status/say.go`, `conditions/definition_compile.go`.

## Decided

- A mark needs an end by the rule a status with changes follows: `maintenance` of at least one rule ("or the status would never end"); no end is refused at `maintenance` in the mark's own sentence — [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653).
- `again` is optional on a mark and is `ignored` when not written (a status with changes must write it); our reading, since a mark has nothing to start over.

## Found

- No change is needed in `resolution`: with a library whose definition has no benefits, `GiveStatus` held the mark on a character's sheet as two linked conditions (tried against a local go.work, not committed).
- Existing assertions changed, all pinning the retired rule: `status_test.go` ("nothing at all" now asks for an end; "no when_given beside" removed) and `conditions/definition_test.go` ("missing benefits" removed from the refusals).
- Pinned unchanged: a `when_given`-only status still `HoldsNothing`, no library, no again (`TestAWhenGivenOnlyStatusStillHoldsNothing`).
- The words table's `RequiredWith` for `maintenance` and `again` still says "with changes"; a mark is the one case where maintenance is written without changes.

## Mistaken

- none observed.
