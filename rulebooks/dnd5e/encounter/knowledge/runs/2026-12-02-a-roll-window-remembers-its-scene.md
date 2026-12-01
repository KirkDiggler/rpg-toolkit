# Run — 2026-12-02 — a roll window remembers its scene

Slice [rpg-project#1402](https://github.com/KirkDiggler/rpg-project/issues/1402) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`b224c870`](https://github.com/KirkDiggler/rpg-toolkit/commit/b224c870).

One line per entry.

## Shipped

- `RecordRollWindow` with a `For` asks the line's own doors, reads the scene (who saw the actor, and every member's part of a line) and keeps the record under the opened beat's seq, saved as `EncounterData.RollWindows` and carried by the roster piece — [rpg-project#1402](https://github.com/KirkDiggler/rpg-project/issues/1402).
- `RollWindow` on `SpeakInput`, `InteractInput` and `UnlockInput` lands a verdict in the recorded scene: reach and sight are not asked again, the hearers and witnesses are the recorded ones — [rpg-project#1402](https://github.com/KirkDiggler/rpg-project/issues/1402).
- `CheckRollWindow` is the read-only door: stands, kept (reach or sight lost) or unlandable (any other refusal) — [rpg-project#1402](https://github.com/KirkDiggler/rpg-project/issues/1402).
- `CloseRollWindow` writes `BeatRollWindowClosed` (taken, declined or withdrawn with its reason) and drops the record — [rpg-project#1402](https://github.com/KirkDiggler/rpg-project/issues/1402).

## Decided

- Landing is an input on the three verbs and not a new door, so the verb's whole body after the door runs unchanged — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328022368).
- A landing's `Revision` is the recorded one; a verb that carries another is `ErrNoRollWindow`, and zero reads as the recorded one — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328022368).
- A verdict is landed before its window is closed, because closing removes the record — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328022368).
- `ErrNoProp` is gone, never reach or sight, and is asked again at landing; `ErrNoDoor` and `ErrBadDoor` likewise; a post holding the door still answers an output with `Refused` — [F4](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328022368).
- An Unlock's door beat goes to the recorded witnesses and a forced door's crash is made from the recorded cell; who LEARNS a door is open stays who sees the door when it opens — [F5](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328022368).
- `RollWindows` rides the roster piece beside `Pause`, the other piece of state that waits on an answer — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328286508).

## Found

- A checkpoint piece is needed for every new `EncounterData` field and `TestPieces_EveryFieldHasAPiece` is what says so — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328286508).
- No existing test fails for the change itself: `Reserve`, `Speak` with no window and `RecordRollWindow` with no `For` are what they were — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328286508).
- A prop's `ErrNoProp` reads discovery and placement, never a live ray, so it divides cleanly from reach and sight — [F4](https://github.com/KirkDiggler/rpg-project/issues/1402#issuecomment-7328022368).

## Mistaken

- The first fixture walked alice out of the guard's sight range as well as out of reach, so the old door refused for sight before reach; the far cell is now one the guard still sees — [rpg-project#1402](https://github.com/KirkDiggler/rpg-project/issues/1402).
