# Run — 2026-12-31 — a proficiency from two sources

Base: `main` at `024163c28`. Issue [rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077), the review of rpg-toolkit#3246. The shape and the decisions are in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2077#issuecomment-8251199687).

## Shipped

- **A chosen duplicate is refused at every creation door, by one judge** (`Draft.duplicate`), as Advance's doors ask one. `ValidateChoices`, `IsRaceComplete`/`IsClassComplete`/`IsBackgroundComplete`, `Progress` and `ToCharacter` say the same words; `TestEveryCreationDoorAgreesOnADuplicateInEveryOrder` walks them for one duplicate draft in every order.
  - A skill, tool or language an answer chooses that the race, the background or the class's or subclass's level-1 rows grant: "Stealth is already yours from Criminal; choose another".
  - One two answers both choose: "Perception is chosen twice (Half-Elf and Rogue); choose another".
  - It is read on the finished draft, so the order of setting does not matter. Sources are named in the sheet's order (race, subrace, background, class, subclass).
  - The step that must change is the later source in that order, and only it goes incomplete: a background set after the class's Stealth leaves the CLASS incomplete, in words, never a silent drop. No setter refuses for a duplicate, so the order the steps are set in never changes what the player is told. Progress is recomputed on every set (`refreshProgress`), so a step can go back to incomplete.
  - The domain language check (`validateSubclassLanguages`) was a second judge of the same fact and spoke first, so the one judge's language words never reached a player. It is deleted: "Dwarvish is chosen twice (Human and Knowledge Domain); choose another".
