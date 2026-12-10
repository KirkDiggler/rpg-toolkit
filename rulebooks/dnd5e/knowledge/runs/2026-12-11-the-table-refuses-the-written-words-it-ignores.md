# Run — 2026-12-11 — The table refuses by name the written words it ignores or breaks on (tableplay)

Issue: [rpg-project#1705](https://github.com/KirkDiggler/rpg-project/issues/1705). Module `rulebooks/dnd5e`, `tableplay` only.

## Shipped

- `WrittenGame` (and, for the compiled rules, `cupShape` at every door: `WrittenGame`, `NewSitting`, a load) refuses by the move, saying what the table plays today, each of these words that built and were then ignored, broke mid-hand or changed another rule:
  - in a game of pieces: a move that asks a roll and moves no piece other than `watch`; `pays` on roll, show, keep or watch; `asks` on roll, show or keep; `oncePerHand` on roll, show, keep or a face-turning move; `outBelow` on a face-turning move or the watch; `sets` and `onYourTurn` on a face-turning move; `winner.of` any place but `kept`; `slots` on `kept` that are not as many as the dice dealt;
  - in a game with no pieces: `pays` on a move, and `showBeatSeconds`;
  - in both: an `on:` effect of any shape the table does not give, by the check every door already runs (`checkEffects`): only `moment: ask_failed, to: the_player` on a named move is carried out.
- The compiled-rules refusals are one function, `cupWordsRead`, called from `cupShape`; the written-only ones (`pays`, `slots`, `showBeatSeconds`, which the compiled game never holds) are in the builder.

## Found

- Every one of the 24 written words accepted at build before the change (24 red cases); each is now refused, with its valid neighbour still building.
- A sitting saved with a game holding one of the compiled words is refused by name when it is read (`ErrBadSettings`, the same sentence), not crashed on, and not migrated.
- The effect refusal already existed behind a host (`checkEffects` in `registry.go`); it now also runs when a written game is built, so `WrittenGame` says the same words.
- The page's two games, the contest and Lady's Favor, and the four site fixtures (encounter's `written-games` and `table-games`, the session's `table-games-site`) still build.
- The test helper `diceJSON` trims the slots it is given to the dice dealt: three tests dealt fewer dice than the five slots they wrote.
