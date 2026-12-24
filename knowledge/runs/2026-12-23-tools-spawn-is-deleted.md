# Run — 2026-12-23 — `tools/spawn` is deleted

Base: `main` at `cb8c98ef`.

Issue [#3121](https://github.com/KirkDiggler/rpg-toolkit/issues/3121), PR [#3127](https://github.com/KirkDiggler/rpg-toolkit/pull/3127).

## Shipped

- The `tools/spawn` module is removed with its map node and its `SPAWN --> ENV & SPATIAL` arrow — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3127).

## Decided

- It merges first with [#3125](https://github.com/KirkDiggler/rpg-toolkit/pull/3125): together they are every importer of `tools/environments` — [issue](https://github.com/KirkDiggler/rpg-toolkit/issues/3121).

## Found

- Nothing imported it; the only hit is its own `go.mod` (grep of `.go`, `go.mod` and `go.sum` across rpg-toolkit and rpg-api, tests included) — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3127).
- Its `go.mod` was, outside the deleted set, the last require of `tools/selectables` after #3125 — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3127).
- The three tools PRs edit adjacent lines of `knowledge/map.md`, so the second and third need `main` merged in — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3127).

## Mistaken

- None observed — [checks](https://github.com/KirkDiggler/rpg-toolkit/pull/3127/checks).
