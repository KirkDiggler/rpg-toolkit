# Run — 2026-12-31 — Classes to level 3: an inert status keeps its name

Slice [rpg-project#2073](https://github.com/KirkDiggler/rpg-project/issues/2073) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). The shape and its reasons are in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2073#issuecomment-8250487790). Module `rulebooks/dnd5e` (`status`) only.

## Shipped

- **`Data.Title` (`"title"`): the name a status was shown under while it played.**
  - It is one word, not a snapshot. A status that plays is read live; only the inert load reads the saved title.
  - It is saved unless it equals the id or the rulebook's own title for that id. The rulebook is code, so its title goes only with its id.
- **An inert load titles a status by its saved title:**
  - gone: the saved title;
  - broken: the saved title;
  - clash: the saved title, the author's name, not the rulebook's;
  - changed: the entry compiles, so its name is read live (`SayGiven`).
- **An old save with no title** is titled by its id, as before, and is saved again without one. Nothing migrates: a release wipes data, and characters are created new until beta.

## Named, not done

- **`EndedWords` taking the held status** (the reviewer's nit). Its one caller, resolution's rpg-toolkit#3240, is in review at v0.339.4, and switching would mean a second pin dance. It is named on #2073 for when a second caller arrives.

## Found

- **Resolution at its bump.** One fixture goes red: `TestOutAndInAgainOnTheSameTurnDealsNothing`. A hand-written place status with no title is now saved with its title, so the place reads as dirty. That is true: the saved shape gained a word, and a real place is saved once with it. The fixture should carry the title.
  - Run against #3240's tree with a replace: that is the one red.
  - Run against resolution main: the same red, plus the monk fixture that #3240 fixes.
- **Session builds after all.** The `EquipmentCategories` loop is gone at session's integration head (rpg-toolkit#3216 removed it).
- **Mutants**, each tried and restored. All were killed:
  - the inert load ignoring the saved title;
  - a changed status not read live;
  - the title never saved;
  - the rulebook's title saved;
  - the id saved as a title.

## The fix round (review 6572943252)

- **The sheets dropped the title** (blocker). `character` and `monster` each copied `status.Data` field by field (`cloneStatuses`) on Load, ToData, `Statuses()` and `SetStatuses`, and neither copied `Title`. So the issue's own case, Feasted on a character, was not fixed: status's tests passed, and no test took a titled status through a sheet. Two changes:
  - **The instance.** Both sheets now copy with `status.CloneAll`.
  - **What permitted it.** `status.Data.Clone` is now the one copy of a saved status, and a reflect test fails when `Data` gains a field the clone does not copy. It sets every field, clones, compares field by field, and checks that nothing is shared. Resolution's `cloneStatusData` (`long_rest.go`) is the next to switch, at its bump.
  - **Pinned red first.** `TestASavedSheetKeepsTheNameOfAStatusTheWorldDeleted` gives a character Feasted, saves it, round-trips it through JSON and loads it, then reads it with a game whose list lacks Feasted: the title is "Feasted". The inert row in `TestReadWithAGameLackingItItIsInert` now reads "Feasted" too. The monster counterpart, `TestAHeldStatusKeepsItsTitleThroughTheSheet`, covers Load, ToData and SetStatuses.
- **Typed rulebook titles were saved** (important). The omit rule compared against the rulebook template's title, but a typed copy is titled by its type ("Poison Immunity"), so every skeleton, zombie and animated armor immunity re-saved a title. The monster clone hid this, and fixing the clone turned three `TestCatalogStatusesSuite` tests red. The rule now compares against the title the rulebook gives the copy (`rulebookTitleOf`: the template title, typed by what the copy holds).
- **The claim, proved.**
  - `TestNoRulebookStatusSavesATitle` gives every rulebook status, with every hole filled and the typed ones under each of the 13 damage types: 80 givings, none saving a title. A control checks that some copies really are typed.
  - Main against head: a character and a monster holding each of the 80 givings save byte-identical sheets. The probe catches the template-title mutant ("Acid Immunity" and the rest appear).
- **The wording** (minor). The title is the name last saved, not the name last shown: a rename followed by a deletion before the next save shows the old name. `Data.Title`'s doc, the inert load's doc and docs/status.md now say so.
- **rpg-api stores a character as JSON** (`entities.Character{Data *character.Data}`, marshalled whole in `repositories/character/redis.go`). The title round-trips there, and no field mapping drops it.
- **Mutants**, each tried and restored. All were killed:
  - the clone drops `Title`;
  - `With` is shared;
  - `Marks` is shared;
  - a nested hole value is shared;
  - the omit rule compares the template title.
- **Consumers, with a replace onto this head** (which carries rulebook main too). Failures are compared against the same consumers replaced onto rulebook main alone, so only this change's own reds are counted.
  - **Resolution** at rpg-toolkit#3240's head: seven reds, all fixtures. Its hand-written world statuses carry no title, so they model a save from before titles, and the first re-save writes one. A sheet that "nothing touched" therefore reads as written. The reds are in `TestBoundaryStatusesSuite` (a relocation; an inert changed copy), `TestCastStatusSuite`, `TestGiveStatusStatusesSuite` (twice), `TestMoveStatusSuite`, `TestPlacesSuite` and `TestStrikeCourierSuite`. With `ToData` made to save no title, every one goes green, so each is caused by the title key alone. The fixtures carry their titles at resolution's bump; no test is relaxed.
  - **Session** at the integration branch: `TestAnInertWorldStatusDoesNothingAndItsHolderActs` (gone, changed, broken) expects "bulls-strength" and gets "Bull's strength". That is the feature working.
- **A changed inert copy is not saved unchanged.** Its title is read live, so after a world owner renames its entry, the holder's sheet is written once under the new name. The inert load's doc now says so.
