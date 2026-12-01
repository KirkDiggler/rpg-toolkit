# Run — 2026-12-01 — the gate of three S8s the session takes the castle whose gate is in the new pieces

Slice [rpg-project#1385](https://github.com/KirkDiggler/rpg-project/issues/1385) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`f278f69f`](https://github.com/KirkDiggler/rpg-toolkit/commit/f278f69f).

## Shipped

- The session pins encounter `v0.280.0`; tidy moved only its two go.sum lines — [rpg-project#1385](https://github.com/KirkDiggler/rpg-project/issues/1385).
- 68 tests that play the castle's gate or assert the old conversation on it are deleted from 18 test files, 6 of which are now empty and removed, with the scene builders and helpers nothing else used — [rpg-project#1385](https://github.com/KirkDiggler/rpg-project/issues/1385).

## Decided

- The tests are deleted, not rewritten: no new test of behaviour, because the new way's focused tests are the front gate's walk site and the gate of three — [operator ruling 2026-12-01](https://github.com/KirkDiggler/rpg-project/issues/989#issuecomment-7296419320).
- `TestCheckContentRefusesNothingForAGoodUntil` is kept and its precondition regenerated from one Held line to two, because it pins the castle as content and the castle now has two — [rpg-project#1385](https://github.com/KirkDiggler/rpg-project/issues/1385).
- The castle's click-to-attack approach tests and `Example_theTroupeActs` are deleted as playing the castle's gate: the captain's own hail stops the walk after one step, and the transcript is the captain's admission — [failing-test list](https://github.com/KirkDiggler/rpg-project/issues/1385#issuecomment-7297473269).

## Found

- At the pin the whole package failed before any test ran: `TestMain` built the admitted gate and indexed `Interactions[0]` of a castle with none — [failing-test list](https://github.com/KirkDiggler/rpg-project/issues/1385#issuecomment-7297473269).
- No test host in this module copies `Outcomes` by hand, so no `RoleOutcomes` field was carried — [failing-test list](https://github.com/KirkDiggler/rpg-project/issues/1385#issuecomment-7297473269).

## Mistaken

- The first deletion pass also took `TestCheckContentRefusesNothingForAGoodUntil` and ran goimports over every test file, which touched two unrelated files; both were restored before the commit — [rpg-project#1385](https://github.com/KirkDiggler/rpg-project/issues/1385).
