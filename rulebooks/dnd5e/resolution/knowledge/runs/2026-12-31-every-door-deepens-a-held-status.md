# Run — 2026-12-31 — Every door that gives a status deepens a held one

[rpg-project#1999](https://github.com/KirkDiggler/rpg-project/issues/1999), of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. Merge order 3 of 4 for deepening (after rpg-toolkit#3184 and #3179). Cut from main after rpg-toolkit#3190 merged.

## Shipped

- Resolution pins `rulebooks/dnd5e` v0.337.5, the first tag carrying #3179 (exhaustion is `Again: deepen`), and `mechanics/effects` v0.10.2 (`Deepen`, `Held.Deepens`).
- The courier's `take` has a deepen branch (`courier.deepen`). It asks the leaf's report first, lets the leaf take the status (no copy, nothing fired), checks the taking did what the report said, and records the giving with the report. Nothing re-derives the count.
- Every telling carries the report as `Deepened` (`*effects.Deepened`), at the held copy's address, with this giving's giver: `ImposedEffect`, `ActivationEffect`, `GiveStatusReceiverOutcome`, `GiveStatusOutcome`, `GiveStatusOutput`.
- Every door, by name, end to end on the rulebook game:
  - GiveStatus: `TestGiveStatusDeepensExhaustionUnderNewApplications` (1–6, 6; one copy).
  - A cast: `TestACastDeepensExhaustion`.
  - A failed save: `TestAFailedSaveDeepensExhaustion`.
  - A strike's hit: `TestAHitDeepensExhaustion`.
  - An activation: `TestAnActivationDeepensExhaustion`.
  - A status's own apply step: `TestAStatusApplyStepDeepensExhaustionOncePerGiving`.
  - Each door's max row, from 6, says `Unchanged` and changes nothing.
- The application id names the giving: `TestGiveStatusRepeatedApplicationIsTheSameGiving`. Save and load: `TestExhaustionSavedAtFourLoadsAndDeepensToFive`.
- An immunity still stops a deepening giving, at GiveStatus (`TestAnImmunityStillStopsADeepeningGiving`) and at the courier (`TestAnImmunityStillStopsADeepeningApplyStep`).
- The other four words are unchanged through GiveStatus: `TestASecondGivingThatDoesNotDeepenIsToldAsBefore`.
- A paused cast resumes after a deepening (`TestACastPausedAfterADeepeningResumes`; `frozenCastLink` skips a deepening's address).
- A thing's timed giving that deepens arms no count (`TestADeepeningGivingForRoundsArmsNoCount`).

## Decided

- **Deepened is a field, not a new kind.** It rides on `ImposedStatusGiven` / `EffectStatusGiven`, so every reader that lands a giving keeps landing it. The value is the leaf's own `effects.Deepened`, so `Unchanged()` and `Reached()` are the leaf's.
- **The record keeps the giving's link.** The address uses the held copy's link (`givenRecord.heldLink`). So `statusConcentrate` still finds the giving landed, and a concentration spell that deepened road exhaustion concentrates.
- **The per-link share is not built.** `TestEndingByLinkTakesBackNoShareOfADeepenedCount` pins today's two outcomes. The spell first, then the road: ending the spell's link ends every level. The road first, then the spell: ending the spell's link takes none back. ARCHITECTURE.md names the gap.
- **rpg-project#2005 is left out.** It is the gift machine, unrelated to giving a status and unreachable from any caller. It ships as its own PR, rpg-toolkit#3196.

## Found

- The bare v0.337.5 pin did not compile against main before rpg-toolkit#3190: #3185 changed `status.SplitCost`, and resolution's half is #3190. The slice was first built on #3190's branch (rpg-toolkit#3194). The lead's ruling not to stack and that push crossed. Once #3190 merged, the one slice commit was cherry-picked onto main as this PR, and #3194 was closed as superseded.
- Three places outside the P-table went wrong on a deepening: `frozenCastLink`, a thing's count of rounds, and `instanceDetail`'s lookup. The first two are pinned by tests.
- `features.RefuseHeldStatuses` (the description door's held-status check) does not refuse a held deepening status: the activation test passes through it.

## Mutants

All run and restored:
- Killed: the deepen branch dropped (10 tests), the address from the giving's link (5), AlreadyHeld for a new id, the answer's address from the application, the frozen check on a deepening, the count armed, the report missing on `ImposedEffect` (5) and on `ActivationEffect` (2), the single answer losing it (2), the held sheet not written (10), the record taking the held link as its own, and the given key dropped.
- Survives, equivalent for today's content: `instanceDetail` by the giving's link. No deepening status says a compelled word.

## Mistaken

- The rests-on comment went up after the failing tests rather than first. The un-compilable pin stopped the work before it, and the disk filled.
