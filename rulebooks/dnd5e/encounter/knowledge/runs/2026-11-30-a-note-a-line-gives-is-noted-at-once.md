# Run — 2026-11-30 — a note a line gives is noted at once

Slice [rpg-project#1345](https://github.com/KirkDiggler/rpg-project/issues/1345) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`054629e8`](https://github.com/KirkDiggler/rpg-toolkit/commit/054629e8).

## Shipped

- `recognitionLine.atOnce`, set by `Speak` for the row grants only; `holdTopic` steps the holder's machine through `react` instead of landing a `topic` beat when it is set — [rpg-project#1345](https://github.com/KirkDiggler/rpg-project/issues/1345).
- Production files changed: 2, `recognition.go` and `option.go` (the doc of `Speak` tells the order) — [rpg-project#1345](https://github.com/KirkDiggler/rpg-project/issues/1345).
- Tests: `note_at_once_internal_test.go`, Tests 1 to 6 written, Test 7 left out (no cheap fixture ties a line to an interaction with carriers) — [rpg-project#1345](https://github.com/KirkDiggler/rpg-project/issues/1345).

## Decided

- The same `applyGrants` call at `interact_prop.go` (an interaction with a prop, not `Speak`) is left landing, as the issue sets the flag in `Speak` only — [issue Design 2](https://github.com/KirkDiggler/rpg-project/issues/1345).
- Test 6 puts a transition given besides first in each state, so the beat a state's note lands is read before the line's own `warned` step — [issue Tests](https://github.com/KirkDiggler/rpg-project/issues/1345).

## Found

- F1 to F7 hold; the suite passed before any change (1m20s) — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1345#issuecomment-7260044528).
- F3: `applyGrants` has a second caller, `interact_prop.go:157`, a prop's interaction, not in the files listed — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1345#issuecomment-7260044528).
- No existing test needed an edit — [rpg-project#1345](https://github.com/KirkDiggler/rpg-project/issues/1345).
- Proof (a), `atOnce` never set: Tests 1, 2, 4, 5, 6 failed; (b), step and land: Tests 1, 3, 5, 6 failed; (c), `atOnce` on a state's outcome: Test 6 failed — [rpg-project#1345](https://github.com/KirkDiggler/rpg-project/issues/1345).

## Mistaken

- A proof's backup file went to a shared directory and was restored from a stale copy, breaking `recognition.go` for one run; restored from git and the change reapplied — [rpg-project#1345](https://github.com/KirkDiggler/rpg-project/issues/1345).
