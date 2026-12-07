# Run — 2026-12-07 — A list states its sender (encounter, dungeonspec)

Slice S6b part 1 of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice issue [rpg-project#1593](https://github.com/KirkDiggler/rpg-project/issues/1593). Base: `rpg-toolkit` `main` at `dd122333`. The removal (part 2) is a separate PR.

## Shipped

- A list is written `<name>: { from: <sender>, rows: [ … ] }` in a behavior definition's `table:`; a bare list is the world's. Each row's keys that are not shared row keys (`weight`, `when`, `say`, `loudness`, `activity`, `use`, `with`, `as`) go to the sender's `Decode` at compile; the compiled list says its sender (`BoundBehavior.Lists`) and the row carries the sender's canonical answer — [rpg-project#1593](https://github.com/KirkDiggler/rpg-project/issues/1593).
- A bundle may state its sender (`from:`); it is used only in a list of that sender, else refused by name.
- `dungeonspec.LoadWith(*LoadInput{Raw, SendersFor})`, `CompileSingleRoomInput.SendersFor`, `readback.OfInput.SendersFor`: the senders are built once per compile from the site's compiled game tables, which are compiled before the behaviours are lowered. The one-argument forms are the world only.
- `CheckRowInput.Creature` and `CheckBehaviorsInput.{Senders, Creature}`: a creature's own behaviours are judged against him (the site check and his seating); a definition is judged unplaced. `MachineWordsWith`.
- `ErrCannotStep` beside `ErrBadLanding` when `Land` finds the creature down or in a fight.

## Decided

- A row decodes in the decode-time check without its sender (the sender is built from compiled tables, which the decode does not have): the shape is judged there, and the whole behaviours are judged at the compile.
- The reorder is safe: a seat names a placement by its authored id and an authored id is the member id (`mintMemberIDs`), so the tables need none of the lowering. The compiled output of every yaml in the module and in `rpg-deployment/content` is byte-identical to main's (75 files, 68 compile, 7 refuse with the same sentences).
- A stated list outside a behavior definition's `table:` (a root `tables:` or an `on:`) is refused by where it goes.
- `RowList` is a named slice with its own `UnmarshalYAML`: a sequence decodes exactly as the plain slice (each row keeps its own refusals), a mapping is the stated form.

## Found

- No retired word is touched: nothing here leans on the `table` key, `play`, `State.Answers` or `AnswerNow`.

## Mistaken

- None this run.
