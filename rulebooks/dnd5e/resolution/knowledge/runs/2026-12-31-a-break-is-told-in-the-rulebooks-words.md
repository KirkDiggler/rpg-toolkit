# Run — 2026-12-31 — Classes to level 3: a concentration break is told in the rulebook's words

The resolution half of [rpg-project#2071](https://github.com/KirkDiggler/rpg-project/issues/2071), story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), with the pin bump and what rpg-toolkit#3240's review left. The shape is §2 of the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2071#issuecomment-8249799957). Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **Pins:** rulebook v0.339.10 and encounter v0.349.6. Two fixtures change for them:
  - the `scale` do is placed in `oneOfEachKind`;
  - the Berserker gate's refusal reads "no bonus melee attack left".
- **A break's `Reason` is the rulebook's reason for its root cause.** A break is concentrating's ending, so it has no vocabulary of its own.
  - `damage` → `damaged`;
  - `caster_down` → `dropped_to_zero`;
  - `duration` → `expired`;
  - `combat_end` → `fight_ended`;
  - `recast` splits into `recast` (a new casting) and `replaced` (the leaf's, a new concentration taking its place);
  - `rested`, `members_empty`, `departed`, `ended`, `given_<status>` and `next_turn` stay what they were.
  - The root cause is found as before: through a lasting or a kept record, what ended first under the link (`breakCause`).
- **A break's `Description`** is that reason in the rulebook's words: `EndedWords{concentrating, why, GivenBy}`, with the giver passed only for `given`. Examples:
  - "its holder failed to keep concentrating";
  - "a rest ended it";
  - "Prone was given to its holder".
  - An ending it cannot word is refused (`ErrBadStep`), never told blank.
- **One break is told once.** When the status a hold kept up is its keeper's own (Bowed, Bracing: a world status kept up by concentrating), the break names it as its spell and tells its ending, reason and words. That status is no longer listed again in the break's `Removed`, so only the break beat speaks. Statuses under the link held by others are still listed, each with its own reason.
- **The contest's up-front check asks as the ending will be told.** An owner held inert is asked inert (`status.InertOf` of its held copy), so its true ending is not refused. The `cast.courier != nil` guard is gone: a cast always carries a courier there.

## Proof

- **Failing first:**
  - the break's reason and words at the doors: a failed save, a rest, a departure, a giving that starts a concentration over, and a status keeping itself up (Bracing, Bowed);
  - `TestAHoldEmptiedByItsKeepersRestIsToldAsTheRest`;
  - `TestARemovalOfAnInertOwnerIsAskedAsItWillBeTold`.
- **Every reason concentrating or spell_lasting can end with** gives a break reason worded for concentrating (`TestEveryReasonConcentratingCanEndWithHasAWord`).
- **Mutants**, each tried and restored:
  - killed: no words; the link's cause skipped; the own spell told twice; the giver never passed; the own spell's cause skipped; the keeper's ending skipped; a keeper's ending read off any holder; inert not passed.
  - The keeper's-ending mutant survived on main too. `TestAHoldEmptiedByItsKeepersRestIsToldAsTheRest` now kills it.
  - **Equivalent:** matching the owner's held copy without its link. One id loads either inert or live in a game, so no two copies can differ.

## Found

- **Session, at its bump:** its pins read the old break words, and `one_road_per_ending_test.go` expects Bowed told twice (`concentration_ended` and `removed`). It now reads once. Session still drops the break's `Description` (`concentrationState`, `act_family.go`); copying it is session's half.
- **Speed readers stay out** (`boundary.go` turn starts and `projection.go`'s `SpeedFeet`). Each needs the statuses' speed (`status.ReadSheet`), not the race's, and door tests for exhaustion and the monk: their own PR, next.
- **Survivors named on #3240** (depart and short rest swallowing the refusal) have no reachable input and stay as they were.
