// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// View is the whole table as anyone seated sees it.
type View struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Game   Game       `json:"game"`
	Stake  int        `json:"stake"` // copper
	Seats  []SeatView `json:"seats"` // table order
	Button string     `json:"button,omitempty"`
	Carry  int        `json:"carry,omitempty"` // copper
	Hand   *HandView  `json:"hand,omitempty"`  // nil between hands
	Hands  int        `json:"hands,omitempty"`

	// Scores are the authored game's own scores as they stand now, in the order
	// its definition declares them, so any game's state can be drawn: a shared
	// score once, a per-player score once per seat dealt into the open hand (a
	// seat that is out keeps its count on the list). The score the open step
	// fills (the pot) is left out: it is Hand.Pot. Between hands the list is the
	// last result's Scores: the count the hand closed on, until the next deal
	// starts the new count. A game of pieces lists none. A game's scores are
	// public: every seat and a bystander read the same list. While a hand is
	// open it is a read, not saved; between hands it is the saved result's list,
	// which a contest sitting's data (and so its hash) holds.
	Scores []ScoreView `json:"scores,omitempty"`

	// Facts are what the game's dice are, derived once from the table's rules so no
	// reader derives them again: how many a seat starts with, the faces, what each is
	// worth, the fewest a keep takes and which end wins. They are the game's public
	// rules, which the view's Game already carries in the written form: nothing a seat
	// may not see (no use left, no count the table keeps). Nil for a game with no pieces.
	Facts *GameFacts `json:"facts,omitempty"`

	// Cheats are the game's face-turning moves, in the order the game lists them.
	// A game with none has none. It is the table's rule, not a secret: every viewer, and
	// every step's view, carries it.
	Cheats []TurnMove `json:"cheats,omitempty"`

	// Offered is the moves the viewer's own seat may make now, in the order the
	// game lists them. It is set only by ViewFor, only for a seated player, and
	// never on ViewOf or on a step's view: no view carries another seat's offers.
	Offered []OfferedMove `json:"offered,omitempty"`

	// WatchingNext is true when the viewer's own seat is marked to watch the next
	// hand (it pressed Watch between hands). It is set only by ViewFor, for the
	// seat's own mark, and never on ViewOf or on a step's view: no view says
	// another seat is marked.
	WatchingNext bool `json:"watching_next,omitempty"`

	Last *HandResult  `json:"last,omitempty"` // the newest result, while no hand is open; nil once the next hand is dealt
	Past []HandResult `json:"past,omitempty"` // every kept result, newest first: on a read (ViewOf) only, never on a step
}

// GameFacts is the dice of a game of pieces as the wire reads them. FaceScores[f-1] is
// what face f counts, and Sides is how many faces a die has.
type GameFacts struct {
	Dice        int   `json:"dice"`
	Sides       int   `json:"sides"`
	KeepAtLeast int   `json:"keep_at_least"`
	FaceScores  []int `json:"face_scores"`
	LowWins     bool  `json:"low_wins,omitempty"`
}

// ScoreView is one score of the authored game at its value now. Member is empty
// for a shared score.
type ScoreView struct {
	Name   string `json:"name"`
	Member string `json:"member,omitempty"`
	Value  int    `json:"value"`
}

// SeatView is one seat at the table.
type SeatView struct {
	Member     string `json:"member"`
	Guard      bool   `json:"guard,omitempty"`
	Purse      int    `json:"purse,omitempty"` // a guard's coins, copper: each step's view shows it as the Door said at the start of the verb and as the verb moved it; ViewOf and ViewFor leave it 0 for the host to fill
	SittingOut bool   `json:"sitting_out,omitempty"`
}

