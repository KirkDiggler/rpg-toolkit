# Run — 2026-12-10 — The session plays the second built-in game, liar's toast

Slice: S23d of [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605), slice issue [rpg-project#1666](https://github.com/KirkDiggler/rpg-project/issues/1666). Pins `rulebooks/dnd5e` v0.286.10 and `encounter` v0.332.7.

## Shipped

- A whole `liars-toast` hand through `Manager.TableMove` with two guards dealt in (`table_toast_test.go`): a player's go offers `drink` and `bluff` by name, both sent as `play`; after her bluff the bluff is gone from her next go (and after a reload), still on offer to bob who has not bluffed; the guards make the first move the game lists; coin conserved at every verb to the copper; a failed bluff and a guard's failed drink each give the status once (no `nothing_applied` step, so none was given twice); the next hand offers the bluff again.

## Found

- NO WIRE, GAME SERVER OR SCREEN CHANGE WAS NEEDED for this second game. The scene reads the offers the existing view carries (a name and a `sends`), and every verb is the one generic `play`: no proto field, no `tableconv` change, no new move kind, no web change. The only places that learned the word are the toolkit's `BuiltinGames` and the compiler's word list, pinned equal by `TestEveryBuiltinWordTheCompilerKnowsIsOneTheToolkitKnows`.
- An existing session test pinned the old guard rule (a guard offered several moves is folded). `TestAGuardWithSeveralMovesCannotChooseAndIsFoldedWithTheReasonRecorded` is rewritten, on purpose and forced by S23c, to `TestAGuardWithSeveralMovesMakesTheFirstTheGameLists`: the guard drinks the first listed, nobody is folded.
- Mutants, each killed (run against the local toolkit by a temporary `replace`, not committed): the bluff not once a hand; the status on the first move only; the moves listed the other way round.
- Not reachable with today's words ("could not yet"): pieces in an authored game, and a score that wins.
