# Run — 2026-12-06 — an author writes `ways:` on a game (dungeonspec)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 1, the dungeonspec half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Pairs with the tableplay half, [rpg-toolkit#2797](https://github.com/KirkDiggler/rpg-toolkit/pull/2797).

## Shipped

- `GameSpec.Ways map[string]WaySpec{keep, keepFaces}` under `games.<id>.ways` and `CompiledGame.Ways map[string]CompiledWay`, omitted when empty, carried to every table that sits at the game — [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562).
- Refusals, each at its path: a built-in's name, a blank name, neither or both of `keep` and `keepFaces`, a `keep` that is not a built-in rule (lists them), empty faces, a face not on the die, a duplicate face (`wayValues`).
- A `table` row's `play:` names a built-in or a way defined on the game the creature sits at (`seatedWayValues`).
- A "Table games" section of the read-back says each game's ways, only when a site defines some.

## Decided

- The yaml spelling is `keepFaces`, following this dialect's camelCase (`keepAtLeast`, `faceScores`, `usesPerHand`); the two fields mirror the tableplay half.
- The seated-at answer: a creature sits in at most one seat (already refused), so it has at most one game. A table is SHARED by creatures at different games (a routine's `table` rows live on a definition), so the row's own check accepts a name any game defines, and each creature is then judged against its own game: seated, a built-in or that game's ways; seated nowhere, built-ins only. A shared definition is judged once per creature, each refusal naming the creature.
- Only the `table` rows of the definitions a creature's own `behaviors:` use are judged per creature (the rows the door asks); a `play:` elsewhere is judged against the union.
- Existing pins edited: the "not a key this build reads" key list of a game gains `ways` (`table_games_test.go`, two sentences).

## Found

- `castleContentHash` and the committed pictures did not move; a site with no `ways:` compiles byte-identical.
- The read-back said nothing of games before; `games` stays among the root keys not yet said, and only the ways are said.

## Mistaken

- I named a new read-back file `ways.go` and overwrote an existing one; restored from git before the build was run.
