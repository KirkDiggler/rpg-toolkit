# Run — 2026-12-30 — resource pool S2 a pool refills itself

Slice [rpg-project#1962](https://github.com/KirkDiggler/rpg-project/issues/1962) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`69a45a388`](https://github.com/KirkDiggler/rpg-toolkit/commit/69a45a388).

## Shipped

- `combat.Refill` (all, or half at least one) is a value on the pool and its config, and replaces `RecoveryFunc`. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- `RecoverableResource.Rest(rest) bool`: the pool decides from its own data whether a rest fills it and by how much. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- The pool's `Apply`/`Remove`/`IsApplied`/`onRest` bus listener is deleted. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- `combat.RestSatisfies` is the one copy of "a long rest covers a short rest". See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- `recoverOnRest` tells each pool of the rest and names no key. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- `classes.PoolRef.Refill` (`classes.PoolRefill`) is mapped onto the pool by `newRowPool`. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- `loadResources` builds the saved hit dice pool with `NewHitDiceResource`. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).

## Decided

- Type and method names, which the issue left to the builder: `combat.Refill` / `RefillAll` / `RefillHalfAtLeastOne`, `RecoverableResource.Rest`, `combat.RestSatisfies`, `classes.PoolRefill` / `PoolRefillAll` / `PoolRefillHalfAtLeastOne`. See [rpg-project#1962 step 1](https://github.com/KirkDiggler/rpg-project/issues/1962).
- `loadResources` sizes the hit dice pool from the saved maximum, as before. Its reset kind comes from `NewHitDiceResource` (long rest), not from the saved `ResetType`. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- `docs/architecture/components/mechanics.md` gets a one-sentence correction ("attaches … to rest events" was false after this change), because a repo-level doc may ride with the module PR. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- `TestARowsRefillReachesItsPool` is added for step 7's mapping, which the issue's named tests did not cover. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).

## Found

- No non-test code in the toolkit subscribes to `RestTopic`. A raw `RestEvent` refills nothing on a character, and the `decisions.md` line saying it refills "only features that subscribe" is corrected to match. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- `character/sheet_keeper.go` (outside this slice's path) says that putting pools on `RestTopic` "would recover attached hit dice twice". A pool can no longer subscribe, so the comment describes something impossible. It is corrected in the fix round, which the lead authorized outside the Path. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- The Done-means grep for `IsApplied` still prints six lines. All of them are status-test names and one comment in `encounter`, `resolution` and `status` that were already on `main`, and none is pool code. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- Mutants: with step 8's load case disabled, both loaded-character tests fail. With `Refill` dropped from `NewHitDiceResource`, all three hit dice tests fail. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).

## Mistaken

- The last paragraph of `recoverOnRest`'s godoc still said feature- and condition-owned pools "hear the rest event", after the same belief had been fixed in two other places. The independent review caught it, and the fix round rewrites it. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
- The PR body counted five leftover grep hits when there are six. Corrected in the fix round. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).

- The first push was refused by GitHub's email-privacy rule. The unpushed commit was re-authored with the account's no-reply address, as the operator ruled on 2026-12-30. See [rpg-toolkit#3152](https://github.com/KirkDiggler/rpg-toolkit/pull/3152).
