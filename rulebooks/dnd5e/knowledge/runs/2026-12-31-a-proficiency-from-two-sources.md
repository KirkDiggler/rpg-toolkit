# Run — 2026-12-31 — a proficiency from two sources

Base: `main` at `024163c28`. Issue [rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077), the review of rpg-toolkit#3246. The shape and the decisions are in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2077#issuecomment-8251199687).

## Shipped

- **A chosen duplicate is refused at creation**, as Advance already refuses one (`Draft.checkNothingChosenTwice`).
  - A skill, tool or language an answer chooses that the race, the background or the class's or subclass's level-1 rows grant: "Stealth is already yours from Criminal; choose another".
  - One two answers both choose: "Perception is chosen twice (Half-Elf and Rogue); choose another".
  - It is read on the finished draft, so the order of setting does not matter. Sources are named in the sheet's order (race, subrace, background, class, subclass).
  - An Entertainer's, Folk Hero's or Guild Artisan's equipment-picked tool counts as chosen.
  - A skill chosen at a rank (the Knowledge domain's) is not judged, because it asks for the rank.
- **A granted duplicate is held once and said on the sheet**: `Character.GrantedTwice()`, for skills and tools only.
  - Example: "Thieves' Tools: granted by Criminal and by Rogue; another tool may be taken in its place, which is not offered yet".
  - It is derived from race, background and every class and subclass row taken, never stored. A save and a load say the same.
  - One source granting again owes nothing. A language owes nothing either, because 2014's rule names skills and tools only.
- **"Same kind" is a data pick** (`sameKind`): any skill for a skill, any tool for a tool. Narrowing a tool to its category is an edition or world-owner pick, and it lives in that one table entry.
- **An offer never asks for more than it offers.** When what is left is fewer than the count, the count shrinks and the label says why: "Choose 2 skills (History is already yours)".
  - `Advance` now judges a level's proficiency answers against that same view (`Character.offerProficiencies`). Before, it judged the class's untrimmed row, so a shrunk offer could not be answered.
  - The already-held refusal runs before the judge, so its words reach the player.
- **A held tool is refused by its title** ("already proficient in Herbalism Kit").
- **Creation reads level-1 rows through `levelRows`**, the seam Advance reads.

## Found

- **Creation sweep, main against head.** Every class × level-1 subclass × 14 races and subraces × 17 backgrounds, first and last options: 7,956 builds, 7,514 built on main.
  - 4,754 are byte-identical.
  - The other 2,760 were built on main and are refused on head. Every one is a real chosen duplicate: a class pick that the background, race or another pick already gives. The largest groups are Religion from Acolyte or Hermit, Insight from Acolyte or Guild Artisan, and Perception from Elf.
  - Nothing else moved. The seven granted-twice combinations (Rogue with Criminal, Spy or Urchin; Druid with Hermit; Half-orc Soldier; Elf with Pirate or Sailor) build identically, because `GrantedTwice` is derived.
- **The host is now a prerequisite.** A creation screen that offers a class skill the background grants leads to a refusal at finalize. The words are right, but the web should leave such a skill out or mark it.
- **Fixtures with duplicates.** About 75 tests in this module chose a skill their own background grants (a cleric's Medicine and Religion beside Hermit, a fighter's Athletics beside Soldier, a rogue's Stealth beside Criminal). Their picks are changed and nothing else.
  - In resolution, `TestOfferPoolCostSuite` (`offer_pool_cost_test.go:62`) does the same and fails against this branch. The bump that takes this rulebook changes that fixture.
  - Resolution's other failures are the nine already failing against rulebook main.
  - Encounter is green. Session does not build against rulebook main, which predates this work.
- **The real Charlatan Assassin.** rpg-toolkit#3241 merged while this was in CI, and rogue 3 now asks for an archetype. After the merge, the sheet says "Disguise Kit: granted by Charlatan and by Assassin". The test-only rogue-3 row is gone.
- **What is left: the replacement choice itself.** It needs three things:
  - a question that can follow another answer in the same level, since the Assassin's kits come with the subclass chosen at rogue 3;
  - more than one tool or skill question from one source;
  - the host asking and sending it.

## Mistaken

- The first short-offer test passed for the wrong reason. Its test-only row handed back the same pointer every call, and `NextLevelRequirements` trimmed it in place, so `Advance` was judged against the trimmed copy by accident. A row is fresh per call, as the rulebook's are, and the test now proves `Advance` judges the trimmed view itself.
- The first subclass-rows test was vacuous. The fixture's Hermit already grants the herbalism kit the test-only row added. The mutant dropping subclass rows survived it. A poisoner's kit, which no fixture source gives, kills it.
