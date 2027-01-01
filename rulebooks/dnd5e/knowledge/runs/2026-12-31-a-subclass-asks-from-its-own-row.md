# Run — 2026-12-31 — A subclass asks from its own row

This run gives a subclass's questions one home, ruled by Kirk on the bard picture ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), comment 8269629698): "it is fine to take a simple approach but it is not great if it is a throw away shortcut." It starts from `main` at [`77ed90617`](https://github.com/KirkDiggler/rpg-toolkit/commit/77ed90617), merges `main` at [`ec567a737`](https://github.com/KirkDiggler/rpg-toolkit/commit/ec567a737), and touches the `rulebooks/dnd5e` module only.

## The shape found

- **Two homes for one thing.** A subclass's questions lived in `SubclassModifications`, which had no level: it was read at creation only, and `GetClassRequirementsWithSubclass` added it at whatever level it was asked. A class's questions already lived in level-tagged rows (`LevelRequirements`), and a subclass's gifts in level-tagged grant rows (`classes.GetSubclassGrants`).
- **The Lore mark was a stand-in.** `lore_bonus_proficiencies` said "does not play yet" for three skills that the level could simply ask.

## Shipped

- **A subclass's questions are its requirement rows.** `SubclassLevelRequirements` is a `LevelRequirements` row plus the options the subclass adds to its class's equipment questions (Tempest, War). It sits in `choices` beside the class rows, because `classes` cannot hold `choices.Requirements`.
  - Nature's cantrip and skill, Knowledge's expert skills and languages, and Tempest's and War's martial weapon and chain mail are rows at cleric 1.
  - `GetSubclassRequirementsGainedAtLevel(sub, level)` reads one; `ApplySubclassRequirements(reqs, sub, level)` adds one to a class's questions.
- **A domain's spells are its grant rows.** Each pair is a `Grant.Spells` row at cleric 1, 3, 5, 7 and 9, after the domain's other rows; Light's `light` is a cantrip on its row at 1.
  - `GrantedSpells` and `GrantedCantrips` read the rows up to a level, and `ExcludeGrantedSpellChoices` is no longer cleric-only.
  - `Advance` applies the spells a level's rows grant, one already known left out; `checkGrantsApplicable` no longer refuses a row for spells.
