# Run — 2026-12-23 — `tools/environments` is deleted

Base: `main` at `cb8c98ef`.

Issue [#3121](https://github.com/KirkDiggler/rpg-toolkit/issues/3121), PR [#3128](https://github.com/KirkDiggler/rpg-toolkit/pull/3128).

## Shipped

- The `tools/environments` module is removed with its map node and its `ENV --> SEL & SPATIAL & EV` arrow — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3128).

## Decided

- It merges after [#3125](https://github.com/KirkDiggler/rpg-toolkit/pull/3125) and [#3127](https://github.com/KirkDiggler/rpg-toolkit/pull/3127), its only importers; the rulebook arrow to it is #3125's to remove — [issue](https://github.com/KirkDiggler/rpg-toolkit/issues/3121).

## Found

- Every importer outside the module is `rulebooks/dnd5e/dungeon` or `tools/spawn` (grep of `.go`, `go.mod` and `go.sum` across rpg-toolkit and rpg-api, tests included) — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3128).
- `encounter` no longer builds rooms through `QuickRoom`; the module was dead before this PR — [docs PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).

## Mistaken

- None observed — [checks](https://github.com/KirkDiggler/rpg-toolkit/pull/3128/checks).
