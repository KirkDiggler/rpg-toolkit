# Run — 2026-12-10 — Base game S24e, the last toolkit step: `play/tablegame` is deleted

Story [rpg-project#1682](https://github.com/KirkDiggler/rpg-project/issues/1682).

## Shipped

- `play/tablegame` is removed with its docs, README row, knowledge-map node and the dnd5e and session `go.mod` requires; its design note is marked retired and names `play/pieces` and `play/game`.
- The hand engine's parity test with the old package is now a golden: `rulebooks/dnd5e/tableplay/internal/handplay/golden_hands_test.go` replays the six scripted hands (`testdata/hands.golden.json`) and the 110 seeded hands (`testdata/seeded-hands.golden.json`), recorded from main while the parity held.

## Decided

- The button rule the old package gave the parity test is one seat on per hand opened (checked against the six hands and all 110 seeds before it was kept).
- The session golden strips only a `game` that holds an `id` (the definition) and `facts`; the saved hand's own `game` is compared.
