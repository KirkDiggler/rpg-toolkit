# Run — 2026-12-31 — Classes to level 3: an inert copy keeps a name that reads like the rulebook's

These are two leftovers from rpg-toolkit#3245 ([rpg-project#2073](https://github.com/KirkDiggler/rpg-project/issues/2073)), story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e` only.

## Shipped

- **`ToData` keeps an inert copy's title even when it equals the rulebook's title for that id.**
  - The omit rule exists for copies the rulebook plays: their title comes back from the rulebook.
  - An inert copy is shown only by its saved title. Omitted once, it showed as its id from then on.
  - The case is a world entry the rulebook now names (for example `dodging`, titled "Dodging") whose held copy does not fit the rulebook's status.
- **The "shares nothing" clone test finds its fields by reflection.** It changes every map and slice of the clone, all the way down, and adds a key to each map. A map or slice field added to `Data` that the clone shares now turns it red.

## Proof

- **Failing first:** `TestAnInertCopyTitledAsTheRulebookKeepsItsTitle`. It loads and saves twice and asserts the title is kept each time.
- **Mutants**, each tried and restored:
  - the inert skip turned off: killed;
  - `With`, `Have` or `Marks` shared by the clone: killed;
  - a new `[]string` field added to `Data` and shared by `out := d`: killed.
- **`TestNoRulebookStatusSavesATitle`** is still green, so copies the rulebook plays save as before.

## Not done

- `EndedWords` taking the held status itself, so a caller cannot misstate the inert flag. This was named on #2073 and is left there.
