# Run — 2026-12-31 — a Dwarf fights with an axe, and every race says what its traits do

This builds [rpg-project#2088](https://github.com/KirkDiggler/rpg-project/issues/2088), found while designing [rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077#issuecomment-8259999712)'s equipment conditions. This run starts from `main` at [`2de638325`](https://github.com/KirkDiggler/rpg-toolkit/commit/2de638325) and touches the `rulebooks/dnd5e` module only.

## Shipped

- **Dwarven Combat Training.** `proficiencies` has the four weapons (battleaxes, handaxes, light hammers, warhammers), `weapons.CoveredBy` maps each to its one weapon, and the Dwarf's row gives them. A Dwarf wizard attacks with a battleaxe with the proficiency bonus (`TestADwarfWizardAttacksWithABattleaxeAsProficient`). A Dwarf fighter holds them beside martial weapons, and nothing is refused: a race's training is a grant, not a pick.
- **A race's and subrace's training reaches the sheet.** `races.Training` reads the race's `Weapons` and the subrace's `Weapons` and `Armor`. Creation used to read only `races.GetGrants`, which holds no weapons or armour for any race, so the Dwarf's row alone would not have played. The High and Wood Elf's swords and bows and the Mountain Dwarf's light and medium armour were the same: data no sheet held. `races.Grant` loses its two never-set fields, so the training has one home. A proficiency two sources give is held once: a Mountain Dwarf barbarian's light and medium armour.
- **The guard: `TestRaceTraitsSuite`.** Every race and subrace the game offers names its 2014 level-1 traits. Each is played (checked on a sheet made of the race), a row not in play (its `races.Trait` row present, with why), or not built (with why, and checked absent, so building one fails until the survey says so). Every row the data holds is named. A commented-out line, a row no reader reaches, or a new race without its survey fails it.

## Measured

- 648 sheets (every class and level-1 subclass × every offered race and subrace × Sage and Soldier) compared main against head, ignoring timestamps. 468 are identical. The other 180 only gain proficiencies, appended in order, with nothing else changed: every Dwarf the four weapons; Mountain Dwarves light and medium armour (where the class lacked them); High and Wood Elves the swords and bows the class lacked.
- `-sweep.full`: 25,232 drafts, 0 stranded.

## Found

The survey's not-built traits, listed for filing rather than built here ([rpg-project#2088](https://github.com/KirkDiggler/rpg-project/issues/2088)):
- a subrace's ability increases are never applied (creation adds only the race's);
- the Half-Elf's two +1s (`AbilityChoice` is data no question asks);
- the High Elf's wizard cantrip (`choices.HighElfCantrip` is an id nothing reads);
- the Wood Elf's speed 35;
- the Rock Gnome's tinker's tools proficiency (a subrace has no tools);
- the Forest Gnome's minor illusion and the Tiefling's thaumaturgy;
- the Dragonborn's ancestry choice;
- the Dark Elf, offered with no subrace data at all.
