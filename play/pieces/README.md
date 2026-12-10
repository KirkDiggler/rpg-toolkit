# `play/pieces` — pieces with a face, and the places they sit in

This README is a guided reading of the package, to be read next to the code. Every type and function named here is in `play/pieces`, and every claim points at the function or test that shows it.

## What it is

`pieces` holds the dice of a game and where they are. A **source** gives pieces (a die with named faces, each face carrying a stated value), a **place** holds them and says who may see them, and a **board** gives every player the same places. Four verbs move pieces about (`Roll`, `Reveal`, `Move`, `Turn`), and `ViewFor` says what one viewer is allowed to see.

It deliberately knows nothing else. It rolls no die: every face arrives from the caller. It reads no clock: every time arrives from the caller. It does not know whose go it is, what a game is, what a rulebook is, what a coin is, or who a viewer is beyond the ID it is handed. It does not judge a turned face: `Turn` changes a face and reports the old one.

The package depends on `core` and the standard library, and nothing else (`TestNoProductionFileImportsBeyondCoreAndTheStandardLibrary`).

## The types, in reading order

| Type | What it is | File |
|---|---|---|
| `Face` | One side of a source: a `Name`, the `Value` it counts (0 is a real value), and `Marks` the package never reads. | `rules.go` |
| `Kind`, `KindDie` | What a source is. `KindDie` is the only kind. | `rules.go` |
| `Source` | Where pieces come from: an `ID`, a `Kind` and its `Faces` in order. A piece's face is an index into them. | `rules.go` |
| `Seen` | Who may see a place's pieces: `SeenOwner`, `SeenEveryone` or `SeenNobody`. | `rules.go` |
| `Place` | Where pieces sit: an `ID`, a `Seen`, `CountOnly` (a view shows a count and never the pieces) and `ShownAfterSeconds` (how long after a roll filled the place a reveal must wait: the beat before a show). | `rules.go` |
| `Holding` | `Count` faceless pieces of a `Source` placed at a `Place` for every player. | `rules.go` |
| `Rules` | Configuration: the sources, the places and what each player starts with. `New` checks it and names the field that breaks a bound (`TestRulesRefusalsNameTheField`). | `rules.go` |
| `NoFace`, `Piece` | A piece is a `Source` and a `Face` index. `NoFace` (-1) is the face of a piece that has not been rolled. | `board.go` |
| `Board`, `NewInput`, `New` | Every player's pieces in every place. `New` gives each player the rules' `Start`, faceless. Not safe for concurrent use. | `board.go` |
| `RollInput`, `RevealInput`, `MoveInput`, `TurnInput` and their outputs | One input and one output per verb. | `verbs.go` |
| `Pieces`, `PiecesInput` | The whole truth of one place, whatever its `Seen`. For the host, never for a viewer. | `view.go` |
| `View`, `PlayerView`, `PlaceView`, `ViewFor`, `ViewForInput` | What one viewer may see: always a count, and the pieces only when the rule shows them. | `view.go` |
| `Sum`, `SumInput` | Adds the stated values of the faces in a place. | `view.go` |
| `Milestone`, `MilestoneKind` | A boundary a verb crossed, returned by it: `Rolled`, `Revealed`, `Moved`, `Turned`. | `milestone.go` |
| `BoardData`, `ToData`, `LoadBoard` | The board as saved data, and back. | `data.go` |
| `ErrNilInput`, `ErrBadRules`, `ErrBadPlayer`, `ErrBadPlace`, `ErrBadFaces`, `ErrBadFace`, `ErrBadPick`, `ErrBadTime`, `ErrTooSoon`, `ErrInvalidData` | The error vocabulary. Every error a verb returns wraps one; dispatch with `errors.Is`. | `errors.go` |

### The verbs

