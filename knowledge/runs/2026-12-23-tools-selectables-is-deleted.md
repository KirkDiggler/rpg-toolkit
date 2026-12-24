# Run — 2026-12-23 — `tools/selectables` is deleted

Base: `main` at `cb8c98ef`.

Issue [#3121](https://github.com/KirkDiggler/rpg-toolkit/issues/3121), PR [#3129](https://github.com/KirkDiggler/rpg-toolkit/pull/3129).

## Shipped

- The `tools/selectables` module is removed with its map node and its `SEL --> DICE & EV` arrow — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3129).

## Decided

- It merges last of the tools PRs, after [#3128](https://github.com/KirkDiggler/rpg-toolkit/pull/3128), its only importer — [issue](https://github.com/KirkDiggler/rpg-toolkit/issues/3121).

## Found

- Its other hits are `go.mod` requires in `tools/spawn` and `rulebooks/dnd5e`, both removed by [#3127](https://github.com/KirkDiggler/rpg-toolkit/pull/3127) and [#3125](https://github.com/KirkDiggler/rpg-toolkit/pull/3125) (grep of `.go`, `go.mod` and `go.sum` across rpg-toolkit and rpg-api, tests included) — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3129).
- `knowledge/decisions.md` (2026-10-28) still names it as "the next tool it draws on"; a dated line, left for the next ingest — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3129).

## Mistaken

- None observed — [checks](https://github.com/KirkDiggler/rpg-toolkit/pull/3129/checks).