// OfferedMove is one move a seat may make now, as the game offers it. Name is
// the game's own word for the move (a cheat's is its own name); Sends is the
// verb the move is made with: the same word, except that a cheat is sent as
// "turn". It is the seat's own: only ViewFor sets it, and only on the view built
// for a seated player.
type OfferedMove struct {
	Name  string `json:"name"`
	Sends string `json:"sends"`

	// AtLeast is a keep's fewest picks as Keep will take them now: the rule's
	// minimum, or every die showing when fewer show. 0 on every other move.
	AtLeast int `json:"at_least,omitempty"`

	// Skill is the skill a cheat is rolled with, when it names one.
	Skill string `json:"skill,omitempty"`

	// UsesLeft is how many more times a limited cheat may be made this hand. Nil
	// is no limit, or not a cheat.
	UsesLeft *int `json:"uses_left,omitempty"`

	// NotBefore is the instant a show is taken from, on the server's clock: the
	// roll's own stamp plus the game's beat. On the nudge (play_on) it is the
	// instant a guard's wait ends, the same stamp plus beat, and the nudge changes
	// nothing before it. THE CONTRACT: show is offered from
	// the moment of the roll; the table accepts it at or after NotBefore and
	// refuses it before, with ErrBeatNotPassed. A zero NotBefore means now (the
	// game has no beat), and it is zero on every other move. The view takes no
	// "now", so an offer is never stale: the viewer draws the wait from this
	// instant and the host's clock still judges the Show.
	NotBefore time.Time `json:"not_before,omitzero"`

	// Pieces and Faces are, on a cheat, what Turn will take now: the indexes
	// (counting from 0) of the dice under the viewer's own cup it may turn, and
	// the faces it may turn one to, each as its position among the die's faces
	// counting from 1: the number Turn takes and Rolled shows. What a face is
	// worth is the game's own FaceScores at that position; nothing is to be read
	// from the number as a value. THE CONTRACT: any listed die to any listed
	// face, the face it already shows included, is accepted; any other index or
	// face is refused. Nil on every other move. A cheat is offered only while the
	// cup is up, and a cup that is up holds dice, so Pieces is never empty here.
	Pieces []int `json:"pieces,omitempty"`
	Faces  []int `json:"faces,omitempty"`
}

// HandView is the open hand.
type HandView struct {
	Pot    int            `json:"pot"`
	Active string         `json:"active,omitempty"` // empty when the hand is ready
	Seats  []HandSeatView `json:"seats"`            // seats still in, play order
}

// HandSeatView is one seat still in the open hand.
type HandSeatView struct {
	Member string `json:"member"`
	Kept   []int  `json:"kept,omitempty"`
	Rolled []int  `json:"rolled,omitempty"`
	Done   bool   `json:"done,omitempty"`
	Total  int    `json:"total"`

	// UnderCup is true while this seat's roll is under the cup. Its Rolled is
	// then shown only to that seat's own viewer.
	UnderCup bool `json:"under_cup,omitempty"`

	// Watching is true when this seat has watched this hand, and Turned when it
	// has turned a die. Both are set only by ViewFor, and only on the viewer's
	// own seat: no other seat's view of it, and no step told to another seat,
	// carries either. ViewOf, the author's whole truth, does not set them.
	Watching bool `json:"watching,omitempty"`
	Turned   bool `json:"turned,omitempty"`

	// TurnsLeft is how many more times this seat may turn a die this hand. It
	// is set only by ViewFor, only on the viewer's own seat, and only when the
	// game writes a limit on the table's cheat; nil is no limit or not the
	// viewer's seat. Zero is a limit reached. Turned stays true once one die
	// has been turned.
	TurnsLeft *int `json:"turns_left,omitempty"`
}

