# Run — 2026-12-12 — the encounter tells a save a status asked for

Slice [rpg-project#1747](https://github.com/KirkDiggler/rpg-project/issues/1747) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`9e722dd0a`](https://github.com/KirkDiggler/rpg-toolkit/commit/9e722dd0a30c13620d443be014c4199939e52e8a).

## Shipped

- `Encounter.TellSaved` records one existing `saved` payload per passed or failed save, with the saver as the actor and its member, sequence and audience returned in input order — [rpg-project#1747](https://github.com/KirkDiggler/rpg-project/issues/1747).
- The small sight fixture covers both outcomes, withheld delivery, the debug audience and payload, exact refusals, and batch order and validation — [rpg-project#1747](https://github.com/KirkDiggler/rpg-project/issues/1747).

## Decided

- A save the encounter is told shares the cast's saver and roll validation, retains the caller's verdict without imposing concentration's success requirement, and requires a source name without requiring a source ref — [rpg-project#1747](https://github.com/KirkDiggler/rpg-project/issues/1747).
- The same saver check runs before source naming in `TellSaved`, and its base tags match a cast's `{"tag":"outcome"}`; the payload's `saver` identifies the actor — [rpg-toolkit#3019](https://github.com/KirkDiggler/rpg-toolkit/pull/3019).
- The audience is `TellEnded`'s `audienceOf` applied to the saver, not the roster; changing who can be told later is outside this slice — [rpg-project#1747](https://github.com/KirkDiggler/rpg-project/issues/1747).

## Found

- `Story` delegates to the audience-filtering `SliceFor` without a cast requirement; in the fixture both Alice and Bob read Alice's standalone save, Billy reads only his own, and `ReadRecord` retains Alice's save with `[alice, bob]` — [Story at base](https://github.com/KirkDiggler/rpg-toolkit/blob/9e722dd0a30c13620d443be014c4199939e52e8a/rulebooks/dnd5e/encounter/encounter.go#L1626-L1635).
- The existing session fold retains the roll even with no cast open by making a `CastAct` fallback with the source and the saver as the result target, but no caster; there is no dedicated status-save row in this slice — [savedPiece at base](https://github.com/KirkDiggler/rpg-toolkit/blob/9e722dd0a30c13620d443be014c4199939e52e8a/rulebooks/dnd5e/session/act_family.go#L628-L662).

- `TellSaved` leaves correlation unset on append. When an act is open, `appendBeat` stamps the current act ID into both the saved beat's `Correlation` and its `ActTag`; when none is open, the correlation stays empty — [appendBeat](https://github.com/KirkDiggler/rpg-toolkit/blob/9e722dd0a30c13620d443be014c4199939e52e8a/rulebooks/dnd5e/encounter/encounter.go#L675-L692).

## Mistaken

- The dispatch initially named `resolution` as the only writable module; checking against the issue exposed the conflict before any edits, and the lead confirmed `encounter` as the sole scope — [rpg-project#1747](https://github.com/KirkDiggler/rpg-project/issues/1747).
- The first refusal tests only supplied one invalid field, so they missed the source-name check masking a missing or unknown saver. Both dual-invalid inputs now pin the saver refusal — [rpg-toolkit#3019](https://github.com/KirkDiggler/rpg-toolkit/pull/3019).
- The original batch chose two savers with identical watchers, so reusing the first audience survived. With Alice and Billy, the mutant records `[alice, bob]` where Billy's beat requires `[billy]` — [rpg-toolkit#3019](https://github.com/KirkDiggler/rpg-toolkit/pull/3019).
- The original standalone-record test asserted empty correlation without a positive control and pinned an extra actor tag with no reader. The test now asserts the cast's existing outcome tags and the code path documents correlation — [rpg-toolkit#3019](https://github.com/KirkDiggler/rpg-toolkit/pull/3019).
