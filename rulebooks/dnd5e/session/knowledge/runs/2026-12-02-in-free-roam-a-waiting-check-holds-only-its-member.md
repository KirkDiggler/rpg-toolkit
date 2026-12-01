# Run — 2026-12-02 — in free roam a waiting check holds only the member it asks

Slice [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`b224c870`](https://github.com/KirkDiggler/rpg-toolkit/commit/b224c870).

## Shipped

- The freeze skips a check window asked of a member on the world clock (`freezesTable`, `tableFreezers`, `writeScope.frozen`), and the panel answers the frozen panel only to a member asked or when a window that freezes is open (`afford.go`) — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
- Design 4 on the encounter's `v0.284.0` doors: a check records its roll window with `For`, lands with `RollWindow`, and at every commit each open check window that has a record is asked `CheckRollWindow` (`waiting_rolls.go`); kept settles declined, unlandable is withdrawn, and every close is recorded with `CloseRollWindow` — [amendment on rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401#issuecomment-7328627783).
- The session pins encounter `v0.284.0` — [amendment on rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401#issuecomment-7328627783).
- Thirteen new tests in `waiting_check_test.go` (tests 1 to 13) — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).

## Decided

- The door's answer governs: an unplaced member is `kept`, as the encounter answers it, where the issue said closed with no verdict — [amendment on rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401#issuecomment-7328627783).
- A held door is asked with `DoorHeldFor` first, at the answer and at every commit, and never landed on — [amendment on rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401#issuecomment-7328627783).
- `BeatRollWindowClosed` is record-only in `act_family.go`: nothing reads it off a panel, so no act body is added — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
- `holdRemainingWindows` skips check windows: they are ended by their answer or the commit's pass, which records the close; closing them there would end a free-roam roll with no record — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
- `Reserve` is no longer called when posing: recording the window with `For` asks the same door and keeps the scene — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
- A window the build cannot read, or whose member is on no clock, still freezes (fail closed) — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).

## Found

- At `v0.283.0` the encounter kept no reservation, so a kept roll could not land once its speaker was out of reach or sight; `v0.284.0` answers it — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1401#issuecomment-7327793575).
- No existing test fails with the freeze moved: the windows they pose are attack, step and cast windows — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
- Tests 2, 8 and 10 pass before the change as well: they pin what must stay (the asked member's second line refused, the turn clock frozen, a rest waiting) — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).

## Mistaken

- `TestEveryBeatHasAFamily` failed after the pin until the new close beat was named record-only — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401#issuecomment-7328834564).
- In the first part the production edit was written before the tests; it was reverted from a saved patch, the tests were written and seen to fail (1, 3, 7, 9, 11), then it was reapplied — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
