# Run — 2026-12-16 — The resolution hands over a next-turn wait

Slice [rpg-project#1826](https://github.com/KirkDiggler/rpg-project/issues/1826) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`4f2709cf8`](https://github.com/KirkDiggler/rpg-toolkit/commit/4f2709cf8292b4a6ce66fedcd0f6593685bba27d).

## Shipped

- `Output.NextTurnsAwaited` carries the rules' member, application and part key in publication order, beside the unchanged `StatusRoundCountChanges` — [rpg-project#1826](https://github.com/KirkDiggler/rpg-project/issues/1826).

## Decided

- A status waiting for its holder's next turn is handed over on its own output list. An entry with a flag on `StatusRoundCountChanges` would change the list today's caller reads to arm counts without checking whether the member is in a fight — [rpg-project#1826](https://github.com/KirkDiggler/rpg-project/issues/1826).

## Found

- The two-receiver kept giving announces one wait on the giver's coordinator, which owns the next-turn part; the receivers' benefit records have no such part — [rpg-project#1826](https://github.com/KirkDiggler/rpg-project/issues/1826).
- `Resolve` assembles both lists; giving and obeying pass it through, boundaries use it directly, and rest and departure return separate outputs that carry neither list — [rpg-project#1826](https://github.com/KirkDiggler/rpg-project/issues/1826).
- The v0.317.0 pin changed only the rules requirement and its two checksum entries; no existing test failed on the pin alone, and no consumer arms a next-turn count — [rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803).

## Mistaken

- None observed — [rpg-project#1826](https://github.com/KirkDiggler/rpg-project/issues/1826).
