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

## Part A — ruling 37 at runtime (rpg-project#1654)

- The sheet seam fills `encounter.SheetFacts.HeldConditions` (encounter v0.332.4) from the held conditions the rulebook names readable, once each, sorted; READ, NEVER TOLD, so `SheetFacts.Statuses` and its seven told-list tests are untouched. `session.ConditionNames()` is the names a host passes to the loader and read-back (a plain map).
- A site status may not take a condition's id, refused in `CheckContent`, which every launch and studio save asks, whether or not the loader was handed the names: one place, so a load given no names cannot let `status:blessed` read true for either. Tested: `TestASiteStatusWithAConditionsIdIsRefusedAtTheSessionsContentCheck`.
- `StatusNames` is on the no-check allow-list in its own commit: a name list read off the registry, holding and deciding nothing.
- A blessing ending through the Rest door is not walked (the cleric must be in the run); the test ends it by storing the unblessed sheet.
