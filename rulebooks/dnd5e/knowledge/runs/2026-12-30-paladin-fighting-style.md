# Run — 2026-12-30 — classes to level 3 S7 a paladin's fighting style at level 2

Slice [rpg-project#1966](https://github.com/KirkDiggler/rpg-project/issues/1966) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`5a752508d`](https://github.com/KirkDiggler/rpg-toolkit/commit/5a752508d).

## Shipped

- The paladin's requirement table asks for a fighting style at level 2: Defense, Dueling, Great Weapon Fighting or Protection. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).
- `fightingStyleGiving` is the one giving for a chosen style. Creation and `Advance` both use it. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).
- `Advance` gives a level's chosen style. `checkRequirementsApplicable` no longer refuses one. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).
- `StatusesAtLevel` gives a style at the level the class's requirement rows ask for it. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).
- `refs.TypeFightingStyles` (`"fighting_styles"`) sits beside `TypeSubclasses`. Nothing in this slice uses it. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).

## Decided

- `StatusesAtLevel` refuses an unknown style at every level, not only at the level where the class asks for its style. This keeps the existing "unknown style" refusal meaning what it meant. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).
- A style named for a class whose rows never ask for one is given at no level. This follows the issue's step 4, read literally ("given at the level the class's requirements ask for it"). See [rpg-project#1966 Path step 4](https://github.com/KirkDiggler/rpg-project/issues/1966).
- `Advance` gives the style after the class's grant statuses and before the subclass's. `StatusesAtLevel`'s loop uses the same order, so the mirror test compares equal slices. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).
- This record lives under the module's `knowledge/runs/`, where the two sibling slices' records are, even though the PR also changes the root `docs/status.md`. The lead moved it there after the PR opened. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).

- `refs.TypeFightingStyles` was added to the path by the lead after the PR opened. The session slice that follows composes `dnd5e:fighting_styles:<style>` from it, the way it composes subclass refs. There is no catalog and no accessor. The constant matches its neighbours in `refs/module.go`, which carry no per-line doc comment. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).

## Found

- Every fact in the issue's Rests on held at `5a752508d`. Before this change, a drafted level 1 paladin advanced to 2 with no choices. See [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1966#issuecomment-8229175134).
- The ranger still asks for its style at level 1, and `StatusesAtLevel` still gives it there, because its row carries the requirement at 1. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).

## Mistaken

- The first draft of `TestAPaladinIsRefusedLevelTwoWithoutAFightingStyle` compared two `ToData` results whole. `ToData` stamps `UpdatedAt` with the wall clock, so the comparison failed once the implementation was correct. The stamp is now zeroed on both sides, the way `TestARefusedAdvanceChangesNothing` already does it. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).
- The two declared departures, an unknown style refused at every level and no style for a class that never asks for one, shipped with no test. The independent review's mutants M6 and M9 survived. `TestStatusesAtLevelGivesAPaladinItsStyleAtTwo` now asserts a bard holds no style at 2, and `TestRefusals` now refuses an unknown style for a level 1 paladin and a level 3 bard. Re-run under each mutant, both tests fail. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).
- `chosenFightingStyle`'s doc said the validator holds the choice to one option. That is false while rpg-toolkit#3147 is open: two answers for one choice are accepted and the first is taken. The doc now says so. See [rpg-toolkit#3147](https://github.com/KirkDiggler/rpg-toolkit/issues/3147).
