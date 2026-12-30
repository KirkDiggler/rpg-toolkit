# Run — 2026-12-30 — resource pool S3b the status view reads a class's pools from its rows

Slice [rpg-toolkit#3151](https://github.com/KirkDiggler/rpg-toolkit/issues/3151) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`646b7f879`](https://github.com/KirkDiggler/rpg-toolkit/commit/646b7f879).

## Shipped

- `ownerResourceReports` allows a held key when `poolsTheRulebookGives` says the rulebook gives it: the keys `buildClassResources` builds for each class in the level record, at that class's level and the character level — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- Deleted: `ownerResourceAllowed`, its `switch` over six classes and its comment; a druid, paladin, ranger, sorcerer, warlock or wizard gets its status view (closes rpg-toolkit#1974) — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- `TestAWizardWearingTheCloakGetsBothViews` and `WorldStatusOutOfPlaySuite.feasted` use a wizard again; both files are byte-identical to their state before #3154 — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- Docs: `StatusView` and `ownerResourceReports` godoc, `character/CLAUDE.md` new-class checklist step 2, the component page's "The status view reads the same pools" — [`57913a395`](https://github.com/KirkDiggler/rpg-toolkit/commit/57913a3959f1d6ed20fe5b96ec95f6a51f92628e).

## Decided

- The allowed set is asked of `buildClassResources` itself, not of a new helper in `draft.go`: it already returns a fresh map and only reads the sheet (`char.id`, `GetAbilityModifier`), so the Path's optional helper was not needed — [rpg-toolkit#3151 Path](https://github.com/KirkDiggler/rpg-toolkit/issues/3151).
- The private helper is named `poolsTheRulebookGives`; the issue left the name to the builder — [rpg-toolkit#3151 Path](https://github.com/KirkDiggler/rpg-toolkit/issues/3151).
- The refusal reads `resource <key> is not a pool the rulebook gives this <class>`, naming `c.classID` as the class, because there is no owner catalog left to name; `ClericFinalizeSuite/TestStatusProjectionStillRejectsCrossClassResources` asserts the new text — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- The cloak test takes back its name from before #3154, `TestAWizardWearingTheCloakGetsBothViews`, since "go back to a wizard" undoes the rename too — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- The every-class test makes each class's draft by answering each level-1 requirement with its first options (`levelOneDraftOf`), because no draft fixture existed for druid, sorcerer or warlock; nothing is seeded — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- `TestEveryClassWithAPoolAllowsItsHitDice` is deleted rather than ported: it pinned the deleted switch, and the every-class view test asserts hit dice in every view — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- `TestEveryFeatureWithAPoolIsInBothCatalogsItBelongsIn` is renamed `TestEveryFeatureWithAPoolNamesAPoolItsClassesRowsBring` and asks `classes.GetPoolsForLevel(class, 2)` for the feature's pool; level 2 is the lowest level at which every listed feature's pool is brought — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- `TestEveryClassInTheRecordIsAsked` writes a fighter-and-monk level record by hand, as `TestLoadSizingCountsHitDiceByTheCharacterLevel` does, because `Load` refuses two classes (R2.4) and no public path makes one; without it the "ask one class only" mutants survive — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).

## Found

- Every rests-on fact F1–F6 held at `646b7f879`; `resources.DisplayName` already names slot levels 1 to 9, so step 3 added nothing — [rests-on comment](https://github.com/KirkDiggler/rpg-toolkit/issues/3151#issuecomment-8232112260).
- The check is stricter than the switch in one way: it asks at the class's level, so a level 1 monk holding ki or a level 1 bard holding 2nd-level slots is refused, where the switch allowed ki on any monk — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
- `go -C docs/architecture/draw run . -check` reads proof rows inside `<details>` only; the pool tables on the character page are not folded, so their test names are not checked by it — [proof.go at base](https://github.com/KirkDiggler/rpg-toolkit/blob/646b7f879/docs/architecture/draw/proof.go#L151-L176).
- `validateFeatureResource` compares a feature's class with `c.classID`, the character's first class; unchanged here, and correct while R2.4 refuses a second class — [status_view.go at head](https://github.com/KirkDiggler/rpg-toolkit/blob/57913a3959f1d6ed20fe5b96ec95f6a51f92628e/rulebooks/dnd5e/character/status_view.go).
- Mutants, each tried on the working tree and reverted:
  - Allow any held key: killed (`TestAFighterCarryingKiIsRefused`, `TestASheetCarryingAnUnknownKeyIsRefused`, `TestALevelOneMonkCarryingKiIsRefused`, `TestABardCarryingSecondLevelSlotsAtLevelOneIsRefused`, `TestStatusViewRejectsCrossClassOwnerResourceKey`, the cleric refusal).
  - Ask only the first class in the record: killed (`TestEveryClassInTheRecordIsAsked`).
  - Ask only `c.classID`: killed (`TestEveryClassInTheRecordIsAsked`).
  - Drop the spell slot pools from what is allowed: killed (`TestEveryFreshlyFinalizedClassGetsItsStatusView` for bard, cleric, druid, sorcerer, wizard; `TestAWizardsViewNamesItsSlots`; the bard and cleric view tests).
  - Ask every class at class level 19: killed (`TestALevelOneMonkCarryingKiIsRefused`, `TestABardCarryingSecondLevelSlotsAtLevelOneIsRefused`).
  - All of the above: [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).

## Mistaken

- The first draft of the component page said a key with no display name "is refused as before", history in a law doc; the genre grep caught it before the commit and it now reads "is refused too" — [rpg-toolkit#3166](https://github.com/KirkDiggler/rpg-toolkit/pull/3166).
