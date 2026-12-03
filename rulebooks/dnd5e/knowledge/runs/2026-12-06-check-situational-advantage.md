# Run — 2026-12-06 — Table games S8 check situational advantage (checks)

Slice [rpg-project#1508](https://github.com/KirkDiggler/rpg-project/issues/1508) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`5c8f80bd`](https://github.com/KirkDiggler/rpg-toolkit/commit/5c8f80bd).

## Shipped

- `checks.AbilityCheckInput` gains `Granted` and `Imposed`, named situational sources seeded onto the chain event before it fires, so they meet the chain's sources by the existing cancel rule and are recorded by name in the keep — [https://github.com/KirkDiggler/rpg-project/issues/1508](https://github.com/KirkDiggler/rpg-project/issues/1508).

## Decided

- The caller's sources are cloned (slice and refs) before they join the event, so a subscriber that edits the event never edits the caller's input; the caller's sources come first in each list — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1508).
- No flag and no new ref: the input is named sources, because a keep record names the rules that met — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1508).

## Found

- Every Rests-on fact held; the checks helpers are suite methods (`s.stealthInput`), not package functions — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1508#issuecomment-7374946031).

## Mistaken

- none observed — [https://github.com/KirkDiggler/rpg-project/issues/1508](https://github.com/KirkDiggler/rpg-project/issues/1508).
