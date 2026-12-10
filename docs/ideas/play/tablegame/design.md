# play/tablegame — Design (the WHAT)

**Status:** RETIRED (S24e, rpg-project#1682). `play/tablegame` is deleted: a game is now a definition in `play/game` over pieces and places in `play/pieces`, played by the dnd5e table (`rulebooks/dnd5e/tableplay`, on its `handplay` engine), and the dice game is one such written game. This note is kept for the history of what the package was; nothing builds against it.
**Module:** `github.com/KirkDiggler/rpg-toolkit/play/tablegame` (package `tablegame`)
**Story:** rpg-project#1458. Rulings R1 to R11 are recorded on rpg-project#851.

## Scope

A dice game in progress at a table: who is seated, who holds the button, whose
turn it is, which dice each seat has kept and which are showing, what is in the
pot, and who is paid when the hand settles. v1 ships one pay rule (the pot),
seats rolling in turn, and persistence.

**Non-goals (v1):** rolling dice (faces arrive from the caller); holding a
purse or moving coins (the table reports amounts, the caller moves them);
deciding whether a changed face is allowed, noticed or punished; skills,
checks, watching and cheating as ideas; a house pay rule; all seats rolling at
once; scoring by combinations; event publication; concurrency safety.

## Rules

- **R1** — The module MUST depend only on `core` and the standard library. It
  MUST NOT import `events`, `dice`, any rulebook, or any `play/` sibling.
- **R2** — No function in this module takes `context.Context`.
- **R3** — Signatures follow the `play/clock` clauses: every exported function
  returns `error` as its final result; every function that takes parameters
  takes exactly one `*XxxInput` struct, and mutating verbs take their Input
  even when it has no fields; mutating verbs return `(*XxxOutput, error)`;
  read-only functions return their value directly. The persistence pair is the
  family exemption: `ToData() TableData` and
  `LoadTable(data TableData, rules Rules) (*Table, error)`. Every exported
  function that takes a `*XxxInput` guards nil first and returns `ErrNilInput`.
- **R4** — Every verb MUST return all `Milestone`s it caused, in causal order,
  in its Output. The module MUST NOT publish or call back.
- **R5** — Verbs MUST be atomic: on a non-nil error, table state is unchanged.
- **R6** — Coins are conserved. The pot and the carry change only in
  `OpenHand` (the pot becomes `Stake * len(In) + carry`, and carry becomes 0),
  `Settle` (the sum of `Payouts` plus the new carry equals the pot),
  `AddToPot`, `TakeFromPot` and `CallOff` (the sum of `Returns` plus the new
  carry equals the pot), and a `Fold` that empties the hand (the pot becomes
  the carry). Every one of them conserves coins: what leaves the pot or the
  carry is returned to the caller as a value, and what enters is given by the
  caller. The table never knows where coins come from or go, and has no
  opinion about when any of these verbs is used. The carry is not added to
  from outside: `AddToPot` needs an open hand.
- **R7** — The module MUST NOT contain randomness. Every die face arrives from
  the caller (`RollInput.Faces`, `SetFaceInput.Face`).
- **R8** — Dynamic state MUST round-trip via `ToData` and `LoadTable` (plain
  JSON-serializable structs, no behavior). `Rules` is configuration: it is
  re-supplied to `LoadTable` and MUST NOT serialize.
- **R9** — `LoadTable` MUST reject state no verb can produce, wrapping
  `ErrInvalidData` (the list is under **Persistence**).
- **R10** — Instances are not safe for concurrent use (family convention).
- **R11** — The table never judges a changed face. `SetFace` changes a die and
  reports what it was and what it is; who may do it, how often, and who
  noticed are the composition's.

## Rules (the configuration type)

```go
// Rules is one dice game: the dice, the round and the score.
type Rules struct {
	Dice        int   // dice in a hand; >= 1
	Sides       int   // faces on each die; >= 2
	KeepAtLeast int   // dice a seat must keep from each roll; 1..Dice
	FaceScores  []int // FaceScores[f-1] is what face f counts; len == Sides
	Low         bool  // true: the lowest total wins; false: the highest
}
```

`New` and `LoadTable` reject a `Rules` value that breaks any bound above with
`ErrBadRules`. The table copies `FaceScores`.

Lady's Favor is `Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores:
[]int{1, 2, 0, 4, 5, 6}, Low: true}`.

## State

- **Seats:** an ordered list of `core.EntityID`, the order around the table.
  No duplicates.
- **Button:** the seat that acts first in the next hand. The zero value when
  no one is seated.
- **Carry:** coins left in from a split that did not divide evenly, or from a
  hand everyone left. Never negative.
- **Hand:** absent between hands. While open it holds the stake, the pot, the
  seats still in (in play order), the active seat, and for each seat still in:
  the faces kept (`Kept`), the faces showing from the last roll and not yet
  kept (`Rolled`), and whether the seat is done.

A seat's **total** is the sum of `FaceScores[face-1]` over its `Kept` faces.
A seat is **done** when `len(Kept) == Rules.Dice`.

**Play order** for a hand is table order starting at the button; when the
button seat is not in the hand, it starts at the first in-seat after the
button. `OpenHandInput.In`'s own order is ignored.

A hand is **ready** when every seat still in is done, or when exactly one seat
is still in.

## Milestone

| Field | Type | Notes |
|---|---|---|
| Kind | `MilestoneKind` | one of the kinds below |
| Seat | `core.EntityID` | zero when not about one seat |
| Faces | `[]int` | `Rolled`: the faces rolled; `Kept`: the faces kept; else nil |
| Zone | `Zone` | `FaceSet` only |
| Index | `int` | `FaceSet` only |
| From | `int` | `FaceSet`: the face before |
| To | `int` | `FaceSet`: the face after |
| Amount | `int` | `HandOpened`: the pot; `SeatDone`: the seat's total; `Paid`: coins paid; `HandVoided`: coins carried; `PotAdded`, `PotTaken`: the coins; `HandCalledOff`: coins returned; else 0 |

Kinds (v1, closed set): `SeatTaken`, `SeatLeft`, `SeatFolded`, `HandOpened`,
`TurnStarted`, `Rolled`, `Kept`, `FaceSet`, `SeatDone`, `HandReady`, `Paid`,
`Settled`, `HandVoided`, `ButtonMoved`, `PotAdded`, `PotTaken`, `HandCalledOff`.

`Zone` is `ZoneKept` or `ZoneRolled`.

## Verbs

| Verb | Input | Output | Semantics |
|---|---|---|---|
| `New` | `{Rules Rules}` | `*Table` | An empty table. `ErrBadRules` on invalid rules. Constructor, no milestones. |
| `Sit` | `{Seat EntityID}` | `{Milestones}` | Adds the seat at the end of the order. `ErrBadSeat` on the zero ID, `ErrDuplicateSeat` when already seated. Allowed while a hand is open; the seat is not in that hand. The first seat at an empty table takes the button. Milestones: `SeatTaken`, and `ButtonMoved` when it took the button. |
| `OpenHand` | `{Stake int, In []EntityID}` | `{Milestones, Pot int, First EntityID}` | `ErrHandOpen` when a hand is open. `ErrBadStake` unless `Stake >= 1`. `ErrBadSeats` unless `In` has at least two seats and no duplicates. `ErrNotSeated` when a seat in `In` is not seated. Pot becomes `Stake*len(In) + carry`; carry becomes 0. Milestones: `HandOpened{Amount: pot}`, `TurnStarted{first}`. |
| `Roll` | `{Seat EntityID, Faces []int}` | `{Milestones}` | The active seat rolls every die it has not kept. `ErrNoHand`; `ErrNotActive` unless `Seat` is the active seat; `ErrMustKeep` when faces are already showing; `ErrBadDice` unless `len(Faces) == Rules.Dice - len(Kept)`; `ErrBadFace` unless every face is in `1..Sides`. `Rolled` becomes a copy of `Faces`. Milestone: `Rolled{Faces}`. |
| `Keep` | `{Seat EntityID, Picks []int}` | `{Milestones, Done bool, Total int}` | The active seat keeps dice from the faces showing. `Picks` are indexes into `Rolled`. `ErrNoHand`; `ErrNotActive`; `ErrMustRoll` when no faces are showing; `ErrBadPick` on an index out of range or repeated; `ErrKeepTooFew` unless `len(Picks) >= min(Rules.KeepAtLeast, len(Rolled))`. The picked faces are appended to `Kept` in pick order; the faces not picked are discarded and `Rolled` becomes empty. Milestone: `Kept{Faces}`. When the seat is now done: `SeatDone{Amount: total}`, then `TurnStarted{next}` for the next seat in play order, or `HandReady` when no seat is left to act. `Total` is the seat's total so far. |
| `SetFace` | `{Seat EntityID, Zone Zone, Index int, Face int}` | `{Milestones, From int}` | Changes one die of a seat still in the hand. Any seat in the hand, active or not, done or not. `ErrNoHand`; `ErrNotInHand`; `ErrBadZone`; `ErrBadPick` when `Index` is outside the zone; `ErrBadFace` unless `Face` is in `1..Sides`. Setting a face to the value it already has is allowed and reported. Milestone: `FaceSet{Zone, Index, From, To}`. |
| `Fold` | `{Seat EntityID}` | `{Milestones}` | The seat leaves the hand and stays seated; its stake stays in the pot. `ErrNoHand`; `ErrNotInHand`. Milestones: `SeatFolded`; then, when the folded seat was active and the hand is not ready, `TurnStarted{next}`; then `HandReady` when the fold made the hand ready (a fold from a hand that was already ready sends no second `HandReady`; faces still showing on the one seat left are cleared, and no seat is active). When no seat is left in, the hand closes: the pot moves to carry, milestones `SeatFolded`, `HandVoided{Amount: pot}`, and the button moves as in `Settle` (`ButtonMoved`). |
| `Leave` | `{Seat EntityID}` | `{Milestones}` | The seat leaves the table. `ErrNotSeated`. When the seat is in the open hand it folds first, exactly as `Fold` (same milestones). Then it is removed from the order (`SeatLeft`). When it held the button, the button passes to the next seat in table order, or to the zero value when the table is empty (`ButtonMoved`). |
| `Settle` | `{}` | `{Milestones, Results []Result, Winners []EntityID, Payouts []Payout, Carry int}` | `ErrNoHand`; `ErrHandNotReady`. When one seat is still in, it wins the whole pot whether or not it is done. Otherwise the winners are the seats with the best total (lowest when `Rules.Low`, else highest). The pot splits evenly: each winner is paid `pot / len(winners)` and `pot % len(winners)` becomes carry. `Results` lists every seat still in, in play order, with its `Kept` faces, `Done` and `Total`. The hand closes. The button moves to the next seat in table order after the current button. Milestones: `Paid{Seat, Amount}` per winner in play order, `Settled`, `ButtonMoved{Seat: new button}`. |
| `AddToPot` | `{Amount int}` | `{Milestones, Pot int}` | The caller's coins go into the open hand's pot. `ErrNoHand` between hands (the carry is not added to from outside); `ErrBadAmount` unless `Amount >= 1`. Milestone: `PotAdded{Amount}`. |
| `TakeFromPot` | `{Amount int}` | `{Milestones, Pot int}` | Coins come out of the open hand's pot and are reported for the caller to move. `ErrNoHand`; `ErrBadAmount` when `Amount < 1` or more than the pot holds. The pot may be emptied. Milestone: `PotTaken{Amount}`. |
| `CallOff` | `{}` | `{Milestones, Returns []Payout, Carry int}` | `ErrNoHand`. Closes the hand with no winner. Every seat dealt in, a folded seat included, is returned `min(Stake, pot / seats dealt in)` rounded down, in play order; what the shares leave becomes the carry, so `Returns` plus `Carry` equal the pot. The button moves as in `Settle`. Milestones: `HandCalledOff{Amount: returned}`, `ButtonMoved`. |

`Result` is `{Seat core.EntityID, Kept []int, Done bool, Total int}`.
`Payout` is `{Seat core.EntityID, Amount int}`.

"The next seat in play order" skips nothing: seats that folded are no longer in
the order.

## Queries

- `Seats() ([]core.EntityID, error)` — a copy; an empty table answers an empty
  slice and nil.
- `Button() (core.EntityID, error)` — `ErrNoSeats` at an empty table.
- `Carry() (int, error)`.
- `Rules() (Rules, error)` — a copy.
- `Hand() (*HandView, error)` — `ErrNoHand` between hands. A deep copy:

```go
type HandView struct {
	Stake  int
	Pot    int
	Active core.EntityID // zero when the hand is ready
	Ready  bool
	Seats  []SeatView // seats still in, in play order
}