// ViewOf builds the view of a sitting outside a verb, for a read. Unlike a
// step's view, it also carries every kept result as Past: a step carries at
// most the last result, so the list does not repeat in every step of a hand
// (rpg-project#1513). It returns the load error, wrapping
// ErrInvalidData and handplay's, when the table state is not one a
// verb can produce.
func ViewOf(data SittingData, host Host) (View, error) {
	if host == nil {
		return View{}, fmt.Errorf("%w: ViewOf: no Host", ErrNilInput)
	}
	data = cloneData(data)
	table, err := openTable(data)
	if err != nil {
		return View{}, err
	}
	// a sitting its host cannot run is refused by name
	if err := checkKinds(data.Settings, table.Rules(), host); err != nil {
		return View{}, err
	}
	view, err := buildView(data, table, nil, sight{all: true})
	if err != nil {
		return View{}, err
	}
	view.Past = cloneResults(data.Results)

	return view, nil
}

// ViewFor builds the view of a sitting as one seated member sees it: a roll
// under the cup shows as UnderCup, and its faces only to the seat that rolled
// them. An empty viewer is anyone not at the table. ViewOf stays the whole
// truth, for the author and the record.
//
// THE HOST IS HANDED TO THE VIEW, never recorded in the sitting, and the view is
// judged as a verb is: under a host that does not answer a kind the table or the
// game names, it is refused by that kind's name, so what a seat is offered is what
// the verbs will accept.
func ViewFor(data SittingData, viewer string, host Host) (View, error) {
	if host == nil {
		return View{}, fmt.Errorf("%w: ViewFor: no Host", ErrNilInput)
	}
	// THE VIEW IS JUDGED AS A VERB IS: a host that cannot run the table (a kind the
	// table's own rules ask, or one a move or an effect of the game names, is not
	// listed) refuses the view by that kind's name, so a seat is never offered what
	// the verbs then refuse.
	data = cloneData(data)
	table, err := openTable(data)
	if err != nil {
		return View{}, err
	}
	if err := checkKinds(data.Settings, table.Rules(), host); err != nil {
		return View{}, err
	}
	view, err := buildView(data, table, nil, sight{viewer: viewer})
	if err != nil {
		return View{}, err
	}
	view.Past = cloneResults(data.Results)
	if view.Offered, err = offeredTo(data, table, viewer); err != nil {
		return View{}, err
	}
	view.WatchingNext = markedToWatchNext(data, table, viewer)

	return view, nil
}

// The words of the moves the table itself offers, which are the verbs' own.
const (
	moveSit    = "sit"
	moveLeave  = "leave"
	moveSitOut = "sit_out"
	moveSitIn  = "sit_in"
	moveDeal   = "deal"
)

// offeredTo is the moves the viewer's own seat may make now: the game's own
// list while the seat is in the open hand (a cheat is sent as "turn"), then the
// table's own. WHAT IS OFFERED IS WHAT THE VERB ACCEPTS, judged from the
// sitting alone: nothing the Door alone can answer (a wallet or a purse that
// cannot cover a stake) is read, so a move is offered when the table itself
// would take it and the Door's answer comes when it is made. Only ViewFor
// asks, so no other view carries it.
func offeredTo(data SittingData, table *handplay.Table, viewer string) ([]OfferedMove, error) {
	member := core.EntityID(viewer)
	if viewer == "" || isGuard(data.Settings, viewer) {
		return nil, nil
	}
	if !slices.Contains(data.Seats, member) {
		// Sit refuses a closed table, a barred member and a full table.
		if data.Closed || slices.Contains(data.Barred, viewer) || len(data.Seats) >= maxSeats {
			return nil, nil
		}

		return []OfferedMove{{Name: moveSit, Sends: moveSit}}, nil
	}
	out, err := handMovesOf(data, table, member)
	if err != nil {
		return nil, err
	}
	// THE NUDGE is offered to every seated member while a guard's roll waits
	// under his cup, with NotBefore the end of that wait ([guardWaiting] and
	// [work.guardWaitOver] read the one cup, so what is offered is accepted).
	if cup, ok := guardWaiting(data, table); ok {
		nudge := OfferedMove{Name: moveNudge, Sends: moveNudge}
		if beat := beatOf(data.Settings); beat > 0 {
			nudge.NotBefore = cup.notBefore(beat)
		}
		out = append(out, nudge)
	}
	handOpen := table != nil && func() bool { _, err := table.Hand(); return err == nil }()
	// BETWEEN HANDS Watch marks the seat to watch the next one: offered while
	// the game holds a mark for him that is not raised, as the verb accepts it.
	if !handOpen {
		if held, ok := nextWatchHeld(table, member); ok && held == 0 {
			out = append(out, OfferedMove{Name: moveWatch, Sends: moveWatch})
		}
	}
	sittingOut := slices.Contains(data.SittingOut, viewer)
	// Deal refuses a closed table, an open hand, a dealer sitting out and fewer
	// than two seats to deal in (judged from the sitting, as Deal judges it; the
	// Door's answer on the coin is left to the moment it deals).
	if !data.Closed && !handOpen && !sittingOut && len(dealCandidates(data)) >= 2 {
		out = append(out, OfferedMove{Name: moveDeal, Sends: moveDeal})
	}
	if sittingOut {
		out = append(out, OfferedMove{Name: moveSitIn, Sends: moveSitIn})
	} else {
		out = append(out, OfferedMove{Name: moveSitOut, Sends: moveSitOut})
	}
	out = append(out, OfferedMove{Name: moveLeave, Sends: moveLeave})

	return out, nil
}

