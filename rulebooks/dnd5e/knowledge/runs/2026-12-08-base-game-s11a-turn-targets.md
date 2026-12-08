# Run — 2026-12-08 — base game S11a a cheat's offer says which dice it may turn and to which faces

Slice [rpg-project#1629](https://github.com/KirkDiggler/rpg-project/issues/1629) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`47495d6d`](https://github.com/KirkDiggler/rpg-toolkit/commit/47495d6d) (S7c, tag `rulebooks/dnd5e/v0.283.7`).

Nothing to try (toolkit).

## Shipped

- A cheat's `OfferedMove` carries `Pieces []int` (`json:"pieces,omitempty"`) and `Faces []int` (`json:"faces,omitempty"`): the indexes, counting from 0, of the dice under the viewer's own cup it may turn, and the face numbers, counting from 1, it may turn one to. Both are nil on every other move and when no die is under the cup — [rpg-project#1629](https://github.com/KirkDiggler/rpg-project/issues/1629).
- THE CONTRACT, in one sentence: any listed die to any listed face, the face it already shows included, is accepted by `Turn`; every other index or face is refused. The shape is flat because that is true: `pieces.Turn` and the game's `SetFace` take a die to the face it shows and report it, so no die has faces of its own.
- One rule: `turnTargets` (`watch.go`) says the dice (every index of the seat's `Rolled`) and the faces (1..sides). `checkTurn` judges a `Turn` by it (same sentences, same order, same "seat not in the hand skips the index check") and the offer lists it through `ownTurnTargets`; there is no second copy.
- What a face carries: its number only, 1..sides, which is the face's name in the game (`strconv.Itoa(i+1)` in `rulesOf`). What it is worth stays where the design has it, in the game's own `FaceScores`; nothing is inferred from a face's name or position, and the offer lists every face because `Turn` takes every face.
- Who learns what: the offer is built only by `ViewFor`, for the viewer's own seat, from the viewer's own cup; `ViewOf` and every other seat's view carry no offers, and a guard or stranger is offered nothing.
- The walk: `TestWhatTheTableOffersItAccepts` now, at every point a cheat is offered, sends a `Turn` for every die index (two before the first to two past the cup) against every face (one before 1 to two past the sides, the shown face included) and requires it taken exactly when the offer lists both. 6,280 pairs tried over its 24 seeds, 1,668 taken.
- Tests: `TestACheatsOfferNamesItsDiceAndFaces` (positive first, then another seat's view holds no dice or faces, and no other move of ana's carries them).

## The history (red, then green)

| step | red commit | green commit |
|---|---|---|
| 1 `Pieces` and `Faces` | `74d6b895` stubs only the two fields; fails `offered_turn_targets_test.go:42 expected: []int{0, 1, 2, 3, 4} actual: []int(nil)` | `979260f4` |
| 2 the walk | `e32745f0` cannot be red (the code was already right after step 1); the mutants below make it fail | none needed |

The two mutants, each run on a scratch copy of the module and never committed: A, the offer lists one die past the cup, fails `"ana"'s turn of die 5 to face 1 is listed in the offer and the table refuses it (tableplay: invalid pick: index 5 of 5 in rolled)`; B, the offer drops the last face, fails `"ana"'s turn of die 0 to face 6 is not listed in the offer and the table accepts it`.

## Decided

- Flat `Pieces` and `Faces`, as the brief wrote them, because the table accepts every listed die to every listed face including the one it shows (checked in `play/pieces/verbs.go` `Turn` and `play/tablegame/hand.go` `SetFace`, which says so in its doc); the walk proves it over every pair. No difference from the brief.
- `Faces` is nil as well as `Pieces` when no die is under the cup: nothing can be turned, so nothing is listed.
- Three existing assertions changed, with the lead's approval ([rpg-project#1629](https://github.com/KirkDiggler/rpg-project/issues/1629)), in step 1's green commit: the exact Palm `OfferedMove` literals at `offered_test.go` (`TestTheViewOffersTheSeatItsMoves` twice, `TestACheatWithNoSkillOrNoLimitIsOfferedAsTheTableRunsIt`) gained `Pieces: fiveDice, Faces: sixFaces`. The offer says more and the test pins exactly what, so they are stronger, not weaker.
- Moved pins: none. Offers are never saved; no file under `testdata/` and no hash pin moved.

## Found

- The differential: tag `rulebooks/dnd5e/v0.283.7` against this head, the harness adapted from the S7c reviewer's, public verbs, the same seeded dice, checker, teller and Door, a save and load before about a quarter of the verbs. 500 seeds × 120 ops, 74,877 records on each side (17,442 of them saves and loads, 2,684 turns), with the whole `ViewOf` and `ViewFor` for every seat compared after every verb. **0 differences** once `pieces` and `faces` are removed from the offered moves of the new side; 9,267 offered moves carried them, every one a `turn` and every one `[0..n-1]` and `[1..sides]`. The harness is a scratch file, not committed.
- Slowest test: `TestWhatTheTableOffersItAccepts`, 6.47 s under `-race` (it was 4.06 s at S7c, before it tried every die and face); the new `TestACheatsOfferNamesItsDiceAndFaces` is 0.01 s.
- `go test -race -count=1 ./...` in `rulebooks/dnd5e` is `ok`; `golangci-lint run ./...` prints 0 issues; `scripts/check-knowledge-map.sh` passes.
- For the wire slice: copy `pieces` and `faces` from `OfferedMove` as written above. `session` is untouched.

## Mistaken

- None found yet.

— mini-game agent (sonnet), on behalf of KirkDiggler