type SeatView struct {
	Seat   core.EntityID
	Kept   []int
	Rolled []int
	Done   bool
	Total  int
}
```

## Errors

Sentinels, all dispatched with `errors.Is`; every returned error wraps exactly
one: `ErrNilInput`, `ErrBadRules`, `ErrBadSeat`, `ErrDuplicateSeat`,
`ErrNotSeated`, `ErrNoSeats`, `ErrHandOpen`, `ErrNoHand`, `ErrHandNotReady`,
`ErrBadStake`, `ErrBadSeats`, `ErrNotInHand`, `ErrNotActive`, `ErrMustRoll`,
`ErrMustKeep`, `ErrBadDice`, `ErrBadFace`, `ErrBadPick`, `ErrBadZone`,
`ErrKeepTooFew`, `ErrBadAmount`, `ErrInvalidData`.

## Persistence

```go
type TableData struct {
	Seats  []core.EntityID `json:"seats,omitempty"`
	Button core.EntityID   `json:"button,omitempty"`
	Carry  int             `json:"carry,omitempty"`
	Hand   *HandData       `json:"hand,omitempty"`
}

type HandData struct {
	Stake  int             `json:"stake"`
	Pot    int             `json:"pot"`
	Active int             `json:"active"` // index into Seats; -1 when the hand is ready
	Seats  []HandSeatData  `json:"seats"`  // seats still in, in play order
	Dealt  []core.EntityID `json:"dealt,omitempty"` // every seat dealt in, in play order, a folded seat included
}