// nextWatchHeld is the seat's mark to watch the next hand, and whether the game
// holds one for him: not before the first deal, and not for a seat that has not
// sat at the game.
func nextWatchHeld(table *handplay.Table, member core.EntityID) (int, bool) {
	if table == nil {
		return 0, false
	}
	n, err := table.Score(scoreWatchNext, member)
	if err != nil {
		return 0, false
	}

	return n, true
}

// markedToWatchNext is whether the viewer's OWN seat is marked to watch the
// next hand. Only ViewFor asks, and only for the viewer himself: another seat's
// mark is told to no one.
func markedToWatchNext(data SittingData, table *handplay.Table, viewer string) bool {
	member := core.EntityID(viewer)
	if viewer == "" || isGuard(data.Settings, viewer) || !slices.Contains(data.Seats, member) {
		return false
	}
	held, ok := nextWatchHeld(table, member)

	return ok && held > 0
}

// turnsAFace is whether the move is one of the game's face-turning moves, as its
// rules say (a move whose verb is a turn), not by what kind a cheat is called.
func turnsAFace(rules handplay.Rules, move string) bool {
	return slices.ContainsFunc(rules.Verbs, func(v handplay.MoveVerbs) bool {
		return v.Move == move && v.Verb == handplay.VerbTurn
	})
}

// holdsUses is whether the game keeps a `<name>-uses` score for the move: the
// move is limited, and the Door pays its uses. The game's score is the record,
// not the cheat's own field.
func holdsUses(table *handplay.Table, move string) bool {
	return slices.ContainsFunc(table.ScoreDefs(), func(d game.Score) bool { return d.Name == usesScore(move) })
}

// turnFlags sets the viewer's own seat's Turned (it has made any face-turning
// move this hand) and TurnsLeft (the uses left across the allowed moves, when
// every one of them is limited; nil when any is not, or the table allows none).
// With one allowed move this is that move's count and limit.
func turnFlags(seat *HandSeatView, settings Settings, table *handplay.Table) error {
	allowed := allowedCheats(settings, table.Rules())
	if len(allowed) == 0 {
		return nil
	}
	member := core.EntityID(seat.Member)
	left, limited := 0, true
	for _, cheat := range allowed {
		made, err := table.Score(madeScore(cheat.Name), member)
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		seat.Turned = seat.Turned || made > 0
		if !holdsUses(table, cheat.Name) {
			limited = false
			continue
		}
		n, err := table.Score(usesScore(cheat.Name), member)
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		left += n
	}
	if limited {
		seat.TurnsLeft = &left
	}

	return nil
}

