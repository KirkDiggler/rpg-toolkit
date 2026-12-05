# Run — 2026-12-05 — a state names the list an ask is answered from

Slice of ruling 20 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851) (an NPC's style at a game table is a state of his own machine), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). PR 1 of two; the encounter reads it in PR 2.

## Shipped

- `State.Answers map[string]string` (`answers`, omitted when empty): "asked key K while in this state, roll list L". The machine carries it and decides nothing with it; `Step` and every guard are unchanged.
- Compile refuses an answer naming no key or no list (`ErrBadState`, at the state).

## Decided

- A key the state does not name is answered from the list of the same name, as before; this module knows no key or list word: both are the host's.
- Every recipe written without `answers` marshals byte for byte as it did (`omitzero,omitempty`).
- Recipes are copied by JSON round trip in the composer and the encounter, so the map is its own on each copy; a test pins it.

## Found

- json/v2's `omitzero` alone writes an empty non-nil map as `{}`; `omitempty` beside it omits it.

## Mistaken

- none observed
