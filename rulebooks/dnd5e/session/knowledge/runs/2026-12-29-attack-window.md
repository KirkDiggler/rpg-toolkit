# Run — 2026-12-29 — Original dice in paused attacks

Slice [rpg-toolkit#3118](https://github.com/KirkDiggler/rpg-toolkit/issues/3118) of [rpg-project#1933](https://github.com/KirkDiggler/rpg-project/issues/1933). Base: [main](https://github.com/KirkDiggler/rpg-toolkit/commit/61042d4bd).

## Shipped

- Carry the paused attack calculation to the opening record and verify both answers on both seats, including reload — [#3141](https://github.com/KirkDiggler/rpg-toolkit/pull/3141).

## Decided

- Preserve the original ordered terms as a prefix, without disclosing the eventual verdict or contribution during the choice — [contract](https://github.com/KirkDiggler/rpg-project/issues/1933#issuecomment-8046647378).

## Found

- The existing record and client shape already accept the calculation. The API consumer checks the original and final terms on both seats — [#1416](https://github.com/KirkDiggler/rpg-api/pull/1416).

## Mistaken

- The paused attack previously carried the total but omitted the calculation available at the call site — [opening evidence](https://github.com/KirkDiggler/rpg-toolkit/issues/3118).
