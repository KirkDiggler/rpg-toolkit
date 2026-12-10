# Run — 2026-12-10 — A second built-in game, liar's toast (tableplay)

Slice: S23d of [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605), slice issue [rpg-project#1666](https://github.com/KirkDiggler/rpg-project/issues/1666). First of three PRs (dnd5e, then encounter, then session).

## Shipped

- Step 0, from the S23c review: a guard's pick asks the host's "would you?" for each candidate's failing effect (after `needsEffects`, before any roll), as `Play` does. A refusal tries the next move; a fault ends the pick; when none can be made he is folded with each reason in the record.
- `BuiltinGame("liars-toast", status)` and `BuiltinGames()` lists it: the contest's words, a round of two on-turn moves, `drink` (Constitution save) and `bluff` (Charisma save, `OncePerHand`), each out below the bar; a failed save of either gives the status named. The one new move is the bluff.

## Decided

- The word, the name, the moves and the abilities are placeholders of ours (rpg-project#1666).
- Nothing saved moves: a built-in game is written into a sitting only when a site names it; the dice table's golden hand and the contest's tests pass unchanged.

## Found

- Not reachable with today's words (listed on the story as "could not yet"): pieces (an authored game with dice or cards) and a score that wins (with no pieces every seat still in ties).
- The red test file had two mistakes of mine, fixed in the green commit: the view also offers the table's `sit_out` and `leave`, and the status effect is now one per move.
- Mutants, each killed: bluff not once a hand; bluff asking Constitution; the status on the first move only; the moves listed the other way round; the guard's `Would` dropped from the pick.
