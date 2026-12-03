# Run — 2026-12-04 — watch, turn a die, and who beat the cheat

Slice [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the session PR.

## Shipped

- `TableMoveWatch` and `TableMoveTurn` (with `Index` and `Face`); `tableChecker` (`table_checker.go`) is tableplay's `Checker` over resolution: a player's roll through `RollSkill` with the sheet, a guard's through its stat block, `Worsen` through `WorsenSkillRoll`, passive Perception from the sheet or the stat block, all on the session's dice.
- The compiled game's cheats, the table's cheats and its `sharing` map into `tableplay.Game` and `Settings` at launch.
- A `spotted` step marked shareable is the one table step a friend is shown through the party (`sharing.go`, `peekShareable`); every other told step stays private.
- Three sentinels with sentences, and a sentence for a seated player not dealt in to the hand.

## Decided

- `Situation.Ref` is filled by the session with a rules ref it builds (`dnd5e:rules:watching_and_cheating`), because tableplay cannot import the rulebook's refs and resolution refuses a source with no ref. Owner: the session, until the rulebook's refs carry it.

## Found

- At the party's default shared view the turner is a friend of the spotter, so a shareable `spotted` step reaches the turner too. Ruling 14 is why the author can write `sharing: own` on the table; the no-tell tests run at `own`.
- Act ids are time-ordered ULIDs and an act carries no sequence number, so a hidden step moves no count another seat can read.
