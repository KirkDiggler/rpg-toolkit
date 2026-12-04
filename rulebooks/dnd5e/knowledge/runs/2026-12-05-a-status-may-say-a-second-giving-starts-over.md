# Run — 2026-12-05 — A status may say a second giving starts over (rulebook)

Slice [rpg-project#1563](https://github.com/KirkDiggler/rpg-project/issues/1563) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`806d479e`](https://github.com/KirkDiggler/rpg-toolkit/commit/806d479e).

## Shipped

- `again` gains the value `starts over`; `status.CompileOutput.Again` (`status.Again`: `AgainIgnored`, `AgainStartsOver`, zero for a status that holds nothing) carries the answer — [rpg-project#1563](https://github.com/KirkDiggler/rpg-project/issues/1563).
- `actions.StatusGiving.Again` (`actions.StatusAgain`) is set in `features.describeStatus` from `CompileOutput.Again` and left out of JSON when ignored — [rpg-project#1563](https://github.com/KirkDiggler/rpg-project/issues/1563).

## Decided

- `actions` cannot import `status` (status imports actions), so `StatusGiving` has its own two-valued type whose zero value is ignored, which makes `omitempty` leave it out — [rpg-project#1563](https://github.com/KirkDiggler/rpg-project/issues/1563).
- `TestSayUsesOnlyTheTablesLabels` took a whole label before it splits a part on commas, because the starts-over label holds one — [rpg-project#1563](https://github.com/KirkDiggler/rpg-project/issues/1563).

## Found

- Readers of `CompileOutput` outside the status package: `features/status_named_ability.go` and `session/statuses.go:467,758`; readers of `StatusGiving`: `session/statuses.go:505,532` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1563#issuecomment-7423719312).
- Nothing acts on `starts over` yet: the resolution and the session do, in the next slices — [rpg-project#1563](https://github.com/KirkDiggler/rpg-project/issues/1563).

## Mistaken

- none observed — [rpg-project#1563](https://github.com/KirkDiggler/rpg-project/issues/1563).
