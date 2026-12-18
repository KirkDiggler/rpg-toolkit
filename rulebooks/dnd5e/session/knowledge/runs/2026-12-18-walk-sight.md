# Run — 2026-12-18 — One sight scope per walk segment

Base: `main` at `4face565`.

[Slice #1867](https://github.com/KirkDiggler/rpg-project/issues/1867) under [#879](https://github.com/KirkDiggler/rpg-project/issues/879).

## Shipped

- Development pin: encounter `v0.347.0` → `v0.347.1-0.20261218010732-be444c299aaf` from [#3107](https://github.com/KirkDiggler/rpg-toolkit/pull/3107), replaced at release.
- `Manager.walk` defers cleanup of encounter's raw ray reuse. `TestWalkSightScope` guards its placement; the movement, pace, reaction, concealment and sharing tests exercise the walk — [plan](https://github.com/KirkDiggler/rpg-project/issues/1867).

## Decided

- Scope the defer to `walk` rather than Move or a whole continuation. Both paths enter it afresh and each pause or pace split returns from it — [checked calls](https://github.com/KirkDiggler/rpg-project/issues/1867#issuecomment-7826405388).

## Found

- Most fresh sight calculations in the garrison repeated earlier geometry in the walk — [profile](https://github.com/KirkDiggler/rpg-project/issues/879#issuecomment-7824131840).

## Mistaken

- None observed — [assumptions](https://github.com/KirkDiggler/rpg-project/issues/1867#issuecomment-7826405388).
