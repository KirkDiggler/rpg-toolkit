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

## Review round 1 (NOT MERGE-READY at 712c5e928)

- **Important: a giving told on the generic lists did not carry its own cause.** A fresh giving's cause sat only in the opaque `Given` key text. A deepening carried the held copy's origin, so exhaustion deepened by a status's ending read as coming from whatever gave level 1.
  - Fixed: `givenRecord.From` (`status.OriginOf` of the status as this giving gave it) and `FromLink` (the link of the held copy whose step made it) reach `ImposedEffect` and `ActivationEffect` for every giving.
  - Pinned with Frenzy's shape: a status's ending deepens exhaustion that Sickening Radiance gave, at a boundary, at a short rest and inside a strike. The telling names the ending status and pairs with its entry on `Ended` by ref and link.
  - Order between `Ended` and `Given` stays a gap, named for rpg-project#2017.
- **Minor 1: the keeper's mark was not pinned to the keeper alone.** `TestWhatAKeepersTakingGivesIsStillTold` covers it: a custom Lasting whose taking gives a keepsake.
- **Minor 2: "told once" was examples only.** It is now a law. A test-only witness at the three returns, set by `TestMain` through a nil hook, counts each courier giving against its tellings over the whole suite.
  - Mutants that drop a door's mark, or tell a giving twice, now fail 39 to 274 calls under the law, beside the tests.
- **Minor 3: older double tellings contradicted "told once".** They are now stated in ARCHITECTURE.md, named as the witness's known exceptions, and filed as rpg-project#2039.
- **Mistaken:** my first ARCHITECTURE line said "every giving is told once" without measuring the older slots. The reviewer's instrument found that three of them repeat a giving. The law now states what holds, and a mechanism holds it.
