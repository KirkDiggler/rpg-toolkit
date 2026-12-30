# Run — 2026-12-30 — Player bodies S1

[Storage #1973](https://github.com/KirkDiggler/rpg-project/issues/1973) of [Player bodies #1971](https://github.com/KirkDiggler/rpg-project/issues/1971). Base: `main` at [`66f16c4e6`](https://github.com/KirkDiggler/rpg-toolkit/commit/66f16c4e6).

## Shipped

- Character customization carries an optional body reference through draft and sheet serialization — [S1](https://github.com/KirkDiggler/rpg-project/issues/1973).

## Decided

- Body is a cosmetic value, not a race or character choice requirement. Kirk declined restrictions on hair or beards by body; an omitted reference preserves old looks — [direction](https://github.com/KirkDiggler/rpg-project/issues/1971).
- Use the same byte bound as style identifiers without consulting a provider catalog in the rulebook — [contract](https://github.com/KirkDiggler/rpg-project/issues/1973).

## Found

- The existing clone already copies scalar fields; the new regression exercises JSON through draft reload, finalization, strict and legacy character loads with a beard and explicit zero outfit color — [test scope](https://github.com/KirkDiggler/rpg-project/issues/1973).

## Mistaken

- None observed — [scope](https://github.com/KirkDiggler/rpg-project/issues/1973).
