# Run — 2026-11-29 — status words S6a2 a status may be only what it does when given

Slice [rpg-project#1310](https://github.com/KirkDiggler/rpg-project/issues/1310) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`a6239e22`](https://github.com/KirkDiggler/rpg-toolkit/commit/a6239e22).

## Shipped

- A status with no `changes` compiles to its `when_given` and no library, with `CompileOutput.HoldsNothing` true — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- The table says what is required truthfully: only `name` is `Required`; `maintenance` and `again` carry `RequiredWith: "changes"`, and the compiler's required loop reads the same table — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- `Say` reads a status that holds nothing as its `when_given` rows and "It holds nothing, so this happens every time it is given." — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- Production files changed: 4, `status/words.go`, `status/compile.go`, `status/say.go`, `status/doc.go` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).

## Decided

- The four refusals of a status with no changes, their sentences, paths and order are the issue's Design 2, taken as written; the until refusal uses path "" like the existing until.rounds refusal — [Design 2](https://github.com/KirkDiggler/rpg-project/issues/1310).
- Invalid `until.rounds` is refused before the holds-nothing until, so a bad number is told first — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- Amendment 1: a status with no changes and an empty `when_given` is refused at path `when_given` with "when_given: a status with no changes does something when given: write at least one act"; a status WITH changes and an empty `when_given` stays accepted with no acts, pinned by `behaviour_test.go` (case "empty") — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1310#issuecomment-7246855684).

## Found

- F1 holds: four `required: true` lines at `words.go:214-218` — [comment](https://github.com/KirkDiggler/rpg-project/issues/1310#issuecomment-7246819395).
- F2 holds: `compile.go:84`, `:204`, `:481`, `:484` — [comment](https://github.com/KirkDiggler/rpg-project/issues/1310#issuecomment-7246819395).
- F3 holds: `lapse_test.go:71`, `status_test.go:355`, `status_test.go:433` pin what is required — [comment](https://github.com/KirkDiggler/rpg-project/issues/1310#issuecomment-7246819395).
- F4: `resolution/give_status.go:216` and `session/statuses.go:158-159` are handed a status's library; an empty one makes `conditions.CompileDefinitions` return "JSON value is required", so both refuse with `ErrBadStatusLibrary` today — [comment](https://github.com/KirkDiggler/rpg-project/issues/1310#issuecomment-7246819395).
- F5: no existing test removes `changes`; `status_test.go:433` (no name) and `lapse_test.go:71` (no maintenance, with changes) are unchanged — [comment](https://github.com/KirkDiggler/rpg-project/issues/1310#issuecomment-7246819395).
- F6: build, vet and `go test ./... -count=1` pass in `rulebooks/dnd5e` before and at the final head — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- Proof (a) (a status with no changes may write maintenance) failed `TestAStatusWithNoChangesIsRefusedWhereItWritesWhatItCannotHold` (maintenance_written, both_written) and `TestTheTableSaysWhichWordsGoWithChanges` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- Proof (b) (HoldsNothing always false) failed `TestAStatusWithNoChangesHoldsNothing` and `TestSayAStatusThatHoldsNothing` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- Proof (c) (changes required again) failed `TestAStatusWithNoChangesHoldsNothing`, the refusal table, `TestTheTableSaysWhichWordsGoWithChanges`, `TestWordsTellAFormWhatEachTakes` and the say test — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- The castle's Feasted library kind for max_hit_points is `hit_point_maximum`; the byte pin in the test holds it — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
- Amendment 1 proof: with the new check removed, case `when_given_empty` failed with "Expected error with ErrBadStatus in chain but got nil" — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1310#issuecomment-7246855684).

## Mistaken

- The first draft of the Feasted library pin wrote `max_hit_points` as the part kind; the first run of the test showed the real byte string, which is what origin/main compiles — [slice](https://github.com/KirkDiggler/rpg-project/issues/1310).
