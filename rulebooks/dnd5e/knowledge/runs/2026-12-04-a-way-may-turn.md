# Run — 2026-12-04 — a way may turn a die (tableplay)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 3, second half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). On top of the guard's cup ([rpg-toolkit#2810](https://github.com/KirkDiggler/rpg-toolkit/pull/2810)). Ruling 18: "Yes they should look identical."

## Shipped

- `WayDef.Turn` (`TurnWorst`, "worst"; empty is never, omitted when empty; built-in ways never turn). A way turning a word that is not "worst", or at a game that defines no `turn` cheat, is refused at settings with its reason.
- `work.guardTurns`: under his cup, before he shows, the guard turns his worst-scoring rolled die to the best-scoring face, once per roll, through the one path a player's `Turn` takes (`tellTurn`, extracted from `Turn` so the two can never be told differently): his Sleight of Hand through the `Checker` (at disadvantage while he watches, a standing watch score re-made on his first turn), the compare against every other seat, `compared` record only, `spotted` to each PLAYER who beat it, naming the guard, the note following `caughtTopic`. A guard who beats his cheat is recorded and told to no one.
- `needsChecker` extends: a game with a turning way needs a Checker, refused as the verb's first act.

## Decided

- "Worst" is the die with the worst score (ties to the lower index), "best" the face with the best score (ties to the lower face); a die already as good as the best face is nothing to improve: no turn, no Sleight of Hand roll, no trace (the steps are those of an honest guard).
- The cheat's `usesPerHand` binds a guard as a player; a table that does not list the cheat never lets a guard turn (as a player may not), while a game that defines no turn cheat is refused at settings.
- The `turned` step is told to him alone, like his `rolled` step; `compared` and `spotted` are the player's own.
- The property of the ruling is tested over the whole hand: for every seat that did not beat the cheat, a hand with a turning guard and the same hand with an honest guard showing the same final faces are byte-identical in told steps and in every view.

## Found

- A guard keeps from the faces as they are after the turn.

## Mistaken

- none observed
