# Run — 2026-12-10 — Status and effects S-turn-end the save a held status asks for at a turn's end is rolled

Slice [rpg-project#1695](https://github.com/KirkDiggler/rpg-project/issues/1695) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`57a94958`](https://github.com/KirkDiggler/rpg-toolkit/commit/57a94958).

## Shipped

- At a `TurnEnded` crossing the boundary publishes `TurnEndChecksTopic` after the turn's end and rolls each save asked with the real saving throw; `BoundaryInput.Roller` is optional and `BoundaryOutcome.FollowUps` records the rolls — [rpg-project#1695](https://github.com/KirkDiggler/rpg-project/issues/1695).

## Decided

- Each question is one save machine and then the consequence that applies, not a contest, because a contest delivers its removal on a failure only and this removal is on a success — [rpg-project#1695](https://github.com/KirkDiggler/rpg-project/issues/1695).
- The checks come after the turn's end at the same crossing, so a count that runs out there ends its giving before anything is asked — [rpg-project#1404 call 70](https://github.com/KirkDiggler/rpg-project/issues/1404).
- Every question is refused before the first is rolled (no roller, no owner, an unsaid reason), so what can be known up front is refused before anything rolls — [rpg-project#1695](https://github.com/KirkDiggler/rpg-project/issues/1695).
- The rolls are on the boundary's outcome only and `followUpsOf` gets no boundary arm, so the concentration telling never reads them — [rpg-project#1695](https://github.com/KirkDiggler/rpg-project/issues/1695).

## Found

- The pin from rulebooks/dnd5e v0.283.9 to v0.296.0 alone changes no answer in this module and moves mechanics/effects v0.8.0 to v0.9.0 with it — [rpg-project#1695](https://github.com/KirkDiggler/rpg-project/issues/1695).
- The save machine refuses a posing save by name when requested without a pause handler, which is what makes the roll automatic — [rpg-project#1695](https://github.com/KirkDiggler/rpg-project/issues/1695).

## Mistaken

- None observed.
