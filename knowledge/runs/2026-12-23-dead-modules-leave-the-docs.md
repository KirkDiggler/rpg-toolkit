# Run — 2026-12-23 — The deleted modules leave status, quality, README and map

Base: `main` at `cb8c98ef`.

Issue [#3121](https://github.com/KirkDiggler/rpg-toolkit/issues/3121), PR [#3130](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).

## Shipped

- `docs/status.md`, `docs/quality.md`, `README.md` and the map's Tools seam stop naming the five deleted modules; the root `spawn/doc.go` and `behavior/doc.go` stubs go — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).

## Decided

- The #757 entry in the historical delivery record is edited in place: the stale `environments.QuickRoom` clause goes and a line says the generator and spawn engine were later deleted (#3121), so the correction stays visible — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).
- `docs/architecture/` is deferred: another lane is working there now; its pages for the deleted modules are a follow-up — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).
- The Tools seam drops its ADR-0013 citation: the spawn engine it cited is gone, the rule it stated stays — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).
- The stubs ride here, not in a module PR: there is no root `go.mod`, so they belong to no release unit — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).

## Found

- ADR-0013, ADR-0014 and ADR-0016 carry no retirement note, and `tools/spatial/doc.go` still names `spawn` and `environments` — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).

## Mistaken

- Removing a rulebook gap left `docs/quality.md` numbered 1, 2, 4 — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3130).
