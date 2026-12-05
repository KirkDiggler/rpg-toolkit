# Run — 2026-12-04 — the session takes the ways and the numbers (invisible half)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) and [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569), of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Part A of two: nothing a player sees changes. Part B (guards under the cup, one becomes three) pins dnd5e v0.280.0.

## Shipped

- Pins: `rulebooks/dnd5e` v0.276.1 to v0.278.0 (authored ways, a way may watch, the Checker on the five verbs, pot and stake to the Decider; NOT guards under the cup, v0.279.0, nor the turn, v0.280.0); `rulebooks/dnd5e/encounter` v0.314.0 to v0.320.0 (`CompiledGame.Ways` with `watch`, `TableNumbers`, `number:`, a guard's `status:`); `mind/behavior` v0.30.0 to v0.31.0 with them. Resolution stays at v0.98.1.
- `tableWaysOf` maps keep, keepFaces and watch (always; the pot's coins through the call a stake is read by) onto the table's ways, and refuses an unknown unit at launch in the stake's words.
- `tableDecider` passes `WayAsk.Numbers` into `AnswerNowInput.Numbers`; `dungeonspec.TableNumbers` is tied to `tableplay.HandedNumbers()`.
- The session's checker goes to `Deal`, `Keep`, `Leave` and the leave an Exit or End makes; a closed run's leave asks no guard, so it records no beat.

## Decided

- Invisible: no table step changes, and no shipped site has ways or `table` rows. A site with none plays byte-identically: the player-path golden and every existing table test pass unmoved.
- A guard's watch is record only, so nobody at the table is told.

## Found

- v0.278.0 has no change to how a guard's roll is told: `git log rulebooks/dnd5e/v0.278.0..rulebooks/dnd5e/v0.280.0 -- tableplay` is the cup (#2810) and the turn (#2811) alone.

## Mistaken

- none observed
