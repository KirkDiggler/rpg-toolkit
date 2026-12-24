# Run — 2026-12-23 — `rulebooks/dnd5e/dungeon` is deleted

Base: `main` at `cb8c98ef`.

Issue [#3121](https://github.com/KirkDiggler/rpg-toolkit/issues/3121), PR [#3125](https://github.com/KirkDiggler/rpg-toolkit/pull/3125).

## Shipped

- The `rulebooks/dnd5e/dungeon` package is removed; the rulebook `go.mod` loses `tools/environments` and `tools/selectables` — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3125).

## Decided

- The environments arrow leaves the rulebook here: `RB --> ENV` goes from `knowledge/map.md` in the PR that drops the require, because arrows are direct requires — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3125).
- `go mod tidy` ran inside `rulebooks/dnd5e` only, and its diff was kept because it was exactly the two removals — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3125).

## Found

- Tidy drops `tools/selectables v0.1.2 // indirect` too: `dungeon` was the rulebook's only path to both — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3125).
- No importer (grep of `.go`, `go.mod` and `go.sum` across rpg-toolkit and rpg-api, tests included); `examples/items` pins `rulebooks/dnd5e v0.231.0`, a published version, and keeps building — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3125).

## Mistaken

- None observed — [checks](https://github.com/KirkDiggler/rpg-toolkit/pull/3125/checks).
