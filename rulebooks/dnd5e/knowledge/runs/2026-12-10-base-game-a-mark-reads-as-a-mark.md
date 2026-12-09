# Run — 2026-12-10 — a mark's status row says what it is

Follow-up to [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653). Module `rulebooks/dnd5e`.

## Shipped

- A status that is only a name and an end (a mark) reads in the sheet's status view as `conditions.MarkDetail`, "A mark: it changes nothing, and stays until it ends." — OUR wording, not the operator's — instead of "Contributes its configured effects under one linked application." A status with changes reads exactly as before.
- `conditions.(*LinkedCondition).CarriesParts` and the character's `markApplications`. Production files changed: 2 (`conditions/linked_info.go`, `character/status_view.go`).

## Found

- The coordinator knows nothing of its recipients' parts, so a mark is told by the recipients on the same sheet: an application whose recipients carry no part and none carries one.
- The linked-effects display is per ref (static), so the fix is in the status view's projection, not in the descriptor.

## Mistaken

- none observed.
