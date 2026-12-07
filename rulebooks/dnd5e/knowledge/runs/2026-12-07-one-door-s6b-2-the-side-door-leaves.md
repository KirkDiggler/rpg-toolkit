# Run — 2026-12-07 — The table's side door leaves (encounter, dungeonspec)

Slice S6b part 2 of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1593](https://github.com/KirkDiggler/rpg-project/issues/1593). Base: `rpg-toolkit` `main` at `cd6bbad0`.

## Shipped

- Removed: `Encounter.AnswerNow` (and `ErrNoAnswer`), the `table` list key (`AnswerTable`; `TableKeys` is `time`), `BuiltInWays`, `TableNumbers`, `games.<id>.ways` with `WaySpec`, `WatchSpec`, `CompiledWay`, `CompiledWatch`, `WayTurnWords`, the seated-way pass, the read-back's "Table games" section (`game.way`), `RoleAnswersFrom`, `ConnWay`, `RolePlays`, the table's ask picker of the `noted` check, and the `playLists` judging in bind — [rpg-project#1593](https://github.com/KirkDiggler/rpg-project/issues/1593).
- Refused by name, each saying what to write instead: a row's `play`, a state's `play: <list>` and a native state `answers`, and `ways` on a game.
- `answerSource` stays (the answered record of a landing names its routine, state and list).

## Decided

- A list named `table` is an ordinary list now: nothing asks it, and a row that says `play` in it is refused. A `number` condition's name is judged against its list's sender (`Notices()`): the world hands none, so a `number` row in a world list is refused; a stated list's row must name a number its sender hands. The rule is general: a condition is refused in a list where nothing could ever make it true. The other row conditions (enemy, heard, hit_points, threat, status, fact, deed, noted) read his own view (S4), so they can hold in any list.
- `Play` and `State.Answers` stay in mind/behavior and mind/machine (a later slice removes them); the encounter refuses any row or state that carries them.

- The `answered` beat no longer records `from` (it was always 0); `answerSource` keeps routine, state and list. Retired words are refused in any list by the encounter first (a stated list's sender no longer gets to say it without the pointer), and by KEY PRESENCE: `ways:` and a state's `answers:` are refused empty, with no value, or full.

## Found

- Only one yaml in the module, castletest and `rpg-deployment/content` used a retired word (`readback/testdata/fold-play-site.yaml`); every other `play` was the document's own `play:` block.
- The read-back of a site with a game lost its "Table games" section (the built-in ways were said for every game). No golden pinned it.

## Mistaken

- The first cut deleted the `table` key's number-name check and put nothing where a `number` row is judged, so `number: pot` in a world list and `number: pott` in a stated one compiled and could never be true. Review found it. What let it through: the check lived under a key, not under the rule it enforced; it now lives at the site check (`judgeLists`), per list, against its sender.
