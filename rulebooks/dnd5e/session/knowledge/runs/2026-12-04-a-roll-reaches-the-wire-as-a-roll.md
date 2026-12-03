# Run — 2026-12-04 — a watched or turned step carries its roll

Slice [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524) (gap G4) and part 2 of [rpg-project#1526](https://github.com/KirkDiggler/rpg-project/issues/1526), the session PR.

## Shipped

- `TableStepAct.Roll *Roll`, built by the existing `rollOf` for `watched` and `turned` steps and nil on every other step.
- The new view fields (`View.Cheats`, `HandSeatView.Watching` and `Turned`, `Step.Die`) ride through unchanged; the no-tell pins now cover them.
- `refs.Rules.WatchingAndCheating()` replaces the session's own ref; `ErrCheatNotAllowed`'s words are "cheat not allowed at this table".

## Found

- The checker kept a roll in the rulebook's untagged shape, which the act decoder does not read, so a watched or turned step would have decoded to no act. A roll is now kept in the record's own shape (`rollCalculationFor`) and read back by `eventsCalculationFrom`.
- A spotted step shared through the party carries the spotter's view, so a party friend's act shows the spotter's own `Watching` flag. It is the spotter's own seat, and never the turner's (who is not shown the step).
