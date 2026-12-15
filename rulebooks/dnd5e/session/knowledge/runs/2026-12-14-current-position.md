# Run — 2026-12-14 — Alive, not lagging: current position

Slice [#1798](https://github.com/KirkDiggler/rpg-project/issues/1798) of [#879](https://github.com/KirkDiggler/rpg-project/issues/879). Base: [toolkit main](https://github.com/KirkDiggler/rpg-toolkit/commit/2cb99a6e).

## Shipped

- `Where` can use a host's current checkpoint without requesting story entries — [session change](https://github.com/KirkDiggler/rpg-toolkit/commit/6fc36539).

## Decided

- KirkDiggler approved proving position first on 2026-12-14; use a distinct read type and nil write scope rather than weakening the full encounter contract for verbs that read the story — [scope](https://github.com/KirkDiggler/rpg-project/issues/1798).

## Found

- The cold read after a walk in an offset room agrees with the full projection at (42,22); the current path does not retry a failed repository read through the full path — [WhereSuite](https://github.com/KirkDiggler/rpg-toolkit/blob/6fc36539/rulebooks/dnd5e/session/where_test.go).

- Selecting every sixteenth top-level test from the first exposes an unknown site in `TestCastleAFriendsShoutReachesTheGreatHallViaHer` on base and head; including `TestCastleTheLaunchSeatsTheGatePost` restores the passing order — [verification](https://github.com/KirkDiggler/rpg-toolkit/pull/3052#issuecomment-7715258927).

## Mistaken

- None observed — [paired check](https://github.com/KirkDiggler/rpg-project/issues/1798#issuecomment-7714716100).
