# Run — 2026-12-12 — Status and effects wiring: the resolution hands back the saves to tell

Slice [rpg-project#1752](https://github.com/KirkDiggler/rpg-project/issues/1752) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`6254ed71c`](https://github.com/KirkDiggler/rpg-toolkit/commit/6254ed71c0c3039e656246246aefc8b3cf16035b).

## Shipped

- `SaveToTell` and `Saved` give the caller one ready-to-tell list; ten red-to-green cases cover hit and turn-end verdicts, concentration exclusion and conversion, and once-only reporting through cast, sequence, movement and retaliation — [work PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fthe-resolution-hands-back-saves-to-tell).
- The resolution README names both placements and explains why concentration is excluded — [work PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fthe-resolution-hands-back-saves-to-tell).

## Decided

- Use `SaveToTell{Source encounter.SpellIdentity, Save encounter.CastSave}` with the existing `castSave` converter, rather than a new conversion or a pin move, because the pinned encounter has both component types — [rpg-project#1752](https://github.com/KirkDiggler/rpg-project/issues/1752).
- Put `Saved` beside `Ended` on `Output`, or on `BoundaryOutcome` instead when resolving a boundary, because the same result that tells the endings also tells the rolls — [rpg-project#1752](https://github.com/KirkDiggler/rpg-project/issues/1752).
- Collect each follow-up once at `answerSave`, in roll order and irrespective of its verdict, rather than reading overlapping nested and flattened lists; keep raw `FollowUps` unchanged and exclude concentration by trigger because its roll already travels as a check or inside a break — [rpg-project#1752](https://github.com/KirkDiggler/rpg-project/issues/1752).

## Found

- Damage and turn-end follow-ups are both recorded by `answerSave`; sequence flattening carries the strikes' direct follow-ups, but a retaliation's follow-ups remain under its contest, so reading only the sequence's flat list would not cover that nesting — [work PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fthe-resolution-hands-back-saves-to-tell).

## Mistaken

- The first red run was stopped by an unused test import; after removing it, all ten cases reached the intended missing-list failure on unchanged production code — [work PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fthe-resolution-hands-back-saves-to-tell).
