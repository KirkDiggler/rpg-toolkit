# Run — 2026-12-05 — items, coins and keys: a thing gives a status that stays, down the road a line's status takes

Slice [rpg-project#1556](https://github.com/KirkDiggler/rpg-project/issues/1556) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`06cc2e24`](https://github.com/KirkDiggler/rpg-toolkit/commit/06cc2e24).

## Shipped

- The session pins dnd5e `v0.274.0`, encounter `v0.311.0` and resolution `v0.97.0`; `Activate` names the status application as a line's giving would and asks the status ahead of the payment, and `land` gives each `Output.DueStatuses` through `giveStatusGroup` after the paid sheet is saved; two sites, one test file and the "attacks against you" proof on the disadvantage site — [rpg-project#1556](https://github.com/KirkDiggler/rpg-project/issues/1556).

## Decided

- The pre-payment ask is the ask half of the line's giving, now one function (`askStatus`) that the group and the pre-pay ask both call, so no second judge exists; a held status is left to the resolution's own sentence — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1556#issuecomment-7422174540).
- `EffectProfile.Status` and the three `StatusGiving` fields are selector identity, as `Healing` and `Condition` are, because the status a row gives is what the row does — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1556#issuecomment-7422174540).

## Found

- Afford never asks the resolution, so a tonic whose status is held is offered as available and refused at use with "already holding Bull's strength" (`ErrCannotActivate`) — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1556#issuecomment-7422174540).
- The status compiler refuses `when_given` words without `fade_out` before and `fade_in` after, so the issue's block needed both — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1556#issuecomment-7422254952).
- The load check already compiled each thing's `give.defined`, so a thing naming a refused status never loaded; its test passed before any production change — [issue 1556](https://github.com/KirkDiggler/rpg-project/issues/1556).

## Mistaken

- The facts comment said `DueStatuses` would join a field list in `land_only_test.go`; that test holds method names only, and `land.go` is the one reader by its own doc — [issue 1556](https://github.com/KirkDiggler/rpg-project/issues/1556).
