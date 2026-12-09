# Run — 2026-12-10 — DescribeCondition says a mark changes nothing

Follow-up to [rpg-project#1653](https://github.com/KirkDiggler/rpg-project/issues/1653), from the review of rpg-toolkit#2911. Module `rulebooks/dnd5e`.

## Shipped

- `conditions.DescribeCondition` (read by a host's active-conditions view) gives a recipient that carries no part `conditions.MarkDetail` (our wording); a status with changes reads exactly as before (asserted first). Production files changed: 1 (`conditions/linked_info.go`).
- The review's surviving mutant, the `carrying` guard in the character's `markApplications`, is pinned by an application with one recipient that carries a part and one that carries none, both held on a sheet; the mutant was run and fails it.

## Found

- A coordinator cannot be described as a mark: it holds only maintenance parts, the same for a mark and a status with changes, and knows nothing of its recipients' parts. Only the recipient's row changes here; the character's status view tells a coordinator's row from the recipients on the same sheet.

## Mistaken

- none observed.
