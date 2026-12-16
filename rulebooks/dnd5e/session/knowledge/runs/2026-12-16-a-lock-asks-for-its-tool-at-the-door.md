# Run — 2026-12-16 — a lock asks for its tool at the door

Slice [rpg-project#1823](https://github.com/KirkDiggler/rpg-project/issues/1823) of [rpg-project#1531](https://github.com/KirkDiggler/rpg-project/issues/1531). Base: `rpg-toolkit` `main` at [`ed073879b`](https://github.com/KirkDiggler/rpg-toolkit/commit/ed073879b).

## Shipped

- The session pins encounter `v0.341.0` (was `v0.340.0`) — [rpg-project#1823](https://github.com/KirkDiggler/rpg-project/issues/1823).
- `Manager.Unlock` reads the acting player's sheet once, after the key step and before a die is staged, and hands the rules only the rolled ways that name no tool or whose tool the sheet holds (a custom item of this site by its stamp, otherwise a rulebook tool by its catalogue row). A lock with rolled ways and none open refuses with `ErrLockNeedsTool`: `picking the lock on "<door>" needs <name>` — [rpg-project#1823](https://github.com/KirkDiggler/rpg-project/issues/1823).
- `session.ToolNames()`, beside `ConditionNames()`: the rulebook's tools, id to name, for a host to pass as `dungeonspec.LoadInput.Tools` and `readback.OfInput.Tools`; the door's sentence reads its names from the same table — [rpg-project#1823](https://github.com/KirkDiggler/rpg-project/issues/1823).
- The word `needs:` is withdrawn here (it was [rpg-project#1813](https://github.com/KirkDiggler/rpg-project/issues/1813)): `ErrLockNeedsThing`, `DoorApproach.Needs`, the `LockWaysFor` step, `lockNeedsSentence` and the `a-pick-needs-the-picks` test and site are removed. The record of that slice stays as written.
- Five tests on `testdata/a-lock-asks-for-its-tool-site.yaml` (copied from the key site) and a sentence unit test, each written first and run red before the change.

## Decided

- A member who is no player is not judged for tools, and no sheet is read for a lock whose rolled ways name no tool — [rpg-project#1823](https://github.com/KirkDiggler/rpg-project/issues/1823).

## Found

- The session never loads a site itself: the host hands names in, so the server step that passes `session.ToolNames()` wherever it passes `ConditionNames()` is its own slice.
- No creature's turn reaches `Manager.Unlock` in this module; its only caller is a host, so the not-judged-creature case has no played test.

## Mistaken

- none observed
