# Run — 2026-12-31 — Every giving is told once

[rpg-project#2015](https://github.com/KirkDiggler/rpg-project/issues/2015), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. No pin change: the tests use site statuses, not Frenzy.

## Shipped

**The primitive: one teller per giving.** `givenRecord.Told` marks a giving as told.
- The door tellers set it as they read: `appliedStatuses` (GiveStatus, casts, contests, obey, a strike's on-hit) and `givenEffects` (activations).
- A cast sets it on its own keepers, which its outcome tells as its concentration.
- `courier.untoldGivings` tells whatever is left, in the door's shape (`ImposedEffect`, with `Deepened`).

Where the untold givings go:
- `Output.Given`, the twin of `Output.Ended`, for every Resolve.
- `BoundaryOutcome.Given` for a boundary, moved there the way `Ended` is.
- `LongRestOutput.Given` and `ShortRestOutput.Given` for the rests.
- A giving to a place goes in none of them, by the same rule `Output.Ended` uses.

## Tests

Each drives a real door: Boundary, LongRest, ShortRest and Strike.

- `TestABoundaryTellsAStatusAStepGave`
- `TestABoundaryTellsADeepening` (exhaustion 2 to 3, at the held copy's address)
- `TestALongRestTellsAStatusAStepGave`
- `TestAShortRestTellsAStatusAStepGave`
- `TestAStrikeThatEndsAStatusTellsWhatItsEndingGave`
- `TestAGivingTheOutcomeTellsIsNotToldTwice`

Assertions added to existing tests:
- Fog Cloud: its place and keepers are not told twice.
- A place's occupant marker is told on entry.
- A driven Disengage's giving is not told twice.

## Found

- **R4 settled: a strike did not tell a giving made by an ending inside its damage.** The on-hit mark covers only the on-hit `giveOne`. `TestAStrikeThatEndsAStatusTellsWhatItsEndingGave` failed first on exactly that.
- **The same hole was wider than the issue named.** I probed every Resolve in the suite for untold givings. Three more kinds were untold and are told now:
  - a place's occupant marker on movement entry (`scorched`);
  - a status a hit gives through a held status's step (`shielded`);
  - the givings made before a pause.
- **The probe also found what must not be told twice.** A cast's keepers and its place's status are told by the cast's own outcome as concentration and the opened area. Two mutants pin the fixes: keepers not marked, and places not excluded.

## Mutants

8 killed, none survived:
- the call tells nothing;
- a keeper not marked;
- a place not excluded;
- `appliedStatuses` does not mark;
- `givenEffects` does not mark (first survived; killed after adding the Disengage assertion);
- the boundary drops `Given`;
- the long rest drops it;
- the short rest drops it.

## Gaps (named, not built)

- G6: death saves, departure and a check keep their own outputs and do not tell untold givings yet.

## Mistaken

- My first version of the suite embedded `BoundaryStatusesTestSuite`, which re-ran all of its tests. I caught it in the probe output and changed the suite to compose instead.
