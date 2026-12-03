# Run — 2026-12-03 — table games S3: a game and a table in a site, and a table step recorded

Slice [rpg-project#1468](https://github.com/KirkDiggler/rpg-project/issues/1468) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`a355db91`](https://github.com/KirkDiggler/rpg-toolkit/commit/a355db91).

One line per entry.

## Shipped

- A single-room site declares root `games:` and `gameTables:`; they compile to `Compiled.GameTables`, each table with its game folded in and each seat's member id read off the placed creature — [rpg-project#1468](https://github.com/KirkDiggler/rpg-project/issues/1468).
- `RecordTrain` accepts `OutcomeTableStep` carrying `TableStepDetail` and writes a `table_step` beat (`BeatTableStep`); the detail is never read — [rpg-project#1468](https://github.com/KirkDiggler/rpg-project/issues/1468).

## Decided

- A `games:` entry no table uses is allowed, as an unused bundle is — [rpg-project#1468](https://github.com/KirkDiggler/rpg-project/issues/1468).
- `stake` and `purse` are judged by `CoinsRefusal` as a test of shape only; the refusal names the key at hand, never `coins:` — [rpg-project#1468](https://github.com/KirkDiggler/rpg-project/issues/1468).
- The read-back lists `games` and `gameTables` as not yet said; the studio round-trip is a later web slice — [rpg-project#1468](https://github.com/KirkDiggler/rpg-project/issues/1468).

## Found

- The castle's content hash moves with the new `Compiled.GameTables` field though its file does not; the edit note's old value is `2f4d5a15...`, not the value the brief quoted, because another lane moved it first — [rpg-project#1468](https://github.com/KirkDiggler/rpg-project/issues/1468).

## Mistaken

- none observed — [rpg-project#1468](https://github.com/KirkDiggler/rpg-project/issues/1468).
