# Run — 2026-12-04 — an unseen table does not answer

Follow-up to [rpg-project#1544](https://github.com/KirkDiggler/rpg-project/issues/1544) (story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458)), from the review of rpg-toolkit#2775. The lead's calls under ruling 16; Kirk can overturn them.

## Shipped

- `TableMove` on a table the member neither sits at nor can see a seat of answers as an id that names no table does (`ErrNoTable`, the same words), for every move, before anything else is read or rolled (`noSuchTable`).
- Sit needs sight of a seat as well as reach: out of sight is "no such table"; in sight and out of reach is "too far".
- A leaver is told her own `left` step: the step names her as a seat (`seatsOf`), since the view after it no longer lists her. No encounter change.

## Found

- A table with no seat at all makes the encounter tell the whole run (an empty seat list falls back to the default). It is reachable only through an Unseat of every seat, which nothing calls; `TestAnEmptyTableTellsTheWholeRun` pins what happens today as a known gap. The fix (pass no step, or tell no one) is the lead's to choose.
- `TestSitNeedsAGuardInReach` moved: the far table's guard is out of alice's sight, so she is told there is no such table, not that she is too far.