- **Deleted:** `SubclassModifications`, `GetSubclassModifications`, `ApplySubclassModifications`, `SpellGrant`, `ClericSpellGrants`, and the `GivesInput.Modifications`/`Level` fields.
- **Creation reads the rows.** The draft's granted spells, `compileSubclassChoices`, the expert-skill rank check and `GetClassRequirementsWithSubclass` read the level-1 rows. `SubclassPlays` is a grant row or a requirement row at the level.
- **A level reads the rows.** `Advance` and `NextLevelRequirements` take the subclass chosen at the level, else the one held:
  - its grant rows at the level are applied (a held domain's spells at 3);
  - its requirement row is judged and applied with the level's other answers, through the same compilers creation uses;
  - a subclass skill question at proficiency is now applied at a level, and one at a rank is still refused.
- **The offer says what an option asks.** `SubclassRequirement.Asks[sub]` is each offered subclass's row at that level, trimmed for what the sheet holds, with the notes that say so. `Gives` says each of its questions by label.
- **College of Lore at bard 3 asks three skills** (`bard-lore-skills`, any skill) with the pick. `lore_bonus_proficiencies` is deleted: its status, ref and row entry.

## Evidence

- **Failing first.** `BardLevelsSuite`:
  - `TestLevelThreeAsksExpertiseAndTheCollege`: the college's question in `Asks`, trimmed, and in `Gives`;
  - `TestLevelThreeTakesExpertiseAndLore`: the three skills applied and kept across save and load, and no mark;
  - `TestLoresSkillsFollowThePick`: missing, held and short answers refused in words.
  - On `main` these do not build (no `Asks`, no `BardLoreSkills`). With the rows in, the level was refused as "skills at a rank" until `checkRequirementsApplicable` let a proficiency question through.
- **Bard 3 is still refused** for its 2nd-level spell (rpg-project#1951). Lore is proven with the `withoutTheSecondLevelSpell` stand-in, which takes that question away, as rpg-toolkit#3297 did. `SubclassRowsSuite` takes a Life cleric to 3 the same way, to prove the held domain's third-level pair arrives once.
- **Sheet diff, `main` (`ec567a737`) against this branch:** creation (15,606 sheets) and the level 1–3 ladder (901 rows) are identical apart from timestamps.
- **Sweep:** `-sweep.full` answers 74,778 on 24,926 drafts, 0 stranded: unchanged.
- **The creation golden is unchanged.** `Asks` is filled only at a character's level.
- **Mutants.** Twelve killed:
  - Lore's row moved to 4;
  - `Asks` untrimmed, and not filled;
  - the level judged by the held subclass only;
  - every subclass skill refused, and a rank question let through;
  - the level's granted spells dropped;
  - grants read for the chosen subclass only;
  - `Gives` skipping skills;
  - granted spells not cumulative;
  - cantrips and spells swapped;
  - Light's cantrip left in the paid choice.

  Four survived:
  - Dropping the known-spell filter on granted spells is equivalent: the commit holds each spell once.
  - `SubclassPlays` at level 1 only is hidden by data: Lore also has a grant row at 3.
  - A row's tools question and a level's granted cantrips are reached by no row today.
- **Gates:** module `fmt`/`tidy`/`golangci-lint` (0 issues) and `go test -race` green; the root checks give 182, 28 and 53.
- **Consumers:**
  - `resolution` at `main`, with a replace to `main`'s rulebook and to this branch: the same two failures both ways, the rpg-toolkit#3300 pins already named.
  - `session` at rpg-toolkit#3211's head (`8917c9de2`, pins v0.340.2), against v0.340.2 and against v0.340.2 with this run's source applied (the Lore and mark parts left out, since that tag has no bard 3): green both ways.

## After review 6580641801, merged with main

- **The merge.** rpg-toolkit#3305 (Jack of All Trades) met this run in prose only: the `bardStatuses` comment and the bard paragraph of `docs/status.md`. Both keep both truths: Jack plays, and Lore's Bonus Proficiencies is a question on the college's row, not a mark. `lore_bonus_proficiencies` is named nowhere in code; main's rulebook test list, which still named it, lost it in the merge.
- **The home fails closed in one place.** A subclass row is a whole `Requirements`, but the merge carried only some of its fields, so a level-1 row writing any other field was dropped at creation without a word.
  - The merge now carries `AdditionalCantrips`, `AdditionalSkills` and `Languages`, the fields whose compilers already take a subclass's answer at creation and at a level-up (`subclassCarried`).
  - Every other field is refused in words (`subclassRefused`): `Skills`, `Cantrips` and `Spellbook` are the class's own questions, and a subclass has its Additional lists and grant rows. `Equipment` is the class's own; a subclass adds options with `EquipmentOptions`. `Tools`, `FightingStyle` and `Expertise` have no compiler for a subclass's answer beside its class's yet. `Subclass` is not a subclass's question.
  - `Tools` was the one field half-carried (only when the class asked none, main's TODO #309). No row used it, so it moved to refused; `Gives` no longer says it.
  - `checkSubclassRow` walks the struct's fields. Every rulebook row is checked once, before the first row is read, and a failing row panics in its words, like a rulebook status that does not read. `TestEverySubclassRowCarriesOnlyWhatItsReadersApply` fails first.
  - `TestEveryRequirementsFieldIsCarriedOrRefused` walks `Requirements`: a new field fails until someone says which list it joins.
- **The tests the review named:**
  - Every domain's spell table at every cleric level from 1 to 20 (`DomainSpellTableSuite`).
  - A Nature and a Knowledge cleric taken to 3, asked none of their level-1 questions again (`TestADomainsFirstQuestionsAreNotAskedAgain`).
  - `SubclassRowsSuite` reaches cleric 3 with no stand-in, answering its 2nd-level spell.
  - A shrunk question keeps its own words. A bard holding all but two skills is asked "Choose 2 skills (College of Lore) (… are already yours)". The count and the noun's number change, and the rest of the label stays.
- **Evidence after the merge:**
  - The creation dump and the level 1–3 ladder are identical between `main` (`9f8616e0d`) and the head, apart from timestamps.
  - `-sweep.full` gives 74,778 answers, 24,926 drafts and 0 stranded.
  - Mutants, 7 killed:
    - `subclassRowAt` with `<=`;
    - Trickery's level-3 pair wrong;
    - the languages merge dropped;
    - the shrunk label said plainly;
    - the noun's number left plural;
    - the refusal skipped;
    - an Expertise added to Lore's row (the rulebook panics in its words).
  - `resolution` gives the same two rpg-toolkit#3300 pins against `main` and the head.

## Integration: what rpg-api reads (origin/dev, pins v0.337.4)

- `internal/handlers/dnd5e/v1alpha1/character/converters.go:3640`, `subclassChoicesToProto`: `GetSubclassModifications(subclass).GrantedCantrips` becomes `choices.GrantedCantrips(subclass, level)`.
- `converters.go:3649`: `ClericSpellGrants(subclass, level)` becomes `choices.GrantedSpells(subclass, level)`. The cleric-only guard can go.
- `converters.go:3636`, `converters_test.go:76` and `internal/orchestrators/character/orchestrator.go:209` call `GetClassRequirementsWithSubclass`. Its signature is unchanged. A subclass's questions now come only at their row's level, which is level 1 for every caller today.

## Named, not built

- **Expertise cannot name a skill Lore gives at the same level.** It is judged against the sheet before the level, and 2014 gives both at bard 3. This is a question for Kirk.
- **rpg-toolkit#3284 also edits `choices/gives_test.go`.** Whichever PR merges second meets a conflict there.

- **The Assassin's replacement kit** ([rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077)).
  - The Assassin's row at rogue 3 grants the disguise kit and the poisoner's kit. A Charlatan already holds the disguise kit and is owed another tool.
  - On this path, that is a question the Assassin asks at rogue 3: offered in `Asks`, said in `Gives`, and judged and applied by `Advance` in the same level.
  - It depends on the sheet, so it needs the "granted twice becomes a choice" derivation #2077 names, not a fixed row.
