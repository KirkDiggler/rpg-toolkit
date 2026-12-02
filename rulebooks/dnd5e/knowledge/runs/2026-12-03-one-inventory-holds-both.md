# Run — 2026-12-03 — A thing is given, carried S2 one inventory holds both

Slice [rpg-project#1452](https://github.com/KirkDiggler/rpg-project/issues/1452) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`6cfee342`](https://github.com/KirkDiggler/rpg-toolkit/commit/6cfee342).

## Shipped

- `character.Data` has one inventory list whose rows are rulebook things (a ref and a count) or authored things (a stamped copy, one row each); `Items` is gone; `HasRulebookItem` and `HoldsAuthoredItem` read it; an authored copy carries `From` (site, item, site version) and `Format` 1, and may carry a worth read from `value` — [rpg-project#1452](https://github.com/KirkDiggler/rpg-project/issues/1452).

## Decided

- A row is one struct with the authored part optional, and one function refuses a row that is neither shape or both, because a sum type would have changed the type of `Data.Inventory` for a guarantee the single door already gives — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1452#issuecomment-7358557106).
- `Character` keeps two typed views of the one saved list, written back rulebook rows first, so order across the two shapes is not kept through a save — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1452#issuecomment-7358557106).
- `CarriesItem` is removed and `HoldsAuthoredItem(site, item)` replaces it, because the bare ref is not scoped to a site — [issue brief](https://github.com/KirkDiggler/rpg-project/issues/1452).
- The site's version is an opaque string, because this module knows no sites and the encounter's own site hash is a string — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1452#issuecomment-7358557106).
- `value` is published as a seventh item word, last, so the order of every other word is unchanged — [failing-tests comment](https://github.com/KirkDiggler/rpg-project/issues/1452#issuecomment-7358656034).

## Found

- The words table has pinned tests in two packages (`magicitems` and `kits`): a new author word changes the "one of" refusal sentence and the published order — [failing-tests comment](https://github.com/KirkDiggler/rpg-project/issues/1452#issuecomment-7358656034).
- `resolution/long_rest.go` clones `Inventory` shallowly, which stops being safe when a row holds a pointer — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1452#issuecomment-7358557106).

## Mistaken

- My Rests-on comment counted "seven places" in `session` and `resolution` that need a change; the list itself shows five — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull).
