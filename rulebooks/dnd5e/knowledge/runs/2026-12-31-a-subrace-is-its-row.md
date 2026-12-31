# Run — 2026-12-31 — a subrace is its row

This run builds items 1, 4 and 8 of [rpg-project#2089](https://github.com/KirkDiggler/rpg-project/issues/2089). It starts from `main` at [`0ed1978b2`](https://github.com/KirkDiggler/rpg-toolkit/commit/0ed1978b2) and touches the `rulebooks/dnd5e` module only.

## Shipped

- **Every subrace's ability increases are applied (item 1).**
  - `races.AbilityIncreases(race, subrace)` is the one reader. It sums the race's increases and the subrace row's, as `races.Training` does for weapons and armour.
  - Creation reads it in place of the race's map alone.
  - Eight subraces have a row: Hill Dwarf Wis +1, Mountain Dwarf Str +2, High Elf Int +1, Wood Elf Wis +1, Lightfoot Halfling Cha +1, Stout Halfling Con +1, Forest Gnome Dex +1, Rock Gnome Con +1.
  - The ninth subrace is the Dark Elf, which has no row (see item 8).
- **The Wood Elf walks 35 feet (item 4).**
  - `SubraceData.Speed` holds the subrace's speed when it changes its race's.
  - `races.Speed(race, subrace)` reads it. `Character.GetSpeed` and `SheetFacts` both read that one answer. The second copy, `raceSpeed`, is deleted.
  - A Wood Elf monk's Unarmored Movement adds its 10 to 35, for 45 at monk 2 (`TestAWoodElfMonkWalksThirtyFiveAndTenMore`).
- **The Dark Elf is not offered (item 8).**
  - `races.Offered(race)` is true for a race the catalogue holds, and for a subrace with a row under its race.
  - `subraceOf`, the one subrace judge, refuses a subrace with no row: "Dark Elf (Drow) is not available yet". It runs at every door that accepts a draft: `SetRace`, `ValidateChoices` (and so `ToCharacter`) and `IsRaceComplete`. A saved draft naming the Dark Elf is refused in the same words at all three (`TestASavedDarkElfDraftIsRefusedAtEveryDoor`).
  - The first push checked `Offered` in `SetRace` only, so a saved Dark Elf draft validated and finalized into an Elf under the Dark Elf's name (review 6578867092). The check now sits in `subraceOf`.
  - The other readers of a draft's subrace, found by grep, compute views and accept nothing: the offers (`RaceRequirementsFor`), `races.Training`, `races.AbilityIncreases`, `StatusesAtLevel` and the source names. Each is reached through a door only after `subraceOf`.
  - `character.Load` of a saved Dark Elf character is left as it is: it loads as an Elf at speed 30. Characters are created new until beta.
  - The race survey keeps the Dark Elf. Every one of its traits is not built, for the same reason: "not offered: the subrace has no row, and its 2014 traits are not written".
  - No Drow data is invented.
- **The race guard went red first.** `TestRaceTraitsSuite` failed on each of the eight increases and on Fleet of Foot, then passed once the readers were in place. Each of those rows has moved to "plays".

## Evidence

- **Sheet diff, `main` against this branch,** over every class, level-1 subclass, race and subrace, background, and three answer modes. Scores are all 15, so every increase moves a modifier.
  - 918 drafts per subrace change, and they change only in that subrace's score and what derives from it:
    - Hill Dwarf and Wood Elf (Wis): Wisdom modifier, Wisdom save, Wisdom skills and passive Perception. The pools sized by Wisdom also change: Warding Flare and Wrath of the Storm, in 51 Light or Tempest drafts each.
    - Wood Elf only: speed 30 to 35.
    - Mountain Dwarf (Str): Strength save and Athletics.
    - High Elf (Int): Intelligence save and Intelligence skills.
    - Forest Gnome (Dex): Dexterity save, Dexterity skills, and armour class.
    - Lightfoot Halfling (Cha): Charisma save, Charisma skills, and Bardic Inspiration in 51 bard drafts.
    - Rock Gnome and Stout Halfling (Con): Constitution save, first-level hit point gain, and maximum hit points.
  - The 918 Dark Elf drafts are gone.
  - Nothing else moves.
- **Full sweep:** 74,778 answers on 24,926 drafts, 0 stranded.
  - The drafts move from 25,232 by exactly the Dark Elf's 306, so the answers drop by 918.
  - The default sample drops from 228 to 226 answers.
- **Mutants, all killed:**
  - the subrace's increases are dropped;
  - the subrace's speed is dropped;
  - the Dark Elf is offered;
  - `SetRace` accepts it;
  - the draft reads the race's increases only;
  - the sheet's facts read a fixed speed.
- **Consumers, run with a local replace to this branch and to `main`:**
  - `resolution` at `main` and `session` at rpg-toolkit#3211's head fail the same tests against either rulebook. No consumer fixture uses a subrace.
  - `resolution`'s `TestOfferPoolCostSuite` (11 tests) fails against `main`'s rulebook as well as this branch. The Light cleric fixture picks chain mail, which rpg-toolkit#3286 offers as unavailable.

## Not in this run

Each of these needs a question that does not exist:

- the Half-Elf's two +1s (`AbilityChoice`);
- the High Elf's cantrip;
- the Rock Gnome's tinker's tools (a subrace has no tools field);
- the Forest Gnome's and the Tiefling's cantrips;
- the Dragonborn's ancestry.

Dwarven Toughness (+1 hit point a level) is a trait of its own. It is a row that hit points do not read yet.

## Integration list

- **rpg-api:**
  - The race list (`convertRaceDataToProto`) shows only the race's increases and speed. A subrace's increases and the Wood Elf's 35 are on the toolkit's sheet but not in that list.
  - The converter still maps the Dark Elf. A draft that names it is now refused in words.
- **Web:** the race picker should not offer the Dark Elf.
