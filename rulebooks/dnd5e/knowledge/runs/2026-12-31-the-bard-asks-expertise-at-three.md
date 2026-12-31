# Run — 2026-12-31 — The bard asks Expertise at three

This run builds the bard's level 2 and 3 data from [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It starts from `main` at [`3cd3d5e61`](https://github.com/KirkDiggler/rpg-toolkit/commit/3cd3d5e61), merges `main` at [`7c27f3376`](https://github.com/KirkDiggler/rpg-toolkit/commit/7c27f3376), and touches the `rulebooks/dnd5e` module only.

## The probe: where a bard stops

A Charisma 16 bard is created and advanced through `Advance`:

- **Level 1** finalizes: two cantrips, four spells, three Bardic Inspiration uses (d6, long rest), two 1st-level slots.
- **Level 2** asks one 1st-level spell (`bard-spells-2`, options: Healing Word) and is taken; three slots.
- **Level 3** asks one 2nd-level spell (`bard-spells-3`) with no options, and `Advance` refuses: "bard level 3 requires choosing from the 2nd-level spells bard knows, and this build has none" (`unansweredContent`, `character/advance.go`).
  - A known caster's new spell is derived at the row's highest spell level only (`addDerivedSpellRequirements`). In 2014 a bard learns any level she has slots for, 1st or 2nd.
- Before this run, bard 3 also asked no Bard College (neither Lore nor Valor had a row, so `SubclassPlays` offered none), and `BardExpertise3` was declared but never asked.

## Shipped

- **Bard 3 asks Expertise in two skills** (`bardLevelRequirements`, 2014 per design R2.2).
- **`Advance` applies a level's expertise** by the rule creation uses. `expertOnto` raises a held skill to expert; the draft's compile and a level's `gainOf(...).onto` both call it. `checkExpertiseHeld` refuses a skill the sheet is not proficient in, one already expert, or one named twice, in a player's words. `checkRequirementsApplicable` no longer refuses expertise (R4.4c: it arrives with the compiler that applies it).
- **The College of Lore has a row at 3**, so it is offered. Bonus Proficiencies (`lore_bonus_proficiencies`) and Cutting Words (`cutting_words`) are marks: given, on the sheet, each saying it does not play yet.
- **Bard 2 gives Jack of All Trades (`jack_of_all_trades`) and Song of Rest (`song_of_rest`)** as marks. Before this run the sheet showed neither.
- **Bardic Inspiration is unchanged and matches 2014 to level 4:** d6, Charisma modifier uses (minimum 1), back on a long rest.
- The statuses are a `bardStatuses` family after the cleric's, with refs in `refs.Statuses`.

## Evidence

- **Failing first:** `BardLevelsSuite` failed on all four cases (no marks at 2, no expertise asked, expertise "not asked" when answered, Lore not offered), then passed. The level-3 refusal case passes on both, since it pins the gap that remains.
- **Guards that moved:** `TestTodaysOfferedSubclasses` and `TestAClassWithNothingOfferedIsNotAsked` (the bard is offered Lore and asked); `TestWhatIsNotAppliedIsStillRefused` (expertise is no longer refused); `TestTheFamiliesAreTheRulebook` (the bard family). `TestEveryOfferSaysWhatTheLevelGives` sweeps 13 subclasses, not 12. It now answers each level by its first options, and for bard 3 it stands in without the missing 2nd-level spell.
- **Sheet diff, `main` against this branch:**
  - Creation sheets for every class, subclass, race, background and answer mode are identical apart from timestamps.
  - On the levels 1–3 ladder, only the 17 bard level-2 sheets change, each gaining the two marks. Bard 3 is refused on both, for the spell.
- **Full sweep:** 74,778 answers on 24,926 drafts, 0 stranded. This is unchanged; the sweep is creation-only.
- **Mutants, all killed:** no expertise applied at a level; `expertOnto` a no-op; `gainOf` drops expertise; no proficient check; no already-expert check; no twice check; the check not called; Jack of All Trades dropped from the row; Cutting Words dropped from the Lore row; expertise count 1.
- **Consumers:** `resolution` at `main` is green with a local replace to `main` and to this branch. `session` at rpg-toolkit#3211's head (`8917c9de2`, pinned to v0.340.2) is green against v0.340.2 and against v0.340.2 with this run's source applied.

## What each unbuilt piece waits on

None of these block level 3. Each leaves a marked row.

| Feature | Waits on |
|---|---|
| Jack of All Trades (bard 2) | a check facet "made without proficiency", and half the proficiency bonus as a number |
| Song of Rest (bard 2) | hit dice spent at a short rest, and a performer's die added to them |
| Bonus Proficiencies (Lore 3) | a question that follows the subclass chosen at the same level (`NextLevelRequirements` builds the level without it) |
| Cutting Words (Lore 3) | an offer answering another creature's roll, priced from the inspiration pool |

## What still blocks level 3

Only spell content, which belongs to the casting story ([rpg-project#1951](https://github.com/KirkDiggler/rpg-project/issues/1951)). It must supply either a 2nd-level bard list, or a known caster's pick that spans levels 1 through her highest slot. The 2014 bard table: two cantrips at 1–3; spells known 4, 5, 6 at levels 1, 2, 3; slots 2 first at 1, 3 first at 2, and 4 first plus 2 second at 3.

## Not in this run

- The `inspired` status offers on attack rolls and ability checks; 2014 also allows saving throws. It ends at fight end and rests, where 2014 says 10 minutes. Both are noted, not changed.
- The College of Valor still has no row and is not offered.
