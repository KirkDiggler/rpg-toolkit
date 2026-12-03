# Run — 2026-12-03 — a table step can name who it is told to

Slice [rpg-project#1510](https://github.com/KirkDiggler/rpg-project/issues/1510) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), PR 1 of 2 (encounter). Beside [rpg-toolkit#940](https://github.com/KirkDiggler/rpg-toolkit/issues/940), not part of it.

## Shipped

- `TableStepDetail` gains `Told []MemberID` and `RecordOnly bool`, neither in the payload; the record door keeps them as the step's whole audience, and a step naming neither goes through `audienceFor` as before (`outcome.go`, `activation.go`).
- Refusals by name: both set, an empty id (`ErrNoMember`), a non-member (`ErrNotMember`), a seat named twice; nothing is appended.
- The field pin in `outcome_test.go` moved to `Table, Step, Data, Told, RecordOnly`.

## Decided

- The actor is not added to a stated audience — [rpg-project#1510](https://github.com/KirkDiggler/rpg-project/issues/1510), call C-a.
