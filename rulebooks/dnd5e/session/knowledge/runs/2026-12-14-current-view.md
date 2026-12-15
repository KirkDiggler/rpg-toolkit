# Run — 2026-12-14 — Alive, not lagging: current observer view

Slice [#1800](https://github.com/KirkDiggler/rpg-project/issues/1800) of [#879](https://github.com/KirkDiggler/rpg-project/issues/879). Base: [toolkit main](https://github.com/KirkDiggler/rpg-toolkit/commit/3bec5176).

## Shipped

- `Where` and `View` share a read-only current load. `Knowledge` still loads the full world — [scope](https://github.com/KirkDiggler/rpg-project/issues/1800).

## Decided

- KirkDiggler chose observer views next on 2026-12-14. Share only the current load · options: share the entire verb setup or duplicate the loader · because: Where and View have distinct input refusals but need the same current pieces and read capabilities — [contract](https://github.com/KirkDiggler/rpg-project/issues/1800).

## Found

- Current and full hosts give equal views to both observers before, during and after loss of sight under both sharing policies; the old route made two full reads per comparison — [checks](https://github.com/KirkDiggler/rpg-project/issues/1800).

## Mistaken

- None observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1800).
