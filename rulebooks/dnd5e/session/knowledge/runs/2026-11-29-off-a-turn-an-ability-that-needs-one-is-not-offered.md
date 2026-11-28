# Run — 2026-11-29 — one way to pay S9b off a turn an ability that needs one is not offered

Slice [rpg-project#1301](https://github.com/KirkDiggler/rpg-project/issues/1301) of story [rpg-project#1131](https://github.com/KirkDiggler/rpg-project/issues/1131). Base: `rpg-toolkit` `main` at [`159f1fd6`](https://github.com/KirkDiggler/rpg-toolkit/commit/159f1fd6).

## Shipped

- The pin `rulebooks/dnd5e` v0.254.0; `go mod tidy` moved nothing else; `encounter` and `resolution` pins stay — [Design 1](https://github.com/KirkDiggler/rpg-project/issues/1301).
- `buildActivationOffers` takes `onATurn bool` (`ClockKind(clock.Kind) == ClockTurn`, passed by `compileOffersFor`); off a turn each row asks `features.RefuseOffATurn` and an error makes it unavailable with `ShortfallUnavailable` and the error's text — [Design 2 and 3](https://github.com/KirkDiggler/rpg-project/issues/1301).
- `off_a_turn_test.go`: Tests 1 to 5 and Test 8 — [Tests](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Production files changed: `activations.go`, `offers.go`, `go.mod`, `go.sum` (four) — [slice](https://github.com/KirkDiggler/rpg-project/issues/1301).

## Decided

- The bool passed is `onATurn`, true on the turn clock, because the issue said a bool is enough and the package reads the world clock as `!= ClockTurn` — [Design 2](https://github.com/KirkDiggler/rpg-project/issues/1301).
- The off-a-turn reason replaces the ability's own `Why` even when `CanUse` is false, because off a turn needing a turn is the first thing true of the row — [Design 3](https://github.com/KirkDiggler/rpg-project/issues/1301).
- The new tests live in `off_a_turn_test.go`, built on `newSurgeScene(t, alice, false)` and the existing rage cloak helpers, not in `world_clock_doors_test.go` — [Tests](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Test 8 ends the fight with `Manager.Dissolve` (`ByDecision`), the verb the package already has, over the second-wind walk site's rage fight; no new way to end a fight — [Test 8](https://github.com/KirkDiggler/rpg-project/issues/1301).
- `activate.go` is untouched: Design 4 holds, the unavailable row is refused as `ErrStaleDeclaration` before anything is charged — [Design 4](https://github.com/KirkDiggler/rpg-project/issues/1301).

## Found

- F6: no existing test used Rage or Action Surge off a turn as a usable example; the suite passes with no test edited — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Design 5: the only hits outside tests are `activations.go:49`, `activations.go:59` (inside the same function) and the one call at `offers.go:282` — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Test 3 before the change: the fighter's Action Surge row was `Available` true off a turn; `Activate` returned no error with `GrantedCapacity` `1 action`, her pool went 1 to 0 and no economy was kept, so the use was spent for nothing (rpg-toolkit#2626) — [Test 3](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Before the change tests 1 to 4 failed on `off a turn the row is not offered` (`Should be false`) and test 5 on reason `no_budget`, expected `unavailable` — [Tests](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Proof (a), the row builder ignoring the clock: Tests 1 to 5 and Test 8 fail — [Proof](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Proof (b), asking on the turn clock too: at least 30 fight tests fail (the listing was cut at 30), the first listed `TestTheWearersActionSurgeIsOfferedAsAFreeActionInAFight`, plus the rage and surge door tests and `TestARingsRageFollowsTheClockWhenTheFightEnds` — [Proof](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Proof (c), asking only when `ability.CanUse`: `TestASpentRingsRageOffATurnStillSaysOnlyInAFight` alone fails — [Proof](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Suite before the change: `go build`, `go vet` and `go test ./... -count=1 -timeout 20m` pass (62.8s); at the final head the same pass (62.9s) and `golangci-lint run ./...` prints `0 issues` — [F7](https://github.com/KirkDiggler/rpg-project/issues/1301).
- Still offered on the world clock for a level-two fighter and a barbarian: Dash, Disengage, Dodge, Help, Hide (all available, no reason); Action Surge and Rage read `only in a fight` — [Finding](https://github.com/KirkDiggler/rpg-project/issues/1301).

## Mistaken

none observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1301).
