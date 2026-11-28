# Run — 2026-11-29 — one way to pay for an ability S9a a named ability can say it needs a turn

Slice [rpg-project#1299](https://github.com/KirkDiggler/rpg-project/issues/1299) of story [rpg-project#1131](https://github.com/KirkDiggler/rpg-project/issues/1131). Base: `rpg-toolkit` `main` at [`a51fed82`](https://github.com/KirkDiggler/rpg-toolkit/commit/a51fed82).

## Shipped

- `NeedsATurn(ref)` and `RefuseOffATurn(ref)`, and the `needsTurn` line on Rage's and Action Surge's entries; Second Wind does not say it — [rpg-project#1299](https://github.com/KirkDiggler/rpg-project/issues/1299).

## Decided

- The refusal lives in a new `features/refuse_off_a_turn.go` beside the other `Refuse*` words, as the issue allowed — [Design 3](https://github.com/KirkDiggler/rpg-project/issues/1299).
- The words are one constant, `offATurnReason` = "only in a fight", written once like `heldStatusReason` — [Design 3](https://github.com/KirkDiggler/rpg-project/issues/1299).
- Neither `TestASecondEntryIsFoundByAllFive` nor `TestTheTableIsWellFormed` learns the field: the latter checks only shape and a boolean has none — [F5 comment](https://github.com/KirkDiggler/rpg-project/issues/1299#issuecomment-7244916842).

## Found

- F1 to F4 held at `a51fed82`: three lines, five `namedAbility{` lines, no existing name, one `CodeTimingRestriction` — [F comment](https://github.com/KirkDiggler/rpg-project/issues/1299#issuecomment-7244916842).
- `err.Error()` of an `rpgerr.New(CodeTimingRestriction, "only in a fight")` reads exactly `only in a fight`; rpgerr adds nothing — [TestOffATurnIsRefusedInThePlayersWords](https://github.com/KirkDiggler/rpg-project/issues/1299).
- The suite passes before the change and at the final head, `golangci-lint` prints 0 issues — [https://github.com/KirkDiggler/rpg-project/issues/1299](https://github.com/KirkDiggler/rpg-project/issues/1299).
- Production files changed, 4: `features/named_abilities.go`, `features/rage_named_ability.go`, `features/action_surge_named_ability.go`, `features/refuse_off_a_turn.go` (new) — [https://github.com/KirkDiggler/rpg-project/issues/1299](https://github.com/KirkDiggler/rpg-project/issues/1299).
- Proof (a), line out of Rage: TestWhoNeedsATurn "Should be true", TestOffATurnIsRefusedInThePlayersWords "An error is expected but got nil" — [https://github.com/KirkDiggler/rpg-project/issues/1299](https://github.com/KirkDiggler/rpg-project/issues/1299).
- Proof (b), RefuseOffATurn always nil: TestALaterAbilityNeedsATurnWithOneLine and TestOffATurnIsRefusedInThePlayersWords "An error is expected but got nil" — [https://github.com/KirkDiggler/rpg-project/issues/1299](https://github.com/KirkDiggler/rpg-project/issues/1299).
- Proof (c), line on Second Wind: TestWhoNeedsATurn "Should be false", TestOffATurnIsRefusedInThePlayersWords "Received unexpected error" — [https://github.com/KirkDiggler/rpg-project/issues/1299](https://github.com/KirkDiggler/rpg-project/issues/1299).

## Mistaken

- none observed — [https://github.com/KirkDiggler/rpg-project/issues/1299](https://github.com/KirkDiggler/rpg-project/issues/1299).
