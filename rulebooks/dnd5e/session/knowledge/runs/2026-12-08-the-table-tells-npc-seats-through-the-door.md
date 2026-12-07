# Run — 2026-12-08 — the table tells NPC seats through the door

Slice S6c-1 of the one-door plan, part of [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice [rpg-project#1594](https://github.com/KirkDiggler/rpg-project/issues/1594); supersedes the side door of [rpg-toolkit#2821](https://github.com/KirkDiggler/rpg-toolkit/pull/2821).

## Shipped

- `SendersFor(tables)` (the factory a host hands `dungeonspec.LoadWith`) and the table sender, built from tableplay's words object; the same senders are given to `NewEncounter` at launch and to `LoadEncounter` at every restore (built there from the run's own sittings).
- `tableTeller`: each telling to a guard seat lands that moment on his creature through `Encounter.Land`, with the telling's numbers as notices, the verb's dice, and an audience of nobody. `ErrCannotStep` is `Told{CannotAct}`.
- `Sit`, `Turn`, `Leave`, `Deal` and `Keep` pass the teller. The old `table_decider.go`, `tableWaysOf` and their tests are gone.
- Pins moved to `rulebooks/dnd5e v0.283.1`, `encounter v0.330.0`, `mind/behavior v0.34.0`, `mind/machine v0.4.0`.

## Decided

- The table's "the turn passes to him" moment is `turn` in tableplay, which is also the world's own moment, so the sender declares it as `table-turn` and the teller maps it back at the door.
- Every moment the table declares has `StepStands` true: his state follows what he was told even when no row is open.
- A landing's audience is nobody, so the state change and the answered entry are record only; a player's paths do not move.
- `giveDueStatuses` already runs at every commit, so a state entered on a table moment that gives a status is given by the session's own path with no new call.
- A guard's whole turn is one run inside the player's verb, so a verb's save comes after his roll and his keep. On a fenced host (the production one, rpg-api's Redis repository) the verb goes through `persistFenced` (`write.go:1441-1447`, `checkpoint.go:454-474`): sheets, the encounter and the session record in one save, all or none, a stale save landing nothing. On an unfenced host (the test fakes) it is three writes in order (`write.go:1455`, `1465`), which is not new: a table verb already wrote its table steps to the encounter on main. What the wiring adds on a half-write is the guard's machine state: on a retry he is told again from his new state, so a transition he already took does not fire again, a step may pick a different row, and the landing traces are written twice. That is a known property of an unfenced host.

## Found

- The player-paths golden moved once, with the tag bump (guards' rolls go under the cup from `rulebooks/dnd5e v0.283`), not with the wiring: the same sum comes out with the teller taken away.
- A downed or off-clock guard with no machine is now `cannot act` too: today's behaviour (a downed guard keeps rolling) was the bug.

## Mistaken

- none observed
