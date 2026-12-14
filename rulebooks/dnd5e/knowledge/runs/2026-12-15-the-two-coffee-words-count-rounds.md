# Run — 2026-12-15 — Status wiring S5: the two coffee words count rounds

Slice [rpg-project#1789](https://github.com/KirkDiggler/rpg-project/issues/1789) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`681cc8e1e344f9a6bd397e25001b1d003b7f9cac`](https://github.com/KirkDiggler/rpg-toolkit/commit/681cc8e1e344f9a6bd397e25001b1d003b7f9cac).

## Shipped

- `ends_after_given` accepts exactly one unit, turns or rounds; the round form begins its own named count on the recipient's giving beat and never ticks it itself — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).
- `rounds_halve_when_given` scales only the giver's unnamed count, has no effect when it has no count to halve, and leaves the turn forms and released words unchanged — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).
- The record publishes `StatusRoundCountChangedEvent`; `StatusLapsedEvent` routes by holder, application and count, with an optional cause for immediate expiry. Eight stories play the keeper of time and assert the messages and ending reasons — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).

## Decided

- A count in rounds is kept by the keeper of world time, and the rules tell it when one begins or is scaled · options: the status counts rounds on a new beat (a rest jumps hundreds of rounds and would wake every status each round); the caller inspects every held status after every giving (it would have to know which parts count) · because: the keeper of time already holds round counts as due rounds, and the rules already hand the caller what only the caller can do — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).
- The record uses `AssemblyChange.PartKey` and the part binding's interpretation of its committed snapshot · options: put triggering event details into the lifecycle or extend the separate mechanics module · because: only the part knows which committed change asks world time to act; repeat halving enters the same active state and still notifies once — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).
- A named round count ends with `rounds_after_given_<id>` · options: reuse the turn code or add a unit to its renderer · because: the renderer sees only the reason, so a separate reason says rounds without changing the turn words; immediate halving still says `given_<id>` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).

## Found

- `Words` can list allowed child keys and numeric bounds for an object, but it cannot express a choice of exactly one of two keys or the alternate read-back label; the release slice needs that studio contract — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).
- An unconfigured `lapse` still has no params and saves the same active empty bag; both turn forms retain their existing transcripts and stored shapes — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).

## Mistaken

- The brief initially reused the turn reason for the round lapse, but the reason-only formatter would say “turns”; the lead corrected the round code and preserved the turn controls — [slice](https://github.com/KirkDiggler/rpg-project/issues/1789).
