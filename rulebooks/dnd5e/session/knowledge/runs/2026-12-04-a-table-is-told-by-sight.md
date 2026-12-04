# Run — 2026-12-04 — a table is told to its seats and to those who can see it

Slice [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the session PR.

## Shipped

- `tableStepUnits` passes the table's seats (every seat in the step's view, guards and players) on a public step; a step told to named seats, or to the record only, passes none (`seatsOf`), so the encounter keeps that audience.
- `Manager.Tables` lists a member only the tables they sit at or can see a seat of (`seesTable`, by `Encounter.Witnesses`); any other table is not in the list.
- The encounter pin moves from v0.309.0 to v0.310.0; nothing else in `go.mod` moves.

## Found

- Reach is not sight: Sit asks the session's reach rule (within `InteractionReach`), which does not look at walls, so a member can sit at a table through a wall that they cannot see. It is left as it was.
- A placed member always witnesses their own cell, so a seated member is listed by the sight rule alone; the explicit seated check is a guard for an unplaced seat.
