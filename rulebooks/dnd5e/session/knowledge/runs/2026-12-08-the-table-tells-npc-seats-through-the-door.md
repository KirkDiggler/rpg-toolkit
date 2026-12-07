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
- One verb is one save: the encounter's data and the table's sitting are written by the same `commit` (`write.go` `commitAt`), after the guard's whole turn, which is one run inside the player's verb.

## Found

- The player-paths golden moved once, with the tag bump (guards' rolls go under the cup from `rulebooks/dnd5e v0.283`), not with the wiring: the same sum comes out with the teller taken away.
- A downed or off-clock guard with no machine is now `cannot act` too: today's behaviour (a downed guard keeps rolling) was the bug.

## Mistaken

- none observed
