# Run — 2026-12-05 — items, coins and keys: a strike's frame says what its target holds

Slice [rpg-project#1554](https://github.com/KirkDiggler/rpg-project/issues/1554) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`3e5ffaa0`](https://github.com/KirkDiggler/rpg-toolkit/commit/3e5ffaa0).

## Shipped

- The strike's attack-roll frame fills `Frame.HeldEffects` for its target from `conditions.ProjectHeldEffects`, so a strike at a holder of `advantage` or `disadvantage: attacks against you` is rolled at that advantage instead of failing — [rpg-project#1554](https://github.com/KirkDiggler/rpg-project/issues/1554).
- `strike_target_holds_test.go`, eight tests through `GiveStatus` and `Resolve` — [rpg-project#1554](https://github.com/KirkDiggler/rpg-project/issues/1554).
- The dnd5e pin moves from v0.271.0 to v0.273.0 — [rpg-project#1554](https://github.com/KirkDiggler/rpg-project/issues/1554).

## Decided

- The frame is filled in `frame.go` (`attackRollFrame`), not `strike.go`: both strike frames are built there and `executionFrame` copies the first — [the rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1554#issuecomment-7421738668).
- A target with a sheet gets a known list, empty when nothing configured is held; a target with no sheet in the cast stays unknown, as `castHeld` leaves it — [the rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1554#issuecomment-7421738668).
- A stored condition that does not load or that the rules' reader refuses fails the frame with `ErrBadWorld`, never framing the target as holding less — [the rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1554#issuecomment-7421738668).
- Test 6 puts the checks-only status on a second member, because a holder of an against-you status is rolled at two dice by design — [rpg-project#1554](https://github.com/KirkDiggler/rpg-project/issues/1554).

## Found

- Before this change no strike at a holder of an `attacks against you` status could succeed: it failed with "authoritative frame lacks configured holding detail" — [rpg-project#1554](https://github.com/KirkDiggler/rpg-project/issues/1554).
- The issue names `strike.go` for the frames; they are in `frame.go` — [the rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1554#issuecomment-7421738668).
- `origin/main` pinned dnd5e v0.271.0 although the issue says v0.273.0; `go get` and `go mod tidy` moved only that line and two go.sum lines — [the rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1554#issuecomment-7421738668).

## Mistaken

- none observed — [rpg-project#1554](https://github.com/KirkDiggler/rpg-project/issues/1554).
