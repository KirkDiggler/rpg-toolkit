# Run — 2026-12-05 — a sheet carries the site statuses a member holds

Slice [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the encounter PR.

## Shipped

- `SheetFacts.Statuses []string`, refused when an id is blank; `MonsterView.Statuses`; `factsInput.statuses` and `Facts.Statuses` through the one projection — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- The fills: `factsFor` (answer rows and machine guards), `buildMonsterView` and `factsFromView` (time picks) — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- `mind/behavior` pinned at v0.30.0 — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Decided

- The castle content hash pin is updated, because the v0.30.0 pin itself moves it: with only `go.mod` moved on a clean main the hash is already `f20dfcb0…bc09`; `ContentHash` writes every struct field by name, zero ones included, so `behavior.When.Status` (and `Answer.Play`) enter every compiled row's encoding — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- The encounter keeps no status of its own and the save is unchanged: the sheet door is a pull at each ask — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Found

- A saved table drops `Status`: `whenDataFrom`, `whenFromData`, `cloneWhen` and `whenShorthand` do not know the field, so a `status` row works in memory and loses its condition on save and load — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- A status a creature holds shows on its loaded sheet as a linked-effects condition whose `ConditionOrigin().Ref` is `site:statuses:<id>`; a status that holds nothing stores no condition and cannot be read from a record — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1561#issuecomment-7423672273).

## Mistaken

- none observed
