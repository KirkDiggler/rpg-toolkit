# Run — 2026-12-10 — S21a reading is not telling (the held-conditions seam)

Slice [rpg-project#1654](https://github.com/KirkDiggler/rpg-project/issues/1654), ruling 37 on rpg-project#851. Base: `rpg-toolkit` `main` after rpg-toolkit#2905.

## Shipped

- `SheetFacts.HeldConditions`: the rulebook conditions a member holds, read by a guard's `status:<id>` and a table's `status` condition beside `SheetFacts.Statuses`, which is the told list and is unchanged — [rpg-project#1654](https://github.com/KirkDiggler/rpg-project/issues/1654).
- `SheetFacts.readStatuses()` merges the two for the two places a view's `Statuses` is built (`facts.go`, `clocks.go`). A blank id in the new field is refused (ErrInvalidData), as in `Statuses`.
- Production files changed: 4 (`sheets.go`, `facts.go`, `clocks.go`, `turndriver.go` comment).

## Decided

- The read list merges at the view, not in the machine: `MonsterView.Statuses` and `Facts.Statuses` are the READ list; `SheetFacts.Statuses` is the told list. A driver reading `MonsterView.Statuses` therefore sees held conditions too.

## Found

- The reach is unchanged: a creature reads only its own list (`TestAGuardReadsItsOwnConditionAndNotAnotherMembers`).
- The told list holds no condition (`TestHeldConditionsAreNotInTheToldStatuses`).

## Mistaken

- none observed.
