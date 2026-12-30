# Run — 2026-12-30 — six classes get their level 1 rows: proficiencies and fixed kit

Slice [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990) (S22) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`3a9d85531`](https://github.com/KirkDiggler/rpg-toolkit/commit/3a9d85531).

## Shipped

- `getDruidGrants`, `getPaladinGrants`, `getRangerGrants`, `getSorcererGrants`, `getWarlockGrants` and `getWizardGrants` added to `classes/grant.go`. Each is one Level 1 row holding `classes.Data`'s armour, weapon and tool proficiencies and the class's fixed kit, with no features, statuses or pools. `GetGrants` has a case for each — [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990).
- `TestEveryClassLevelOneRowGivesItsClassDataProficiencies` covers all twelve classes and keeps the two homes equal. `TestEveryClassStartsWithItsFixedKit` checks the six kits against the dnd5eapi snapshot — [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990).
- In `character/level_one_rows_test.go`:
  - `TestAPaladinIsCreatedProficientWithItsGreatsword`: Strength + PB on the assembled attack.
  - `TestEachRowlessClassIsCreatedWithItsProficienciesAndKit`: all six, after save and load.
  - `TestADruidsExplorersPackIsUnpackedIntoItsContents`.

  [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990).
- `TestUnmigratedClassesGrantNothingAtAll` is deleted, because no class is left without rows. `GetGrants`' `default` comment now says that only an id that is not a class has no rows — [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990).
- `TestGetGrantsGainedAtLevel_AClassWithNoGrantsIsNil` had used the wizard as its class with no rows. It now asks for `Class("artificer")`, an id that is not a class. `TestGetGrantsGainedAtLevel_LevelOneIsUnchangedForEveryClass` now covers all twelve classes — [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990).
- `docs/status.md` now says every class is created with its level 1 proficiencies and fixed kit — [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990).

- Review minors taken after merging main (#3169): `TestADruidsExplorersPackIsUnpackedIntoItsContents` now also asserts that no `explorer-pack` is held. A keep-the-pack mutant of `materializeItem` fails on it. The `GetPoolsForLevel` godoc sentence about "a class with no rows yet" is gone, and the PR's Try-it has a druid line — [rpg-toolkit#3173 review](https://github.com/KirkDiggler/rpg-toolkit/pull/3173#pullrequestreview-6566923149).

## Decided

- The character tests build drafts with the existing `levelOneDraftOf` (first legal option for every requirement, from #3166), not a second copy of it. The paladin test starts from `newPaladinDraft` and calls `SetClass` again with a greatsword, the way a player changes a pick — [status_view_reads_pools_test.go](https://github.com/KirkDiggler/rpg-toolkit/blob/3a9d85531/rulebooks/dnd5e/character/status_view_reads_pools_test.go#L31-L34).
- The sorcerer and wizard share one weapon list, through the private `arcaneCasterWeapons`, because `classes.Data` gives both the same five weapons — [data.go](https://github.com/KirkDiggler/rpg-toolkit/blob/3a9d85531/rulebooks/dnd5e/classes/data.go#L82-L93).
- The kit test maps the snapshot's ids by name: `leather-armor`→`leather`, `explorers-pack`→`explorer-pack`, and `arrow`×20→`arrows-20`×1, since the catalog has one bundle of twenty arrows — [ammunition/types.go](https://github.com/KirkDiggler/rpg-toolkit/blob/3a9d85531/rulebooks/dnd5e/ammunition/types.go#L13).

## Found

- F1–F6 all held at `3a9d85531`. F1 was re-run: all six classes were created with no class proficiencies and none of the kit — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1990#issuecomment-8235248026).
- No fixed item overlaps an equipment choice for any of the six. The warlock's secondary-weapon choice is "any simple weapon", separate from its two fixed daggers — [requirements.go](https://github.com/KirkDiggler/rpg-toolkit/blob/3a9d85531/rulebooks/dnd5e/character/choices/requirements.go#L1906).
- Advance at levels 2 and 3, measured the same way before and after for each of the six (a throwaway probe, not committed), is identical. The druid and wizard refuse at 2 (subclass). The ranger refuses at 2 (no 1st-level spells to choose). The sorcerer takes 2 and refuses at 3. The paladin and warlock take both. `checkGrantsApplicable` only looks at rows gained above level 1 — [advance.go](https://github.com/KirkDiggler/rpg-toolkit/blob/3a9d85531/rulebooks/dnd5e/character/advance.go#L160).
- Mutants, each reverted:
  - Drop martial from the paladin row: killed by the proficiency table, the paladin greatsword test and the six-class paladin case.
  - Drop all six rows: every character-package test fails for the six — [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990).

## Mistaken

- The first full race run failed in `classes` on `TestGetGrantsGainedAtLevel_AClassWithNoGrantsIsNil`, which used the wizard as "unmigrated". My grep had looked only for the deleted test's name. Fixed as above, and the gate re-ran green — [rpg-project#1990](https://github.com/KirkDiggler/rpg-project/issues/1990).
- I first wrote my own draft builder, then found that `levelOneDraftOf` already did the same job, and replaced mine before committing — [status_view_reads_pools_test.go](https://github.com/KirkDiggler/rpg-toolkit/blob/3a9d85531/rulebooks/dnd5e/character/status_view_reads_pools_test.go#L31-L34).
