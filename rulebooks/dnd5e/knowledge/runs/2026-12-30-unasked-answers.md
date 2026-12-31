# Run — 2026-12-30 — classes to level 3 s41: creation refuses an answer nothing asked for

Slice [rpg-project#2008](https://github.com/KirkDiggler/rpg-project/issues/2008) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`fe4eb37da`](https://github.com/KirkDiggler/rpg-toolkit/commit/fe4eb37da).

## Shipped

- `choices.Unasked` refuses a submission whose choice id, the empty id included, is not among the requirements that apply. Creation reads it across class, race and background, and `IsRaceComplete` reads it for the race. See [rpg-project#2008 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2008#issuecomment-8241066654).
- `SetRace` and `getRaceSubmissions` take each id from `RaceRequirementsFor` and invent none. See [rpg-project#2008 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2008#issuecomment-8241066654).
- From the #3195 closure review: a level commits the same sheet value it read its hit point growth from, and an unreadable maximum is coded internal. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).

## Decided

- `Advance` keeps its own `checkNothingUnasked`. It reads the raw choices that go into the append-only record, where an unasked choice with an empty selection must also be refused. Submissions drop empty selections. See [rpg-project#2008](https://github.com/KirkDiggler/rpg-project/issues/2008).
- For the #3195 minor, one shared value was chosen over an after-commit assert: it is smaller, and it makes the read and the write the same value. The mutant that drops the level's statuses fails 7 tests. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).

## Found

- The High Elf's cantrip has no requirement and was compiled unchecked from any list. It is refused now, and the gap is filed. See [rpg-project#2021](https://github.com/KirkDiggler/rpg-project/issues/2021).
- The server's race info comes from `races.Data`, which matches the toolkit's race requirements for every race. Subraces carry no choices there. See [rpg-project#2008 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2008#issuecomment-8241066654).

## Mistaken

- The `choices.Unasked` unit tests were first seen failing only as a compile error (undefined function), not on their assertions. The character tests did fail on their stated reasons. Writing a stub that returns nil before the real function would show the assertions failing. See [rpg-project#2008](https://github.com/KirkDiggler/rpg-project/issues/2008).
