# Run — 2026-12-08 — base game S5a the table's game runs on play/game, play/pieces and a play/clock Turn

Slice [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`0b25a0e8`](https://github.com/KirkDiggler/rpg-toolkit/commit/0b25a0e8).

## Shipped

- `tableplay/internal/handplay`, a package beside `play/tablegame` that nothing outside its own tests calls: `Rules` with `Check`, `Table` with `Deal`, `Paid`, `Offered`, `Move`, `Answer`, `Fold`, `Settle`, `EndHand`, `Hand`, `Score`, `Next`, and `Data` with `Load` — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `rulebooks/dnd5e` requires `play/pieces` v0.1.0, `play/game` v0.1.0 and `play/clock` v0.2.0, in a commit of their own with the whole module suite run after it — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `TestEventsMatchTablegameForTheSameHand` plays three hands in a row through `play/tablegame` and `handplay` and compares every event, with a tie on an odd pot and its carry joining the next hand, a palm, picks out of order, a fold of the seat to act, and the button rotating the play order; `TestOneSeatLeftWinsTheWholePot`, `TestEveryoneFoldsVoidsTheHand` and `TestAFoldWhenTheHandIsReadyMakesNoSecondReady` do the same for the fold endings — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).

## Decided

- The pin move is committed with a package stub that imports the three leaves blank, because `go mod tidy` drops a require nothing imports and the issue asks for the pins first and alone; the next commit replaces the blank imports with the real uses — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `AnswerInput` carries `Total` as the issue says and hands it to `game.AnswerInput.Result`; the issue's `Wait` has no stake field and none is used — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- Faces handed in (a roll's `Faces`, a turn's `Face`) and faces reported (events, `Hand`) count from 1, as `play/tablegame`'s do, and are turned to the pieces' 0-based indexes at the verb; a piece's `Index` and a pick count from 0 — [design R5](https://github.com/KirkDiggler/rpg-project/blob/design/base-game/ideas/base-game/design.md).
- `FaceSet.Zone` is the place's ID (`cup`), where `play/tablegame` writes `rolled`; the parity test maps `rolled` to `cup` and says so — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `Settled` carries no amount, as `play/tablegame`'s does; the carry is `SettleOutput.Carry`, where the game's own `settled` milestone carries it — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `Rules.Check` also refuses what would panic or do nothing silently and the issue did not list: a verb the table does not know, a `From` count the verb cannot take, a move written twice, a negative `AtLeast`, `Rest` or `AtLeast` on a verb that is not a move, and a `Kept` place the pieces lack; each names its field — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `ErrNilInput` is added to the four errors the issue lists, for the nil-input rule every verb follows — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- A game error is wrapped, and a game that is not waiting on the verb is also `ErrNotNow` of this package, so both `errors.Is` checks hold — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- Atomicity is a saved `Data` put back through `Load` when a verb is refused, since `play/game` has no copy; every refused-verb test compares `ToData` before and after — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- The pot is the open step's `Into` (else the settle's `From`), read from the definition, so `Rules` gains no field; `HandOpened` and `HandVoided` read it — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `Hand().Seats[].Done` is the game's list of finished goes while goes are played and the turns step's `Done` tests on the player's counts once the game is at the settle, because the game clears that list when it leaves the step — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `Load` also refuses a board whose players are not the game's, a clock that is not the players still in, a board in a game with no hand open and a hand open with no board, which no verb produces — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `EndHand` drops the board and the clock and leaves the pot in the game, so it joins the next hand; it does not return the stakes as `play/tablegame`'s `CallOff` does, and no parity claim is made for it — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).

## Found

- `go mod tidy` removes a require that nothing imports, so "pin move first and alone" cannot be a go.mod-only commit — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- No function of `handplay` hands one viewer a view: `Hand` is the whole truth like `tablegame.HandView`, and `Offered` lists moves; `pieces.ViewFor` is not yet called, so the owner-sees-own-cup test has nothing to bind to until S5b adds a viewer-scoped read — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- `play/game` clears its list of finished goes when a turns step ends, so a finished seat cannot be read from the game at the settle — [`run.go` `enter`](https://github.com/KirkDiggler/rpg-toolkit/blob/0b25a0e8/play/game/run.go#L103-L112).
- `play/tablegame` clears the faces showing of the last seat standing when a fold makes the hand ready; `handplay` leaves the cup and showing pieces where they lie, because no leaf verb clears a place, and `Hand` shows them — [`tablegame/hand.go` `advance`](https://github.com/KirkDiggler/rpg-toolkit/blob/0b25a0e8/play/tablegame/table.go#L257-L266).
- `play/game` has a setup step with no verb in `handplay` to end it, so a definition with a `setup` step would wait for ever; `Check` does not refuse it — [`game/run.go` `SetUp`](https://github.com/KirkDiggler/rpg-toolkit/blob/0b25a0e8/play/game/run.go#L329-L348).
- A seat folds out of a hand that has not opened (while the stakes are paid) and `handplay` takes it off the clock and opens the hand when the rest have paid; `play/tablegame` has no paying step, so nothing is compared there — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- The deliberate-breakage runs on a scratch copy: no clock `End`, kept faces in sorted order, `Settled` carrying the carry, a fold leaving the clock, the hand opening without the carry, a void hand with no pot, `HandReady` twice, a palm's old face wrong and a reversed clock order each fail the parity test or a named test; the first run of `HandReady` twice passed until `TestAFoldWhenTheHandIsReadyMakesNoSecondReady` was added — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).

## Mistaken

- The first parity script showed the cup in the same step as the roll, which left the cup empty for the palm; the script now lifts the cup when the dice are kept — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
- The first set of parity hands never folded a seat when the hand was already ready, so a second `HandReady` went unseen; the test above closes it — [rpg-project#1613](https://github.com/KirkDiggler/rpg-project/issues/1613).
