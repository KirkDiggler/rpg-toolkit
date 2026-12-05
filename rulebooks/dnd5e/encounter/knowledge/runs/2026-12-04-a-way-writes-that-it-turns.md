# Run — 2026-12-04 — an author writes `turn:` on a way (dungeonspec)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 3, the site-file half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Pairs with the tableplay half, [rpg-toolkit#2811](https://github.com/KirkDiggler/rpg-toolkit/pull/2811) (`WayDef.Turn`).

## Shipped

- `games.<id>.ways.<name>.turn: worst`, carried in `CompiledWay.Turn` as the word, omitted when empty. No key, never turns. A way may both watch and turn.
- Refusals at `…ways.<name>.turn`: a word other than `worst` (the words are listed from `WayTurnWords`, one list), and a way that turns on a game whose `cheats:` define no cheat of kind `turn`. A mapping where the word belongs is refused as a decode defect.
- The read-back says it after the keep and watch clauses: ", and it turns its worst die".

## Decided

- NOT refused: a way that turns at a TABLE that does not allow the cheat. That guard simply never turns, the table's choice, as it is for a player.

## Found

- `castleContentHash` and the committed pictures did not move; a site with no `turn:` compiles byte-identical. `go.mod` and `go.sum` are untouched.
