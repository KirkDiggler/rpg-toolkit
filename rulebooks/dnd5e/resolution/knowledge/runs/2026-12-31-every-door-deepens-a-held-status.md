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
- The application id names the giving: `TestGiveStatusRepeatedApplicationIsTheSameGiving`. Nothing remembers a giving: a retry under an id that already deepened once deepens again, pinned as today's behaviour for rpg-project#2000's per-occurrence call (`TestARetryUnderAnIDThatDeepenedOnceDeepensAgain`).
- A deepening from another giver is told with this giving's giver and the held copy's given key (`TestADeepeningFromAnotherGiverIsToldWithTheHeldCopysKey`).
- A deepening site status that says a compelled word is told with it, read at the held copy's link (`TestADeepeningSiteStatusIsToldWithItsCompelledWord`). Save and load: `TestExhaustionSavedAtFourLoadsAndDeepensToFive`.
- An immunity still stops a deepening giving, at GiveStatus (`TestAnImmunityStillStopsADeepeningGiving`) and at the courier (`TestAnImmunityStillStopsADeepeningApplyStep`).
- The other four words are unchanged through GiveStatus: `TestASecondGivingThatDoesNotDeepenIsToldAsBefore`.
- A paused cast resumes after a deepening (`TestACastPausedAfterADeepeningResumes`; `frozenCastLink` skips a deepening's address).
- A thing's timed giving that deepens arms no count (`TestADeepeningGivingForRoundsArmsNoCount`).

## Decided

- **Deepened is a field, not a new kind.** It rides on `ImposedStatusGiven` / `EffectStatusGiven`, so every reader that lands a giving keeps landing it. The value is the leaf's own `effects.Deepened`, so `Unchanged()` and `Reached()` are the leaf's.
- **The record keeps the giving's link.** The address uses the held copy's link (`givenRecord.heldLink`). So `statusConcentrate` still finds the giving landed, and a concentration spell that deepened road exhaustion concentrates.
- **The per-link share is not built.** `TestEndingByLinkTakesBackNoShareOfADeepenedCount` pins today's two outcomes. The spell first, then the road: ending the spell's link ends every level. The road first, then the spell: ending the spell's link takes none back. ARCHITECTURE.md names the gap.
- **Doors not applicable today, and why.**
  - The keeper record: an author's words have no deepen, so no status kept by its giver (`kept_by`) can deepen today. #1998 G4's compile refusal was never built.
  - An ability's fixed status (`activate_status.go`): it goes through the shared path and would deepen correctly. "Not applicable" is true only for today's content; Berserker's Frenzy (exhaustion when rage ends) will come through it.
- **rpg-project#2005 is left out.** It is the gift machine, unrelated to giving a status and unreachable from any caller. It ships as its own PR, rpg-toolkit#3196.

## Found

- The bare v0.337.5 pin did not compile against main before rpg-toolkit#3190: #3185 changed `status.SplitCost`, and resolution's half is #3190. The slice was first built on #3190's branch (rpg-toolkit#3194). The lead's ruling not to stack and that push crossed. Once #3190 merged, the one slice commit was cherry-picked onto main as this PR, and #3194 was closed as superseded.
- Three places outside the P-table went wrong on a deepening: `frozenCastLink`, a thing's count of rounds, and `instanceDetail`'s lookup. All three are pinned by tests.
- `features.RefuseHeldStatuses` (the description door's held-status check) does not refuse a held deepening status: the activation test passes through it.

## Mutants

All run and restored:
- Killed: the deepen branch dropped (10 tests), the address from the giving's link (5), AlreadyHeld for a new id, the answer's address from the application, the frozen check on a deepening, the count armed, the report missing on `ImposedEffect` (5) and on `ActivationEffect` (2), the single answer losing it (2), the held sheet not written (10), the record taking the held link as its own, and the given key dropped.
- Killed after the review: the given key taken from the giving rather than the held copy (two givers), and `instanceDetail` looked up by the giving's link (a site status that deepens and says "flee").
- Survives, equivalent: `deepenedFor` ignoring the holder, since a deepening GiveStatus has one receiver; the giver read from the holder instead of the giving, since no door names a different giver hole for a deepening; the fail-closed guard removed, since it is unreachable with the real leaf.

## Mistaken

- The rests-on comment went up after the failing tests rather than first. The un-compilable pin stopped the work before it, and the disk filled.
- I called the `instanceDetail` mutant equivalent "for today's content". It was reachable: a site shape can deepen and say a compelled word. A mutant counts as equivalent only when no shape an author can write tells it apart, not when today's rulebook content doesn't.
- I gave the keeper record's "not applicable" reason as a compile refusal that was never built. The true reason is that the author's words have no deepen.