- `Roll` moves every piece in the `From` places into `To`, in order, and gives piece *i* the face `Faces[i]`. It stamps `To` as filled at `At`. It refuses a count of faces that is not the count of pieces (`ErrBadFaces`) and a face outside the source (`ErrBadFace`). `TestRollFillsTheCupWithTheFacesHandedIn`.
- `Reveal` moves every piece in `From` to `To`, no sooner than `From`'s `ShownAfterSeconds` after a roll filled it. Inside the wait it returns `ErrTooSoon`. `TestRevealBeforeShownAfterIsRefusedTooSoon`, `TestRevealAtShownAfterIsAllowed`.
- `Move` sends the picked pieces of `From` to `To` in pick order, and the unpicked to `Rest` when `Rest` is set. It obeys the same wait. `To` and `Rest` may not be `From`. `TestMoveKeepsPickOrderAndSendsTheRestBack`, `TestMoveRefusesToOrRestEqualFrom`, `TestMoveOutOfAPlaceInsideItsWaitIsRefused`.
- `Turn` changes the face of one piece and returns the face it had (`TurnOutput.From`). `TestTurnChangesOneFaceAndReportsTheOld`.

A verb that is refused leaves the board unchanged (`TestVerbsAreAtomic`). Each verb works on a copy of the player's places and replaces them only when it has succeeded.

## One worked example

Five dice are rolled into a cup only the owner sees, one is turned to another face, and the cup is shown. It is a real, compiled program; its output is printed under it.

```go
package main

import (
	"fmt"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
)

func main() {
	d6 := pieces.Source{ID: "d6", Kind: pieces.KindDie, Faces: []pieces.Face{
		{Name: "1", Value: 1}, {Name: "2", Value: 2}, {Name: "3", Value: 0},
		{Name: "4", Value: 4}, {Name: "5", Value: 5}, {Name: "6", Value: 6},
	}}
	rules := pieces.Rules{
		Sources: []pieces.Source{d6},
		Places: []pieces.Place{
			{ID: "unrolled", Seen: pieces.SeenEveryone, CountOnly: true},
			{ID: "cup", Seen: pieces.SeenOwner, ShownAfterSeconds: 3},
			{ID: "showing", Seen: pieces.SeenEveryone},
		},
		Start: []pieces.Holding{{Source: "d6", Count: 5, Place: "unrolled"}},
	}
	board, err := pieces.New(&pieces.NewInput{Rules: rules, Players: []core.EntityID{"ana", "bo"}})
	if err != nil {
		panic(err)
	}
	at := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	// The caller rolls: the faces are indexes into the source's faces.
	_, _ = board.Roll(&pieces.RollInput{Player: "ana", From: []string{"unrolled"}, To: "cup", Faces: []int{0, 1, 2, 3, 5}, At: at})

	bo, _ := board.ViewFor(&pieces.ViewForInput{Viewer: "bo"})
	fmt.Println("bo sees ana's cup:", bo.Players[0].Places[1].Count, "pieces, faces shown:", bo.Players[0].Places[1].Pieces != nil)
	ana, _ := board.ViewFor(&pieces.ViewForInput{Viewer: "ana"})
	fmt.Println("ana sees her cup:", ana.Players[0].Places[1].Pieces)

	// A reveal inside the beat is refused.
	_, err = board.Reveal(&pieces.RevealInput{Player: "ana", From: "cup", To: "showing", At: at.Add(time.Second)})
	fmt.Println("too soon:", err)

	// Turn the 6 (piece 4) to face index 4 (the 5): the old face index comes back.
	t, _ := board.Turn(&pieces.TurnInput{Player: "ana", Place: "cup", Index: 4, Face: 4})
	fmt.Println("turned from face index", t.From)

	_, _ = board.Reveal(&pieces.RevealInput{Player: "ana", From: "cup", To: "showing", At: at.Add(3 * time.Second)})
	sum, _ := board.Sum(&pieces.SumInput{Player: "ana", Place: "showing"})
	fmt.Println("showing sums to", sum)
}
```

```
bo sees ana's cup: 5 pieces, faces shown: false
ana sees her cup: [{d6 0} {d6 1} {d6 2} {d6 3} {d6 5}]
too soon: too soon to reveal: "cup" is shown at 2026-01-01T12:00:03Z
turned from face index 5
showing sums to 12
```

Read it with the tests that say the same things: `TestViewForShowsTheOwnerTheirCup` and `TestViewForHidesAnotherPlayersCupFaces` for the two views, `TestSumAddsTheStatedValues` for the sum.

One piece, from the start to shown:

