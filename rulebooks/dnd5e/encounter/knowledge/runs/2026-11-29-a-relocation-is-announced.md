# Run — 2026-11-29 — a relocation is announced, one boundary per member moved

Slice [rpg-project#1336](https://github.com/KirkDiggler/rpg-project/issues/1336) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`363ef0b8`](https://github.com/KirkDiggler/rpg-toolkit/commit/363ef0b8).

## Shipped

- `MemberRelocated` (`"relocated"`) in `turndriver.go`, announced by `relocate` once per member moved, in the order asked, before rounds are paid — [rpg-project#1336](https://github.com/KirkDiggler/rpg-project/issues/1336).
- Production files changed: 2, `turndriver.go` and `relocate.go` — [rpg-project#1336](https://github.com/KirkDiggler/rpg-project/issues/1336).

## Decided

- The block comment above `BoundaryKind` now says FIVE KINDS and that `StatusLapsed` and `MemberRelocated` are not clock boundaries — [issue Design 1](https://github.com/KirkDiggler/rpg-project/issues/1336).
- The announcement stands between `sweepHolds` and `payRounds`; its error returns as `relocate: announce: %w` — [issue Design 2](https://github.com/KirkDiggler/rpg-project/issues/1336).
- Tests 4 and 5 were both written; Test 4 rebuilds `secretpassage_test.go`'s hall in the new file with the recorder, Test 5 calls `applyJail` on `heldIn`'s world in an internal twin — [issue Tests](https://github.com/KirkDiggler/rpg-project/issues/1336).

## Found

- F1 to F4 and F6 hold; the suite passed before any change (encounter package 58s) — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1336#issuecomment-7252674327).
- F5: more ignoring announcers than the lead listed (castletest, replaytest, dungeonspec, freeroam-workbench), and `RefusingAnnouncer` is exported; no test here relocates under it — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1336#issuecomment-7252674327).
- The module has `AGENTS.md`, not `CLAUDE.md`; no doc file lists the boundary kinds — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1336#issuecomment-7252674327).
- Proof (a), announcement removed: Tests 1, 3, 4, 5 failed; (b), `order` instead of `Moves`: Test 1 failed; (c), error swallowed: Test 3 failed — [rpg-project#1336](https://github.com/KirkDiggler/rpg-project/issues/1336).

## Mistaken

- none observed — [rpg-project#1336](https://github.com/KirkDiggler/rpg-project/issues/1336).
