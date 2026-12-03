# Run — 2026-12-03 — A row hands a held thing over

Slice [rpg-project#1496](https://github.com/KirkDiggler/rpg-project/issues/1496) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `b57ffd01` (encounter `v0.300.0`).

## Shipped

- A row's `give: { prop, to: speaker }` and `take: { prop }` hand a held thing from one living party to the other; the line requires that whoever hands it over holds it — [rpg-project#1496](https://github.com/KirkDiggler/rpg-project/issues/1496).
- `TriggerSpokenToHolds`, `Consequence.Prop`, `TakeGrant.Prop`; the `held` beat gains `from`, left out when empty; the read-back says both statements — [rpg-project#1496](https://github.com/KirkDiggler/rpg-project/issues/1496).

## Decided

- A hand-over writes the one fact a transfer writes (`holdProp`, cause "handed"), no held mark, because the thing is already off the floor; the beat has its own writer so a pick-up's bytes cannot move — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1496).
- A landing for a line whose requirement stopped holding is refused by the door that already weighs it (`lineDoor`, or `lineSite` for a felled creature); nothing new was built for it — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1496).
- A prop's own line may not hand a thing over or ask who a creature holds, refused at construction — [rpg-project#1496](https://github.com/KirkDiggler/rpg-project/issues/1496).

## Found

- The session must decode the `held` beat's `from` if it wants to say whose it was; its decode is a plain struct, so the extra key is tolerated today — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1496).
- The disk filled mid-run from the Go build cache (75 GB) and truncated a half-written file; the cache was pruned of entries older than ten hours and the file repaired before any test ran.

## Mistaken

- The first draft of the same-prop conflict test edited a line that had no give, so it could not have conflicted; it was corrected before the code was written.
