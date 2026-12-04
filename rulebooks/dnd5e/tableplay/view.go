// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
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

	// Cheats are the game's cheats this table allows, resolved by name to the
	// game's definitions, in the order the table lists them. A table that allows
	// none has none. It is the table's rule, not a secret: every viewer, and
	// every step's view, carries it.
	Cheats []Cheat `json:"cheats,omitempty"`

	Last *HandResult  `json:"last,omitempty"` // the newest result, while no hand is open; nil once the next hand is dealt
	Past []HandResult `json:"past,omitempty"` // every kept result, newest first: on a read (ViewOf) only, never on a step
}

// SeatView is one seat at the table.
type SeatView struct {
	Member     string `json:"member"`
	Guard      bool   `json:"guard,omitempty"`
	Purse      int    `json:"purse,omitempty"` // a guard's coins at the table, copper; 0 for a player (a player's coins are their wallet)
	SittingOut bool   `json:"sitting_out,omitempty"`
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
// tablegame.ErrInvalidData, when the table state is not one a verb can produce.
func ViewOf(data SittingData) (View, error) {
	table, err := tablegame.LoadTable(data.Table, data.Settings.Game.Rules)
	if err != nil {
		return View{}, fmt.Errorf("tableplay: %w", err)
	}
	view, err := buildView(data, table, sight{all: true})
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
func ViewFor(data SittingData, viewer string) (View, error) {
	table, err := tablegame.LoadTable(data.Table, data.Settings.Game.Rules)
	if err != nil {
		return View{}, fmt.Errorf("tableplay: %w", err)
	}
	view, err := buildView(data, table, sight{viewer: viewer})
	if err != nil {
		return View{}, err
	}
	view.Past = cloneResults(data.Results)

	return view, nil
}

// sight is who a view is built for: everything (all), or one seat's eyes. A
// zero sight is a public one, which hides every cup.
type sight struct {
	all    bool
	viewer string
}

// buildView reads the table as it stands into a View that shares no slice
// with data or table.
func buildView(data SittingData, table *tablegame.Table, who sight) (View, error) {
	data = foldTurned(data)
	seats, err := table.Seats()
	if err != nil {
		return View{}, fmt.Errorf("tableplay: %w", err)
	}
	v := View{
		ID:    data.Settings.ID,
		Name:  data.Settings.Name,
		Game:  cloneGame(data.Settings.Game),
		Stake: data.Settings.Stake.Copper,
		Seats: make([]SeatView, 0, len(seats)),
		Hands: data.Hands,
	}
	for _, name := range data.Settings.Cheats {
		for _, c := range data.Settings.Game.Cheats {
			if c.Name == name {
				v.Cheats = append(v.Cheats, c)
			}
		}
	}
	for _, seat := range seats {
		member := string(seat)
		sv := SeatView{Member: member, SittingOut: slices.Contains(data.SittingOut, member)}
		if isGuard(data.Settings, member) {
			sv.Guard = true
			sv.Purse = data.Purses[member]
		}
		v.Seats = append(v.Seats, sv)
	}
	if button, err := table.Button(); err == nil {
		v.Button = string(button)
	}
	if v.Carry, err = table.Carry(); err != nil {
		return View{}, fmt.Errorf("tableplay: %w", err)
	}
	hand, err := table.Hand()
	switch {
	case errors.Is(err, tablegame.ErrNoHand):
		if len(data.Results) > 0 {
			last := cloneResult(data.Results[0])
			v.Last = &last
		}
		return v, nil
	case err != nil:
		return View{}, fmt.Errorf("tableplay: %w", err)
	}
	hv := &HandView{Pot: hand.Pot, Active: string(hand.Active), Seats: make([]HandSeatView, 0, len(hand.Seats))}
	for _, hs := range hand.Seats {
		seat := HandSeatView{
			Member: string(hs.Seat),
			Kept:   nilIfEmpty(hs.Kept),
			Rolled: nilIfEmpty(hs.Rolled),
			Done:   hs.Done,
			Total:  hs.Total,
		}
		if data.Cup != nil && data.Cup.Seat == seat.Member {
			seat.UnderCup = true
			if !who.all && who.viewer != seat.Member {
				seat.Rolled = nil
			}
		}
		if !who.all && who.viewer == seat.Member {
			_, seat.Watching = data.Watch[seat.Member]
			seat.Turned = data.Turns[seat.Member] > 0
			if cheat, ok := allowedCheat(data.Settings); ok && cheat.UsesPerHand > 0 {
				left := max(cheat.UsesPerHand-data.Turns[seat.Member], 0)
				seat.TurnsLeft = &left
			}
		}
		hv.Seats = append(hv.Seats, seat)
	}
	v.Hand = hv
	return v, nil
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
