# Run — 2026-12-03 — Table games S2 tableplay

Slice [rpg-project#1467](https://github.com/KirkDiggler/rpg-project/issues/1467) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`28bdd597`](https://github.com/KirkDiggler/rpg-toolkit/commit/28bdd597), on S1's pushed head [`9e489ab3`](https://github.com/KirkDiggler/rpg-toolkit/commit/9e489ab3ac92aaadd46b0938b0e3a57262e4fa0e).

## Shipped

- `rulebooks/dnd5e/tableplay`: `NewSitting`, `Sit`, `Leave`, `SitOut`, `Deal`, `Roll`, `Keep`, `ViewOf`, the guard keep rule, thirteen step kinds and eleven sentinels, with a full hand of Lady's Favor in its tests — [https://github.com/KirkDiggler/rpg-toolkit/pull/2718](https://github.com/KirkDiggler/rpg-toolkit/pull/2718).
- `core` moves v0.12.0 to v0.12.2 for the module, the cost of pinning the leaf — [https://github.com/KirkDiggler/rpg-toolkit/pull/2718](https://github.com/KirkDiggler/rpg-toolkit/pull/2718).

## Decided

- A step's view is built once after each leaf call and each step holds its own copy, because the issue says steps from one call share one view but no slice — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1467).
- `Roll` asks the roller before the leaf refuses a second roll, because the issue lists `RollN` then leaf `Roll` — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1467).
- A voided hand is counted in `Hands` before the snapshot, so the view after the leaf call is consistent; the issue says only that a void counts — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1467).
- `SitOut` to the state already held returns the caller's data copied as it came, with no table reload, because the issue asks for no change — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1467).

## Found

- Every Rests-on fact held at build time; `origin/main` had moved from `60b3cc32` to `28bdd597` — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1467#issuecomment-7363298295).
- A leaf `Keep` that does not finish the seat emits no `TurnStarted`, so a partial player keep yields a `kept` step and no `turn` — [leaf Keep](https://github.com/KirkDiggler/rpg-toolkit/pull/2718).
- A void cannot happen through `Leave` today, since guards never leave and a lone remaining seat folds to ready, so the voided path is reached only by hand-built data — [https://github.com/KirkDiggler/rpg-toolkit/pull/2718](https://github.com/KirkDiggler/rpg-toolkit/pull/2718).

## Mistaken

- My first conservation test named a carry case but all three seats tied, so carry stayed 0; the test now scripts a losing guard and asserts carry 1 — [https://github.com/KirkDiggler/rpg-toolkit/pull/2718](https://github.com/KirkDiggler/rpg-toolkit/pull/2718).