```mermaid
flowchart LR
  A["unrolled<br/>faceless, count only"] -- "Roll (faces and time handed in)" --> B["cup<br/>faces set, owner sees them"]
  B -- "Turn (optional): one face changes" --> B
  B -- "Reveal, once ShownAfterSeconds has passed" --> C["showing<br/>everyone sees them"]
  C --> D["Sum: the stated values"]
```

## Who asks and who answers

The package asks for everything it needs, and answers for nothing it does not own.

- **A face** is chosen by something above and handed in: `RollInput.Faces` for a roll, `TurnInput.Face` for a turn. A face is always an index into the source's faces, never its name and never a roll: face 0 of the example's die is named "1" and counts 1, and the index and the name are different things. `Roll` returns `ErrBadFaces` for a wrong count and `ErrBadFace` for an index outside the source (`TestRollRefusesTheWrongNumberOfFaces`, `TestRollRefusesAFaceOutOfRange`).
- **A time** is chosen by something above and handed in: `RollInput.At`, `RevealInput.At`, `MoveInput.At`. A zero time is refused naming the field (`ErrBadTime`, `TestAZeroTimeIsRefusedNamingTheField`). `Turn` takes no time.
- **A viewer** is an ID handed to `ViewFor`. A viewer need not be a player. A zero ID is `ErrBadPlayer`.

What the package answers is the shape of a place: `ViewFor` for what a viewer may see, `Pieces` for the whole truth, `Sum` for the stated values.

## What a caller above must supply, and what it gets back

| Verb | The caller supplies | It gets back |
|---|---|---|
| `New` | `Rules` and the players | A `Board`, with every player holding `Start`, faceless |
| `Roll` | The player, the places to take from, the place to fill, one face per piece, the time | A `Rolled` milestone with the faces handed in |
| `Reveal` | The player, from, to, the time | A `Revealed` milestone naming the place the pieces went to |
| `Move` | The player, from, to, the picks, an optional rest place, the time | A `Moved` milestone naming the place the picks went to |
| `Turn` | The player, the place, the index of the piece, the new face | A `Turned` milestone with the old face then the new, and `TurnOutput.From` |
| `ViewFor` | The viewer | A `View`: for each player and place, a count, and pieces when allowed |
| `Pieces` | The player and the place | Every piece with its face |
| `Sum` | The player and the place | The total of the stated values |
| `ToData` and `LoadBoard` | Saved data and the same `Rules` | The same board, or `ErrInvalidData` for state no verb could have made (`TestLoadBoardRefusesUnreachableState`) |

Milestones carry the whole truth, hidden faces included: a rolled cup, a turned face. They are for the host, never for a viewer (`TestMilestonesCarryTheFaces`). What a viewer may see comes only from `ViewFor`, and `TestViewForWideningFails` is the test that fails when a view is made wider than the rule allows.

## What it does not do yet

Each line is something the code refuses or does not hold.

- **Only dice.** `Rules` refuses a source whose `Kind` is not `KindDie`: `Sources[i].Kind is unknown`.
- **Only three seeings.** `Seen` is `SeenOwner`, `SeenEveryone` or `SeenNobody`. A place cannot be seen by some players and not others; `Rules` refuses any other word.
- **The dnd5e table sets no `ShownAfterSeconds`.** It builds its places without one, and the beat before a show is the table's own `showBeatSeconds` (`Game.RollBeatSeconds` in `rulebooks/dnd5e/tableplay`), kept as `Game.RollBeatSeconds`. The field is this package's, for a caller that wants it.
- **Every place is per player.** A board gives each player the same places. A place shared by the table is not a thing.
- **No supply, deal or draw.** `Start` places faceless pieces of a source in places. There is no finite supply, no deck, and no verb that draws.
- **A turn has no wait and no judge.** `Turn` does not read `ShownAfterSeconds`, and does not ask whether the turn is allowed or noticed. That belongs to the caller.
- **No default value.** `Sum` refuses a piece with no face (`TestSumRefusesAFacelessPiece`).
- **No pattern, no best subset.** A caller above works out which pieces to keep.
- **One goroutine at a time.** A `Board` is not safe for concurrent use.

## See also

- [`play/README.md`](../README.md), the floor these packages sit on.
- [`doc.go`](doc.go), the package comment: the same contract, numbered.
- `play/game`, which names a game's moves and leaves the pieces to this package.
