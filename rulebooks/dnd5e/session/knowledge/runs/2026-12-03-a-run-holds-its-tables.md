# Run — 2026-12-03 — a run holds its tables, and a player moves at one

Slice [rpg-project#1471](https://github.com/KirkDiggler/rpg-project/issues/1471) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`a355db91`](https://github.com/KirkDiggler/rpg-toolkit/commit/a355db91).

## Shipped

- `SessionData.Tables` holds each authored table's sitting, filled at `Launch` by `launchTables` from the compiled game tables; unreadable coins refuse the launch as `ErrUnknownContent`, a pay other than the pot, a `wins` other than low or high, or a seat naming no placed creature as `ErrInvalidWorld` — [rpg-project#1471](https://github.com/KirkDiggler/rpg-project/issues/1471).
- `Manager.TableMove` (sit, leave, sit_out, sit_in, deal, roll, keep) and `Manager.Tables`; coins move through the verb's one sheet store and every step is recorded as a `table_step` beat (`table_move.go`, `tables_read.go`).
- `TableStepAct` is a `FamilyAct` body decoded from `BeatTableStep`.
- `leaveTables` takes a leaver off every table at `Exit`, `End` and `departClosedRun` (no beats for a closed run).
- Nine session sentinels; `tableplay` and the leaf's sentinels join `innerSentinels`; `tableplay.SittingData`, `View` and `Step` join the boundary pins.

## Decided

- Sit's reach check is `refuseSpeakOutOfReach`, not `Interact`, which refuses a monster target — wave contract amendments, 2026-12-03.
- A refusal from `tableplay` is told with `%v`, so no inner sentinel is reachable from the host's error.

## Found

- Built on pushed-commit pins of S2 (`feat/tableplay`) and S3 (`feat/encounter-game-tables`); the PR stays a draft until they are tags.
