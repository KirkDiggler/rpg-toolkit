# Run — 2026-12-15 — Alive, not lagging: current tables

Slice [#1810](https://github.com/KirkDiggler/rpg-project/issues/1810) of [#879](https://github.com/KirkDiggler/rpg-project/issues/879). Base: [toolkit main](https://github.com/KirkDiggler/rpg-toolkit/commit/63497993).

## Shipped

- `Tables` reads current pieces without requesting the retained story when the host supports it — [scope](https://github.com/KirkDiggler/rpg-project/issues/1810).

## Decided

- Change only the encounter load · options: bypass the encounter for an empty list or always validate membership against the current encounter · because: an empty list cannot authorize an absent member, and a visible sitting still requires sight and clock checks — [contract](https://github.com/KirkDiggler/rpg-project/issues/1810).

## Found

- Both viewers' complete answers with a roll under the cup match the full read. The old route fetched history twice. An old sitting alongside a valid one still reports its refusal — [checks](https://github.com/KirkDiggler/rpg-project/issues/1810).

## Mistaken

- None observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1810).
