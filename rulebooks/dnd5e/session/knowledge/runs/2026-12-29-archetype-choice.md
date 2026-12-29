# Run — 2026-12-29 — classes to level 3 S2 the session offers and takes the archetype choice

Slice [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`61042d4bd`](https://github.com/KirkDiggler/rpg-toolkit/commit/61042d4bd). Provider: `rulebooks/dnd5e` [`v0.327.0`](https://github.com/KirkDiggler/rpg-toolkit/releases/tag/rulebooks/dnd5e/v0.327.0), the tag CI minted when [rpg-toolkit#3145](https://github.com/KirkDiggler/rpg-toolkit/pull/3145) merged as `25bb0802b`; built on that PR's pushed commits `3be75141e`, then `da2fec699`.

## Shipped

- `LevelChoiceSubclass` ("subclass"): `NextLevel` offers a level 2 fighter the `fighter-archetype` choice with the Champion ref as its one option — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).
- `LevelUp` takes a subclass ref (`selectedSubclass`), sends it down as `SubclassSelection`, and saves a level 3 Champion holding `improved_critical` with `crit_from` 19 — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).

## Decided

- The new fixture is `advancingLevelTwoFighter`, not the issue's `levelTwoFighter`, because that name is taken in the package by a different fixture; reported as a find, not blocking — [gap](https://github.com/KirkDiggler/rpg-project/issues/1953#issuecomment-8198335835).
- `selectedSubclass` checks the shape only (one selection, a ref, type `subclasses`) and leaves "is it offered" to the rulebook's validator, as the issue's step 4 names; the Battle Master refusal is the rulebook's "Invalid subclass choice 'battle-master'" arriving as `ErrBadLevelRequest` — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).
- Subclass option refs are composed with `core.Ref{Module, TypeSubclasses, ID}`, as `classRef` composes a class's, because `refs` has no subclass catalog — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).
- `choiceDemand` names a subclass row ("1 subclass") rather than falling through to "cantrip", kept although unreachable today (a subclass row is minted only with an option and a count of 1), so a short-option refusal can never name the wrong kind — [rpg-toolkit#3146 review](https://github.com/KirkDiggler/rpg-toolkit/pull/3146).

## Found

- `levelTwoFighter(t *testing.T)` already exists in `fighter_action_surge_test.go:32` (a fighter taken to level 2 through `LevelUp`, 300 experience), used by four test files — [gap](https://github.com/KirkDiggler/rpg-project/issues/1953#issuecomment-8198335835).
- Neither the session README nor `doc.go` lists the level choice kinds; the doc comments on `LevelChoiceKind`, `LevelChoice`, `levelChoicesOf`, `NextLevel`, `LevelUp` and `ErrBadLevelRequest` are where they are written — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).

- The done-means command as written, `go test -race ./...`, panics with "test timed out after 10m0s" on this machine (the session package takes about 630s under `-race`, still in `TestRuleOneWrathDoesNotAbsorbDazed` at the alarm); CI passes `-timeout 25m` (`.github/workflows/ci-optimized.yml:18`), and the gate was run that way — [rpg-project#1953](https://github.com/KirkDiggler/rpg-project/issues/1953).

## Mistaken

- `selectedSubclass`'s shape refusals shipped with no test sending those shapes, and the Battle Master test did not assert the rulebook's own words, so a seam-side copy of the offer would have passed; the independent review found both by mutant, and the follow-up pins them — [rpg-toolkit#3146 review](https://github.com/KirkDiggler/rpg-toolkit/pull/3146).
- Three descriptions stayed stale after the change (the `Requirements` field count in `types.go`, `LevelChoiceSubmission.Selections`, the wizard test's comment), because the doc sweep searched for the words the diff touched rather than reading each description of a submission — [rpg-toolkit#3146 review](https://github.com/KirkDiggler/rpg-toolkit/pull/3146).
