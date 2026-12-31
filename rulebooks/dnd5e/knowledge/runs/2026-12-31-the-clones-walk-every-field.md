# Run: 2026-12-31: Classes to level 3: the clones walk every field

This repairs merged work on slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e` only.

## Shipped

- **`TestCloneSpendProfileCarriesEveryField` and `TestDefinitionCloneCarriesEveryField`** (`combat/actions`). Each fills every exported field of the type by reflection, through every pointer, slice, map and nested struct, twelve levels deep. Each test then checks that:
  - the clone equals the original;
  - changing every field of the clone leaves the original unchanged.

  A field added tomorrow is covered the day it is added. This closes review 6576947869's surviving mutant: `CloneSpendProfile` dropping `GrantsInSpeeds` would charge a Dash's ki and bank nothing, with no error.
- **Disciple of Life's doc** now says it is owned by its mark, not by the class and subclass. This was review 6576603907's nit on rpg-toolkit#3274; the commit was not in #3275's merge.

## Evidence

- The walk found no clone gap on main.
- Mutants killed:
  - the measure dropped;
  - a map aliased (Pools);
  - the attack shared;
  - the sequence shared.

## Left

- Nothing.
