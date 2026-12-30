# Run — 2026-12-30 — Resolution takes Step of the Wind's option

Slice S24, [rpg-project#1996](https://github.com/KirkDiggler/rpg-project/issues/1996), of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`.

## Shipped

- Resolution pins `rulebooks/dnd5e` v0.336.1, the version in which Step of the Wind is used from its option ([rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171)).
- The feature path's tests take Patient Defense, the monk feature that still runs its own activate (`monk()`, `patientDefense()` in `activation_test.go`).
- `TestStepOfTheWindsDisengageIsPaidAtTheDoorAndGivesDisengaging` and `TestTheFeaturePathRefusesStepOfTheWind` replace `TestStepOfTheWindSpendsKiAndGivesDisengaging` (`activate_status_test.go`).

## Decided

- Four tests are about the activation machine (a refusal is an error; a refusal is not malformed; a cleanup error survives success; a cleanup error joins a refusal). The off-the-bus test is about the sheet. All five keep their assertions and take Patient Defense, which spends ki, refuses with "no ki points remaining", takes a bonus action and gives dodging — [issue](https://github.com/KirkDiggler/rpg-project/issues/1996).
- The Step of the Wind test is about Step of the Wind. Resolution is where a description is used (`NewAction` and the door's cost), so it is rewritten against the option's Definition rather than retired — [issue](https://github.com/KirkDiggler/rpg-project/issues/1996).

## Found

- Patient Defense's giving counts "next turn", so a feature-path activation of it needs an `ApplicationID`. Without one it is refused as malformed (`ErrBadActivation`), which is why `patientDefense()` names a link — [issue](https://github.com/KirkDiggler/rpg-project/issues/1996).
- No `RecoverableResourceData.ResetType` line is left in resolution. The three `ResetType` uses left are `coreResources.ResetType` on magic-item refills, which compile — [issue](https://github.com/KirkDiggler/rpg-project/issues/1996).

## Mistaken

- Nothing in this slice.
