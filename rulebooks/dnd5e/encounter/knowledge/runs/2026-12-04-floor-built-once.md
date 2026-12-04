# Run — 2026-12-04 — keep cast S3 floor built once

Slice [rpg-project#1543](https://github.com/KirkDiggler/rpg-project/issues/1543) of story [rpg-project#1531](https://github.com/KirkDiggler/rpg-project/issues/1531). Base: `rpg-toolkit` `main` at [`38aaf395`](https://github.com/KirkDiggler/rpg-toolkit/commit/38aaf395).

## Shipped

- Compiling a single-room site builds the floor, vocabulary, doors, topics, values and props once into a `behaviorSite` passed to every binding; the floor is built 5 times for 2 or 20 creatures (was 10 and 64) — [rpg-project#1543](https://github.com/KirkDiggler/rpg-project/issues/1543).

## Decided

- `newBehaviorSite` is built before the creature loop in the compiler, as the issue's step e orders; a vocabulary error for a site with no creatures already returned (validateSingleRoom runs first), so the compile path's new error branch is not reached — [rpg-project#1543](https://github.com/KirkDiggler/rpg-project/issues/1543).
- The definitions loop in `behaviorSourceValues` keeps its per-definition `roomPropIDs`, because the site is built after that loop to keep error order, as step d allows — [rpg-project#1543](https://github.com/KirkDiggler/rpg-project/issues/1543).

## Found

- With zero behaviours bound, 2 creatures cost 10 floor builds and 20 cost 64: the rest is per-faction and validation builds outside this slice — [rpg-project#1543](https://github.com/KirkDiggler/rpg-project/issues/1543).

## Mistaken

none observed — [rpg-project#1543](https://github.com/KirkDiggler/rpg-project/issues/1543).
