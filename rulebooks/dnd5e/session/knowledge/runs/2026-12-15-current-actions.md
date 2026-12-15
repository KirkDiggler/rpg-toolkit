# Run — 2026-12-15 — Alive, not lagging: current turns and offers

Slice [#1804](https://github.com/KirkDiggler/rpg-project/issues/1804) of [#879](https://github.com/KirkDiggler/rpg-project/issues/879). Base: [toolkit main](https://github.com/KirkDiggler/rpg-toolkit/commit/775d3510).

## Shipped

- `Turn` and `Afford` can request current pieces without the retained story; selectors still go through full writes — [slice](https://github.com/KirkDiggler/rpg-project/issues/1804).

## Decided

- Keep the guard and offer compiler unchanged · options: memoize declarations or change only the input load · because: the current clock, sheets and window ledger decide what can be offered, and a selector belongs to its own window — [contract](https://github.com/KirkDiggler/rpg-project/issues/1804).

## Found

- The two-window test issued nine full reads before the change. A fresh selector still works through the full write path after the first is declined; reusing the first fails with `ErrNoWindow` — [proof](https://github.com/KirkDiggler/rpg-project/issues/1804).

## Mistaken

- The `AffordOutput` comment described an empty world-clock panel despite the existing free-roam offers; corrected alongside the read — [scope](https://github.com/KirkDiggler/rpg-project/issues/1804).
