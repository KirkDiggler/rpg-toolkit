# Run — 2026-12-05 — Table games a guard's way of playing has a name (tableplay)

Slice [rpg-project#1557](https://github.com/KirkDiggler/rpg-project/issues/1557) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`06cc2e24`](https://github.com/KirkDiggler/rpg-toolkit/commit/06cc2e24).

## Shipped

- `Way` with `WayBestTwo`, `WayCareful` and `WayReckless`, `Ways()`, the `Decider` seam with `WayAsk` and `DefaultDecider`, a `Decider` field on every verb that lets guards play on, and `ErrUnknownWay`. The table asks before each guard roll; nil is the default decider; nothing about how a hand plays changes — [https://github.com/KirkDiggler/rpg-project/issues/1557](https://github.com/KirkDiggler/rpg-project/issues/1557).

## Decided

- `best-two` is the old `guardPicks`; `careful` is the same rule over the best three distinct scores, so both share one `keepBest` — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1557).
- The five verbs that reach `finish` are `Deal`, `Keep`, `Leave`, `FoldSeat` and `Unseat`; each gains the `Decider` field — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1557).
- A name no way answers to is refused (`ErrUnknownWay`, naming the way and the guard) after the decider answers and before the roller is asked — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1557).
- The golden hand uses a seeded generator written in the test, because tableplay's own rule is no randomness outside the Roller — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1557).

## Found

- A hand of three guards and a player plays sixteen rolls and sixteen keeps to the settle on the seeded dice, and the file written before the change equals the hand after it, with a nil decider and with the default one — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1557).

## Mistaken

- Three of my first mutants did not compile or changed nothing (a no-op, an undeclared type, an unused import) and proved nothing until rewritten — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1557).
