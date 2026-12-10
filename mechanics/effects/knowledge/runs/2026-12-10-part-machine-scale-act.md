# Run — 2026-12-10 — Status and effects as one definition: the part machine scales a number

Slice [rpg-project#1684](https://github.com/KirkDiggler/rpg-project/issues/1684) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`3688a990`](https://github.com/KirkDiggler/rpg-toolkit/commit/3688a990).

## Shipped

- The `scale` act beside `set` and `add`: a declared integer times a whole ratio, rounding always said, staged and committed in order — [rpg-project#1684](https://github.com/KirkDiggler/rpg-project/issues/1684).

## Decided

- Halving is `times 1, over 2`, not a "halve" word; one general ratio act — [rpg-project#1684](https://github.com/KirkDiggler/rpg-project/issues/1684).
- `round` is required and is `down` or `up`, with no default — [rpg-project#1404 call 65](https://github.com/KirkDiggler/rpg-project/issues/1404).
- A negative value scales by the same arithmetic: down is toward negative infinity, up toward positive — [rpg-project#1684](https://github.com/KirkDiggler/rpg-project/issues/1684).

## Found

- `add`'s overflow test never leaves a scale written before a refusal visible; a scale followed by a refused `add` is the case that fails when a scale writes straight to the bag — [rpg-project#1684](https://github.com/KirkDiggler/rpg-project/issues/1684).

## Mistaken

- none observed — [rpg-project#1684](https://github.com/KirkDiggler/rpg-project/issues/1684).
