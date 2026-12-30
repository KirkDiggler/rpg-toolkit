# Run — 2026-12-30 — One resource pool S8 session adopts the engine pool

Slice [rpg-project#1993](https://github.com/KirkDiggler/rpg-project/issues/1993) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`0e21a1ccb`](https://github.com/KirkDiggler/rpg-toolkit/commit/0e21a1ccb).

## Shipped

- `session` pins `rulebooks/dnd5e` v0.335.1, `mechanics/effects` v0.10.1 and resolution's pushed commit 4fb8b4275 (a pseudo-version until its tag); tests stop writing the deleted `ResetType` — [https://github.com/KirkDiggler/rpg-toolkit/commit/bf8de5c57](https://github.com/KirkDiggler/rpg-toolkit/commit/bf8de5c57).

## Decided

- The join long rest fighter's made-up `join-rest-pool` and its refill assertion are deleted; the fighter's spent Second Wind, already asserted full after the rest, carries "a short-rest pool also fills on a long rest", as ruled for the sibling slice — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1992#issuecomment-8236027941).
- `rest.go`'s godoc says a pool refills by the rulebook's short-rest line instead of by its "own reset kind" (comment only), because the provider deleted the reset kind — [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).

## Found

- No production code in `session` used a deleted pool name; the only failing tests were the seven `TestJoinLongRestSuite` cases sharing `assertCompleteRest`, all on the made-up pool — [rests-on](https://github.com/KirkDiggler/rpg-project/issues/1993#issuecomment-8236232472).
- Three item `restore_on` fixtures still name `coreResources.ResetType` (`off_a_turn_test`, `rage_wearer_test`, `worn_item_row_test`); item pools are left alone — [rpg-toolkit#3169](https://github.com/KirkDiggler/rpg-toolkit/pull/3169).

## Mistaken

none observed — [https://github.com/KirkDiggler/rpg-toolkit/commit/bf8de5c57](https://github.com/KirkDiggler/rpg-toolkit/commit/bf8de5c57).
