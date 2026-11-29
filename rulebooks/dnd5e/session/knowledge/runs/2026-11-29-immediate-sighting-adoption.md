# Run — 2026-11-29 — adopt immediate sighting in Session tests

## Shipped

- Pending merge: Session adopts released Encounter v0.274.0 with captured material-channel values and the already-approved immediate-sighting behavior — [PR2623](https://github.com/KirkDiggler/rpg-toolkit/pull/2623).

## Decided

- Assert completion inside the triggering Move rather than a later Wait because the operator ruled that a guard notices a free-roam walker in that step — [Project1356](https://github.com/KirkDiggler/rpg-project/issues/1356).
- Place both group receivers in sight before one triggering Move because two sequential moves now cause separate givings; preserve the five shared ticks and both-relocations-before-fade checks, and require the other relocation to exist — [plan and old/new expectations](https://github.com/KirkDiggler/rpg-toolkit/issues/2664#issuecomment-7262614231).
- Change no production behavior because the corrected scenarios pass with the existing implementation; keep exact clock counts and single state entry rather than relax assertions — [investigation](https://github.com/KirkDiggler/rpg-toolkit/issues/2664).

## Found

- Five existing tests needed the approved timing or a correct simultaneous-group fixture: walk, one-step save boundary, two receivers, group ordering, and interrupted march. The focused state-status suites pass with no production changes — [Toolkit2664](https://github.com/KirkDiggler/rpg-toolkit/issues/2664).
- The revised immediate-boundary assertions fail against old Encounter v0.272.0 and pass against pre-channel v0.273.0. Splitting one due group into per-receiver givings fails the retained fade ordering, shared-tick and newly explicit other-relocation assertions; restoring grouping passes — [Toolkit2664](https://github.com/KirkDiggler/rpg-toolkit/issues/2664).

## Mistaken

- The initial release-gate report suspected a multi-recipient production regression. Its fixture actually triggered two separate givings after the timing change. Starting both receivers in sight makes it test the intended group again; the deliberate grouping mutant establishes that its ordering checks still detect a real defect — [original report and correction](https://github.com/KirkDiggler/rpg-toolkit/issues/2664).
