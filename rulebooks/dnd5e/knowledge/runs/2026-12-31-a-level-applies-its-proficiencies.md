# Run — 2026-12-31 — a level applies its proficiencies

Base: `main` at `080bfc878`. Issue [rpg-project#2068](https://github.com/KirkDiggler/rpg-project/issues/2068); the shape is in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2068#issuecomment-8250387222).

## Shipped

- `proficiencyGain` / `gainOf` is the one applier for what rows grant (armor, weapons, tools, skills, languages) and what answers chose (skills, tools, languages).
  - Creation reads it for the class's and subclass's level-1 rows and the draft's answers.
  - `Advance` reads it for the level's class and subclass rows and that level's answers.
  - Merging holds each proficiency once and never lowers a skill's rank.
- The fences narrowed to what is still unbuilt: rows carrying equipment or spells, and levels asking expertise, equipment or ranked `AdditionalSkills`.
- Already held:
  - granted again: held once;
  - chosen again: left out of `NextLevelRequirements`' options (nil "any" lists written out first) and refused by `Advance` in words.
- `levelRows` is the one place Advance reads a level's rows. Tests put test-only rows there.

## Found

- Probe: no real level from 2 to 20 in any class, and no subclass row, grants or asks a skill, tool, language, armor or weapon proficiency. No real ladder changes.
- Every class made with its first options and advanced as far as they carry it (31 sheets), main against head: the full saved sheets are identical apart from timestamps. `TestProficiencyMatrixSuite` pins that no level past the first changes a proficiency.
- A test-only subclass cannot be offered: the validator holds a subclass to `SubclassPlays`, so the subclass path is proven on the Way of the Open Hand's real rows with a test-only tool added.
- Resolution with a replace on this branch: the same 8 `TestMartialArtsDieSuite` failures as against rulebook main ("monk level 3: Monastic Tradition required"); nothing new.

## Mistaken

- The first mutant run let a row granting a skill held as an expert demote it. No test held the rank; `TestAGrantedSkillHeldAsExpertStaysExpert` now does.
