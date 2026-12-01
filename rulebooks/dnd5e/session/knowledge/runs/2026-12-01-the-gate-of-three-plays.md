# Run — 2026-12-01 — the gate of three: each speaker's own routine, and notes that are told

Slice [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`751efc8a`](https://github.com/KirkDiggler/rpg-toolkit/commit/751efc8a).

## Shipped

- The session pins encounter `v0.279.0`; tidy moved only its two go.sum lines — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).
- `launch.go` copies a compiled creature's `RoleOutcomes` beside its `Outcomes` — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).
- The site `testdata/the-gate-of-three-walk.yaml` and four top-level tests in `gate_of_three_test.go` — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).

## Decided

- The captain's `toward` is written `{ at: { q: -3, r: 3 } }`, the only form the compiler reads; the cell was first (-3,3), then (2,3) by amendment 1 — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).
- Test 2 asserts the entries into `alert` and `warning` from the record, not the current state, which has already settled — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).
- The captain's target is `(2,3)`; alice speaks to him from `(1,3)` and bob from `(2,4)`, in a fifth top-level test, `TestGateOfThreeTheCaptainNeverHeard` — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).

## Found

- Without the launch line every launch is refused with `launch: invalid encounter data`, so proof (a) fails at launch, not in the play — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).
- The captain at `(-3,3)` caught words said in the yard (a `recognized` beat held by him): speech carries 30 feet through the open door; at `(2,3)` he holds none — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).
- A say advances the world one round before it returns, so a failed claim's `alert` and `warning` settle inside the same verb — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).
- Removing `noted.anyone:admitted` from the failed-claim rows is caught only by asserting the guards never enter `warning` or `seizing` — [rpg-project#1383](https://github.com/KirkDiggler/rpg-project/issues/1383).

## Mistaken

none observed
