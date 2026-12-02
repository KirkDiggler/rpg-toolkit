# Run — 2026-12-02 — a lock being worked is not offered again

Slice [rpg-project#1441](https://github.com/KirkDiggler/rpg-project/issues/1441) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`97a934ab`](https://github.com/KirkDiggler/rpg-toolkit/commit/97a934ab).

One line per entry.

## Shipped

- While a roll waits on an Unlock of a door, another member is refused the Unlock (`ErrLockWorked`) and a second window on the same lock is refused; one function, `lockWorkedBy`, answers `Unlock`, `RecordRollWindow` and the host's offer `LockWorkedBy` — [rpg-project#1441](https://github.com/KirkDiggler/rpg-project/issues/1441).
- A checked thing done reads "While its roll waits, it is not offered again at this thing, and doing it is refused."; a locked door's read-back says the lock rule — [rpg-project#1441](https://github.com/KirkDiggler/rpg-project/issues/1441).

## Decided

- The encounter has no list of offered Unlocks, so the offer is an exported read, `LockWorkedBy`, shaped like `DoorHeldFor` without its reach, and the host asks it where it asks `DoorHeldFor` — [facts](https://github.com/KirkDiggler/rpg-project/issues/1441#issuecomment-7337458503).
- The lock check sits after the held door's own refusal and before the lock is read, so a held door keeps its refusal first — [facts](https://github.com/KirkDiggler/rpg-project/issues/1441#issuecomment-7337458503).
- No new field is stored: a lock is worked when an open record names the door and another member; a continuing window keeps it worked until the last closes — [facts](https://github.com/KirkDiggler/rpg-project/issues/1441#issuecomment-7337458503).
- The read-back test reads the castle's statements (the altar's `examine`, the locked doors) because the castle read-back is built once for the package and carries the only checked thing done — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1441#issuecomment-7337566288).

## Found

- No verb other than `Unlock` can change a locked door: `OpenDoor` and `CloseDoor` refuse a locked one and the module has no lock or key verb — [facts](https://github.com/KirkDiggler/rpg-project/issues/1441#issuecomment-7337458503).
- The only existing test that reached a second member's unlock while a window waited was my own landing test, repaired by opening the door directly — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1441#issuecomment-7337566288).

## Mistaken

- The first lock fixture put the guard behind a locked door, so the line window could not be recorded (the target could not see the speaker); the guard stands on the speakers' side — [rpg-project#1441](https://github.com/KirkDiggler/rpg-project/issues/1441).
