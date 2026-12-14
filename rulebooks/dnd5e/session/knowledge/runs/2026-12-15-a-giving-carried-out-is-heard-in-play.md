# Run — 2026-12-15 — a giving carried out is heard in play

Slice [rpg-project#1796](https://github.com/KirkDiggler/rpg-project/issues/1796) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`0341641e826e9a100d3621c2fb5127723314a97c`](https://github.com/KirkDiggler/rpg-toolkit/commit/0341641e826e9a100d3621c2fb5127723314a97c).

## Shipped

- Pinned rules `v0.316.0` and resolution `v0.114.0`; both Antidote stories, the restarted same-round cups, and the count started by a cup that holds nothing go red to green without a session code change for call 103 — [rpg-project#1796](https://github.com/KirkDiggler/rpg-project/issues/1796).
- The landing refuses a scale that does not round down before changing any timer, consumes the count list after applying it, and distinguishes a non-site origin from a missing application record — [review of #3050](https://github.com/KirkDiggler/rpg-toolkit/pull/3050#issuecomment-7710696802).

## Decided

- The session takes call 103 by pins and proves it in play · options: none considered · because: the rule is built below and the session already lands what a giving ends — [rpg-project#1796](https://github.com/KirkDiggler/rpg-project/issues/1796).

## Found

- No other requirement or existing test assertion moved. Both suites passed with the new plays and pin-only production; the ignored-cup and first-mark controls still pass — [rpg-project#1796](https://github.com/KirkDiggler/rpg-project/issues/1796).
- A named timer armed after a scale already removed its application can still come due harmlessly or be cleared by a fresh giving; the encounter's announce still does not carry the verb's cancellation. Neither is changed here — [review of #3050](https://github.com/KirkDiggler/rpg-toolkit/pull/3050#issuecomment-7710696802).

## Mistaken

- The initial no-hold Coffee fixture omitted the required fades around its private `words`; adding those let the YAML site launch and exposed the expected missing named lapse on the base — [rpg-project#1796](https://github.com/KirkDiggler/rpg-project/issues/1796).
