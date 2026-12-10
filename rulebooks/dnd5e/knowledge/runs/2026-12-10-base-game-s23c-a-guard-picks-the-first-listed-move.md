# Run — 2026-12-10 — A guard offered several moves makes the first the game lists (tableplay)

Slice: S23c of [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605), slice issue [rpg-project#1665](https://github.com/KirkDiggler/rpg-project/issues/1665).

## Shipped

- `work.defaultMove` (`tableplay/guard.go`): a guard's go in an authored game makes the first on-turn move, in the order the round lists its moves, that is offered him, moves no piece and the table can make. Before, two or more candidates folded him ("no answer chooses between them").
- `firstPlayable`: the choice itself, a pure function (first accepted, else each refusal's reason in order).

## Decided

- The author's order is the guard's preference. The creature's own behaviour (answer keys) is not consulted at a table; this is a lead call, easy to change, and `defaultMove` is the one place it would go.
- A guard is folded, with the reasons in the record-only `moved` step, only when the game offers him no on-turn move that moves no piece, or none of them can be made.

## Found

- Nothing is saved or hashed differently: `SittingData` did not move; the dice table never reaches `playAuthored`. Seeded differential, dice table, old (guard.go before) against this head: 500 seeds, 1,000 lines, byte-identical (sha256 `4074b733...70923d7` both sides).
- A move `Play` cannot make is unreachable in an authored game today: a move that moves a piece is refused at build, and a move with no ask is refused by the definition. "The first cannot be made, he makes the second" is therefore proven on `firstPlayable` (internal test), not through a deal.
- The old "several moves is folded" test was rewritten on purpose (the brief names it) to the fold that remains: the game offers the guard nothing (`Uses` at zero).
- Mutants, each killed: scan from the end (4 tests fail), ignore `playable` (2), restore the fold for several (2).
