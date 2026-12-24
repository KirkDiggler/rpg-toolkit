# Run — 2026-12-23 — `items` is deleted

Base: `main` at `cb8c98ef`.

Issue [#3121](https://github.com/KirkDiggler/rpg-toolkit/issues/3121), PR [#3123](https://github.com/KirkDiggler/rpg-toolkit/pull/3123).

## Shipped

- The `items` module (`items/`, `items/validation`) is removed with its knowledge-map node — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3123).

## Decided

- `items` goes first and alone, as the probe for what CI does with a deleted `go.mod` — [issue](https://github.com/KirkDiggler/rpg-toolkit/issues/3121).
- The Core seam sentence drops "and the `items` base interfaces" with the node: the map check holds nodes only, the seam prose is held by review — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3123).

## Found

- Changed-module detection copes with a deleted `go.mod`: `test-changed` and `lint-policy` skip, `changes`, `tagger` pass; no workflow branch is needed — [checks](https://github.com/KirkDiggler/rpg-toolkit/pull/3123/checks).
- The first run failed only `knowledge-map`: `scripts/check-knowledge-map.sh` refuses a map node whose `go.mod` is gone, so a retired module edits the map in its own PR — [run](https://github.com/KirkDiggler/rpg-toolkit/actions/runs/51461760797).
- No importer outside the module (grep of `.go`, `go.mod` and `go.sum` across rpg-toolkit and rpg-api, tests included); `examples/items` is a separate module on published tags only — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3123).

## Mistaken

- Expected CI to need no change and missed the knowledge-map rule until the first red run — [run](https://github.com/KirkDiggler/rpg-toolkit/actions/runs/51461760797).
