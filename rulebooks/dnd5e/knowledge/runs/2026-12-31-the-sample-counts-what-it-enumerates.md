# Run — 2026-12-31 — The sample counts what it enumerates

Three pins left by review 6575478970 on rpg-toolkit#3268 ([rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077)), carried in the rpg-project#2083 PR as their own commit.

## Shipped

- **`TestEveryOfferAnsweredFromItselfIsAccepted` asserts the exact count it enumerates** (`sweepEnumerated`, 25,232), in the sample and in the full run.
  - The old guard (`swept*stride > 25000`) rounded each class up to a multiple of 61, so it could not see a shrunken enumeration.
  - With the in-place trim put back, the default run now goes red on every try: 24,966 enumerated, still 0 stranded.
- **A background's equipment question whose pick is a tool proficiency names a later step's pick:** "Choose your musical instrument (Bagpipes, Drum and Dulcimer are your Bard picks)". These are the Entertainer's instrument and the Folk Hero's and Guild Artisan's tools, named once in `toolGivingEquipment`, which the duplicate judge also reads.
  - It is the background's one requirement, so the offer can say it truthfully. Its pick is the tool proficiency the judge counts.
  - Nothing is left out of it, because an equipment question is not trimmed.
- **Pins:**
  - the language note ("Choose 1 language (Dwarvish and Elvish are your Knowledge Domain picks)");
  - the skill note with nothing held (a Half-Elf before a background, beside a Rogue);
  - `laterPicks` reads what is left, not every option (a held Insight that a Rogue also chose is not named as the Rogue's), for skills and for tools;
  - the equipment question and its list are copies.

## Found

- **Mutants, each tried and restored, all killed:**
  - the skill note and the language note needing a trim;
  - `laterPicks` over options, for skills and for tools;
  - the equipment note off;
  - the equipment question's copy dropped;
  - the list's clone dropped.
- **The count is exact,** so a content change (a race, a background, a question's options) states its new count. A floor would not have caught the in-place trim, which removed 266 drafts.
