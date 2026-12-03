# Run — 2026-12-03 — a lock opens for the one who carries its key

Slice [rpg-project#1479](https://github.com/KirkDiggler/rpg-project/issues/1479) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`007effb7`](https://github.com/KirkDiggler/rpg-toolkit/commit/007effb7).

## Shipped

- The session pins encounter `v0.297.0` (was `v0.296.0`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [rpg-project#1479](https://github.com/KirkDiggler/rpg-project/issues/1479).
- `Manager.Unlock` asks the member's sheet for the lock's key before any die is staged: the first key held opens the door with no roll, a lock with no check refuses one without it (`ErrLockNeedsKey`), anything else rolls against `lock.Checks()` only — [rpg-project#1479](https://github.com/KirkDiggler/rpg-project/issues/1479).
- One shared read, `readMemberSheet` with `holdsAuthored` and `copyName` (`member_has.go`), serves a line's `has` and a lock's key — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1479#issuecomment-7363947468).
- `UnlockOutput.Key`, `UnlockKey`, `DoorApproach.Key`, `DoorAct.Key`; the door act folds a key's beat with no roll — [Rests on, F4](https://github.com/KirkDiggler/rpg-project/issues/1479#issuecomment-7363947468).
- Eleven tests — [rpg-project#1479](https://github.com/KirkDiggler/rpg-project/issues/1479).

## Decided

- `readMemberSheet` returns a value whose sheet is nil for a member with none by design, not `(nil, nil)` — [rpg-project#1479](https://github.com/KirkDiggler/rpg-project/issues/1479).
- The key-only refusal reuses `weighedError`, the session's refusal-with-sentence detail — [Rests on, F6](https://github.com/KirkDiggler/rpg-project/issues/1479#issuecomment-7363947468).
- The site's two-way door is the servants' door beside the party and the key-only door is the gate; the gate's tests start the party beside it — [rpg-project#1479](https://github.com/KirkDiggler/rpg-project/issues/1479).

## Found

- A key's opening beat carries `"dc": 0`, so the door act's fold would have folded a check against DC 0 with no calculation — [Rests on, F4](https://github.com/KirkDiggler/rpg-project/issues/1479#issuecomment-7363947468).
- Door reach is one cell: the party's start in the shared given-thing site was two cells from every door — [rpg-project#1479](https://github.com/KirkDiggler/rpg-project/issues/1479).

## Mistaken

- none observed