// handMovesOf is the game's own list for a seat in the open hand.
func handMovesOf(data SittingData, table *handplay.Table, member core.EntityID) ([]OfferedMove, error) {
	hand, err := table.Hand()
	switch {
	case errors.Is(err, handplay.ErrNotNow):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	if !slices.ContainsFunc(hand.Seats, func(s handplay.SeatView) bool { return s.Seat == member }) {
		return nil, nil
	}
	listed, err := table.Offered(&handplay.OfferedInput{Player: member})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	rules := table.Rules()
	// Turn makes any face-turning move the game has, by its name, so each is offered by
	// its own name.
	allowed := allowedCheats(data.Settings, rules)
	var out []OfferedMove
	for _, name := range listed {
		move := OfferedMove{Name: name, Sends: name}
		// A MOVE OF AN AUTHORED GAME that Play can make is sent as Play, the one
		// verb that makes it (the same reading Play accepts it by).
		if _, err := playableIn(data.Settings, rules, name); data.Settings.Game.pieceless() && err == nil {
			move.Sends = movePlay
		}
		if cheat, ok := factsOf(data.Settings.Game).turnNamed(name); ok && turnsAFace(rules, name) {
			if !slices.ContainsFunc(allowed, func(c TurnMove) bool { return c.Name == cheat.Name }) {
				continue
			}
			move.Sends = cheatKindTurn
			move.Pieces, move.Faces, _ = table.TurnTargets(member, name)
			move.Skill = cheat.Skill
			if move.Skill == "" {
				move.Skill = defaultCheatSkill
			}
			if holdsUses(table, name) {
				left, err := table.Score(usesScore(name), member)
				if err != nil {
					return nil, fmt.Errorf("tableplay: %w", err)
				}
				move.UsesLeft = &left
			}
		}
		if name == moveShow && data.Cup != nil && data.Cup.Seat == string(member) {
			if beat := beatOf(data.Settings); beat > 0 {
				move.NotBefore = data.Cup.notBefore(beat)
			}
		}
		if name == moveKeep {
			showing := 0
			for _, hs := range hand.Seats {
				if hs.Seat == member {
					showing = len(hs.Rolled)
				}
			}
			for _, verb := range rules.Verbs {
				if verb.Move == moveKeep {
					move.AtLeast = keepFloor(verb.AtLeast, showing)
				}
			}
		}
		out = append(out, move)
	}

	return out, nil
}

// sight is who a view is built for: everything (all), or one seat's eyes. A
// zero sight is a public one, which hides every cup.
type sight struct {
	all    bool
	viewer string
}

// publicViewer is the id a view for no one in particular is built for: the
// pieces refuse a zero viewer, and no member holds this id.
const publicViewer core.EntityID = "\x00public"

// buildView reads the table as it stands into a View that shares no slice
// with data or table.
func buildView(data SittingData, table *handplay.Table, purses map[string]int, who sight) (View, error) {
	v := View{
		ID:    data.Settings.ID,
		Name:  data.Settings.Name,
		Game:  cloneGame(data.Settings.Game),
		Stake: data.Settings.Stake.Copper,
		Seats: make([]SeatView, 0, len(data.Seats)),
		Hands: data.Hands,
	}
	// A table plays its game as written: it allows each face-turning move the game has.
	facts := factsOf(data.Settings.Game)
	v.Cheats = slices.Clone(facts.Turns)
	if data.Settings.Game.hasPieces() {
		d := facts.Rules
		v.Facts = &GameFacts{Dice: d.Dice, Sides: d.Sides, KeepAtLeast: d.KeepAtLeast, FaceScores: slices.Clone(d.FaceScores), LowWins: d.Low}
	}
	for _, seat := range data.Seats {
		member := string(seat)
		sv := SeatView{Member: member, SittingOut: slices.Contains(data.SittingOut, member)}
		if isGuard(data.Settings, member) {
			sv.Guard = true
			sv.Purse = purses[member]
		}
		v.Seats = append(v.Seats, sv)
	}
	v.Button = string(data.Button)
	hand, err := seatsOf(table, who)
	switch {
	case errors.Is(err, handplay.ErrNotNow):
		// between hands the carry is what the game's pot still holds.
		if v.Carry, err = carryOf(table); err != nil {
			return View{}, err
		}
		if len(data.Results) > 0 {
			last := cloneResult(data.Results[0])
			v.Last = &last
			// the screen holds the count the hand closed on until the next deal.
			v.Scores = slices.Clone(last.Scores)
		}
		return v, nil
	case err != nil:
		return View{}, fmt.Errorf("tableplay: %w", err)
	}
	hv := &HandView{Pot: hand.pot, Active: string(hand.active), Seats: make([]HandSeatView, 0, len(hand.seats))}
	for _, hs := range hand.seats {
		seat := HandSeatView{
			Member: string(hs.seat),
			Kept:   nilIfEmpty(hs.kept),
			Rolled: nilIfEmpty(hs.rolled),
			Done:   hs.done,
			Total:  hs.total,
		}
		if data.Cup != nil && data.Cup.Seat == seat.Member {
			seat.UnderCup = true
		}
		if !who.all && who.viewer == seat.Member {
			seat.Watching = watching(table, seat.Member)
			if err := turnFlags(&seat, data.Settings, table); err != nil {
				return View{}, err
			}
		}
		hv.Seats = append(hv.Seats, seat)
	}
	v.Hand = hv
	// A game of pieces plays by the table's cup, whose scores (the watch's total,
	// the rolls, what each seat has made) are the table's own bookkeeping and were
	// never shown: a guard who turned a die looks, to the others, like one who did
	// not. Only a game played by its own steps lists its scores.
	if data.Settings.Game.pieceless() {
		if v.Scores, err = scoresOf(table); err != nil {
			return View{}, err
		}
	}
	return v, nil
}

// scoresOf lists the authored game's declared scores at their value now, in
// declaration order: the pot is left out (Hand.Pot is it), a shared score is
// listed once and a per-player score once per seat dealt into the hand, out or
// in, in play order. Whether a seat is out is on the view already (it is not
// among Hand.Seats).
func scoresOf(table *handplay.Table) ([]ScoreView, error) {
	var out []ScoreView
	pot := table.PotName()
	dealt := table.Dealt()
	for _, def := range table.ScoreDefs() {
		if def.Name == pot {
			continue
		}
		if !def.PerPlayer {
			n, err := table.Score(def.Name, "")
			if err != nil {
				return nil, fmt.Errorf("tableplay: %w", err)
			}
			out = append(out, ScoreView{Name: def.Name, Value: n})
			continue
		}
		for _, seat := range dealt {
			n, err := table.Score(def.Name, seat)
			if err != nil {
				return nil, fmt.Errorf("tableplay: %w", err)
			}
			out = append(out, ScoreView{Name: def.Name, Member: string(seat), Value: n})
		}
	}
	return out, nil
}

// closingScores is the scores a hand closed on, for its result: listed as
// [scoresOf] lists them, read before the next deal puts the per-hand ones back.
// A game that is not played by its own steps has none (see [View.Scores]).
func closingScores(data SittingData, table *handplay.Table) ([]ScoreView, error) {
	if !data.Settings.Game.pieceless() {
		return nil, nil
	}
	return scoresOf(table)
}

// carryOf is the coins the game's pot holds while no hand is open: what a split
// did not divide, or a hand everyone left. Before the first deal it is none.
func carryOf(table *handplay.Table) (int, error) {
	pot := table.PotName()
	if pot == "" {
		return 0, nil
	}
	n, err := table.Score(pot, "")
	if errors.Is(err, handplay.ErrNotNow) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("tableplay: %w", err)
	}

	return n, nil
}

