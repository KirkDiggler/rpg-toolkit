# Run — 2026-12-29 — Resource pool S1 the monk's ki is a pool its level 2 class row brings

Slice [rpg-project#1958](https://github.com/KirkDiggler/rpg-project/issues/1958) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`9429c273f`](https://github.com/KirkDiggler/rpg-toolkit/commit/9429c273f).

## Shipped

- `classes.PoolRef`, `classes.PoolSize` (`Number`, `ClassLevel`, `At`), `Pools` on `Grant` and `MergedGrants`, and the monk's level 2 row bringing `ki` sized by the class level and filled by a short rest — [rpg-toolkit#3149](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).
- `buildClassResources` builds every pool a class row brings and loses its `case classes.Monk`; `resizeClassResources` meets a row's pool full at its new size; a load sizes a row's pool from the row, never the saved maximum — [rpg-toolkit#3149](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).
- Review fixes: the lenient loader's sizing pinned through `LoadFromData` (with a malformed saved ki), "reported only when its maximum moved" pinned, the `Grant` and monk-row comments brought to the code, a rogue level 2 test for the no-row, no-choice level (R4.5) — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).

## Decided

- The sizing sits in `loadSheet`, so `Load` and `LoadFromData` both size a row's pool, because the Path's "after the levels and the resources are set" happens inside `loadSheet` and the ruling "never a number the sheet trusts from a save" names no loader; `resolution` loads through `LoadFromData` when it drops the unreadable — [rpg-project#1958 Path step 5](https://github.com/KirkDiggler/rpg-project/issues/1958).
- `resizeClassResources` decides "a pool from a class row" by a second `classRowPools` read of the rows at the new class level, not by a mark on the built pool, because the row is the one source of truth and a mark would be a second representation the built `RecoverableResource` does not carry — [rpg-project#1958 Path step 4](https://github.com/KirkDiggler/rpg-project/issues/1958).
- `sizeRowPools` walks the level record by distinct class and asks each class's rows at that class's level, because pools are indexed by class level (`Character.ClassLevel`) and the record, not `classID`, is the sheet's statement of its levels; today every entry names one class (R2.4) — [rpg-toolkit#3149](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).
- The rogue's level 2 stands as the R4.5 case (no grant row, no choice), because the monk's level 2 now brings a pool and the existing `TestTheMartialClassesTakeLevelTwoWithNoQuestion` shows rogue 2 asks nothing and is accepted — [review comment](https://github.com/KirkDiggler/rpg-toolkit/pull/3149#discussion_r5092225328).

## Found

- Every rests-on fact F1–F9 held at `9429c273f`; the `case classes.Monk` line is `character/draft.go:2004`, inside `buildClassResources` at `:1938` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1958#issuecomment-8202565546).
- `status_view.go`'s owner-resource catalog names each class's keys by hand (monk → `Ki`), so each future row pool for another class also needs an entry there — [rpg-toolkit#3149](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).
- No public `Advance` reaches the replace-full branch today: monk level 2 arrives from no pool and level 3 asks for a subclass the monk has no rows for (F8); the tests call `resizeClassResources` directly — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).
- A strict `Load` of an internally inconsistent saved ki (current above maximum) is refused by the bounds check before sizing; the lenient loader drops it and the row adds the pool full — [rpg-toolkit#3149](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).

## Mistaken

- The first head proved the load sizing through `Load` only; moving the call into `Load` left the suite green while `LoadFromData` would trust the saved maximum. `TestLenientLoadSizesARowsPoolFromItsRow` now fails that mutant — [review comment](https://github.com/KirkDiggler/rpg-toolkit/pull/3149#discussion_r5092225306).
- The first head asserted the level's change with `Contains`, which cannot see an extra report; the mutant `if true` survived. A second resize at the same level now asserts no change — [review comment](https://github.com/KirkDiggler/rpg-toolkit/pull/3149#discussion_r5092225323).
- The first head's monk-row comment said the ki features arrive at level 2 and the `Grant` godoc said any row brings pools; neither is what the code does — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).
- No run record rode on the first head — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3149).
