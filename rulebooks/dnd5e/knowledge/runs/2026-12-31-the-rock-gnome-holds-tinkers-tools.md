# Run — 2026-12-31 — the Rock Gnome holds tinker's tools

This run builds item 1 of the race survey in [rpg-project#2089](https://github.com/KirkDiggler/rpg-project/issues/2089): the Rock Gnome's tinker's tools, a grant. It starts from `main` at [`3cd3d5e61`](https://github.com/KirkDiggler/rpg-toolkit/commit/3cd3d5e61) and touches the `rulebooks/dnd5e` module only.

## Shipped

- **`SubraceData.Tools`**, set on the Rock Gnome to tinker's tools.
- **`races.Training` is the one reader of a race's tools.** It now returns tools beside weapons and armour: the race's `Data.Tools`, which existed and was read by nothing, and the subrace's `Tools`.
- **Both readers ask `races.Training`:**
  - creation's `compileProficiencies`;
  - `grantsOf`, the judge of a proficiency from two sources. `grantsOf` now takes the subrace and names it as the source ("Rock Gnome").
- **The second path is gone.** `races.Grant.ToolProficiencies` was set by no race and read in those same two places. It is deleted.
- **The race guard went red first.** The survey's Tinker row is split in two:
  - "Tinker (tinker's tools)" plays;
  - "Tinker (devices)" stays a row not in play, because nothing builds the devices.
- **The repeated-tool rule holds** (`TestARockGnomesTinkersToolsFollowTheRepeatedToolRule`):
  - A Rock Gnome Guild Artisan is still offered tinker's tools, for the item. The label says the proficiency is already hers. She keeps the item and holds the proficiency once.
  - A Rock Gnome monk's tool question leaves tinker's tools out, and says so.
- **The rpg-toolkit#3293 review nit:** one assert that `dwarven_toughness` records the Dwarf as its origin. A mutant that drops the origin is killed.

## Evidence

- **Sheet diff, `main` against this branch.** It covers every class, level-1 subclass, race and subrace, background, and three answer modes: 15,606 drafts.
  - Only Rock Gnomes change.
  - All 918 Rock Gnome drafts gain tinker's tools.
  - 54 of them change their pick in the held-first answer mode, which picks what the draft already holds first: a Folk Hero, Guild Artisan or Guild Merchant now takes the tinker's tools item, where it took alchemist's supplies. Three monks among them then pick alchemist's supplies for the monk's tools, where they picked brewer's supplies.
  - No score, hit point or other derived value moves.
- **Full sweep:** 74,778 answers on 24,926 drafts, 0 stranded. This is unchanged.
- **Mutants, all killed:**
  - the subrace's tools are not read;
  - the row's tools are dropped;
  - creation drops the race's tools;
  - the judge drops them;
  - the draft's judge ignores the subrace;
  - the toughness loses its origin.
- **Consumers.** `resolution` at `main` and `session` at rpg-toolkit#3211's head (`8917c9de2`) both pin rulebook v0.340.2.
  - Against rulebook `main` they fail to build, with or without this change: `status.IsBookkeeping` and `status.Rows` are undefined since rpg-toolkit#3289.
  - With this change's source applied onto v0.340.2, both are green, the same as plain v0.340.2.

## Not in this run

- The Tinker's devices and Artificer's Lore stay rows not in play.
- The survey's other items wait on Kirk's rulings (#2089 comment 8267339759).
