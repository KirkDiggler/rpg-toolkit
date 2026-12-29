# Run — 2026-12-29 — Classes to level 3 S1 a fighter takes Champion at level 3

Slice [rpg-project#1952](https://github.com/KirkDiggler/rpg-project/issues/1952) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`61042d4bd`](https://github.com/KirkDiggler/rpg-toolkit/commit/61042d4bd).

## Shipped

- `Character.Advance` takes a level 2 fighter to level 3 as a Champion, saves the subclass and gives `improved_critical` with `crit_from` 19 — [rpg-toolkit#3145](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).
- `shared.ChoiceSubclass`, `ChoiceData.SubclassSelection`, `refs.TypeSubclasses`, `classes.GetSubclassGrants` / `GetSubclassGrantsGainedAtLevel` / `SubclassHasGrants`, `Character.Subclass` — [rpg-toolkit#3145](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).
- `StatusesAtLevel` gives a subclass's statuses from level 2 up — [rpg-toolkit#3145](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).

- Review fixes: the origin pinned in three tests, the narrowing pinned by a fighter-at-2 test, `cloneChoices` and `Levels` copy selection pointers, the subclass's grants pass `checkGrantsApplicable` — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).

## Decided

- The issue fixed every name and step; the builder chose only private helper shapes (`keepSubclassesWithGrants` copies the requirement rather than editing it, `chosenSubclass`, `anySubclassHasGrants`) — [rpg-project#1952 Path](https://github.com/KirkDiggler/rpg-project/issues/1952).
- The cleric validator fixture's subclass category follows step 5 to `ChoiceSubclass`, because the other reading (the validator accepting both categories) contradicts step 5 — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1952#issuecomment-8197965672).

## Found

- Every rests-on fact F1–F12 held at `61042d4bd` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1952#issuecomment-8197885683).
- `character/choices/class_comprehensive_test.go` hand-builds the cleric's domain submission, a second feeder of `validateSubclass` beside `Draft.addSubclassSubmission`; moving the category turned ten cleric validator subtests red — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1952#issuecomment-8197965672).
- `Advance` gives subclass grants only for the subclass the level's own choices name, so a row at a later class level (a Champion's 7) would need the saved `subclassID` read at that level; no such row exists yet — [rpg-toolkit#3145](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).
- `checkGrantsApplicable` checks a class's grants only; a subclass row carrying proficiencies, equipment, spells or languages would not be refused by it. The Champion's row carries a status only — [rpg-toolkit#3145](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).

## Mistaken

- The first head claimed the Champion's origin in the PR body and README with no test asserting it; two mutants on the origin and one dropping the narrowing survived the suite. All three now fail it — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).
- `cloneChoices` copied the slice only, so the first pointer a level record carries (`SubclassSelection`) was shared between the input, the returned entry and the sheet's record — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3145).
