# Run — 2026-12-31 — Jack of All Trades, on the sheet and at the roll

This run makes the bard's Jack of All Trades play: call J1, option (b), ruled by Kirk on the bard picture ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)): "We are choosing less honest things on the sheet." It starts from `main` at [`5baa677c2`](https://github.com/KirkDiggler/rpg-toolkit/commit/5baa677c2) and touches the `rulebooks/dnd5e` module only.

## The shape found

- **An ability check was already a question.** `status.Check` is raised by resolution's three check doors through one builder (`statusCheckEvent`), carrying `ability`. Exhaustion, the standard conditions and rage already answer it with modes.
- **The sheet asked nothing.** `SkillChecks` said a held status's effect on a check "is the courier's, read at the roll, and is not here". Initiative already read held statuses' flat bonuses through `Limits.Initiative`.

## Shipped

- **`half_proficiency`**: half the proficiency bonus, rounded down, beside `proficiency`. It is in a character's numbers and a stat block's, and in the least sheet `Holdable` assumes.
- **`proficient`** is a fact of `status.Check`: Yes when the check adds the checker's proficiency bonus, No when it does not.
  - `status.CheckFacts(ability, proficient)` is the one builder for the question.
  - `status.ReadCheck` and `status.RulebookCheck` read each held status's flat bonus on it, by title.
- **`jack_of_all_trades` plays.**
  - `Check` when `proficient` is No gives a bonus from `half_proficiency`.
  - `Initiative` gives a bonus from `half_proficiency`.
  - It is no longer a mark.
- **The sheet asks the roll's question.**
  - `Character.CheckBonuses(ability, proficient)` asks the held statuses the roll's question.
  - `SkillCheck.Bonuses` names each bonus, and `Modifier` includes it.
  - `PassivePerception` counts it.
  - Proficient and expert skills are untouched.
  - A read that cannot be made shows no bonus.

## Evidence

- **Failing first.** With `main`'s mark in place of the playing status, `JackOfAllTradesSuite` fails: the skills, passive Perception, initiative and the bare check. `CheckReadSuite` fails too: without proficiency, the unsaid fact, and initiative. Two controls pass either way: level 1 shows nothing, and the fixture reads as data.
- **Remarkable Athlete, as a test fixture only.** A status adding `half_proficiency` to Str/Dex/Con checks made without proficiency shows on exactly the Strength and Dexterity skills, by name, with no code of its own. (2014 rounds it up; a number of its own would say that.)
- **Sheet diff, `main` against this branch:**
  - Creation: 15,606 sheets, including each skill row's modifier and passive Perception. Identical apart from timestamps.
  - The level 1–3 ladder: 901 rows, with skill rows, passive Perception and initiative added to the probe. 17 rows differ, all bards at level 2, and nothing else moves. (Bard 3 is still refused.)
  - Example, the dragonborn bard at 2, whose proficiency bonus is 2:
    - its five trained skills (Acrobatics, Animal Handling, Arcana, Insight, Religion) stay at 4;
    - each of its 13 untrained skills goes up by 1: Athletics 3→4, History 2→3, Performance 3→4, Perception 2→3, Stealth 2→3, and the rest;
    - passive Perception 12→13, initiative 2→3.
  - The three rows whose passive Perception did not move are bards proficient in Perception.
- **Mutants:** 11 killed.
  - proficiency stacked, or the fact not read;
  - initiative dropped;
  - rounded up;
  - the modifier without the bonus;
  - training ignored;
  - passive Perception without the bonus;
  - the facts inverted, or the ability dropped;
  - the sheet's game ignored;
  - the stat block's number dropped (killed in `monster`).

  One survived, and it is equivalent: the read's error branch, because the read returns no bonuses on any error.
- **Gates:** module `fmt`/`tidy`, `golangci-lint` (0 issues) and `go test -race` pass. The root checks give 187, 28 and 53.
- **Consumers:**
  - `resolution` at `main`, with a replace to `main`'s rulebook and to this branch: the same two failures both ways (the #3300 pins).
  - A probe there, not committed: a hero holding `jack_of_all_trades` making an Athletics check is refused with "hero's jack_of_all_trades cannot answer "check": proficient is missing". It fails closed (law 9): the check is refused in words, never given a wrong bonus.
  - `session` at rpg-toolkit#3211's head (`8917c9de2`, pins v0.340.2) is green against v0.340.2 with and without this source. The bard status was left out, because that tag has no bard 2.

## What resolution must pass (its own PR, next)

- In `statusCheckEvent` (`resolution/status_facts.go`), build the facts with `status.CheckFacts(ability, proficient)`.
  - `proficient` is Yes when the approach names a skill the checker is proficient or expert in, because the check's modifier then adds the proficiency bonus.
  - It is No for a skill she is untrained in, and for an approach that names a bare ability.
  - All three check doors go through it: `check_status.go:78`, `roll_status.go:111` and `effect_check.go:274`.
- Apply the `Check` answers' flat `Bonus` to the roll, named as the sheet names it.
- Until then, adopting this rulebook refuses every check of a bard at level 2 or higher. The bump and the fact belong in one change.
- `combatabilities/hide.go` rolls Hide's Stealth with `GetSkillModifier` and asks no `Check` at all. Exhaustion's disadvantage misses it too, so the gap predates this run. It is named here, not widened.

## The sheet's doc line, and what else could show

- The old line was "a held status's effect on a check is read at the roll, not shown there". It becomes this: a held status's flat bonus on a check is shown on the sheet, by name, from the question the roll asks. Only what needs the roll is read there: an offer on the d20 seen (Guidance, Bardic Inspiration) and a mode.
- No other rulebook status has a flat bonus on a check today. The modes that could show beside `Imposed` are not shown, because that would widen the change:
  - poisoned's and exhaustion's disadvantage;
  - rage's advantage on Strength;
  - a world status's advantage on checks (Bull's strength).
