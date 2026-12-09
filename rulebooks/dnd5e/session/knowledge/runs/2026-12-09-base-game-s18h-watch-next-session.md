# Run — 2026-12-09 — base game S18h Watch between hands, through the session

Slice [rpg-project#1640](https://github.com/KirkDiggler/rpg-project/issues/1640) (the session's half) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`350c48ec`](https://github.com/KirkDiggler/rpg-toolkit/commit/350c48ec) (`rulebooks/dnd5e/v0.284.0`, session `v0.275.7`).

One line per entry. Every line ends with a link.

## Shipped

- `rulebooks/dnd5e` pinned to v0.284.0, alone, tidy; the module compiles and the whole session suite passes after it, 0 failing, since the session already passes Watch straight to `tableplay.Watch` and no fixture holds a sitting dealt before the mark — [c0994c98](https://github.com/KirkDiggler/rpg-toolkit/commit/c0994c98).
- A Watch with no hand open is accepted through `Manager.TableMove` for a seated player who has been in a hand: he is marked (`View.WatchingNext`), his answer no longer offers watch, other seats' views, reads and offers are unchanged; before any hand it is refused (`ErrNoHand`) and not offered; a second mark is `ErrAlreadyWatching` — [9c9f944f](https://github.com/KirkDiggler/rpg-toolkit/commit/9c9f944f).
- The `watch_next` step is told to the marker alone: by read and live, alice seated and carol a bystander are told nothing, its one record row has the audience [bob], and no other member's table read carries `watching_next` — [9c9f944f](https://github.com/KirkDiggler/rpg-toolkit/commit/9c9f944f).
- The mark survives a save and reload between hands; at the next deal it is rolled with the real checker and counts against a guard who goes first and palms (bob's watch 19 beats the cheat total 12, he is told he spotted it, alice is not; with no mark the same deal compares him by passive) — [790cdc7a](https://github.com/KirkDiggler/rpg-toolkit/commit/790cdc7a).
- A fight calling the hand off after a marked deal gives the mark back (the next deal rolls it again); a marked player who leaves loses it; a marked player who leaves mid-hand and then the hand is called off is not marked sitting again — [2533a274](https://github.com/KirkDiggler/rpg-toolkit/commit/2533a274).
- A sitting whose game holds no `watch-next` score (a real one saved at session v0.275.7) is refused with the existing "saved before the table changed" sentence, never migrated, the rest of the run working — [c7ea2e66](https://github.com/KirkDiggler/rpg-toolkit/commit/c7ea2e66).

## Decided

- The score's name `watch-next` is tableplay's own and is repeated in the session as `watchNextScore`, pinned by the test against a sitting dealt now, as `rolls` is — [c7ea2e66](https://github.com/KirkDiggler/rpg-toolkit/commit/c7ea2e66).
- Steps 2 to 5 could not be red: the session already carried the new table with nothing in the way; each test names the mutants that fail it, tried on a scratch copy (a Watch refused with no hand open, and a Deal handed no Checker, both killed) — [9c9f944f](https://github.com/KirkDiggler/rpg-toolkit/commit/9c9f944f).

## Found

- Differential against session v0.275.7 with Watch never pressed between hands (and not offered it by the policy): 320 seeds of 150 calls, twice (without and with fights), 96,000 calls, 9,566 save and reloads; per call, the error text, every wallet, every guard's coin and sheet, every pot, result and seat, the dice in order and every table step are identical on both sides: 0 of 96,000 differ; 3,166 hands settled, 2,135 cheats compared, 1,581 spotted, 116 hands called off — [rpg-project#1640](https://github.com/KirkDiggler/rpg-project/issues/1640).
- The marker's screen knows he is marked by `tableplay.View.WatchingNext` (json `watching_next`) on his own `TableMoveOutput.Table` and `TablesOutput.Tables`, and watch leaves his offered list; neither is on the wire yet — [rpg-project#1640](https://github.com/KirkDiggler/rpg-project/issues/1640).
- The slowest new tests under `-race` are 1.97 s, 1.88 s and 1.61 s — [rpg-project#1640](https://github.com/KirkDiggler/rpg-project/issues/1640).
- The newcomer gap (a seat that has not been in a hand cannot mark) stays open and needs `play/game`; not touched — [rpg-project#1640](https://github.com/KirkDiggler/rpg-project/issues/1640).

## Mistaken

- The first marked-hand test read the first compared cheat in the record, which was the first hand's, and miscounted the scripted dice by one (the cheat roll draws a die after its d20); the dice list and a last-compared reader fixed both — [790cdc7a](https://github.com/KirkDiggler/rpg-toolkit/commit/790cdc7a).
