# Run — 2026-12-09 — base game S19d the table plays an authored game: a drink is a save, and a failed save asks for a status

Slice [rpg-project#1646](https://github.com/KirkDiggler/rpg-project/issues/1646) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605); ruling 34 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851). Base: `rpg-toolkit` `main` at [`33b9585d`](https://github.com/KirkDiggler/rpg-toolkit/commit/33b9585d) (`rulebooks/dnd5e/v0.285.0`). Module `rulebooks/dnd5e`; the tag expected is `rulebooks/dnd5e/v0.286.0`. Every name and number of the contest in the tests (the pot "kitty", the bar 12 rising by 1, the move "drink", the status "tipsy", the purses and stake) is a placeholder of ours, labelled in the fixture.

One line per entry. Every line ends with a link.

## Shipped

- `Game.Authored *GameRules` (an alias of `handplay.Rules`), played in place of the dice; omitted from a saved sitting when empty, deep-copied by `cloneGame`; a game that fails its own check, or an authored game with a cheat, is `ErrBadSettings` naming the game with the game's refusal still reachable — [968a3bba](https://github.com/KirkDiggler/rpg-toolkit/commit/968a3bba).
- `Play(ctx, *PlayInput{Data, Member, Move, At, Teller, Checker, Door, Statuses})` makes an offered move with no piece verbs whose ask is `save:<ability>`: `Checker.RollSave(ctx, *SaveAsk{Member, Ability}) (*Score, error)` rolls it for its total, a public `StepSaved{Seat, Move, Total, Roll}` tells it, the total is answered to the game, which judges it; refused before any roll as `ErrNotOffered` (no such move, not the seat's go) or `ErrNotPlayable` (piece verbs, or an ask that is not a save) — [dff04a7f](https://github.com/KirkDiggler/rpg-toolkit/commit/dff04a7f).
- `GameRules.FailStatus` (move name to the site's status name, omitted when empty, checked) and the seam `Statuses.Give(ctx, *GiveStatus{Member, Status, Why}) error`, modelled on `Door`: provisional until the verb returns, a host refusal is `ErrCannotGive` and ends the verb with nothing changed, a move that may give a status with no `Statuses` is `ErrNilInput` before the save is rolled. `Deal`, `Leave`, `FoldSeat` and `Unseat` gain `Statuses` — [8b16f735](https://github.com/KirkDiggler/rpg-toolkit/commit/8b16f735), [07f50dad](https://github.com/KirkDiggler/rpg-toolkit/commit/07f50dad).
- A guard's go in an authored game is played inside the verb (no cup to wait under): told `turn`, folded if his creature cannot act, else the one on-turn move with no piece verbs the game offers him, through the path `Play` uses — [07f50dad](https://github.com/KirkDiggler/rpg-toolkit/commit/07f50dad).
- A move `Play` can make is offered as `OfferedMove{Name: <the game's word>, Sends: "play"}`, read by `playableMove`, the one reading `Play` accepts it by — [3af6a4e9](https://github.com/KirkDiggler/rpg-toolkit/commit/3af6a4e9).

## Decided

- Steps 2 and 3 of the brief are one pair: a pieceless game's only playable move is one that asks, so `Play` has no positive case without the save — [bc18ec4a](https://github.com/KirkDiggler/rpg-toolkit/commit/bc18ec4a).
- `Checker` gains `RollSave` as the brief says. This is a break for every implementer: the session's `tableChecker` does not build against this tag until S19e adds it — [rpg-project#1647](https://github.com/KirkDiggler/rpg-project/issues/1647).
- `Play` refuses any ask that is not `save:<ability>` (so every dice move is refused: `watch` asks `perception`, a cheat asks a skill, roll, show and keep move pieces), which leaves the dice table's own verbs and bookkeeping untouched — [dff04a7f](https://github.com/KirkDiggler/rpg-toolkit/commit/dff04a7f).
- A guard with several (or no) on-turn moves is folded with the reason in a record-only `moved` step: no answer word chooses between moves, and an NPC quitting before it fails is left out (ruling 34) — [07f50dad](https://github.com/KirkDiggler/rpg-toolkit/commit/07f50dad).
- The status is asked after the answer and before the guards play on; a later failure in the verb drops it with the verb (the provisional contract) — [8b16f735](https://github.com/KirkDiggler/rpg-toolkit/commit/8b16f735).

## Found

- S19c's `ToDataBetweenHands` told a hand open by its board, which a game with no pieces does not have: every save mid-contest reset the bar and each seat's last answer to their start. Fixed in `handplay` with its own red test — [962c8f55](https://github.com/KirkDiggler/rpg-toolkit/commit/962c8f55), [0a996686](https://github.com/KirkDiggler/rpg-toolkit/commit/0a996686).
- The carry was read from a score named `pot`; it is now the score the game's open step fills (`Table.PotName`), and the contest's pot is called "kitty" so no test reads the old name. Mutant (back to `scorePot`) fails four tests — [3af6a4e9](https://github.com/KirkDiggler/rpg-toolkit/commit/3af6a4e9).
- Widening: the mutant that offers every seated viewer the active seat's moves fails `TestTheViewOffersDrinkToTheSeatToAct`, `TestNoViewOffersAnotherSeatsMovesInTheContest` and `TestWhatTheContestOffersPlayAccepts`; the clone mutants (authored game, fail status) fail their own tests; the `omitempty` mutant fails the no-key test — [3af6a4e9](https://github.com/KirkDiggler/rpg-toolkit/commit/3af6a4e9).
- The dice table is untouched: no existing test file was modified (the five test Checkers only gained a `RollSave` method to stay Checkers); `go test -count=1 ./...` of the whole module and `-race ./tableplay/...` pass; the slowest new test is under 0.1 s, the slowest of the package 0.66 s; `golangci-lint run ./...`, `go mod tidy` and `scripts/check-knowledge-map.sh` pass — [rpg-project#1646](https://github.com/KirkDiggler/rpg-project/issues/1646).
- The whole `session` suite, run without `-race` against this change through an uncommitted `go.work` and an uncommitted `RollSave` stub (both deleted), passes except one test: `TestEverySentinelATableVerbReturnsHasASentenceOfItsOwn` fails because `ErrNotOffered`, `ErrNotPlayable` and `ErrCannotGive` have no sentence yet, which S19e gives — [rpg-project#1647](https://github.com/KirkDiggler/rpg-project/issues/1647).

## Mistaken

- The first walk of the contest forgot the `turn` step that follows a guard folding; the test was corrected against the table's behaviour, which was right — [07f50dad](https://github.com/KirkDiggler/rpg-toolkit/commit/07f50dad).
- The first pre-commit run reformatted four files I had left unstaged; I committed each red test with the other work stashed so no red commit carries implementation — [962c8f55](https://github.com/KirkDiggler/rpg-toolkit/commit/962c8f55).