- **The creation offers are draft-aware, and they are what every door judges by.** `Draft.ClassRequirements`, `RaceRequirements` and `BackgroundRequirements` are each the one requirement for their step. They are trimmed by `offerHeld`, the function a level's offer uses. Every door reads them: SetClass's skill count, `ValidateChoices`, `Is*Complete`, Progress, and so ToCharacter. An offer can therefore never ask for what a judge refuses, nor offer what one refuses.
  - A step's offer leaves out every grant and the picks of the sources the sheet takes before it. It never leaves out a later source's pick, because that duplicate is the later source's to change.
  - `offerHeld` copies each question it trims. A subclass's added questions are the rulebook's own pointers, and trimming them in place had been changing every later Knowledge cleric's question.
  - A subclass's skill question at proficiency (the Nature domain's) is trimmed too. One at a rank (Knowledge's) is not. Asked beside a Criminal background, a rogue's skills read "Choose 4 skills (Deception and Stealth are already yours)". Asked before any background exists, the class offers its whole list; the background set later makes a now-duplicate pick incomplete with the words.
- **This departs from 2014, on purpose.** 2014 keeps a chosen duplicate and lets ANY skill (or tool) replace it. This build asks for another from the same question's options. What a player loses is the reach beyond those options. Grants alone never leave a class's list short of its count: a probe of every class × race and subrace × background (3,672 drafts) found none. A player's own other picks can, and then the offer shrinks and says why. Which way a world rules is an edition or world-owner pick, not yet a setting.
  - An Entertainer's, Folk Hero's or Guild Artisan's equipment-picked tool counts as chosen.
  - A skill chosen at a rank (the Knowledge domain's) is not judged, because it asks for the rank.
- **A granted duplicate is held once and said on the sheet**: `Character.GrantedTwice()`, for skills and tools only.
  - Example: "Thieves' Tools: granted by Criminal and by Rogue; another tool may be taken in its place, which is not offered yet".
  - It is derived from race, background and every class and subclass row taken, never stored. A save and a load say the same.
  - One source granting again owes nothing. A language owes nothing either, because 2014's rule names skills and tools only.
- **"Same kind" is a data pick** (`sameKind`): any skill for a skill, any tool for a tool. Narrowing a tool to its category is an edition or world-owner pick, and it lives in that one table entry.
- **An offer never asks for more than it offers.** When what is left is fewer than the count, the count shrinks and the label is said again for it: "Choose 1 skill (History is already yours)". When nothing is left, the question is not asked at all, and the level is taken with no answer for it.
  - `Advance` now judges a level's proficiency answers against that same view (`Character.offerProficiencies`). Before, it judged the class's untrimmed row, so a shrunk offer could not be answered.
  - The already-held refusal runs before the judge, so its words reach the player.
- **A held tool is refused by its title** ("already proficient in Herbalism Kit").
- **Creation reads level-1 rows through `levelRows`**, the seam Advance reads.

## Found

- **The offer sweep** (`TestEveryOfferAnsweredFromItselfIsAccepted`). It covers every class × level-1 subclass × race and subrace × background, and varies every race pick one question at a time. A pick that meets nothing relevant (no option of any question, no grant) is represented by one such pick, so the sweep is exhaustive up to that renaming.
  - Each draft is answered from its own offers and walked through every door.
  - At head: 25,232 drafts, 0 stranded.
  - Before the judges read the offer, the unreduced sweep (68,238 drafts) found 814 stranded. One was the review's half-elf (History and Medicine) Acolyte Life cleric, whose offer asks for one skill while the setter demanded two.
  - At that point the Nature domain's skill question was still untrimmed, which made 1,231 more drafts fail the same way.
  - It takes 138s under `-race` locally and is in the test-budget allowlist.
- **Creation sweep, main against head.** Every class × level-1 subclass × 14 races and subraces × 17 backgrounds, first and last options: 7,956 builds, 7,514 built on main.
  - 4,754 are byte-identical.
  - The other 2,760 were built on main and are refused on head. Every one is a real chosen duplicate: a class pick that the background, race or another pick already gives. The largest groups are Religion from Acolyte or Hermit, Insight from Acolyte or Guild Artisan, and Perception from Elf.
  - Nothing else moved. The seven granted-twice combinations (Rogue with Criminal, Spy or Urchin; Druid with Hermit; Half-orc Soldier; Elf with Pirate or Sailor) build identically, because `GrantedTwice` is derived.
- **The host is now a prerequisite.** A creation screen that offers a class skill the background grants leads to a refusal at finalize. The words are right, but the web should leave such a skill out or mark it.
- **Fixtures with duplicates.** About 75 tests in this module chose a skill their own background grants (a cleric's Medicine and Religion beside Hermit, a fighter's Athletics beside Soldier, a rogue's Stealth beside Criminal). Their picks are changed and nothing else.
  - In resolution, `TestOfferPoolCostSuite` (`offer_pool_cost_test.go:62`) does the same and fails against this branch. The bump that takes this rulebook changes that fixture.
  - Resolution's other failures are the nine already failing against rulebook main.
  - Encounter is green.
- **The real Charlatan Assassin.** rpg-toolkit#3241 merged while this was in CI, and rogue 3 now asks for an archetype. After the merge, the sheet says "Disguise Kit: granted by Charlatan and by Assassin". The test-only rogue-3 row is gone.
- **What is left: the replacement choice itself.** It needs three things:
  - a question that can follow another answer in the same level, since the Assassin's kits come with the subclass chosen at rogue 3;
  - more than one tool or skill question from one source;
  - the host asking and sending it.

## Mistaken

- The first short-offer test passed for the wrong reason. Its test-only row handed back the same pointer every call, and `NextLevelRequirements` trimmed it in place, so `Advance` was judged against the trimmed copy by accident. A row is fresh per call, as the rulebook's are, and the test now proves `Advance` judges the trimmed view itself.
- The second version judged by the raw requirements while it offered the trimmed ones: a draft whose offer asked for one skill was refused at the setter for not giving two, and refused at every door for giving two. The closure review of fdd785d57 found it with one probe. The fix is one requirement for the offer and every judge, not two computations that should agree.
- The first version refused only at `ToCharacter`. `ValidateChoices`, `IsClassComplete` and `Progress` all said a duplicate draft was fine, the offer still listed the duplicate, and a shrunk offer kept its old count in the label ("Choose 2 skills" asking one). A count of 0 was asked ("Must choose 0 skills"). The review of 0d9b94dfe found all of it.
- The first subclass-rows test was vacuous. The fixture's Hermit already grants the herbalism kit the test-only row added. The mutant dropping subclass rows survived it. A poisoner's kit, which no fixture source gives, kills it.
