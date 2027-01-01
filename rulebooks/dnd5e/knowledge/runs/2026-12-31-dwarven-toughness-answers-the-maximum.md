# Run — 2026-12-31 — Dwarven Toughness answers the maximum

This run builds the Hill Dwarf's Dwarven Toughness from [rpg-project#2089](https://github.com/KirkDiggler/rpg-project/issues/2089). It starts from `main` at [`5a2b8f182`](https://github.com/KirkDiggler/rpg-toolkit/commit/5a2b8f182) and touches the `rulebooks/dnd5e` module only.

## The shape found

- **The hit point maximum is already a question statuses answer.**
  - Creation and `Advance` store a base: hit die plus Constitution at level 1, plus each level's gain.
  - Every read of the maximum is the base plus each held status's raise on the `MaxHitPoints` subject (`Character.maximumOf`). Its numbers come from the level record (`numbersAt`: `level`, `<class>_level`, the ability modifiers, `proficiency`).
  - `Advance` reads the maximum the new level will make before it commits, and current hit points follow the growth (`maximumGrowth`).
- **Draconic Resilience already answers that question.** `draconic_resilience` carries a `Bonus{AmountFrom: "sorcerer_level"}` on `MaxHitPoints`, and the Draconic Bloodline's level-1 row gives it. Nothing about it changes in this run.
- So nothing new was invented. Dwarven Toughness is a second status answering the same question.

## Shipped

- **`dwarven_toughness`** (`status/rulebook_races.go`) is a `Bonus{AmountFrom: "level"}` on `MaxHitPoints`. It reads the character level, not one class's levels.
- **The trait row names it.** `races.Trait.Status` is a new field, set on the Hill Dwarf's Dwarven Toughness row. `raceSenses` gives that status at birth, recording the race it came from, the way it gives a sense with its feet.
- **`refs.Statuses.DwarvenToughness()`** is its ref. `Rulebook()` gains a races family after the sorcerer's.
- **The race guard went red first.** `TestRaceTraitsSuite`'s Dwarven Toughness row moved from "not in play" to "plays", and it failed until the status was given. `TestAHillDwarfsToughnessRaisesHerMaximumEveryLevel` failed on every level, then passed.
  - Its sheet is a Hill Dwarf monk with Con 15: 11 at level 1, 19 at 2, 27 at 3.
  - The stored base holds no raise.
  - Save and load give the same sheet.
  - A Mountain Dwarf has no raise.

## Evidence

- **Sheet diff, `main` against this branch.**
  - It covers every class, level-1 subclass, race and subrace. Each is built and advanced to level 3 by average hit points, and saved and loaded at each level.
  - Only Hill Dwarves change: 18 at level 1, 17 at level 2, 14 at level 3.
  - The ladder stops where `main` stops too: ranger 2 and bard, sorcerer and wizard 3 need a spell answer this probe does not give.
  - Maximum and current hit points rise by exactly the level: +1, +2, +3. The saved statuses gain `dwarven_toughness`. The stored base is unchanged.
  - Every sheet loads back identical, at the same maximum.
- **The raises stack.** A Hill Dwarf Draconic sorcerer has 11 at level 1 (9 + 1 + 1) and 20 at level 2 (16 + 2 + 2).
- **Full sweep:** 74,778 answers on 24,926 drafts, 0 stranded. This is unchanged.
- **Mutants, all killed:**
  - the giving is dropped;
  - the row's status is dropped;
  - the raise is a flat 1;
  - the raise reads `proficiency`;
  - `Advance` stores a raise in the base.
- **Consumers, run with a local replace to this branch and to `main`:** `resolution` at `main` and `session` at rpg-toolkit#3211's head (`99e7118ea`) are green against both.

## Not in this run

- The Tough feat (+2 a level) will answer the same question when feats exist.
- A character saved before this run has no `dwarven_toughness`. Characters are created new until beta, so nothing backfills it.
