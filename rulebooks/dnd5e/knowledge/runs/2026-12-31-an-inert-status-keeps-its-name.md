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
- **Session does not build against rulebook main.** `next_level.go:323` refers to `reqs.EquipmentCategories`, which no longer exists. That comes from `character/` work on main and predates this PR, so session's suite could not be run with a replace.
- **Mutants**, each tried and restored. All were killed:
  - the inert load ignoring the saved title;
  - a changed status not read live;
  - the title never saved;
  - the rulebook's title saved;
  - the id saved as a title.
