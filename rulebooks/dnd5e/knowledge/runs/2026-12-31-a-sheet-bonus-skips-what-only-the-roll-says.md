# Run — 2026-12-31 — A sheet bonus skips what only the roll says

This run repairs the two SHOULDs and the nit from review 6580619369 on rpg-toolkit#3305 (Jack of All Trades, [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)). It starts from `main` and touches the `rulebooks/dnd5e` module only.

## The shape

- **What only the roll can say is no sheet bonus.** A held status's check effect that Depends on a fact the sheet is not asked (for example, whether she is seen), or that adds a die or a typed bonus, is skipped by itself in `status.Game.ReadCheck`. Every other bonus still shows.
- **A broken read is an error.** `Character.CheckBonuses` and `Character.SkillChecks` now return it. A broken read is a held status the reading game does not have (`status.ErrNotInGame`), or a step that reads a number the sheet lacks. Before this run they returned nil.
- **Passive Perception** is zero when the read fails, as its contract already said for unreadable statuses.
- **The sheet never shows a wrong number.** It shows what it can say and leaves the rest to the roll. The roll refuses a Depends in words (law 9).

## Evidence

- **Failing first:** `CheckReadSuite` `TestABonusTheSheetCannotShowIsSkippedByItself` and `TestAnUnsaidProficiencyFailsClosed`. On `main` the whole read failed, so Jack was blanked too.
- **The reviewer's two cases beside Jack, on the level-2 bard:**
  - a `When seen: Yes` +2;
  - a 1d4+1;
  - poisoned's mode.

  Jack alone shows, on each untrained skill, and passive Perception stays 12. A held status the game lacks, or a bonus reading a missing number, is an error from `SkillChecks` and `CheckBonuses`.
- **The pins from the review:**
  - A bard expert in Perception gets no Jack: modifier 5, passive 15. This kills the `== Proficient` mutant.
  - `AnyoneCanHold(jack_of_all_trades)` holds. This kills `leastSheet` without `half_proficiency`.
- **Mutants:** all 10 killed:
  - expertise read as untrained;
  - `leastSheet` without `half_proficiency`;
  - a Depends as an error;
  - a Depends shown;
  - dice not skipped;
  - a fill error skipped;
  - the amount changed;
  - an error swallowed in `SkillChecks`;
  - passive Perception with the error ignored;
  - a zero amount kept.
- **Sheet diff, `main` against this branch:** creation (15,606 sheets, with skill rows and passive Perception) and the level 1–3 ladder (901 rows, with skill rows, passive Perception and initiative) are identical apart from timestamps.
- **Gates:** `fmt`/`tidy`, `golangci-lint` (0 issues) and `go test -race` pass. The root checks give 187, 28 and 53.
- **Consumers:** `SkillChecks` and `CheckBonuses` have no caller outside this module (rpg-api at origin/dev reads neither).
