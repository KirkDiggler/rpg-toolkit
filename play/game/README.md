# `play/game` — a game's definition, and a game in progress

This README is a guided reading of the package, to be read next to the code. Every type and function named here is in `play/game`, and every claim points at the function or test that shows it.

## What it is

`game` holds a game as data (a **Definition**: steps written in seven words, moves, scores, effects, a winner rule) and a game being played (a **Game**: who is in, where in the steps it is, the scores, what it waits on). A `Game` runs its own steps: it offers only the current step's moves, moves on when a step's own test holds, and tells the caller what it waits on as a `Wait` value. Every wait is ended only by the verb named for it, so no step can be skipped.

It deliberately knows nothing else. It does not know a rulebook, a die, a coin, a skill or how a creature decides. It keeps no turn order and reads no clock: whose go it is arrives as an input. It holds no pieces: the count of each place arrives by name. It rolls nothing: a roll is an *ask* named by an opaque key, and something above answers it with a number. It never publishes, and takes no `context.Context`.

The package imports `core` and the standard library, and nothing else.

## The types, in reading order

### The definition (data an author writes)

| Type | What it is | File |
|---|---|---|
| `StepWord`, `StepWords` | The seven words a step is written in: `StepSetup`, `StepOpen`, `StepTurns`, `StepRound`, `StepRepeat`, `StepSettle`, `StepGroup`. The list is closed. `GroupMethod`, `GroupMethods` list the two ways a group step combines answers: `best` and `total`. | `definition.go` |
| `TestKind`, `TestKinds`, `Test` | The closed list of tests: `TestHolds`, `TestEmpty`, `TestNotEmpty`, `TestPlayersLeft`, `TestReaches`, `TestBelow`. `reaches` holds when the named score is N or more and `below` when it is less than N; a per-player score is read for the player the test is asked about. A test reads one count or one score. There are no expressions. | `definition.go` |
| `Raise` | A shared score a repeat raises, and by how much: a fixed amount. | `definition.go` |
| `Step` | One step: a word and the fields that word carries (see below). | `definition.go` |
| `Request` | A `Kind` word and a `Body` the game never reads and hands back byte for byte. | `definition.go` |
| `Move` | A move a player may be offered (see below). | `definition.go` |
| `Receiver`, `Receivers` | Who an effect's request is for: `ThePlayer` or `EveryoneIn`. | `definition.go` |
| `Effect`, `Requested` | When the game emits a moment, hand back a `Request` for a receiver. `Requested` is the request handed back, with the player it is for. An effect may carry `When`, score tests (`reaches` and `below` only) that must all hold for its request to be handed back: a per-player score is read for the player the request goes to, a shared score once. The scores are read as they stand when the verb that caused the moment returns, so an effect on `HandEnded` reads a per-hand score `NextHand` has already reset, and one on `Paid` or `Settled` reads the score `Settle` has already written the carry into. | `definition.go` |
| `Score` | A named count: `PerPlayer` or shared, `PerHand`, and a `Start`. | `definition.go` |
| `WinnerRule`, `TieRule` | `WinLowest` or `WinHighest`; and `TieSplit`. | `definition.go` |
| `Definition` | `ID`, `Name`, `Steps`, `Moves`, `Scores`, `Winner`, `Tie` and `On` (the effects). Play never changes it. | `definition.go` |
| `Check`, `CheckInput` | Refuses a definition that contradicts itself, by name, and says what may be written. `New`, `NewTable` and `Load` all run it. | `check.go` |

What a step may carry, by word (`Step`, checked by `Check`):

| Word | Fields | What the game waits on |
|---|---|---|
| `setup` | `Do`: keys the caller carries out | `WaitSetUp`, ended by `SetUp` |
| `open` | `Cost`: an opaque key the caller prices; `Into`: the shared score a payment lands in | `WaitPay`, ended by `Paid` for each player |
| `turns` | `Moves`, `Done` (when a go is over), `Until` (optional, ends the step early) | `WaitMoves` |
| `round` | `Moves`, `Until` (optional) | `WaitMoves` |
| `repeat` | `Steps`, `Until`, `Raise` | none of its own: it runs its steps again until `Until` holds |
| `settle` | `From`: the shared score split among the winners | `WaitSettle`, ended by `Settle` |
| `group` | `Of`: the per-player score whose answers are combined; `Method`: `best` or `total`; `Beats`: the shared score the result is read against; `Into`: the shared score raised by 1 when the result is `Beats` or more | none: it resolves the moment the game enters it, in the verb that reached it |

