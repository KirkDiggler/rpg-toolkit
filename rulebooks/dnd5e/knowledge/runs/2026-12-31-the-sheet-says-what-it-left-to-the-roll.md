# Run — 2026-12-31 — The sheet says what it left to the roll

This run closes the three gaps review 6580734995 found on rpg-toolkit#3306 (Jack of All Trades, [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)), and pins its k4 and k7. It starts from `main` and touches the `rulebooks/dnd5e` module only.

## The shape

- **One loop.** Every sheet read asks through `status.askHeld`. It fills each answer that applies or depends, and it errors on a read that cannot be made (a step that does not fill, more effects than answers). Its two askers rule on a Depends by what kind of question they ask:
  - **The sheet's own questions** (initiative, maximum hit points, armor class, speed, can, appearance, compulsion) go through `askSheet`. The sheet asks each one with every fact it is ever asked with (`askedWith`), and no later roll asks again with more. A Depends there is a broken read, an error as before.
  - **The check** is the roll's question, which the sheet asks with less than the roll has. `Game.ReadCheck` leaves a Depends to the roll and names it.
- **The sheet says what it left** (`status.CheckRead.Left`, `character.SkillCheck.Left`). Each entry gives the status, its title, what the effect does (`SayDo`: "-3", "+1d4") and why it was left:
  - the fact it waits on, in its fact's words ("Depends on whether you can see it");
  - or `status.WhyRolled`, "Rolled at the check".

  A mode (poisoned, rage on Strength) is the roll's and is not named, as before.
- **A bonus is added the way the roll adds it** (`status.TallyTest`, the rule resolution's `pendingTest.addBonus` writes):
  - The flat part of `2 + 1d4` is shown and its die is named. The roll adds the two as separate lines, so the sheet shows the roll's flat line and names its dice line.
  - A typed bonus adds as an untyped one ("a test is not damage"). Before this run it was skipped, so the sheet showed less than the roll adds.
- **Passive Perception that cannot be read is an error.** `Character.ReadPassivePerception` and `Monster.ReadPassivePerception` return `(int, error)`. The int `PassivePerception` stays only for `combat.Combatant`, and it is documented as the method its callers leave.
- **Quiet statuses are never named.** `Decode` refuses a status told "never" that answers anything, so none can reach a check row.

## Why the sheet questions stay strict

The review's premise was that a "when seen" bonus on initiative, armor class or speed fails the whole sheet read. That holds only for a held list built outside a game. In a game, `Game.Check` refuses the status before anyone can hold it. A probe gave, for each of the four:

- `seen_bonus: effect 0 narrows "initiative" by "seen", which it is never asked with; it is asked with no facts`;
- the same for armor class and speed, "asked with armored and shield";
- the same for maximum hit points.

A check is not in `askedWith`, so the same status on a check passes the game's check.

Those questions also have no roll after them to leave anything to:
- The initiative roll takes the sheet's bonuses directly (`status.InitiativeOf`).
- Resolution asks armor class and speed with the same facts the sheet does (`resolution.sheetQuestion`).

Naming an effect there as "left to the roll" would be untrue.

## Evidence

- **Failing first** (on `main` none compile, since `CheckRead`, `LeftToRoll`, `ReadPassivePerception` and `SkillCheck.Left` are new; each mutant below shows what it pins):
  - `CheckReadSuite`:
    - `TestTheSheetSaysWhatItLeftToTheRoll`: a seen −3, `2 + 1d4` and a typed 1;
    - `TestOneStatusIsOneRow` (k4);
    - `TestAQuietStatusIsNeverNamed`;
    - `TestAnUnsaidProficiencyFailsClosed`, which now names Jack's "+1" as depending.
  - `JackOfAllTradesSuite`:
    - `TestTheRowNamesWhatItLeftToTheRoll`, where passive Perception is 13 (10, Wis 1, Jack 1, the die's flat 1);
    - `TestAnUnreadableCheckIsAnErrorOnPassivePerception`;
    - `TestAnUnreadableStatusIsAnErrorOnPassivePerception`.
  - `monster.PassivePerceptionReadSuite`.
- **Mutants, 11 of 12 killed:**
  - a Depends not named;
  - a die not named;
  - k4 (no merge);
  - k7 (the type kept);
  - the flat part beside a die dropped;
  - a Depends left unfilled;
  - a sheet question's Depends allowed;
  - the character's passive swallowing the check error;
  - the character's passive swallowing the limits error;
  - the monster's passive swallowing its error;
  - the row not carrying Left.

  The survivor was an explicit ending case in `ReadCheck`. It was equivalent (an ending says no bonus), so it is deleted.
- **Sheet diff:** the creation dump (15,606 lines) and the level 1–3 ladder, with skill rows, passive Perception and initiative, are identical between `main` (`fb9237782`) and the head apart from timestamps.
- **Gates:** module `fmt`/`tidy`/`golangci-lint` (0 issues) and `go test -race` are green. The root checks give 187, 28 and 53.
- **Consumers:** `resolution` at `main` (pins v0.347.0) does not build against `main`'s own rulebook. Its `jack_of_all_trades_test.go:65` calls `SkillChecks()` single-valued, a break rpg-toolkit#3306 made. With that one line adapted, it is green against `main` and against the head.

## For the consumers' own PRs (named, not built)

- **resolution:** the watcher (`effect_check.go:221`) reads `ch.PassivePerception()` and `mon.PassivePerception()` as the DC to beat, so a 0 from a broken read lets every Stealth win. It moves to `ReadPassivePerception()` and refuses the gate in words on the error (`ErrBadAction`, naming the watcher and the status). It also takes `SkillChecks`' error (the #3306 break above). `pendingTest.addBonus` can call `status.TallyTest` so the rule is written once.
- **session:** `characterHeldReads` (`sheets.go:353`) and `monsterHeldReads` (`sheets.go:369`) feed the int into the encounter's `SheetFacts.PassivePerception`. `encounter/noise.go` reads 0 as deaf ("ZERO IS DEAF"), so a player whose check bonus reads a number the sheet lacks hears nothing. `readStatuses` refuses a status the game lacks first, so only the missing number reaches the 0. Session moves to `ReadPassivePerception` and refuses as `ErrBadCharacter` / `ErrBadNPC`, as it does for a record that will not load.
- **`combat.Combatant.PassivePerception`** goes when both have moved.
