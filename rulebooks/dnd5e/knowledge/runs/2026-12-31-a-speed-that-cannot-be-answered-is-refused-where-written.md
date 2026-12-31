# Run — 2026-12-31 — Classes to level 3: a sheet number that cannot be answered is refused where it is written

This is the mitigation [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072)'s resolution half rests on, for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e` only. The shape is the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2072#issuecomment-8253896678).

## Why

Resolution is about to ask a turn's speed of the holder's statuses, strictly, as it asks armor class. If a status cannot answer, the read refuses. Because that status is saved, every turn crossing of its holder's fight then fails the same way. That is a soft lock. The refusal has to come when the status is written, not when it is played.

## What was there

- **The world vocabulary guards its own changes.** A sheet-number change takes no when (`initiative cannot be narrowed by attack; it can use nothing`). The world has no speed or armor class change at all.
- **Nothing guarded an effect.** `Game.Check` and the site compiler accepted a Go or site status with `on speed, when reach: melee`, and the same with armor class and initiative.

## Shipped

- **`askedWith`:** every sheet number with the facts its question carries.
  - armor class and speed: armored and shield;
  - appearance, sheet (what compels a turn), initiative and max hit points: none.
- **`onQuestions`** (in `Game.Check`, run by `Compile` and `CheckWorld`) refuses an effect on one of these that narrows by any other event fact. The refusal names the fact and the facts the question carries.
- **Not refused:** a resource word (the status's own, or one from the status it works from).
- **`Can` is left out:** doors ask it with more than `what` (Shillelagh's hand slot).

## Proof

- **Failing first:** `TestAStrictQuestionNarrowedByAFactItIsNotAskedWithIsRefused`.
  - Refused: speed by reach, armor class by ability, initiative by reach.
  - Passed: armored, shield, own resource.
- **The sweep:** `TestTheRulebookNarrowsNoStrictQuestionByAFactItIsNotAskedWith`. The whole rulebook game checks clean.
- **The world:** `TestAWorldSheetNumberTakesNoFactItIsNotAskedWith` pins the world vocabulary's guard through `CheckWorld`.
- **One fixture moved:** `host_test.go`'s `picky` moved out of the checked site to a held list built outside a game. The read still fails closed on it, as it already does for `fickle`.
- **Mutants**, each tried and restored, all killed:
  - armor class left out;
  - initiative left out;
  - nothing refused;
  - armored refused too.
- **Consumers:** resolution and session main, with a replace onto this tree, give no new refusal.

## Not done

- A missing number (Unarmored Movement held without `monk_level`) still refuses the read. It is bounded: only the monk's level-2 row gives it.
