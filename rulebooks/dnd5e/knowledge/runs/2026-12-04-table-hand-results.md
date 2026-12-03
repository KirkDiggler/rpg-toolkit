# Run — 2026-12-04 — Table games S11 R1 tableplay keeps hand results

Slice R1 of [rpg-project#1513](https://github.com/KirkDiggler/rpg-project/issues/1513), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`fc17e195`](https://github.com/KirkDiggler/rpg-toolkit/commit/fc17e195).

## Shipped

- `SittingData.Results` keeps the last `maxResults` (20) settled or voided hands, newest first; `View.Last` shows the newest while no hand is open; `ViewOf` also carries the whole list as `View.Past`, and a step's view never does — [https://github.com/KirkDiggler/rpg-project/issues/1513](https://github.com/KirkDiggler/rpg-project/issues/1513).

## Decided

- `maxResults` is a constant marked as the lead's placeholder, not an author setting (D3) — [https://github.com/KirkDiggler/rpg-project/issues/1513](https://github.com/KirkDiggler/rpg-project/issues/1513).
- A void's result is counted inside `record`, before the snapshot, with the pot and the carry both the leaf's `HandVoided` amount — [https://github.com/KirkDiggler/rpg-project/issues/1513](https://github.com/KirkDiggler/rpg-project/issues/1513).
- The three-way-tie test seeds `Table.Carry` on the data to reach a 61 cp pot, since the stake alone cannot leave a carry at that table — [https://github.com/KirkDiggler/rpg-project/issues/1513](https://github.com/KirkDiggler/rpg-project/issues/1513).

## Found

- A void cannot be reached through the verbs, because a hand with one seat in is ready and settles at once; the void test builds a one-seat hand in the data and has its seat leave — [https://github.com/KirkDiggler/rpg-project/issues/1513](https://github.com/KirkDiggler/rpg-project/issues/1513).
- No existing tableplay test asserted a whole post-settle view or step, so none needed updating; `TestSittingRoundTrip` gained a settled hand — [https://github.com/KirkDiggler/rpg-project/issues/1513](https://github.com/KirkDiggler/rpg-project/issues/1513).

## Mistaken

- none observed — [https://github.com/KirkDiggler/rpg-project/issues/1513](https://github.com/KirkDiggler/rpg-project/issues/1513).
