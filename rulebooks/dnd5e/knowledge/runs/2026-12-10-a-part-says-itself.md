# Run — 2026-12-10 — a part says itself in plain words

[rpg-project#1672](https://github.com/KirkDiggler/rpg-project/issues/1672), part of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Module `rulebooks/dnd5e`.

## Shipped

- `effects.SayPart`: one function for every registered part kind. For a bound part and its saved state it says what the part does while held, what it ends the status on, and what it has left. A test walks the one kind registration and fails for a kind with no words.
- `conditions.DescribeConditionOutput` gains `Does`, `Ends` and `Left`, filled from the held record's parts in the parts' own order. `Display` is unchanged.
- The story bench reads a held status from those fields; the seven stories were regenerated and read.

## Found

- One giving is two held records on the holder. The coordinator carries the ending parts (`Ends`, `Left`); the recipient carries the changing parts (`Does`). A reader describes both and joins them by name.
- The part's words cannot be built from the author's word table: `status` imports `effects`. A test in `status` holds the two together, so the sentence of an author's row and of the bound part stay the same.
- The ending's reason ("duration") is saved and read above this module, so it is not changed here.

## Mistaken

- none observed.
