# Run — 2026-12-04 — an author writes `watch:` on a way (dungeonspec)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 2, the site-file half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Pairs with the tableplay half, which merged first (`WayDef.Watch *WatchDef`).

## Shipped

- `games.<id>.ways.<name>.watch`: the word `always`, or `{ potAtLeast: "4 sp" }`. No key, never watches. `CompiledWay.Watch *CompiledWatch{Always, PotAtLeast}`, omitted when empty, PotAtLeast in COPPER, one to one onto the rulebook's `WatchDef`.
- Refusals at the way's path: an empty mapping (`watch: {}`), a word other than `always` (`watch`), a pot that is not an amount of coins (`watch.potAtLeast`), an unknown key (`watch.<key>`).
- The read-back says it after what the way keeps: "and it watches every hand" / "and it watches when the pot is at least 4 sp".

## Decided

- ONE spelling: `watch: always` is the word and the mapping takes only `potAtLeast`. `always` as a key under `watch` is refused by the unknown-key rule, with a hint to write `watch: always`. So "both at once" cannot be written and has no refusal.
- ONE coin reader: the pot goes through the dialect's own shape check for stakes and purses (`encounter.CoinsRefusal`) and then `currency.ParseCost`, the reader the host uses for a stake and a purse at launch. `rulebooks/dnd5e/currency` is now a dependency of the encounter module (`go.mod`: `rulebooks/dnd5e v0.278.0`); the root dnd5e module does not import encounter, so there is no cycle. A test pins that a string is the same copper as a stake, a purse and a pot.

## Found

- `castleContentHash` and the committed pictures did not move; a site with no `watch:` compiles byte-identical.
- The game's "not a key this build reads" list for a way gains `watch`; the existing pin is a prefix, so it needed no edit.
