# Run — 2026-12-16 — Architecture drawings from the code

Slice [rpg-project#1805](https://github.com/KirkDiggler/rpg-project/issues/1805) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`775d3510`](https://github.com/KirkDiggler/rpg-toolkit/commit/775d3510e347c5d931a4f8165b3e3a435eefadcb).

## Shipped

- A standard-library Go command and drift test build and compare standalone architecture SVGs; the root module map registers it — [draw](../../docs/architecture/draw/README.md).
- `machine-types.svg` shows ten source-backed type boxes and the rulebook vocabulary note in the status-and-effects component guide — [How a part works](../../docs/architecture/components/rulebook-dnd5e-status-effects.md#how-a-part-works).

## Decided

- An architecture drawing is drawn from the code and checked by a test · options: hand-drawn SVG, mermaid · because: a drawing kept by memory drifts and is trusted anyway · [rpg-project#1805](https://github.com/KirkDiggler/rpg-project/issues/1805)

## Found

- The effects `machineVocabulary` registers 14 beats and 14 facts with `holder` as the selector; no publisher-coverage test asserts that every registered beat has a publisher — [base vocabulary](https://github.com/KirkDiggler/rpg-toolkit/blob/775d3510e347c5d931a4f8165b3e3a435eefadcb/rulebooks/dnd5e/effects/vocabulary.go#L131-L255).
- `PartDeclaration` uses `generic.KindName`, `*generic.Amount` and `generic.EndScope`; all the reference fields remain and no box needs resizing — [base declaration](https://github.com/KirkDiggler/rpg-toolkit/blob/775d3510e347c5d931a4f8165b3e3a435eefadcb/rulebooks/dnd5e/effects/parts.go#L26-L33).
- A misspelled `Recipe.States` made the drift test red with the present fields, the drawing source and the regeneration command — [actual diagnostic](../../docs/architecture/draw/README.md#check-for-drift).

## Mistaken

- The first note test inadvertently pinned CSS property order; the dashed-note distinction was already present, and the assertion passed after aligning the declaration order without changing rendering — [box-kind test](../../docs/architecture/draw/figure_test.go).
