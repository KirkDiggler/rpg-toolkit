# Run — 2026-12-30 — classes to level 3 s16: Cunning Action

Slice [rpg-project#1987](https://github.com/KirkDiggler/rpg-project/issues/1987) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`0ed638773`](https://github.com/KirkDiggler/rpg-toolkit/commit/0ed638773).

## Shipped

- Cunning Action (`cunning_action`) describes Dash and Disengage, each a bonus action with no pool. The rogue's level 2 row grants it. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).
- One builder, `dashAndDisengage`, makes the Dash/Disengage pair for both Cunning Action and Step of the Wind. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).
- Gap G3, the described check that Hide waits on, is filed. See [rpg-project#2001](https://github.com/KirkDiggler/rpg-project/issues/2001).

## Decided

- The shared builder lives inside `features` and keeps Step of the Wind's options, words and errors byte for byte, because a second copy of the cost-building code would drift. See [rpg-project#1987 rests-on](https://github.com/KirkDiggler/rpg-project/issues/1987#issuecomment-8237893203).
- Each option carries its own words, and the feature's description names both and says, in a player's words, that hiding as a bonus action is not available yet. This was carried over from #3182's review. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).
- `CanActivate` refuses as `Activate` does, because Cunning Action has no pool to check and is used only from its options. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).

## Found

- The design R4.5 test "a level that grants nothing is still a level" pinned rogue 2. No level 2 grants nothing now, and bard 2 asks for spells, so the test first moved to monk 3. After review it searches at run time for a class whose level 3 is empty, and fails loudly naming a test-only class table when none is left, because monk 3 gains rows in this story. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).
- Five rogue level-1 grant tests pinned "exactly one row". They now read the level-1 row by its level. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).
- Every "Rests on" fact held at today's main; only F4's rows moved, to `classes/grant.go:511-544`. See [rpg-project#1987 rests-on](https://github.com/KirkDiggler/rpg-project/issues/1987#issuecomment-8237893203).

## Mistaken

- My first probe of which levels grant nothing printed through `fmt` without `-v`, so it showed nothing and read as "every level grants something". I reran it with `t.Logf` and `-v`. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).
- The PR body and the slice said the session needed no code changes because s14 already offers a row per option. rpg-project#1984 is still being built, so a session pin bump alone gives a rogue two rows that refuse when used. The order is #1984 and #1986, then the session bump. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).
- The feature's first description said Hide joins "when hiding can be described", our engine word, in player text. See [rpg-toolkit#3187](https://github.com/KirkDiggler/rpg-toolkit/pull/3187).
