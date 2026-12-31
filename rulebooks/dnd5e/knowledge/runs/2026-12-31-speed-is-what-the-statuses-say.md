# Run — 2026-12-31 — speed is what the statuses say

Base: `main` at `080bfc878`. Issue [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072); the shape is in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2072#issuecomment-8250029400). Closes the rulebook half of [rpg-toolkit#3175](https://github.com/KirkDiggler/rpg-toolkit/issues/3175)'s first gap.

## Shipped

- `scale` is a new answer kind, `Scale{Num, Den}`, homed on `speed`. Decode refuses `den < 1` and `num < 0`.
- `SpeedOf` is the one place a speed is worked out, in this order: base, then add every Bonus, then multiply every Scale, rounded down once, never below 0. Its breakdown (`SpeedRead.Parts`) is what the total is computed from.
- `ReadSheet` asks `speed` with the sheet's armor facts. `SheetFacts.Speed` is the sheet's own speed: a race's for a character, the stat block's walk for a monster. `SheetRead.Speed` is the speed now.
- Exhaustion level 2+ halves speed (`slowed`, `Scale{1, 2}`), and its Detail says so.
- `unarmored_movement` adds +10/15/20/25/30 by monk level, unarmored and shieldless only. The monk's level-2 row gives it beside ki.

## Found

- The 12-class matrix (`TestSpeedMatrixSuite`): every class made with its first options and advanced to level 3 where the options carry it. Each sheet is read as made and with armor and hands emptied, both with and without exhaustion 2. That is 31 sheets and 124 rows.
  - Before this PR, every row reads 30: the race base is the only speed there was.
  - With it, 66 rows change: the 62 exhausted rows are halved (15, and 20 for an unarmored monk 2 or 3), and the 4 unexhausted monk 2–3 rows read 40.
  - No other row moves.
  - The ladder stops early in four places, each refused on a spell row with "this build has none": bard at 2, ranger at 1, sorcerer at 2, wizard at 2.
- Resolution's suite with a replace on this branch: one new failure, `TestEveryKindTheRulebookListsIsPlaced`. That is the tripwire that asks resolution to place `scale`, and it belongs to resolution's PR. Eight `TestMartialArtsDieSuite` failures ("monk level 3: Monastic Tradition required") fail the same way against rulebook main.
- Session with a replace does not build against rulebook main (`reqs.EquipmentCategories` in `next_level.go`), with or without this branch.

## Mistaken

- None.

## Follow-up (review of #3244, on rpg-toolkit#3246)

- **Exhaustion 5+ is speed 0** (2014), a `Scale{0, 1}` beside "cannot move". Before, it read 15, and a Dash would have banked 15 feet for a creature that cannot move. `TestExhaustionLeavesSpeedZeroFromTheFifthLevel` covers it, an Unarmored Movement monk 18 included.
- **The sheet words for a scale are pinned:** "speed halved to its speed" at level 2, and that line plus "speed 0 to its speed" at level 5 (`TestExhaustionSaysWhatItDoesToSpeed`). Four mutants were killed: no halved words, no zero words, stopped at 6+, a quarter instead of 0.
- **Named in the doc:**
  - `SpeedOf` rounds down to the foot, so 35 halved is 17.
  - A monster's speed is its walk only.
  - `raceSpeed`'s silent 0 stays silent. Making it loud would mean failing `SheetFacts`, a cannot-fail read that session uses for every sheet question. Only a sheet built in place can reach it, because Load and Finalize both refuse an unknown race.
- `docs/status.md`: Dash's base-speed line and exhaustion's applied levels are corrected.
