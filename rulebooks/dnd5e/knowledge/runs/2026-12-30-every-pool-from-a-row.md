# Run — 2026-12-30 — resource pool S3 every pool comes from a row and its size is asked

Slice [rpg-project#1963](https://github.com/KirkDiggler/rpg-project/issues/1963) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`5a752508d`](https://github.com/KirkDiggler/rpg-toolkit/commit/5a752508d).

## Shipped

- `classes.PoolSizeInput` (class level, character level, ability-modifier reader), `PoolSize.CharacterLevel`, `PoolSize.Modifier` (`classes.PoolModifier{Ability, AtLeast}`), and `PoolSize.At(PoolSizeInput)` — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- Rows for rage (2 at 1, said again at 3, 6, 12, 17 and with 0 at 20), Second Wind (fighter 1), Action Surge (fighter 2), Bardic Inspiration (bard 1, Charisma at least 1), and hit dice written once as the pool every class brings at level 1 — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- `classes.GetPoolsForLevel`: one pool per key, a later row's saying of a key being the pool — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- `buildClassResources` with no `switch` and no hit dice block; `resizeClassResources` meets every row's pool full and removes one whose size answers zero; `sizeRowPools` asks each rule with the character level and ability modifiers; `loadResources` names no pool by key — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- Deleted: the fighter rows' `{"uses": 1}` configs, `fighterGrantUses`, `calculateBarbarianRageUses`, `resources.NewHitDiceResource` and its test — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).

## Decided

- Names the issue left to the builder: `PoolSizeInput` with a `Modifier func(abilities.Ability) int` reader; the rules `PoolSize.CharacterLevel` and `PoolSize.Modifier` of type `PoolModifier{Ability, AtLeast}`, so the floor belongs to the modifier rule and to no other; the sheet's `poolSizeInput` helper passes `Character.GetAbilityModifier` — [rpg-project#1963 step 1](https://github.com/KirkDiggler/rpg-project/issues/1963).
- The ability is named by its type (`abilities.Ability`), because `classes` already imports `abilities` in `data.go` with no cycle; step 2 gave this choice — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1963#issuecomment-8228807689).
- Hit dice live in `classes/grant.go` as `everyClassPools`, read by the new `classes.GetPoolsForLevel`, not appended to each class's level 1 row, because `GetGrants` returning nil for a class with no rows is pinned (`TestGetGrantsGainedAtLevel_AClassWithNoGrantsIsNil`) and a class with no rows still holds hit dice today; step 4 named the place as the builder's — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- "A later row says the pool again" is applied in `classes.GetPoolsForLevel` (data), and "a size that answers zero holds no pool" in `character.newRowPool` (it returns nil), because only the sheet can ask a size rule — [rpg-project#1963 step 3](https://github.com/KirkDiggler/rpg-project/issues/1963).
- A fixed zero is the rule when no other rule is set, and the well-formed check refuses a zero only on the row that first says a key — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1963#issuecomment-8228904635).
- A level that takes a row's pool to zero removes it and reports `{From: n, To: 0}`, so the level-up report names what moved — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- `resources.NewHitDiceResource` is deleted although three character tests called it, because "no caller" was read as no production caller; those tests build the pool from the every-class row through a `hitDicePool` test helper — [rpg-project#1963 Path](https://github.com/KirkDiggler/rpg-project/issues/1963).
- The status-view tests that read a hand-built wizard use a rogue instead, because `status_view.go` is not this slice's — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1963#issuecomment-8229217663).

- Fix round: a row that says a key again with no size rule ends the pool, and the `PoolSize` godoc says so; `Number` stays an `int` with no flag, as the lead ruled — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3154#discussion_r5101446325).
- Fix round: the `features/factory.go` godoc on `createSecondWind` and `createActionSurge` is corrected in this PR, which the lead authorized outside the Path (comments only; closes rpg-toolkit#3159) — [rpg-toolkit#3159](https://github.com/KirkDiggler/rpg-toolkit/issues/3159).

## Found

- Every rests-on fact F1–F7 held at `5a752508d` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1963#issuecomment-8228807689).
- `features/factory.go` godoc on `createSecondWind` and `createActionSurge` still says the grant's `{"uses": n}` config is read where the pool is built; no such config exists after this slice — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1963#issuecomment-8228904979).
- `status_view.go`'s owner catalog has no arm for druid, paladin, ranger, sorcerer, warlock or wizard. A loaded or created sheet of those classes holds hit dice, so its status view is refused — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1963#issuecomment-8229217663).
- `knowledge/decisions.md`'s 2026-11-24 Second Wind line says the pool is "sized from the level-1 grant's `uses`" and "no pool is added at load". Both stopped being true: since S1 a load adds a row's pool full, and the pool is sized from its row — [decisions at base](https://github.com/KirkDiggler/rpg-toolkit/blob/5a752508d/rulebooks/dnd5e/knowledge/decisions.md).
- Because a load adds every row's pool a save lacks, every hand-built sheet in the tests gains hit dice (and its class's level 1 pools) on load. Four fixtures and two golden byte strings now state them — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- Mutants, each tried on the working tree and reverted:
  - `At` without the modifier floor: killed (`TestBardRowBringsBardicInspiration`, `TestPoolNeverFallsBelowOne`, among others).
  - A later row not replacing an earlier one: killed by `TestBarbarianRowsBringRage` and `TestALaterRowSaysThePoolAgain`.
  - Hit dice sized by class level: killed (`TestEveryClassBringsHitDiceAtLevelOne`, among others).
  - `newRowPool` building a zero-size pool: killed (`TestALevelTwentyBarbarianHoldsNoRagePool`).
  - `resizeClassResources` keeping what was spent for a row's pool: killed (`TestALevelMeetsItsHitDiceFull`, `TestAFighterMeetsLevelTwoFull`, `TestAdvanceFillsARowsPool`).
  - The resize not removing a zero pool: killed (`TestALevelTwentyBarbarianHoldsNoRagePool`).
  - The load trusting a saved pool: killed (`TestASavedHitDiceMaximumIsNotTrusted`, `TestASavedInspirationIsSizedFromCharisma`, among others).
  - The load keeping a zero pool: killed (`TestALevelTwentyBarbarianHoldsNoRagePool`).
  - The modifier reader always answering 0: killed (`TestPoolIsTheCharismaModifier`, `TestASavedInspirationIsSizedFromCharisma`, among others).
  - The load sizing hit dice by class level: killed only after `TestLoadSizingCountsHitDiceByTheCharacterLevel` was added.
  - All of the above: [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).

## Mistaken

- The first set of tests let a mutant survive that made the load size hit dice by class level. `Load` refuses a record in two classes (R2.4), so on every sheet a test could load, the two levels were equal. A test now asks `sizeRowPools` of a struct-built character holding one fighter level among five — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- The first replace mutant reported as surviving, but it had failed to compile (`i` declared and unused). The mutation script counted only `--- FAIL` lines, so the failed build read as a survivor. Redone with `_ = i`, the mutant is killed — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- The first pushed head failed CI's lint (`SA1019`, the deprecated `classes.All` read from `character`): `golangci-lint` was not run before the push. The test now reads `classes.ClassData`, and a local `golangci-lint run ./...` reports 0 issues — [rpg-toolkit#3154](https://github.com/KirkDiggler/rpg-toolkit/pull/3154).
- The first head deleted two existing tests, `TestAPoolSizeReadsItsOneRule` and `TestMergeGrantsCarriesPools`, without listing them, because the rewrite of `classes/pool_test.go` replaced a file that had only been read in part. `MergeGrants` was left with no test. Both are restored in the fix round, and the first is ported to `At(PoolSizeInput)` over every rule — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3154#discussion_r5101446317).
- The lifecycle and level tests asserted `NotNil` on `GetResource`, which never answers nil, so those assertions could not fail. They now read existence from `GetResourceData()` through a `holds` helper that names the pool — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3154#discussion_r5101446332).
