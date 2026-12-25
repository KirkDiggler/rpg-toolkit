// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// castle_jail_test.go is the castle's arrest played to the cells through the
// session's own verbs (rpg-project#925): both claims fail and the gate
// arrests alice and the cleric; bob, who came up to the gate after, watches.
// A held member's walk is refused; alice says "We'll come quietly." and the
// taken are set down in the cells, each viewer shown the move as they
// perceived it; jailed, alice picks the cell door and walks out; seen out of
// the cells by an arresting guard, she turns the garrison and the fight is
// published.
//
// THE VERBS ARE PLAYED ONCE, IN [TestMain], and each test asserts on what
// they published and left: the jail and the lock are the castle's two
// heaviest verbs, and the CI budget is judged per test.

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// newJailHost is a castle over the given stores, with its manager, and
// dice that throw d20 on every check.
func newJailHost(stores castleStores, sharing encounter.Sharing, d20 int) (*freeRoamCastle, error) {
	c := &freeRoamCastle{
		live: &actCapture{}, dice: &castleDice{d20s: []int{d20}},
		sessions: newFakeSessions(), encounters: newFakeEncounters(),
		characters: newFakeCharacters(), seats: newFakeSeats(),
	}
	if err := restoreInto(c, stores); err != nil {
		return nil, err
	}
	if sharing != "" {
		c.encounters.byID["sess"].Sharing = sharing
	}
	var err error
	c.mgr, err = session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(c.live), Seats: c.seats, CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: c.dice, TurnDriver: session.Driver(),
		Sessions: c.sessions, Encounters: c.encounters, Characters: c.characters,
	})
	return c, err
}

// capture runs one verb and returns what it published.
func capture(c *freeRoamCastle, label string, verb func() error) (beat, error) {
	c.live.mu.Lock()
	c.live.acts = nil
	c.live.mu.Unlock()
	err := verb()
	c.live.mu.Lock()
	defer c.live.mu.Unlock()
	return beat{label: label, acts: append([]session.Act(nil), c.live.acts...)}, err
}

// placedAt is where a member stands in a host's stored world.
func placedAt(c *freeRoamCastle, id encounter.MemberID) spatial.Position {
	for _, m := range c.encounters.byID["sess"].Members {
		if m.ID == id && m.Cell != nil {
			return spatial.Position{X: m.Cell.X, Y: m.Cell.Y}
		}
	}
	return spatial.Position{}
}

// standIn puts a member on a cell in a host's stored world.
func standIn(c *freeRoamCastle, id encounter.MemberID, cell spatial.Position) {
	for i, m := range c.encounters.byID["sess"].Members {
		if m.ID == id {
			c.encounters.byID["sess"].Members[i].Cell = &encounter.PositionData{X: cell.X, Y: cell.Y}
		}
	}
}

// storesOf is a copy of a castle's stores as they stand.
func storesOf(c *freeRoamCastle) castleStores {
	out := castleStores{
		sessions: map[string]*session.SessionData{}, encounters: map[string]*encounter.EncounterData{},
		characters: map[string]*character.Data{}, seats: map[string]session.SeatData{},
	}
	for id, d := range c.sessions.byID {
		copied, _ := copyOf(d)
		out.sessions[id] = copied
	}
	for id, d := range c.encounters.byID {
		copied, _ := copyOf(d)
		out.encounters[id] = copied
	}
	for id, d := range c.characters.byID {
		copied, _ := copyOf(d)
		out.characters[id] = copied
	}
	for id, d := range c.seats.byID {
		out.seats[id] = d
	}
	return out
}

// moverIs keeps a RelocateAct moving member.
func moverIs(member string) func(session.RelocateAct) bool {
	return func(r session.RelocateAct) bool { return r.Mover.ID == member }
}
