# Run — 2026-12-30 — classes to level 3 S13 a described feature answers with its options

Slice [rpg-project#1983](https://github.com/KirkDiggler/rpg-project/issues/1983) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`9118532c9`](https://github.com/KirkDiggler/rpg-toolkit/commit/9118532c9).

## Shipped

- `features.DescribesOptions` and `features.Option`: a feature describes several options, each a key, a name and an `actions.Definition` — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).
- The sheet lists a row per option (`AvailableAbility.Option`, `CanUse` from `combat.CanPay`) and compiles one with `Character.AbilityOptionDefinition` — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).
- Step of the Wind describes one option, `disengage` (bonus action, 1 ki, gives `disengaging`), refuses its own Activate, needs a turn, and `StepOfTheWindActivatedEvent` is deleted — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).

## Decided

- The interface is a second optional interface beside `Described`, `DescribesOptions.Options(owner) ([]Option, error)`, not a widened `Described`: every described feature today keeps its one method and its row untouched, and a caller of `AbilityDefinition` that names no option cannot run one (ruling R21, approach 1) — [rpg-project#1983](https://github.com/KirkDiggler/rpg-project/issues/1983).
- Names: `DescribesOptions`, `Option{Key, Name, Definition}`, `AvailableAbility.Option`, `AbilityOptionDefinition(*AbilityOptionInput) (*AbilityOptionOutput, error)`, as the issue's Shape suggested; the shape was fixed, the names the builder's — [rpg-project#1983](https://github.com/KirkDiggler/rpg-project/issues/1983).
- A short pool on an option row reads `no <key> points remaining`, the row's text today for ki — [gap](https://github.com/KirkDiggler/rpg-project/issues/1983#issuecomment-8235033781).
- `NeedsATurn` answers true for a ref whose factory-built feature describes options, rather than a table entry, so nothing duplicates the option's definition (the issue's smallest way) — [rpg-project#1983](https://github.com/KirkDiggler/rpg-project/issues/1983).
- `ActivateGiving` and `StatusGiven` are deleted from Step of the Wind rather than kept refusing, because a kept `ActivateGiving` leaves it a `GivingFeature` structurally — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).
- An option row's slot is the first of action, bonus action, reaction its cost charges, else free; a feature whose `Options` errors is one unusable row naming the error — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).
- `AbilityOptionDefinition` errors for an unheld ref and for a feature without options as well as for an unknown key — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).

## Found

- Every rests-on fact F1–F9 holds at `9118532c9`; the event is also read by `features/step_of_the_wind_test.go`, which the issue lists for update — [rests-on](https://github.com/KirkDiggler/rpg-project/issues/1983#issuecomment-8234971409).
- `combat.CanPay` returns only a bool, and the gate's shortfall sentence is in the unexported `check` — [gap](https://github.com/KirkDiggler/rpg-project/issues/1983#issuecomment-8235033781).
- No `session` test names Step of the Wind; in `resolution`, three tests fail when it re-pins this tag (`TestStepOfTheWindSpendsKiAndGivesDisengaging`, `TestAnAbilityThatRefusesIsAnErrorNotADoneInteraction`, `TestOffTheBusTheSameCallSucceedsAndAppliesNothing`) and three pass for the wrong reason, losing their subject (`TestARefusalIsNotAMalformedActivation`, `TestActivationSuccessPreservesCollectorCleanupError`, `TestActivationErrorJoinsCollectorCleanupError`), with the `monk()` fixture doc going stale — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3171#discussion_r5103402109).
- After rpg-toolkit#3169 ki is the sheet's one engine pool: the option row's `CanUse` and reason (`PoolLeft`), the gate's `Pay` (`SpendPool` → `UseResource`), `ResourceStatus` and save/load all read and spend the same `c.resources` entry, held by `TestStepOfTheWindSurvivesSaveAndLoadWithItsOption` — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).
- Review mutants M1 (a broken-options feature dropped), M2a/M2b (the two refusals skipped) and M5b (the early refusal removed, the sheet dirtied) each fail a test added in the review round — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).
- `features/every_giving_test.go` lists no Patient Defense giving although Patient Defense is a `GivingFeature` — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).
- The mutant "`CanUse` ignores `Pools`" fails `TestAnOptionRowCannotBeUsedWhenItsPoolIsEmpty` — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).

## Mistaken

- none observed — [rpg-toolkit#3171](https://github.com/KirkDiggler/rpg-toolkit/pull/3171).
