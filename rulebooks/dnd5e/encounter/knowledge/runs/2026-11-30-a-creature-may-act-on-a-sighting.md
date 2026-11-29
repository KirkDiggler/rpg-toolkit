# Run — 2026-11-30 — a creature may act on a sighting

Slice [rpg-project#1357](https://github.com/KirkDiggler/rpg-project/issues/1357) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`124d5468`](https://github.com/KirkDiggler/rpg-toolkit/commit/124d5468).

## Shipped

- `seen` joins `time`, `turn`, `barred` and `approached` as a beat a step may `pick` on (one flag in the words table), and `react` runs a `seen` step that asks for a pick as an opportunity, after `Observe` has refused it — [rpg-project#1357](https://github.com/KirkDiggler/rpg-project/issues/1357).
- `Step` reports a fight the pass formed, the pass's intel deltas, and the new `StepOutput.Answered` — [rpg-project#1357](https://github.com/KirkDiggler/rpg-project/issues/1357).
- Production files: `machinewords.go`, `wakebeats.go`, `worldtime.go`, `step.go`, and `field.go` for `StepOutput.Answered` and its doc only (amendment 1) — [amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1357).

## Decided

- A `seen` beat is observed first, exactly as before; only an `ErrSelectionRequired` from `Observe` (nothing committed, `mind/behavior/composer.go` `preview` on a clone) makes it an opportunity, under the bump-and-hail guards — [amendment 2](https://github.com/KirkDiggler/rpg-project/issues/1357).
- `wakePass` keeps its signature and wraps `wakePassReport`; the pass resets and reads `stanceFormed`, since a fight a stance turn formed is the pass's and not the refresh's — [amendment 2](https://github.com/KirkDiggler/rpg-project/issues/1357).
- A fight's reported shape follows a hail's: the refresh's fight replaces a stance turn's when both formed one — [rpg-project#1357](https://github.com/KirkDiggler/rpg-project/issues/1357).

## Found

- Design 2 as first written sent every `seen` beat down the opportunity branch, so a creature put in a fight by the same refresh stopped stepping on a pick-less `seen`; three existing tests caught it — [gap](https://github.com/KirkDiggler/rpg-project/issues/1357#issuecomment-7261948924).
- `StepOutput` is declared in `field.go`, not `step.go` — [gap](https://github.com/KirkDiggler/rpg-project/issues/1357#issuecomment-7261844682).
- Two files pin the beats a step may pick on beyond F5's grep: `behavior_test.go` and `dungeonspec/behaviors_test.go` — [edits comment](https://github.com/KirkDiggler/rpg-project/issues/1357#issuecomment-7261974791).
- The read-back needed no change: a `seen` step that picks already reads "when someone comes into Guard (g)'s sight, Guard (g) acts from its own `post` rows" — [rpg-project#1357](https://github.com/KirkDiggler/rpg-project/issues/1357).
- Benchmarks `KeepStepLearns` and `RefreshSightWarm`, three runs of 3x: before 41.2/40.6/41.8 ms, 6.13/6.36/6.24 ms and 6.91/7.12/6.96 ms; after 40.8/41.0/41.1 ms, 6.26/6.26/6.24 ms and 7.18/7.30/7.05 ms — [rpg-project#1357](https://github.com/KirkDiggler/rpg-project/issues/1357).

## Mistaken

- The first cut of Design 2 broke a pick-less `seen` step in a fight; the three red tests found it and I stopped instead of editing them — [gap](https://github.com/KirkDiggler/rpg-project/issues/1357#issuecomment-7261948924).
