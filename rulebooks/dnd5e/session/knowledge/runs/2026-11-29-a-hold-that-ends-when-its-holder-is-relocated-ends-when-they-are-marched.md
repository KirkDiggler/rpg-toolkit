# Run — 2026-11-29 — the front gate in the new pieces S7d held then marched

Slice [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`f181515b`](https://github.com/KirkDiggler/rpg-toolkit/commit/f181515b).

## Shipped

- The three pins moved together: rules v0.256.0 to v0.257.0, encounter v0.270.0 to v0.271.0, resolution v0.89.0 to v0.90.0; tidy moved only those three go.mod lines and their go.sum lines — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).
- `testdata/held-then-marched-walk.yaml` and `hold_ends_on_relocation_test.go` (five tests: held, marched, free; across a reload; a hold not written to end on it stays; only the one set down; both set down) — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).
- No production file changed; `export_test.go` gained `OpenWorldAsAVerbForTest` and `castle_relocate_test.go` takes its world from it — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).

## Decided

- The two castle relocation tests take their world from `OpenWorldAsAVerbForTest` (`Manager.openForWrite`), not `LoadWorldForTest`: a relocation announces and a read world refuses every announcement; the assertions are unchanged — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1338#issuecomment-7252885700).
- `openForWrite` holds no lock or release (the verbs take theirs with `acquireSession`), so the export takes none; the test is the only thing on its stores — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).
- The new suite carries twins of the helpers it needs, since every one is a method of another suite; `told` reuses `StatusPiecesSuite.told` on a bare suite value carrying this test's `T` — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).

## Found

- With the pins alone two tests fail, both from `alicesRelocation` relocating on a read world: `relocate: announce: encounter: RefusingAnnouncer: a clock advanced on a construction-only world` — [gap](https://github.com/KirkDiggler/rpg-project/issues/1338#issuecomment-7252875151).
- Before the pins the new tests fail at launch: `status: not a status this engine can run: maintenance[0].ends_on: "relocated" is not one of: "run", "rest", "fight starts", "fight ends", "next turn", "dropped to zero"` — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).
- Proof: with resolution back at v0.89.0 (rules and encounter new) the march is not refused; Held stays on her saved sheet (`Should be zero, but was 1`) and her step is refused with `You are Held; you cannot move.` — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).
- A hold not written to end on a relocation refuses the step in the cells with `You are Held fast; you cannot move.` — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).

## Mistaken

- The pins were moved once before the new tests were written, while checking the amendment's export; they were put back and the tests were seen to fail on the old pins before they moved again — [rpg-project#1338](https://github.com/KirkDiggler/rpg-project/issues/1338).
