# Run — 2026-12-10 — S20e the walk of a name-only status through the session

Slice [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653), rulings 34-36 on rpg-project#851. Base: `rpg-toolkit` `main` at `f1e33675`.

## Shipped

- The session's pins move to `rulebooks/dnd5e` v0.285.3 and `rulebooks/dnd5e/encounter` v0.332.3. No session code changed.
- Four walk tests through the Speak and Rest doors on `testdata/a-status-gives-disadvantage-walk.yaml`, with a status rewritten to a name and an end.

## Found

- A mark given by a line is held on the sheet, is in the member's statuses (what a guard and a row read), is removed by a short rest, and is held once when given twice (`again` unwritten is ignored).
- Who is told is the same as for a status with changes: the shape of the acts each member is told (family, verb, body type) matches the cursed status's giving for the speaker and the member beside her.
- A monster holds a mark too, once.
- `resolution` needed no pin change: `GiveStatus` held the mark on the sheet with the dnd5e v0.285.3 compiler.
- The guard and the row reading `status:<id>` are proved in the encounter module (`TestARoutineMovesWhileItsCreatureHoldsTheStatus`, `TestARowReadsAHeldRulebookCondition` family); the session proves the list they read. No session test runs a machine guard on a status.

## Mistaken

- none observed.
