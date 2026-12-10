# Run — 2026-12-10 — A status can take away acting, noticing and speaking

Slice: step 9 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1692](https://github.com/KirkDiggler/rpg-project/issues/1692). Low level only: nothing above the rules reads the new answers.

## Shipped

- Three more things a `cannot` part takes away: `act` (no action, bonus action or reaction of its own; moving is separate), `notice` (perceives nothing: neither sees nor hears), `speak` (cannot say a line and cannot answer one). Each is in force while held, with no guard and no amount. Each doc comment states the meaning later enforcing pieces will be held to.
- The author's `cannot: [move, act, notice, speak]`, said "cannot move by its own will", "cannot act", "notices nothing", "cannot speak".
- The sheet answers for each, naming the statuses: `conditions.CannotAct/CannotNotice/CannotSpeak` and `Character.CannotAct/CannotNotice/CannotSpeak`, beside `CannotMove` (whose answer is unchanged). One private reader (`takenBy`) serves all four.
- The bench asks the sheet (`asks`) and says each answer in one line; its closing line says nothing above the rules reads them yet. Stories `asleep_composed` and `a_status_that_only_silences`.

## Decided

- `Monster` is not given the new answers: nothing asks.
- A refusal sentence that listed what `cannot` can take away lists four things now; the two tests that used `speak` as the unknown word use `fly`.

## Found

- Every reader of the `CannotMove` family is inside this module (encounter's `SheetFacts.CannotMove` is a list of names the host fills; session calls `sheet.CannotMove()`); no interface lists it, so adding methods breaks none.

## Mistaken

- None.
