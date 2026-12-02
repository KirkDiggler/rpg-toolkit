# Run — 2026-12-02 — the front gate in the new pieces a check asks about each offered die in turn

Slice [rpg-project#1406](https://github.com/KirkDiggler/rpg-project/issues/1406) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`124cd075`](https://github.com/KirkDiggler/rpg-toolkit/commit/124cd075).

## Shipped

- `poseCheck` asks about the first gathered offer and freezes the rest in `frozenCheck.Remaining`; `ResumeCheck` asks the next one while the check misses and lands the verdict when it passes or none is left — [rpg-project#1406](https://github.com/KirkDiggler/rpg-project/issues/1406).

## Decided

- The order is the order the offers were gathered, because that order is the checker's condition order and does not change between runs, and the frozen list fixes it across a reload — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1406#issuecomment-7330177430).
- The `Remaining` field is omitted when empty so one offer freezes to the bytes it always did — [rpg-project#1406](https://github.com/KirkDiggler/rpg-project/issues/1406).
- A check that passes leaves the remaining offers unasked and unspent — [rpg-project#1406](https://github.com/KirkDiggler/rpg-project/issues/1406).

## Found

- Two Guided conditions on one member cannot coexist: both add the chain id `guided_offer` and `StagedChain.Add` returns `ErrDuplicateID`; the tests use two test-only doubles — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1406#issuecomment-7330177430).
- The suite, build, vet and lint pass before and after; no existing test pinned the check's one-offer refusal — [failing-test comment](https://github.com/KirkDiggler/rpg-project/issues/1406#issuecomment-7330212956).
- The attack (`strike_pose.go:172`) and the save (`save_pose.go:105`) still pose one question and are the next pieces — [rpg-project#1406](https://github.com/KirkDiggler/rpg-project/issues/1406).

## Mistaken

- none observed — [rpg-project#1406](https://github.com/KirkDiggler/rpg-project/issues/1406).
