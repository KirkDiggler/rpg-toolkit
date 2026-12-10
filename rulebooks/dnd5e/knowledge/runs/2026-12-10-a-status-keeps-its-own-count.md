# Run — 2026-12-10 — a status keeps its own count of its holder's turns

[rpg-project#1673](https://github.com/KirkDiggler/rpg-project/issues/1673), part of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Module `rulebooks/dnd5e`.

## Shipped

- `status.Until` gains `Turns *int`: how many of the holder's own turn ends a giving lasts (1 to 1000; nil is not given, zero is refused). `status.Compile` adds a `duration` part with that count to the status's ending parts, after the author's own endings and after a `lapse` when rounds are given too. The status ends on whichever comes first. The count is the part's own, so it is saved and loaded with the sheet.
- A giving with no `turns` compiles to the text it compiled to before; `turns_test.go` holds that text.
- Four new stories in the bench: given for six turns, a rest first, the count kept through a save and a load, turns and rounds together. The bench gains one happening, a sheet saved and loaded.

## Found

- A second giving does not touch the count in either `again` answer: `resolution/give_status.go` answers "already held" before binding anything, and `starts over` only does the `when_given` acts again. It is decided in `resolution`, so the stories do not tell it.
- `Until{Rounds: 0}` was refused and still is. Rounds left at zero beside a count of turns means rounds were not given.
- The bench reloads every sheet together on a fresh bus; a single sheet cannot be taken off the bus.

## Left for the wiring pass

- The site compiler (`encounter/dungeonspec`) cannot write `turns` yet; the engine's ending reason stays "duration".

## Mistaken

- none observed.