type HandSeatData struct {
	Seat   core.EntityID `json:"seat"`
	Kept   []int         `json:"kept,omitempty"`
	Rolled []int         `json:"rolled,omitempty"`
}
```

An empty table marshals to `{}`.

`LoadTable` rejects, wrapping `ErrInvalidData`: invalid `rules` (wrapping
`ErrBadRules` instead); a zero or duplicate seat; a button that is not seated,
or a zero button at a table with seats, or a non-zero button at an empty
table; a negative carry; a positive carry while a hand is open (a hand's pot already
holds it, and no verb leaves both); and, for a hand: `Stake < 1`; `Pot < 0` (a take may leave a pot below the stake); a zero or repeated `Dealt` seat, or a seat still in that is not in a present `Dealt` (an absent `Dealt` loads as the seats still in); no
seats; a hand seat that is not seated or is repeated; `Active` outside
`-1..len(Seats)-1`; a face outside `1..Sides`; a seat with
`len(Kept) > Rules.Dice`; a seat with faces showing where
`len(Kept)+len(Rolled) != Rules.Dice`; faces showing on a seat that is not the
active seat; `Active == -1` while the hand is not ready; `Active >= 0` while
the hand is ready, or pointing at a seat that is done.

## Worked example

`ladysfavor_test.go` plays Lady's Favor end to end and asserts the full
milestone transcript, so it doubles as the specification:

1. Ana, Bo and Cy sit. Ana holds the button.
2. A hand opens at stake 2: the pot is 6, Ana acts first.
3. Ana rolls 3 3 5 2 6, keeps both threes, rolls 1 4 6, keeps the 1, rolls
   3 2, keeps both: her kept faces are 3 3 1 3 2, total 3.
4. Bo rolls 6 6 5 4 4 and keeps the lot: total 25.
5. Cy rolls 3 1 2 6 6, keeps 3 1 2, rolls 5 5, keeps one 5, rolls 4, keeps it:
   total 12. Cy then has one kept die set from 5 to 3: total 7.
6. Settle: Ana wins, paid 6, carry 0. The button moves to Bo.

`secondgame_test.go` sets up a different game from the same pieces
(`Rules{Dice: 3, Sides: 8, KeepAtLeast: 2, FaceScores: 1..8, Low: false}`) and
plays one hand of it with a two-way tie on an odd pot, proving the split and
the carry.
