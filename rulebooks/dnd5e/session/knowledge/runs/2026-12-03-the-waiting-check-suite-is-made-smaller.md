# Run — 2026-12-03 — the waiting-check suite is made smaller

Slice [rpg-project#1478](https://github.com/KirkDiggler/rpg-project/issues/1478) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`4a4f3bf4`](https://github.com/KirkDiggler/rpg-toolkit/commit/4a4f3bf4).

## Shipped

- `TestWaitingCheckSuite` (51 methods behind one name) is five top-level suites by behaviour, every method and assertion kept; the shared helpers moved to `waitingCheckBase` — [rpg-project#1478](https://github.com/KirkDiggler/rpg-project/issues/1478).
- `TestCastleTheStrangersFactRidesWithHisWords` is two tests, one castle launch each — [rpg-project#1478](https://github.com/KirkDiggler/rpg-project/issues/1478).

## Decided

- The budget judges a top-level test as one number, so the suite is split by behaviour (the free-roam hold, the question in turn, a cast kept up on another sheet, a run closing with a question open, a line weighed or a lock worked); the castle test stays on the castle and is split into its two halves — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1478#issuecomment-7364008629).

## Found

- No method was slow: 51 launches of small sites summed behind one name, 10.3 s under `-race` locally against the 10 s line; after the split the slowest suite is 3.0 s and each castle half 3.5 s — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1478#issuecomment-7364008629).

## Mistaken

- none observed
