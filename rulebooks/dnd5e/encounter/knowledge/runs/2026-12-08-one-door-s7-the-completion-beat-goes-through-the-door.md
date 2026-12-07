# Run — 2026-12-08 — the completion beat goes through the door

One-door cleanup slice, [rpg-project#1596](https://github.com/KirkDiggler/rpg-project/issues/1596) (decision D3), story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583).

## Shipped

- `landWith` gains `instance`: a landing steps only that instance; empty steps every instance, as before.
- `completeBehaviorWork` lands the completion beat through `landMoment` as an observe-only world moment for `work.Instance`, in place of its own `composer.Observe`. `moment.go` is now the only non-test file that calls `composer.Observe(`.

## Decided

- Behaviour is unchanged: same `Env`, no event, same `behaviorStepped` call with no one the moment is about, same decision record from the outcomes. The one added read is the landing's check of the env's own error after the step.

## Found

- Nothing changed in any test; every `behavior_work*_test.go` and the replays pass unedited.

## Mistaken

- none observed
