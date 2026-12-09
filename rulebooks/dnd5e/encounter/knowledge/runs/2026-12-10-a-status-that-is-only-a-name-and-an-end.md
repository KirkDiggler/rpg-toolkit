# Run — 2026-12-10 — S20e a status that is only a name and an end (dungeonspec half)

Slice [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at `b6e96293`.

## Shipped

- The shape judge in `dungeonspec/statuses.go` accepts a status written with a name and an `maintenance` and nothing else: it is a mark, carried in the author's words — [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653).
- Production files changed: 1, `rulebooks/dnd5e/encounter/dungeonspec/statuses.go`.

## Decided

- Neither `changes` nor `when_given` with no `maintenance` is refused at `maintenance`: "a status that changes nothing needs an end: write maintenance, what ends it"; an empty or non-list end gets the existing non-empty-list sentence.
- `again` on a mark is allowed and carried (the rules half makes it optional, `ignored` when unwritten). A `when_given` status with `maintenance` stays refused as before. The same rule of needing an end as a status with changes: a non-empty `maintenance`.

## Found

- The rules' own compiler (`rulebooks/dnd5e/status/compile.go`, a different module) still compiles a status with no changes to no library (`HoldsNothing`), refuses its `maintenance`, and so nothing lands on a sheet. This slice does not change it; see rpg-toolkit#2902.
- Tests that pinned the retired sentence ("a status needs changes, when_given, or both") are in this module only: `dungeonspec/status_test.go` (the "a status with no changes" case and two cases of `TestDungeonspec_AStatusWithNoChangesIsRefusedWhereItIsWrong`). No other module in rpg-toolkit and nothing in rpg-api (`origin/dev`) pins it or any such sentence; every status in rpg-api's shipped sites has `changes` or `when_given`, so no site or content hash moves (castle hash pin and the reference `*.compiled.json` goldens pass unchanged).
- Mutant: the `!maintenanceWritten` branch removed leaves a name-only status with no end accepted; `TestANameOnlyStatusWithNoEndIsRefused/no_end` fails.

## Mistaken

- none observed.