A `group` step combines the answers to `Of` of the players still in. Under `best` the result is the highest answer, and its holder is the winner: a tie goes to the higher edge, and a tie after that to the earlier answer. Under `total` the result is the sum, and nobody wins. A player still in who has not answered `Of` since the last `group` step read it (or since the hand began) contributes nothing and cannot win; when nobody has, the result is 0 and there is no winner. Folded players are not counted. The step emits `GroupResolved` between its `StepStarted` and `StepEnded`, then a `ScoreChanged` of +1 for `Into` when the result is `Beats` or more.

A `Move` is `Name`, `OnTurn` (offered only to the player whose go it is), `When` (tests that must hold), `Uses` (the score that counts its uses down; none is no limit), `OncePerHand` (one make per player per hand), `Ask` (the request the move waits on), `Sets` (the score the ask's answer is stored in) and `OutBelow` (a shared score: an answer below it puts the player out).

### The game in progress

| Type | What it is | File |
|---|---|---|
| `Game`, `NewInput`, `New` | A game at hand 1, with its first step entered. `New` copies the definition and runs `Check`. | `game.go` |
| `NewTable`, `NewTableInput` | A game with no hand yet, for a table that seats players before its first deal. It waits on `NextHand`. | `game.go` |
| `Offered`, `OfferedInput` | The moves a player may make now, in the order the step names them, given `Active` (whose go it is) and `Counts` (each place's count, by name). | `game.go` |
| `Apply`, `ApplyInput`, `ApplyOutput` | Makes an offered move. A move with an `Ask` opens it. | `game.go` |
| `Ask` | An open ask: `Key`, `Move`, `Player`, and the request's `Body` (never saved). | `game.go` |
| `Answer`, `AnswerInput`, `AnswerOutput` | Closes the open ask with the rulebook's number and, optionally, an `Edge`. | `game.go` |
| `Add`, `Fold`, `Score` | Change a score by an amount; take a player out; read a score. | `game.go` |
| `Wait`, `WaitKind`, `Next` | What the game waits on: `WaitPay`, `WaitSetUp`, `WaitMoves`, `WaitAsk`, `WaitCounts`, `WaitSettle`, `WaitHand`. | `run.go` |
| `Advance`, `Paid`, `SetUp` | End a go after a move (with the counts), count a payment, report a setup done. | `run.go` |
| `Settle`, `SettleInput`, `SettleOutput`, `Share` | Rank the totals handed in and split the pot. | `settle.go` |
| `NextHand`, `EndHand`, `Seat` | Start the next hand; end a hand without a settle; sit a player down between hands. | `hand.go` |
| `Milestone`, `MilestoneKind`, `EffectMoments` | What a verb caused, in causal order. | `milestone.go` |
| `GameData`, `ToData`, `Load` | The game as saved data, and back. The definition is not in it; `Load` is handed it again. `GameData.Answered` holds, for each per-player score a `group` step reads, each player's answer's `Order` and `Edge` since the last `group` step read that score, within the hand; it is absent for a game with no such step, so such a game saves as it always did. | `data.go` |
| `ErrNilInput`, `ErrUnknownWord`, `ErrBadDefinition`, `ErrBadPlayer`, `ErrNotOffered`, `ErrWaiting`, `ErrNoAsk`, `ErrNotNow`, `ErrNoUses`, `ErrNotInGame`, `ErrInvalidData` | The error vocabulary. Every error wraps at least one; dispatch with `errors.Is`. | `errors.go` |

Scores belong to the `Game`, never the `Definition`: the definition says a score exists and where it starts, and the game counts it. A refused verb leaves the game unchanged, and every mutating verb returns its milestones as values.

## One worked example

The drinking contest, played two rounds. Each player pays a stake, then in rounds each drinks once: the drink asks a `con-save` and the answer is stored in `last`; an answer below the shared `dc` puts the player out; `dc` goes up by one at the start of every round after the first; the last one in takes the pot. The caller is a loop that carries out whatever the game waits on, and a stub stands where the rulebook would be.

It is a real, compiled program. The full game is also played in `TestTheDrinkingContestPlaysThroughTheGame` (`contest_test.go`), which this example follows.

```go
package main

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

func main() {
	def := game.Definition{
		ID: "drinking-contest", Name: "Drinking contest",
		Steps: []game.Step{
			{Word: game.StepOpen, Cost: "stake", Into: "pot"},
			{
				Word:  game.StepRepeat,
				Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
				Raise: []game.Raise{{Score: "dc", Amount: 1}},
				Steps: []game.Step{{Word: game.StepRound, Moves: []string{"drink"}}},
			},
			{Word: game.StepSettle, From: "pot"},
		},
		Moves: []game.Move{
			{Name: "drink", OnTurn: true, Ask: &game.Request{Kind: "con-save"}, Sets: "last", OutBelow: "dc"},
		},
		Scores: []game.Score{
			{Name: "pot"},
			{Name: "dc", PerHand: true, Start: 10},
			{Name: "last", PerPlayer: true, PerHand: true},
		},
		Winner: game.WinHighest,
		Tie:    game.TieSplit,
	}
	players := []core.EntityID{"ana", "bo", "cy"}
	g, err := game.New(&game.NewInput{Definition: def, Players: players})
	if err != nil {
		panic(err)
	}

	// The stub the rulebook would be: it answers an ask by its key.
	answers := map[core.EntityID][]int{"ana": {12, 10}, "bo": {9}, "cy": {15, 11}}
	answer := func(key string, p core.EntityID) int {
		r := answers[p][0]
		answers[p] = answers[p][1:]
		return r
	}

	for { // the caller carries out whatever the game waits on
		w, _ := g.Next()
		switch w.Kind {
		case game.WaitPay:
			for _, p := range w.Players {
				_, _ = g.Paid(&game.PaidInput{Player: p, Amount: 20})
			}
		case game.WaitMoves:
			p := w.Players[0] // whose go it is: the caller's to decide
			offered, _ := g.Offered(&game.OfferedInput{Player: p, Active: p})
			fmt.Println(p, "is offered", offered)
			_, _ = g.Apply(&game.ApplyInput{Player: p, Active: p, Move: "drink"})
			a, _ := g.Next() // WaitAsk
			result := answer(a.Ask.Key, p)
			out, _ := g.Answer(&game.AnswerInput{Key: a.Ask.Key, Player: p, Result: result})
			var kinds []game.MilestoneKind
			for _, m := range out.Milestones {
				kinds = append(kinds, m.Kind)
			}
			fmt.Println(p, "answered", result, kinds, "next:", out.Next.Kind)
			if out.Next.Kind == game.WaitCounts {
				_, _ = g.Advance(&game.AdvanceInput{Player: p})
			}
		case game.WaitSettle:
			out, _ := g.Settle(&game.SettleInput{})
			fmt.Println("winners:", out.Winners, "shares:", out.Shares)
			return
		}
	}
}
```

```
ana is offered [drink]
ana answered 12 [ask_answered] next: counts
bo is offered [drink]
bo answered 9 [ask_answered ask_failed player_folded] next: moves
cy is offered [drink]
cy answered 15 [ask_answered] next: counts
ana is offered [drink]
ana answered 10 [ask_answered ask_failed player_folded] next: moves
cy is offered [drink]
cy answered 11 [ask_answered] next: counts
winners: [cy] shares: [{cy 60}]
```

In round one the bar is 10: bo answers 9 and is out (`TestAnAnswerBelowTheScorePutsThePlayerOut`). In round two the bar has been raised to 11 (`TestARepeatRaisesItsScoreEachPass`): ana answers 10 and is out. With one player left the settle step is reached, and `Settle` pays that player the whole pot (`TestSettleOneLeftWinsAll`).

One move, from offered to settled:

```mermaid
flowchart TD
  O["Offered: the moves this player may make now"] --> A["Apply: the move is made"]
  A -- "the move has an Ask" --> W["WaitAsk: the game holds the ask by its key"]
  W -- "Answer: the number comes from outside" --> R{"answer below OutBelow?"}
  R -- yes --> F["AskFailed, PlayerFolded: the player is out"]
  R -- no --> C["WaitCounts: Advance ends the go"]
  A -- "no Ask" --> C
  C --> S{"every player's go over, or Until holds?"}
  F --> S
  S -- no --> O
  S -- yes --> N["the step ends: the next step, or WaitSettle, then Settle"]
```

## Who asks and who answers

The game never rolls and never knows a skill. A move names what it needs by a key; something above answers with a number.

1. The definition names the ask: `Move.Ask` is a `*Request`, whose `Kind` is the key and whose `Body` the game keeps and never reads (`TestAnAskIsCarriedUnread`).
2. `Apply` makes the move. The output carries the open ask: `ApplyOutput.Waits` is an `*Ask` with the `Key`, the `Move`, the `Player` and the `Body`. `Next` returns it as a `Wait` of kind `WaitAsk`, in `Wait.Ask`.
3. The caller (or something it calls) works out the number. The game does not say how: a roll, a table lookup, a stub.
4. `Answer` hands it back: `Answer(&AnswerInput{Key: key, Player: player, Result: n})`. The game stores `n` in the move's `Sets` score for that player (and, when a `group` step reads that score, keeps beside it the answer's `Edge`, a number the game never interprets that breaks a tie between equal results, and its place in the hand's order of answers: 1 for the first) and, when the move has `OutBelow` and `n` is below that shared score, puts the player out. An answer to an ask that is not open is `ErrNoAsk`.

While an ask is open, `Apply` and `Settle` return `ErrNotNow` (wrapping `ErrWaiting`) and `Offered` lists nothing, so the list and `Apply` never disagree. `Fold` and `Add` stay allowed. Folding the player who was asked cancels the ask (`AskCancelled`).

In the dnd5e table the host answers an ask by its key: `Host.Read` in `rulebooks/dnd5e/tableplay/host.go`. That layer, not this one, knows a saving throw.

## What a caller above must supply, and what it gets back

| Verb | The caller supplies | It gets back |
|---|---|---|
| `New`, `NewTable` | The definition (and for `New`, the players) | A game, waiting on its first step |
| `Offered` | The player, whose go it is (`Active`), and each place's count by name (`Counts`) | The move names the player may make now |
| `Apply` | The player, `Active`, the move, `Counts` | `MoveMade` and, for a move with an ask, `AskOpened`, with `Waits` set; `Next` |
| `Answer` | The ask's key, the player, the number, and optionally an edge | `AskAnswered` (and `AskFailed`, `PlayerFolded` when out); `Requested` for the effects; `Next`. When the answer ends a round that a `group` step follows, `GroupResolved` is in the same output |
| `Advance` | The player and the counts after the move was carried out | `GoEnded` and step milestones; `Next` |
| `Paid` | The player and the amount paid (the caller made the payment) | `PaymentLanded`; the step ends when all have paid |
| `SetUp` | The step's keys, carried out | `SetUpDone` |
| `Settle` | Each player's total (`Totals`), worked out above | `Winners`, `Shares`, `Carry`; `Paid` and `Settled` milestones |
| `Add`, `Fold` | A score and an amount; a player | `ScoreChanged`; `PlayerFolded` |
| `NextHand`, `EndHand`, `Seat` | The next hand's players; nothing; a player to sit | `HandStarted`, `HandEnded`; `PlayerSeated` |
| `ToData`, `Load` | `Load` is handed the data and the definition | The same game, or an error for state no verb could have made |

Every mutating verb's output carries `Next`, the `Wait` the game is now in. Every one but `Apply` and `Seat` also carries the effects' `Requested`. The game hands a request back and never reads it: what to do with `Requested{Player, Request}` is the caller's.

`Wait` is a value: `Kind`, the position `At`, and the fields that kind uses (`Players`, `Player`, `Key`, `Keys`, `Into`, `Ask`). It is never saved: `Next` derives it from the game's position.

The milestone kinds are `MoveMade`, `AskOpened`, `AskAnswered`, `AskFailed`, `AskCancelled`, `StepStarted`, `StepEnded`, `GoEnded`, `PaymentLanded`, `SetUpDone`, `HandStarted`, `HandEnded`, `RepeatCouldNotGoOn`, `ScoreChanged`, `PlayerFolded`, `PlayerSeated`, `Paid`, `Settled`, `GroupResolved` (`Player` the winner, empty for `total` or when nobody answered; `Amount` the result; `Score` the `Of` score; `Key` the method) and `StepsEnded` (no player; `Amount` the hand's number). `StepsEnded` follows the last `StepEnded`, once, when a hand's steps end by play: the last step ending, nobody left in, a `RepeatCouldNotGoOn`, or a `Settle`. `EndHand`, the caller calling a hand off, does not emit it. An `Effect` may hang on `EffectMoments()`: `AskAnswered`, `AskFailed`, `PlayerFolded`, `GoEnded`, `StepStarted`, `StepEnded`, `HandStarted`, `HandEnded`, `Paid`, `Settled`, `GroupResolved` and `StepsEnded` (`ThePlayer` on `GroupResolved` is the winner, and asks for nothing when there is none; `Check` refuses `ThePlayer` on `StepsEnded`, which names no player, and `EveryoneIn` reaches each player in when the steps ended) (`TestAnEffectOnAskFailedIsRequestedForThePlayerPutOut`).

### Hands

A game plays hand after hand. `NextHand` resets every `PerHand` score, the once-per-hand marks, the folds and the edge and order of the answers, and keeps every other score: what a settle leaves in its `From` score (the carry) joins the next hand (`TestEveryoneFailingInOneRoundEndsTheHandAndKeepsThePot`). A player who sits a hand out keeps their scores and finds them when dealt back in. `Seat` sits a player down only between hands (`TestSeatMidHandIsRefusedNotNow`).

## What `play/game` judges of a written game, and what it does not

A site writes a game in keys, and the dnd5e table reads those keys into this package's `Definition`, `play/pieces`' `Rules` and its own code. Which layer judges which key:

| Written key | Judged by | Where |
|---|---|---|
| `scores` (`shared`, `perPlayer`, `perHand`, `start`) | `play/game` | `Score` in `definition.go`, `Check` in `check.go` |
| `steps` (`open`, `turns`, `round`, `repeat`, `settle`, `group`), their tests (a place's count, `playersLeft`, a score that `reaches` or is `below`) and `raise` | `play/game` | `Step`, `Test` and `Raise` in `definition.go`, `check.go`, `run.go`. The counts a test reads are handed in from the pieces by the layer above. |
| a move's `onYourTurn`, `oncePerHand`, `when`, `asks`, `sets`, `outBelow` | `play/game` | `Move` in `definition.go`; `Offered`, `Apply` and `Answer` in `game.go`. The ask's number comes from the host: `Host.Read` in `rulebooks/dnd5e/tableplay/host.go`. |
| `on` effects (a moment, a move, who, `give`) | `play/game` emits the request | `Effect` in `definition.go`, `EffectMoments` in `milestone.go`. `rulebooks/dnd5e/tableplay/written.go` turns a `give` into a give-status request (`KindGiveStatus`); the session gives the status. |
| `winner` (`lowest`, `highest`) and `tie: split` | `play/game` | `Settle` in `settle.go`. The place summed for each total (`winner.of`) is the table's `Rules.Kept`, summed by `play/pieces`' `Sum`. |
| `pieces` (a die's faces and values), `places` (`seenBy`, `show: count`), `eachPlayerStarts` | `play/pieces` | `Rules`, `Source`, `Place` and `Holding` in `play/pieces/rules.go`; `ViewFor` in `view.go` |
| a move's `does` (`roll`, `reveal`, `move`, `turn`, with `into`, `rest`, `atLeast`) | the table's handplay layer | `MoveVerbs` in `rulebooks/dnd5e/tableplay/internal/handplay/rules.go`; `verbs.go` carries each out through `play/pieces` |
| a turn's `pick` and `to` | the table's handplay layer | `MoveVerbs.Pick` and `MoveVerbs.Faces`; `Table.TurnOf` in `verbs.go` is the one judge of what a turn does |
| a move's `pays` | `tableplay` | `written.go` (only `{ <move>-uses: 1 }`), `usesOf` and `payUse` in `door.go`, `mayCheat` in `watch.go` |
| `slots` (on the `kept` place only) and `showBeatSeconds` | `tableplay` | `written.go`; `Game.Slots` and `Game.RollBeatSeconds`, the show's beat |
| the cup's shape (the places `unrolled`, `cup`, `showing`, `kept`; the moves `roll`, `show`, `keep`, `watch`; one kind of piece dealt once) and the table's own score names (`rolls`, `watch-next`, `watch-marked`, `<move>-made`) | `tableplay` | `cupShape` in `written.go`, run by `WrittenGame`, `NewSitting` and every load |

**`Move.Uses` exists, and the dnd5e table never sets it.** A written `pays: { palm-uses: 1 }` is a score the table charges through its Door (`payUse` in `door.go`), and the palm is offered by the move's own `when: [{ score: palm-uses, reaches: 1 }]`. `Uses` is for a game that wants this package to count a move's uses down itself (`Apply` in `game.go` counts it down, and `TestUsesCountDownAndRefuseAtZero` shows the refusal at zero).

## What it does not do yet

Each line is something `Check` or a verb refuses, or something the types do not hold.

- **A tie other than split.** `TieRule` has one value, `TieSplit`. `Check` refuses any other, naming what may be written (`ErrUnknownWord`). Shares are the pot divided by the winners; what does not divide is the carry (`TestSettleTieSplitsAndLeavesTheRemainderInTheSource`).
- **A winner rule other than lowest or highest.** `WinLowest` and `WinHighest` only. A score cannot win a game: `Settle` ranks the totals handed in (`SettleInput.Totals`, one for each player still in, else `ErrInvalidData`), and the definition has no word that makes a score a total.
- **A score that says who sees it.** `Score` is a name, `PerPlayer`, `PerHand` and `Start`. It has no word for who may read it.
- **Arithmetic.** A `Raise` adds a fixed amount above zero to a shared score; there is no other sum. `Check` refuses a raise of a per-player score, of nothing, or outside a repeat (`TestCheckRefusesRaiseOfAPerPlayerScore`, `TestCheckRefusesARaiseNamingNoScoreOrNothingToAdd`).
- **A repeat that reads a count.** A repeat's `Until` may read only `TestPlayersLeft` or `TestReaches` on a shared score, because a repeat is read after verbs that carry no counts. `Check` refuses the rest.
- **Out below a per-player score.** `OutBelow` names a shared score, and a move with `OutBelow` must have an `Ask`. `Check` refuses both otherwise (`TestOutBelowWithNoAskIsRefused`, `TestCheckRefusesOutBelowNamingNoSharedScore`).
- **A go that cannot end.** A `turns` or `round` step with no `OnTurn` move is refused, because only an `OnTurn` move ends a go.
- **Two asks at once.** One ask is open at a time; a second `Apply` is `ErrNotNow`.
- **Seating mid-hand.** `Seat` is refused until the hand is over.
- **Piece verbs.** The definition says nothing about what a move does to pieces (roll, reveal, turn, keep). That joins this package to [`play/pieces`](../pieces/README.md) one level up: see the table above. The game only counts: it is handed each place's count by name.
- **A payment, a roll, a turn order.** A cost, a setup and an ask are opaque keys the caller carries out, and whose go it is arrives as `Active`.

## See also

- [`play/README.md`](../README.md), the floor these packages sit on.
- [`doc.go`](doc.go), the package comment: the same contract, numbered.
- [`play/pieces`](../pieces/README.md), which holds the pieces a game's moves act on.
