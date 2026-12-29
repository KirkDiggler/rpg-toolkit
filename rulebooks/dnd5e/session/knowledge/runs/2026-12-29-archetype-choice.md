# Run — 2026-12-29 — classes to level 3 S2 the session offers and takes the archetype choice

Slice [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`61042d4bd`](https://github.com/KirkDiggler/rpg-toolkit/commit/61042d4bd). Provider: `rulebooks/dnd5e` pinned at the pushed commit [`da2fec699`](https://github.com/KirkDiggler/rpg-toolkit/commit/da2fec699f31ee2ae0f57d6d09877a4f2ad8fb84) of [rpg-toolkit#3145](https://github.com/KirkDiggler/rpg-toolkit/pull/3145), pseudo-version `v0.326.1-0.20261229213914-da2fec699f31` (first built on `3be75141e`, re-pinned after that PR's review fixes).

## Shipped

- `LevelChoiceSubclass` ("subclass"): `NextLevel` offers a level 2 fighter the `fighter-archetype` choice with the Champion ref as its one option — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).
- `LevelUp` takes a subclass ref (`selectedSubclass`), sends it down as `SubclassSelection`, and saves a level 3 Champion holding `improved_critical` with `crit_from` 19 — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).

## Decided

- The new fixture is `advancingLevelTwoFighter`, not the issue's `levelTwoFighter`, because that name is taken in the package by a different fixture; reported as a find, not blocking — [gap](https://github.com/KirkDiggler/rpg-project/issues/1953#issuecomment-8198335835).
- `selectedSubclass` checks the shape only (one selection, a ref, type `subclasses`) and leaves "is it offered" to the rulebook's validator, as the issue's step 4 names; the Battle Master refusal is the rulebook's "Invalid subclass choice 'battle-master'" arriving as `ErrBadLevelRequest` — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).
- Subclass option refs are composed with `core.Ref{Module, TypeSubclasses, ID}`, as `classRef` composes a class's, because `refs` has no subclass catalog — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).

## Found

- `levelTwoFighter(t *testing.T)` already exists in `fighter_action_surge_test.go:32` (a fighter taken to level 2 through `LevelUp`, 300 experience), used by four test files — [gap](https://github.com/KirkDiggler/rpg-project/issues/1953#issuecomment-8198335835).
- Neither the session README nor `doc.go` lists the level choice kinds; the doc comments on `LevelChoiceKind`, `LevelChoice`, `levelChoicesOf`, `NextLevel`, `LevelUp` and `ErrBadLevelRequest` are where they are written — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).

- The done-means command as written, `go test -race ./...`, panics with "test timed out after 10m0s" on this machine (the session package takes about 630s under `-race`, still in `TestRuleOneWrathDoesNotAbsorbDazed` at the alarm); CI passes `-timeout 25m` (`.github/workflows/ci-optimized.yml:18`), and the gate was run that way — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).

## Mistaken

- none observed — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).
