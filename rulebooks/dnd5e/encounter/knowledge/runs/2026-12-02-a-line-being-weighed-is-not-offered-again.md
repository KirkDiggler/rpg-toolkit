# Run — 2026-12-02 — a line being weighed is not offered again

Slice [rpg-project#1438](https://github.com/KirkDiggler/rpg-project/issues/1438) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`8f4cadde`](https://github.com/KirkDiggler/rpg-toolkit/commit/8f4cadde).

One line per entry.

## Shipped

- While a roll waits on a checked line, another member is not offered that line at the creature it was said to or at one the record says caught the words, and is refused with `ErrLineWeighed` if they say it — [rpg-project#1438](https://github.com/KirkDiggler/rpg-project/issues/1438).
- The offer (`offeredAt`) and the refusal (`replyDoor`) read ONE function, `weighedBy`, over the open roll-window records; nothing new is stored — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1438#issuecomment-7337047812).
- The read-back says it on a checked line's check statement — [rpg-project#1438](https://github.com/KirkDiggler/rpg-project/issues/1438).

## Decided

- The refusal sits after the line door, so a line never offered to this speaker still answers `ErrNoOption` and the probe law holds — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1438#issuecomment-7337047812).
- A line on a prop is held at that prop for every other member, because a prop has no hearers to carry it to — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1438#issuecomment-7337047812).
- `Unlock` is not covered: its offer does not go through `offered` or `replyDoor`; reported, left alone — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1438#issuecomment-7337047812).
- `offered` keeps its signature and the prop-aware form is `offeredAt`, because an existing internal test calls `offered` directly — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1438#issuecomment-7337175532).
- The old test that said nothing holds a line against anyone is deleted; two ending and exit tests are repaired by walking on, with the second member's window on a second checked line — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1438#issuecomment-7337175532).

## Found

- The record already holds the line's id, the actor, the target or prop and each member's `words`, so no field was missing — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1438#issuecomment-7337047812).
- A wall of one column of boundaries closes a room only when its odd rows also cross diagonally — [rpg-project#1438](https://github.com/KirkDiggler/rpg-project/issues/1438).

## Mistaken

- The first fixture's wall left a diagonal gap, so the guard past it still caught the words; the test's precondition said so before the rule was built — [rpg-project#1438](https://github.com/KirkDiggler/rpg-project/issues/1438).
- The Rests-on comment named a closing function from memory; the code's names are `closeRollWindowsForEnd` and `closeRollWindowsOf` — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1438#issuecomment-7337047812).
