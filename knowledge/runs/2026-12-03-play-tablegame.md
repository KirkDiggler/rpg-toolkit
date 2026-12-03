# Run — 2026-12-03 — Table games S1 play/tablegame

Slice [rpg-project#1459](https://github.com/KirkDiggler/rpg-project/issues/1459) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`661ef406`](https://github.com/KirkDiggler/rpg-toolkit/commit/661ef4063ca406924594490edb0e20df32ad5288).

## Shipped

- `play/tablegame`: Rules, Table verbs, queries, persistence, 21 sentinels, 14 milestone kinds, and the named tests with Lady's Favor end to end — [rpg-project#1459](https://github.com/KirkDiggler/rpg-project/issues/1459).
- README, both maps and the overview list the fifth leaf — [rpg-project#1459](https://github.com/KirkDiggler/rpg-project/issues/1459).

## Decided

- Internal state is an unexported `hand` with seats in play order and an `active` index; slices handed out are copies and empty ones are nil, because the issue left the representation to the builder — [rpg-project#1459](https://github.com/KirkDiggler/rpg-project/issues/1459).
- The constructor is `New(*NewInput)` returning `(*Table, error)`, so the nil guard of R3 applies to it as to every Input-taking function — [rpg-project#1459](https://github.com/KirkDiggler/rpg-project/issues/1459).
- The next seat to act is the first not-done seat from the following position, wrapping; in states a verb can produce this is the next seat in play order — [rpg-project#1459](https://github.com/KirkDiggler/rpg-project/issues/1459).
- Verbs check in the order the contract lists their errors, so the first listed error wins when several apply — [rpg-project#1459](https://github.com/KirkDiggler/rpg-project/issues/1459).

## Found

- F1 held: `ls play` also prints the non-leaf `knowledge` directory beside the four leaves, which the rests-on comment noted — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1459#issuecomment-7361058279).
- LoadTable accepts a carry above 0 under an open hand, which no verb produces — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1459#issuecomment-7361215678).
- The contract does not say whether Fold from an already-ready hand repeats HandReady — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1459#issuecomment-7361216207).

## Mistaken

- The first TestButton draft carried a leftover helper that did nothing; it was rewritten before the first commit — [rpg-project#1459](https://github.com/KirkDiggler/rpg-project/issues/1459).
