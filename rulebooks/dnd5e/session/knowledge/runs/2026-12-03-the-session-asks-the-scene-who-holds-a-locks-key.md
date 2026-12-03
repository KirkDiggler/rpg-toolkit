# Run — 2026-12-03 — the session asks the scene who holds a lock's key

Slice [rpg-project#1493](https://github.com/KirkDiggler/rpg-project/issues/1493) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`7d61753a`](https://github.com/KirkDiggler/rpg-toolkit/commit/7d61753a).

## Shipped

- The session pins encounter `v0.299.0` (was `v0.298.0`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [rpg-project#1493](https://github.com/KirkDiggler/rpg-project/issues/1493).
- `Manager.Unlock`'s key step asks `enc.HeldKeyFor(member, door)` and reads no sheet: the holder opens with no roll and is told the key prop's id and label; one who holds none rolls against the checks alone; a lock with no check refuses them as `ErrLockNeedsKey` — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1493#issuecomment-7369430354).
- The key site is re-authored: the key is a holdable prop beside the party, a line gives a cloak (an inventory item that is no key) — [rpg-project#1493](https://github.com/KirkDiggler/rpg-project/issues/1493).
- Ten tests in `a_lock_opens_for_its_key_test.go`, with the ruling pinned by a restarted run — [rpg-project#1493](https://github.com/KirkDiggler/rpg-project/issues/1493).

## Decided

- Nothing was removed: every sheet helper the key used (`readMemberSheet`, `holdsAuthored`, `copyName`) keeps a caller in `has:` or a row's take — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1493#issuecomment-7369430354).
- The test of another site's same-id copy is removed: with no sheet read for a key, such a copy cannot be a key; the ruling is test 9 — [Rests on, F5](https://github.com/KirkDiggler/rpg-project/issues/1493#issuecomment-7369430354).
- "No sheet read" is observed by saves (none) and, for a refusal, by a read count equal to a refusal that never reaches the key step; a read count of zero is not observable (see Found). One limit: a read placed only on the held branch would not be caught by either check — [rpg-project#1493](https://github.com/KirkDiggler/rpg-project/issues/1493).

## Found

- An unlock reads the opener's sheet about a dozen times without any key: twelve reads of the opener's sheet happen in a keyed unlock, one when the verb opens (`stageCheck`) and eleven inside the encounter's own `Unlock` when the door changes, none in `commitAt`, so the brief's "the sheet was never read" cannot be a count of zero; a refusal at the key step still reads it once, as any refusal after the verb's opening does — [rpg-project#1493](https://github.com/KirkDiggler/rpg-project/issues/1493).
- The gate is not on a member's door list from the servants' door, so a test of both doors needs two scenes — [rpg-project#1493](https://github.com/KirkDiggler/rpg-project/issues/1493).
- A holdable prop does not appear in the atlas's props or placed props; whether it lies unheld is shown by another member being able to hold it — [rpg-project#1493](https://github.com/KirkDiggler/rpg-project/issues/1493).

## Mistaken

- none observed
