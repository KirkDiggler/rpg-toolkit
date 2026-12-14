# Run — 2026-12-12 — status wiring step 2, a song a hit may break

Slice [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`ca29feb66`](https://github.com/KirkDiggler/rpg-toolkit/commit/ca29feb66).

One line per entry. Every line ends with a link.

## Shipped

- A played run reads what alice, bob and carol are each handed for a concentrating Song (failing die, passing die, miss, dropped to zero), two statuses sharing `one_at_a_time`, a concentrating Trance that a hit also ends, and a Ward that a giving, an ability, a cast, a driven Disengage and a commanded Grovel end by name — [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742).
- A landing with no record step tells the concentration it is handed as a boundary does, a giving's and an ability's record steps tell the break they cause, a landing that can never carry concentration (a strike paused before its roll, a movement with no outcome) refuses it with its own sentence, and `land` tells an ending only when no told break already removes it — [rpg-project#1742 hold](https://github.com/KirkDiggler/rpg-toolkit/pull/3016#issuecomment-7631950129).

## Decided

- The actor of a break told by a landing with no record step is its concentrator, as for a boundary, because the encounter's verb needs an actor who is a member of the run; the lead withdrew the amendment's "the member whose act caused it" — [hold, point 4](https://github.com/KirkDiggler/rpg-toolkit/pull/3016#issuecomment-7631950129).
- An ability's break rides the activation's own record (`RecordActivationInput` carries concentration as `RecordCastInput` does), and the activation's own results leave out a removal the break tells, so the order is the break's end, then the removal — [hold, point 2](https://github.com/KirkDiggler/rpg-toolkit/pull/3016#issuecomment-7631950129).
- A concentration ending is two beats (`concentration_ended`, then the removal), kept and pinned as the existing shape of a break, and the older status of a `one_at_a_time` group ends with reason `recast`, kept and pinned — [rpg-project#1742 amendment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631074421).

## Found

- A giving that broke a concentrating status was refused with `speak: status "hush" for "alice": invalid encounter data: 0 concentration checks and 1 breaks with nothing to tell them (written [character:alice], failed [encounter:sess])` — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631056374).
- An ability that broke a concentrating status (Dodge ending Bracing) dropped the break without a word: alice, bob and carol were handed the removal and no `concentration_ended` — [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742).
- A cast whose effect ends a concentrating status (Blade Ward on Warded) told the removal twice, by the cast's break and by the landing's carried removals; a driven Disengage told it twice after the first fix; both tell it once now — [hold](https://github.com/KirkDiggler/rpg-toolkit/pull/3016#issuecomment-7631950129).
- A status with only `one_at_a_time` is refused at launch: `maintenance: needs at least one rule, or the status would never end` — [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742).
- `TestAnUndeclaredLandingRefusesConcentration` pinned the retired rule and is replaced by `TestALandingWithNoRecordStepTellsTheConcentrationItIsHanded` — [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742).

## Mistaken

- I first read `land.go` in the main checkout, which was behind the worktree, and described a landing without its `Ended` field; the gap comment's cited lines are right and its note about the landing's shape is not — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631056374).
