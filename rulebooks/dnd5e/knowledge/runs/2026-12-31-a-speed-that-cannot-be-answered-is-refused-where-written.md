# Run — 2026-12-31 — Classes to level 3: a speed that cannot be answered is refused where it is written

This is the mitigation [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072)'s resolution half rests on, for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e` only.

## Why

Resolution is about to ask a turn's speed of the holder's statuses, strictly, as it asks armor class. If a status cannot answer, the read refuses. Because that status is saved, every turn crossing of its holder's fight then fails the same way. That is a soft lock and a playtest stopper. The refusal has to come when the status is written, not when it is played.

## What was there

- **No check held this.** `Game.Check` and the site compiler accepted an effect on `speed` or `armor_class` narrowed by any known fact (a probe: `on speed, when reach: melee` passed).
- **World statuses cannot reach it today.** The world vocabulary has no speed or armor class change (`changes[0].speed: not a change`). Only Go-written rulebook statuses answer these questions.

## Shipped

- **`askedWith`:** `armor_class` and `speed` are asked with `armored` and `shield` and nothing else.
- **`onQuestions`** (part of `Game.Check`, which the site compiler runs on what it compiles) refuses an effect on either question that narrows by another event fact. It names the effect, the question and the fact.
- **What still passes:** a resource word (the status's own, or one from the status it works from) is the status's to answer, so it is not refused. Exhaustion's `level` is one.

## Proof

- **Failing first:** `TestAStrictQuestionNarrowedByAFactItIsNotAskedWithIsRefused`. It refuses speed narrowed by `reach` and armor class narrowed by `ability`, and passes armored, shield and an own resource.
- **`TestTheRulebookNarrowsNoStrictQuestionByAFactItIsNotAskedWith`:** the whole rulebook game checks clean (exhaustion, Unarmored Movement, Unarmored Defense, Draconic Resilience, the armored style).
- **Mutants**, each tried and restored, all killed:
  - armor class left out of `askedWith`;
  - nothing refused;
  - armored refused too.

## Not done

- A missing number (Unarmored Movement held without `monk_level`) still refuses the read. It is bounded: only the monk's level-2 row gives it.
