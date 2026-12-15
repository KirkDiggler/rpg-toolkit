# Run — 2026-12-16 — Check cited architecture proof tests

Slice [rpg-project#1809](https://github.com/KirkDiggler/rpg-project/issues/1809) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`240c7a13f`](https://github.com/KirkDiggler/rpg-toolkit/commit/240c7a13f7fa408b86d3bb2e2e38e6f212c4516f).

## Shipped

- The draw check resolves proof citations in folded and marked architecture tables against Go test declarations and reports repairs alongside drawing drift errors — [draw README](../../docs/architecture/draw/README.md#my-pull-request-failed-this-check).
- The existing workflow runs the draw module for pull requests that change its Go files and on every push to `main` — [workflow](../../.github/workflows/ci-optimized.yml).

## Decided

- The proof checker ships separately; this change neither edits the workflow nor closes the parent slice — [rpg-project#1809](https://github.com/KirkDiggler/rpg-project/issues/1809).

## Found

- The status-and-effects page has 172 test citations across its folded and marked tables and no unresolved test names — [component guide](../../docs/architecture/components/rulebook-dnd5e-status-effects.md).
- The detect-step change to select draw on any Go or architecture-doc change is written and gated at `ae6588b66e532d3b1fd9522c3bc7849d7daef9bd`, but is not merged or pushed: the credential lacks workflow scope — [rpg-project#1809](https://github.com/KirkDiggler/rpg-project/issues/1809).
- Dry runs of the unmerged step select session and draw for a session Go file, draw alone for the status page, and neither for the root README; a workflow edit still selects every module — [rpg-project#1809](https://github.com/KirkDiggler/rpg-project/issues/1809).

## Mistaken

- The first budget measurement grouped both independent checks in `TestCommittedDrawings` (7.66 s under race locally, above the 5 s target). CI now measures committed SVG drift and proof checking as separate tests without excluding either — [draw tests](../../docs/architecture/draw/main_test.go).
