# Run — 2026-12-05 — the read-back says what each built-in way does (dungeonspec/readback)

Slice of [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562). Kirk: "you say it needs no definition but i dont even see what they mean."

## Shipped

- For every game, one `game.way` statement per built-in way (`best-two`, `careful`, `reckless`), said from the rule in tableplay's `ways.go` and `guard.go` in the game's own terms: the faces at the best scores, best first in the game's order (`wins` and `faceScores`), the gloss "the two best faces" only when the faces number the scores asked for (else "the faces with the two best scores"), and the top-up only when the game keeps more than one die (at one die `keepBest`'s "its one best die if none does" already covers it: checked in `guard.go`). The built-in is marked by the words "built into the table rules" in the sentence and by the connection `{game-way, <name>, is-built-in}`; an authored way carries `{game-way, <name>, is}`.
- `best-two`'s sentence says it is how a guard plays when no `play:` row says otherwise (the default decider).
- A row that `play:`s a way carries `{game-way, <name>, plays}`, so a reader follows the row to the way by its name; the way's statement is about the game.
- A built-in with no words is said as unsaid, never left out; `TestEveryBuiltInWayHasItsWordsAndNoOtherDoes` fails for a new built-in with none (the list is `dungeonspec.BuiltInWays`, mirrored from tableplay and still pinned).

## Decided

- A built-in's statement has path `games.<id>` (it is written nowhere in the file); an authored way keeps `games.<id>.ways.<name>`.
- Said for every game, not only those that define ways: `play: reckless` needs no `ways:`.

## Found

- No golden moved: neither the hail site nor the conversations site defines a game.
- One existing test edited: `TestAGamesWaysAreSaid` asserted a site with no ways says nothing of ways; it now asserts it says only the built-in ones, and its authored count looks at authored ways by their connection role.

## Review fixes

- The kind is `game-way`, not `way`: `way` is a passage, which the web studio follows as a link (hubs.go uses it).
- Truth at more than one die: the rule keeps min(keepAtLeast, dice showing), so the top-up says "until 2 are kept, or all it has showing if fewer" and reckless "its best 2 dice, or all it has showing if fewer". A game with fewer different scores than the way counts says "it keeps every die, as this game's faces have only two different scores".
- `tableplay/ways_sentence_internal_test.go` checks the real keep rules against a model of the sentences over every roll of 1 to 4 dice, keepAtLeast 1 to 3, six score boards. The encounter module cannot import tableplay, so the two halves are tied by the counts in the model (2, 3 best scores) and the wording tests.
