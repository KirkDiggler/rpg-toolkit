# Run — 2026-12-31 — Classes to level 3: a turn banks the speed its statuses give

Slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), resolution's readers. The rulebook half is `status.Speed` / `status.SpeedOf`; its compile guard is [rpg-toolkit#3260](https://github.com/KirkDiggler/rpg-toolkit/pull/3260) (`rulebooks/dnd5e` v0.339.16). Base: `main` after [rpg-toolkit#3254](https://github.com/KirkDiggler/rpg-toolkit/pull/3254). Module `rulebooks/dnd5e/resolution` only.

## Shipped

- `Participants.speed` (courier_speed.go), armor class's twin: the `status.Speed` question asked through the courier with armored, shield and the holder's numbers, folded by `status.SpeedOf` over the race's speed. It is strict: an answer the holder cannot give fails the read.
- Three readers take it in place of `Character.GetSpeed()`:
  - a turn start in a fight (`RefreshForTurn`);
  - a fight's entrant (`StartTurn` for the turn before its first);
  - the projection: `CharacterFacts.SpeedFeet` becomes `CharacterFacts.Speed`, a `status.SpeedRead` with its breakdown.
- Door table, each row through every door: a fighter 30; exhaustion 2 → 15; exhaustion 5 → 0; a monk 2 unarmored → 40; in leather → 30; unarmored with exhaustion 2 → 20 (added, then halved).
- Fails closed: a fighter holding Unarmored Movement has no monk level, so both turn doors and the projection refuse with `ErrBadStep` and bank or show nothing.
- `Turn.Speed`'s doc names the split: turns seeded through it take the caller's number (the session's is the race's) until it is filled at the door from the same read.
- The pin moves to rulebook v0.339.16 and encounter v0.349.7. Eight hand-written world-status fixtures carry the title a saved copy now keeps (#3245); saved statuses clone with `status.CloneAll`.

## Found

- **The long-rest clone dropped the title.** `cloneStatusData` copied `status.Data` field by field and never learned `Title`; `status.CloneAll` replaces it, so a field `Data` gains is copied the day it is added.
- **Session at its next bump** (probe of `feat/1949-session-integration` against this head):
  - two compile breaks are this PR's: `projected.Sheet.SpeedFeet` at entities.go and sheets.go, now `.Speed.Feet`;
  - two are #3253's (`ActionRefusal.Reason`, `RefusedSteps` in wield.go), already on main;
  - one new red: `TestActivatingStepOfTheWindDashBanksHerSpeed`. Her precondition "base speed 30" now reads 40, Unarmored Movement at the fight's entrant. The Dash still banks the race's 30 until the rulebook measures it in speeds.
- **Mutants**, each tried and restored, all killed: either turn door banking the race's speed; the projection dropping the read; the projection swallowing its error; the question leaving out armored; leaving out shield; the title dropped from what the statuses said.
- **Not here:** Dash measured in speeds (a rulebook PR); `Turn.Speed` deleted and filled at the door (resolution, then session).

## Second round: refused when given (review 6574441369)

- **The lock, as the review built it.** `GiveStatus` handed `unarmored_movement` to a level-1 barbarian, and every boundary holding her turn start then failed whole. In session one hearing is one boundary, so the verb ending the turn before hers failed and the fight stalled for everyone. Now that giving is refused.
- **The one landing.** `status.Held.Take` is called only in `courier.takeStatus`, which is now a courier method. It asks `status.Holdable` over the holder's own sheet (`sheetFactsOf`: a character's or monster's `SheetFacts`; a place is asked nothing). A refusal is `ErrGivingRefused` and `status.ErrCannotHold`, naming the holder, the status, its effect and the missing number or fact.
  - `TestEveryLandingAsksWhetherItsHolderCanHoldIt`, an AST guard, turns red on a `Take` or `Give` of `status.Held` anywhere else, or on `takeStatus` no longer asking.
  - `Game.Give` is not a landing here: each of its calls builds a copy to read.
  - Loading is not a giving.
- **The barbarian case:** `TestAStatusItsHolderCannotAnswerIsRefusedWhenGiven`. The barbarian is refused, naming `monk_level`, and nothing is resolved; a level-2 monk is given it.
- **The questions are built from the sheet:** `sheetQuestion` builds armor class and speed from `status.QuestionFacts` over the holder's `SheetFacts`. It replaces `statusArmorClassEvent` and `statusSpeedEvent`, and drops their redundant numbers (M3: the courier puts the holder's numbers beneath every asked event).
- **The race's part has words** (M1): `status.SheetSpeedTitle`, "Walking speed", from the rulebook's `SpeedOf`.
- **The `keen` fixture stays in its game.** It is the one status the check now refuses (sight is asked with no facts), kept to pin that a read meeting such a status, saved from before, is refused naming it.
- **Still reachable:** a sheet saved holding an unholdable status loads as saved, and its turn start fails the boundary. Whether it should fail only that holder is asked on rpg-project#2072 (comment 8255357156).
- **Mutants**, each tried and restored, all killed:
  - `takeStatus` not refusing;
  - a second `Take` in `deepen` (killed by the guard);
  - `sheetQuestion` with no facts;
  - a monster with no sheet facts.
