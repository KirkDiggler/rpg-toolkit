# Run — 2026-12-04 — an author writes `watch:` on a way (dungeonspec)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 2, the site-file half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Pairs with the tableplay half, which merged first (`WayDef.Watch *WatchDef`).

## Shipped

- `games.<id>.ways.<name>.watch`: the word `always`, or `{ potAtLeast: "4 sp" }`. No key, never watches. `CompiledWay.Watch *CompiledWatch{Always, PotAtLeast}`, omitted when empty, PotAtLeast in COPPER, one to one onto the rulebook's `WatchDef`.
- Refusals at the way's path: both forms (`watch`), neither (`watch: {}`), a word other than `always` (`watch`), a pot that is not a whole number above zero with a unit, or whose unit is not a coin (`watch.potAtLeast`), an unknown key (`watch.<key>`).
- The read-back says it after what the way keeps: "and it watches every hand" / "and it watches when the pot is at least 4 sp".

## Decided

- The mapping also takes `always: true`, so "both at once" is something an author can write and be told about; the rulebook refuses it the same way.
- The encounter module does not import the currency package, so the coin words are read here (`cp 1, sp 10, ep 50, gp 100, pp 1000`), the same values; a stake is still carried as written.
- A pot refusal says `potAtLeast`, not the shared coin refusal's `coins:`, which would name a key the author did not write.

## Found

- `castleContentHash` and the committed pictures did not move; a site with no `watch:` compiles byte-identical.
- The game's "not a key this build reads" list for a way gains `watch`; the existing pin is a prefix, so it needed no edit.
