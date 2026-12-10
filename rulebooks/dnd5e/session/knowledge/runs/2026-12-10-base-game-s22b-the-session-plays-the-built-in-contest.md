# Run — 2026-12-10 — The session plays the built-in contest (session, part 3 of 3)

Slice: S22b of [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605), slice issue [rpg-project#1658](https://github.com/KirkDiggler/rpg-project/issues/1658), with the scores proof owed from S22a ([rpg-project#1657](https://github.com/KirkDiggler/rpg-project/issues/1657)). Base: `rpg-toolkit` `main` at [`20bce4d3`](https://github.com/KirkDiggler/rpg-toolkit/commit/20bce4d3). Pins dnd5e v0.286.6 and encounter v0.332.6.

## Shipped

- `gameOf` builds a compiled game that names `builtin:` through `tableplay.BuiltinGame`, giving the status the site's `gives:` names; the table keeps the site's own id and name for it — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1658).
- Launch saves each distinct `Gives` into the run (`encounter.SetupInput.GameStatuses`), so `tableStatuses.declared`, the one lookup, finds it through the walk that finds a row's grant. Two tables playing one game give one.
- The session contest scenes use `BuiltinGame`: the contest has one definition, not two. No existing contest assertion changed.

## Decided

- A STATUS A LINE AND THE GAME BOTH GIVE IS ONE STATUS: the game's giving to a creature that already holds it is neither refused nor folded, and it is held once.
- THE KEYS `builtin:` AND `gives:`, THE WORD `drinking-contest`, THE STATUS NAMES USED IN TESTS, AND THE BUILT-IN'S SCORE NAMES `kitty`, `dc`, `drinks` AND MOVE NAME `drink` ARE PLACEHOLDERS OF OURS, not the author's spelling. A screen draws the score and move names as given.
- The two lists of built-in words (the compiler's and the toolkit's) are pinned equal here: the compiler takes every toolkit word, and its refusal lists exactly the toolkit's.

## Found

- A contest table's session read (`Manager.Tables`) carries `View.Scores` for a seat and for a bystander alike, the pot left out; the dice table's read carries none.
