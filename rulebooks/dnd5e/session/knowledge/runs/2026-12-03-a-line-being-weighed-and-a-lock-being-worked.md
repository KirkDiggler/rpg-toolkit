# Run — 2026-12-03 — a line being weighed and a lock being worked are refused

Slice [rpg-project#1443](https://github.com/KirkDiggler/rpg-project/issues/1443) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`51d7b25d`](https://github.com/KirkDiggler/rpg-toolkit/commit/51d7b25d).

## Shipped

- The session pins encounter `v0.293.0` (was `v0.291.2`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [rpg-project#1443](https://github.com/KirkDiggler/rpg-project/issues/1443).
- `ErrLineWeighed` and `ErrLockWorked`, each kept as a refusal with the encounter's sentence (`translate` arms; a `weighedError` detail) — [rpg-project#1443](https://github.com/KirkDiggler/rpg-project/issues/1443).
- `Manager.Unlock` asks `LockWorkedBy` after the held door and refuses a worked lock before any roll; `Manager.Doors` sets `Door.WorkedBy` — [rpg-project#1443](https://github.com/KirkDiggler/rpg-project/issues/1443).
- Nine new tests (`weighed_line_test.go`, `worked_lock_test.go`) and three cut down — [rpg-project#1443](https://github.com/KirkDiggler/rpg-project/issues/1443).

## Decided

- `social` asks the encounter's `ChooseOption` when the offer read finds the line absent, and returns only `ErrLineWeighed` from it: the session's own offer read came before the door, so the sentence never arrived — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1443#issuecomment-7338004965).
- `Unlock` builds its own sentence for a worked lock from the member's name, as the encounter does, because it refuses before the encounter is asked to land — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1443#issuecomment-7338004965).
- The three tests that had a second member say the first member's own line say the other line — [failing-test comment](https://github.com/KirkDiggler/rpg-project/issues/1443#issuecomment-7338051061).

## Found

- With the pin moved and nothing else changed, a second member saying a weighed line met the session's own `ErrNoOption`, never the encounter's refusal — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1443#issuecomment-7338004965).
- Without the session's `LockWorkedBy` call a worked lock is still refused (by the encounter's `Unlock`), but only after the check has been rolled; the die count is what tells them apart — [rpg-project#1443](https://github.com/KirkDiggler/rpg-project/issues/1443).

## Mistaken

- The first version of the lock test could not tell the session's early refusal from the encounter's late one; it now counts the dice — [rpg-project#1443](https://github.com/KirkDiggler/rpg-project/issues/1443).
