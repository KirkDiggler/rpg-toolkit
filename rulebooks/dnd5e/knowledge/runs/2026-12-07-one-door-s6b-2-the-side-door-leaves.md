# Run — 2026-12-07 — The table's side door leaves (encounter, dungeonspec)

Slice S6b part 2 of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1593](https://github.com/KirkDiggler/rpg-project/issues/1593). Base: `rpg-toolkit` `main` at `cd6bbad0`.

## Shipped

- Removed: `Encounter.AnswerNow` (and `ErrNoAnswer`), the `table` list key (`AnswerTable`; `TableKeys` is `time`), `BuiltInWays`, `TableNumbers`, `games.<id>.ways` with `WaySpec`, `WatchSpec`, `CompiledWay`, `CompiledWatch`, `WayTurnWords`, the seated-way pass, the read-back's "Table games" section (`game.way`), `RoleAnswersFrom`, `ConnWay`, `RolePlays`, the table's ask picker of the `noted` check, and the `playLists` judging in bind — [rpg-project#1593](https://github.com/KirkDiggler/rpg-project/issues/1593).
- Refused by name, each saying what to write instead: a row's `play`, a state's `play: <list>` and a native state `answers`, and `ways` on a game.
- `answerSource` stays (the answered record of a landing names its routine, state and list).

## Decided

- A list named `table` is an ordinary list now: nothing asks it, and a row that says `play` in it is refused. A `number` condition's name is no longer checked against a table's handed numbers: a number is the sender's notice, judged where a sender is.
- `Play` and `State.Answers` stay in mind/behavior and mind/machine (a later slice removes them); the encounter refuses any row or state that carries them.

## Found

- Only one yaml in the module, castletest and `rpg-deployment/content` used a retired word (`readback/testdata/fold-play-site.yaml`); every other `play` was the document's own `play:` block.
- The read-back of a site with a game lost its "Table games" section (the built-in ways were said for every game). No golden pinned it.

## Mistaken

- None this run.