// sightedHand is the open hand as one audience sees it.
type sightedHand struct {
	pot    int
	active core.EntityID
	seats  []sightedSeat
}

type sightedSeat struct {
	seat   core.EntityID
	kept   []int
	rolled []int
	done   bool
	total  int
}

// seatsOf reads the open hand as who sees it: the whole truth for the author
// (all), and otherwise the game's view for one viewer, which shows another
// seat's cup as a count and never as faces. It wraps ErrNotNow between hands.
func seatsOf(table *handplay.Table, who sight) (sightedHand, error) {
	if who.all {
		hand, err := table.Hand()
		if err != nil {
			return sightedHand{}, err
		}
		out := sightedHand{pot: hand.Pot, active: hand.Active}
		for _, hs := range hand.Seats {
			out.seats = append(out.seats, sightedSeat{seat: hs.Seat, kept: hs.Kept, rolled: hs.Rolled, done: hs.Done, total: hs.Total})
		}
		return out, nil
	}
	viewer := core.EntityID(who.viewer)
	if viewer == "" {
		viewer = publicViewer
	}
	hand, err := table.ViewFor(&handplay.ViewForInput{Viewer: viewer})
	if err != nil {
		return sightedHand{}, err
	}
	out := sightedHand{pot: hand.Pot, active: hand.Active}
	for _, hs := range hand.Seats {
		out.seats = append(out.seats, sightedSeat{seat: hs.Seat, kept: hs.Kept, rolled: hs.Rolled, done: hs.Done, total: hs.Total})
	}
	return out, nil
}

