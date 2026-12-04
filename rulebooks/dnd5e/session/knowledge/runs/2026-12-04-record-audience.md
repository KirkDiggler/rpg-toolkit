# Run — 2026-12-04 — Table games the record read carries each entry's audience and the typed table step (session)

Slice: PR 1 of [rpg-project#1529](https://github.com/KirkDiggler/rpg-project/issues/1529), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`bd5fcea8`](https://github.com/KirkDiggler/rpg-toolkit/commit/bd5fcea8).

## Shipped

- `RecordEvent.Audience []string`, copied from the entry's roster: empty is the record only, an entry told to the table names every member at it — [https://github.com/KirkDiggler/rpg-project/issues/1529](https://github.com/KirkDiggler/rpg-project/issues/1529).
- `TableStepOfRecord(fields json.RawMessage) (TableStepAct, error)`, the one decode of a `table_step` row that the act path and the record read both use — [https://github.com/KirkDiggler/rpg-project/issues/1529](https://github.com/KirkDiggler/rpg-project/issues/1529).

## Decided

- The audience is the entry's own roster, guards included, so an entry told to the table lists the monsters at it as well as the players — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1529).
- A row it cannot decode is an error naming the step's kind and returns a zero step beside it, never a blank one with no error — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1529).
- `TestRecordEventCarriesNoSeq`'s field list gains `Audience`, with the argument in its comment, because the pin asks a new field to be argued for there — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1529).
- The player paths are pinned by a hash of one hand's moves, acts and table reads (ordering keys numbered), written on the code before the change — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1529).

## Found

- A member's acts equal the table entries whose audience names her only when the party and the table share nothing; at the default dial a friend also holds a shareable spotted step — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1529).

## Mistaken

- My first comparison of the two paths ran on a site that shares by default, so a friend's acts held a step her audience did not name; it now runs on an `own` site — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1529).
