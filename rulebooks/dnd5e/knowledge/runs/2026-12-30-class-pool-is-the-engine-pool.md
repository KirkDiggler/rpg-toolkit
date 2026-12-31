# Run — 2026-12-30 — resource pool S6 a class pool is the engine's pool

Slice [rpg-project#1977](https://github.com/KirkDiggler/rpg-project/issues/1977) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`9118532c9`](https://github.com/KirkDiggler/rpg-toolkit/commit/9118532c9).

## Shipped

- `classes.PoolRef` is a key, a `pools.Amount` size and one `pools.Refill` per event; every row is rewritten in those words, and `RestoreOn`, `PoolRefill`, `PoolSize`, `PoolModifier` and `PoolSizeInput` are deleted. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
- `classes.Numbers` answers every named number a row writes (class levels, `character_level`, `half_hit_dice`, ability modifiers at least 1). See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
- The sheet holds its pools as one `pools.Pool`; a rest raises `status.ShortRest` or `status.LongRest` once at it (`recoverOnRest`). See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
- `combat.RecoverableResource` and its test are deleted, `Character.GetResource` and `AddResource` are deleted, the saved `reset_type` is no longer written or read, and the module drops `mechanics/resources`. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).

## Decided

- Item pools keep "a long rest also refills a short-rest pool", ruled on the issue: the exported `combat.RestSatisfies` is deleted and the rule is one unexported helper, `itemRestCovers`, beside `restoreItemPools`, which goes when item pools become the engine's pool; its test is ported from combat's `TestRestSatisfies`. See [the gap](https://github.com/KirkDiggler/rpg-project/issues/1977#issuecomment-8233602292) and [the answer](https://github.com/KirkDiggler/rpg-project/issues/1977#issuecomment-8233610215).
- Named-number spellings (`monk_level`, `character_level`, `half_hit_dice`, `charisma_modifier_at_least_1`) were the builder's choice. They are snake_case like the rest words (`short_rest`) and the resource keys, and each says what it answers, including its floor. A shorter spelling (`cha_mod`) would hide the "at least 1", and a generic `class_level` cannot tell monk from bard once a sheet holds two classes. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
- A test that needs a pool no row gives puts it on with one helper, `givePool`; the fixtures for the rest fighter's rage and `test-short-rest-pool` get their lines that way, and no asserted number changed. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
- A saved spell slot pool is sized from the table on load; a slot pool the save does not hold is not added (the cleric's no-implicit-grants test holds that). See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
- `UseResource` keeps its old error texts (`insufficient %s: have %d, need %d`, `resource %s not found` as `CodeNotFound`, `cannot use negative amount`). Callers in `features`, `resolution` and `session`, and tests that read the message, keep working unchanged. A new coded `rpgerr` for a short pool would change what downstream callers see, and the slice does not call for that. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).

- `Character.LoadResourceData` is deleted with its five tests, including `TestLoadResourceDataPoolsFillOnNoRest` and `TestRoundTripSerialization`. It had no caller in the toolkit or rpg-api, and it was the one path that put saved resource data on a sheet without `validatePersistedResource`. It also put pools back with no lines, so a sheet loaded that way filled on no rest. `Load` and `LoadFromData` are the load paths. The raw-`RestEvent` claim its test held is held by `TestSheetKeeperSuite/TestCharacterResourcesRecoverOnlyThroughCharacterRest`. See [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3169#discussion_r5103212701).

## Found

- The level-1 spell slot test used a fixture whose slot no rulebook row gives; it now uses a level 1 bard so the slot is the rulebook's. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
- `resolution` and `session` production code reads pools only through `Character.ResourceStatus`; their tests break on the removed `ResetType` field of `RecoverableResourceData` when they adopt this tag. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
- Thirteen mutants of the new code, each caught (two on `itemRestCovers`); the independent review's 29 mutants found one survivor, `newRowPool` keeping the row's lines, now held in `TestARowsRefillReachesItsPool`; the first spell slot mutant did not compile, and the compiling one (a slot line on the short rest) was caught by three suites. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).

## Mistaken

- A mechanical regex port dropped four `TestShortRest` subtests and stripped `ResetType` from combat config literals; they were restored from the base before the first push. See [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).