func nilIfEmpty(v []int) []int {
	if len(v) == 0 {
		return nil
	}
	return slices.Clone(v)
}

// cloneView is a deep copy of a view that keeps nil slices nil.
func cloneView(v View) View {
	v.Game = cloneGame(v.Game)
	v.Seats = slices.Clone(v.Seats)
	v.Cheats = slices.Clone(v.Cheats)
	if v.Facts != nil {
		facts := *v.Facts
		facts.FaceScores = slices.Clone(facts.FaceScores)
		v.Facts = &facts
	}
	v.Scores = slices.Clone(v.Scores)
	v.Offered = cloneOffered(v.Offered)
	if v.Last != nil {
		last := cloneResult(*v.Last)
		v.Last = &last
	}
	v.Past = cloneResults(v.Past)
	if v.Hand != nil {
		hand := *v.Hand
		hand.Seats = slices.Clone(hand.Seats)
		for i := range hand.Seats {
			hand.Seats[i].Kept = slices.Clone(hand.Seats[i].Kept)
			hand.Seats[i].Rolled = slices.Clone(hand.Seats[i].Rolled)
			if left := hand.Seats[i].TurnsLeft; left != nil {
				copied := *left
				hand.Seats[i].TurnsLeft = &copied
			}
		}
		v.Hand = &hand
	}
	return v
}

// isGuard reports whether member is one of the authored guard seats.
func isGuard(s Settings, member string) bool {
	return slices.ContainsFunc(s.Seats, func(g GuardSeat) bool { return g.Member == member })
}

// cloneOffered is a deep copy of a seat's offers that keeps nil nil.
func cloneOffered(moves []OfferedMove) []OfferedMove {
	if moves == nil {
		return nil
	}
	out := slices.Clone(moves)
	for i := range out {
		if left := out[i].UsesLeft; left != nil {
			copied := *left
			out[i].UsesLeft = &copied
		}
	}

	return out
}

// guardWaiting is the cup of a guard whose roll is under it, in an open hand
// with that guard the active seat, and whether there is one: the one reading the
// nudge is offered by and accepted by.
func guardWaiting(data SittingData, table *handplay.Table) (Cup, bool) {
	if data.Cup == nil || table == nil || !isGuard(data.Settings, data.Cup.Seat) {
		return Cup{}, false
	}
	hand, err := table.Hand()
	if err != nil || hand.Ready || string(hand.Active) != data.Cup.Seat {
		return Cup{}, false
	}

	return *data.Cup, true
}
