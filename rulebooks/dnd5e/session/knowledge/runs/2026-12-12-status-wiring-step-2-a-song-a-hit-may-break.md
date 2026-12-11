# Run — 2026-12-12 — status wiring step 2, a song a hit may break

Slice [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`ca29feb66`](https://github.com/KirkDiggler/rpg-toolkit/commit/ca29feb66).

One line per entry. Every line ends with a link.

## Shipped

- A played run reads what alice, bob and carol are each handed for a concentrating Song (failing die, passing die, miss, dropped to zero), two statuses sharing `one_at_a_time`, and a concentrating Trance that a hit also ends — [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742).
- Every landing tells the concentration it is handed: a landing with no record step of its own tells it as a boundary does, a giving's and an ability's record steps tell the break they cause, and none refuses or drops one — [rpg-project#1742 amendment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631074421).

## Decided

- A break's removals the activation already carries are not told a second time by the break, because an ending must not reach a member by two roads — [rpg-project#1742 amendment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631074421).
- The actor of a break told by a landing with no record step is its concentrator, as for a boundary; for Ward given Hush that is alice, who keeps it up — [rpg-project#1742 amendment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631074421).
- A concentration ending is two beats (`concentration_ended`, then the removal), kept and pinned as the existing shape of a break, and the older status of a `one_at_a_time` group ends with reason `recast`, kept and pinned — [rpg-project#1742 amendment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631074421).

## Found

- A giving that broke a concentrating status was refused with `speak: status "hush" for "alice": invalid encounter data: 0 concentration checks and 1 breaks with nothing to tell them (written [character:alice], failed [encounter:sess])` — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631056374).
- An ability that broke a concentrating status (Dodge ending Bracing) dropped the break without a word: alice, bob and carol were handed the removal and no `concentration_ended` — [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742).
- A status with only `one_at_a_time` is refused at launch: `maintenance: needs at least one rule, or the status would never end` — [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742).
- `TestAnUndeclaredLandingRefusesConcentration` pinned the retired rule and is replaced by `TestALandingWithNoRecordStepTellsTheConcentrationItIsHanded` — [rpg-project#1742](https://github.com/KirkDiggler/rpg-project/issues/1742).

## Mistaken

- I first read `land.go` in the main checkout, which was behind the worktree, and described a landing without its `Ended` field; the gap comment's cited lines are right and its note about the landing's shape is not — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1742#issuecomment-7631056374).
