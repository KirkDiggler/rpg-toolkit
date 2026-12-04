# Run — 2026-12-04 — a barred or closed table is told in words

Slice [rpg-project#1528](https://github.com/KirkDiggler/rpg-project/issues/1528) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the session part (words only).

## Shipped

- `ErrBarred` and `ErrTableClosed`, told as `<sentinel words>: <sentence>` ("You are barred from this table." and "This table is closed."), for the moves a player can make today: Sit and Deal. The sentence is the lead's placeholder wording.
- `tableplay.ErrBarred`, `ErrTableClosed`, `ErrBadAmount` and `ErrNotInHand` join the inner sentinels the host must never reach; `ErrBadAmount` and `ErrNotInHand` fall to the default word (no move reaches them yet).
- No new move and no caller.

## Found

- Nothing in play can bar a member or close a table yet, so the tests set the state through `tableplay.Bar` and `tableplay.Close` and write it to the stored sitting.
