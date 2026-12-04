# Run — 2026-12-04 — an author writes `watch:` on a way (dungeonspec)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 2, the site-file half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Pairs with the tableplay half, which merged first (`WayDef.Watch *WatchDef`).

## Shipped

- `games.<id>.ways.<name>.watch`: the word `always`, or `{ potAtLeast: "4 sp" }`. No key, never watches. `CompiledWay.Watch *CompiledWatch{Always, PotAtLeast}`, omitted when empty, PotAtLeast the coins AS WRITTEN ("4 sp"), as a table's stake is carried; the session turns it into copper at launch with `currency.ParseCost`, onto the rulebook's `WatchDef`.
- Refusals at the way's path: an empty mapping (`watch: {}`), a word other than `always` (`watch`), a pot that is not an amount of coins (`watch.potAtLeast`), an unknown key (`watch.<key>`).
- The read-back says it after what the way keeps: "and it watches every hand" / "and it watches when the pot is at least 4 sp".

## Decided

- ONE spelling: `watch: always` is the word and the mapping takes only `potAtLeast`. `always` as a key under `watch` is refused by the unknown-key rule, with a hint to write `watch: always`. So "both at once" cannot be written and has no refusal.
- The pot is carried like a stake: shape-checked with `encounter.CoinsRefusal`, in the stake's words, and carried as the author's string. The encounter module takes no dependency on `rulebooks/dnd5e`.

## Known gaps

- An unknown unit in the pot (`4 zz`) has the shape and is refused at launch, as a stake's unit is; the session maps it with the same `ParseCost`.

## Found

- `castleContentHash` and the committed pictures did not move; a site with no `watch:` compiles byte-identical.
- The game's "not a key this build reads" list for a way gains `watch`; the existing pin is a prefix, so it needed no edit.
