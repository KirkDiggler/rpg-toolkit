# Run — 2026-12-16 — the session refuses a pick without the thing it needs

Slice [rpg-project#1813](https://github.com/KirkDiggler/rpg-project/issues/1813) of [rpg-project#1531](https://github.com/KirkDiggler/rpg-project/issues/1531). Base: `rpg-toolkit` `main` at [`4f34000f4`](https://github.com/KirkDiggler/rpg-toolkit/commit/4f34000f4).

## Shipped

- The session pins encounter `v0.340.0` (was `v0.339.0`) — [rpg-project#1813](https://github.com/KirkDiggler/rpg-project/issues/1813).
- `Manager.Unlock` asks `LockWaysFor` after the key step and before a die is staged: a lock whose every rolled way is shut for want of a thing refuses with `ErrLockNeedsThing` (`picking the lock on "<door>" needs the <label>`); otherwise only the open ways go to resolution — [rpg-project#1813](https://github.com/KirkDiggler/rpg-project/issues/1813).
- `DoorApproach.Needs`, copied by `projectApproach`, so a door's ways say what each needs — [rpg-project#1813](https://github.com/KirkDiggler/rpg-project/issues/1813).
- Six played tests and a sentence unit test on `testdata/a-pick-needs-the-picks-site.yaml`, copied from the key site, each written first and run red before the change — [rpg-project#1813](https://github.com/KirkDiggler/rpg-project/issues/1813).

## Decided

- The refusal fires only when the lock has rolled ways and none is open; a key-only lock keeps `ErrLockNeedsKey` — [rpg-project#1813](https://github.com/KirkDiggler/rpg-project/issues/1813).

## Found

- `lock.Checks()` reaches resolution in one place in this module, `Unlock`; the other callers of `resolveStagedCheckPoseable` carry a line's or a concealment's checks, never a lock's, and a resumed unlock reads the pause, not the lock — [rpg-project#1813](https://github.com/KirkDiggler/rpg-project/issues/1813).

## Mistaken

- none observed
