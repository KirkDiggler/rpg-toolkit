// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// TestATurnStartTheHostDidNotSeedIsRefused (rpg-project#2039): a
// TurnStarted for a character that holds an action economy (it is in a
// fight) but has no round in CombatTurns is a host that did not seed the
// turn. Run, the economy would not refresh, a turn-start grant would bank
// on the last turn's economy, and the next turn's cost door would reseed
// it and lose the bank: a player would read "1 needed, 0 left" a turn
// later. It is refused at the door instead, before anything is published
// or granted, with words that say the host did not seed the turn.
func (s *BoundaryTestSuite) TestATurnStartTheHostDidNotSeedIsRefused() {
	sheet := withEconomy(probeSheet(heroID))
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: encounter.MemberID(heroID), Round: 2}},
	})
	s.Require().NoError(err)
	h := &heard{}
	bus := events.NewEventBus()
	h.listen(s.ctx, bus)
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(), World: s.world(),
		Participants: []Participant{{Character: sheet}}, Machine: machine,
		Capabilities: s.capabilities(),
	}, newSurface(bus))
	s.Require().ErrorIs(err, ErrBadBoundary)
	s.ErrorContains(err, "the host did not seed this turn")
	s.ErrorContains(err, heroID)
	s.Nil(out)
	s.Empty(h.order, "nothing was published")
}

// TestASeededTurnStartRuns: the same turn start with the hero's round in
// CombatTurns runs, refreshes the economy to that round, and is heard.
func (s *BoundaryTestSuite) TestASeededTurnStartRuns() {
	machine, err := NewBoundary(&BoundaryInput{
		Crossed:     []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: encounter.MemberID(heroID), Round: 2}},
		CombatTurns: map[string]int{heroID: 2},
	})
	s.Require().NoError(err)
	h := &heard{}
	bus := events.NewEventBus()
	h.listen(s.ctx, bus)
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(), World: s.world(),
		Participants: []Participant{{Character: withEconomy(probeSheet(heroID))}}, Machine: machine,
		Capabilities: s.capabilities(),
	}, newSurface(bus))
	s.Require().NoError(err)
	s.Equal([]string{"start:" + heroID}, h.order)
	s.Require().Len(out.DirtyCharacters, 1)
	s.Equal(2, out.DirtyCharacters[0].ActionEconomy.TurnNumber)
}

// TestAFreeRoamersTurnStartNeedsNoSeed: a character with no economy is
// not in a fight, so a turn start for it (a world turn) needs no round.
func (s *BoundaryTestSuite) TestAFreeRoamersTurnStartNeedsNoSeed() {
	sheet := probeSheet(heroID)
	sheet.ActionEconomy = nil
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: encounter.MemberID(heroID), Round: 1}},
	})
	s.Require().NoError(err)
	_, err = Resolve(s.ctx, &Input{Game: rulebookGame(), World: s.world(),
		Participants: []Participant{{Character: sheet}}, Machine: machine, Capabilities: s.capabilities()})
	s.Require().NoError(err)
}

// withEconomy is sheet in a fight: holding an action economy at turn 1.
func withEconomy(sheet *character.Data) *character.Data {
	sheet.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	return sheet
}

// capabilities is the boundary suite's capability set.
func (s *BoundaryTestSuite) capabilities() encounter.Capabilities {
	return encounter.Capabilities{
		Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
		Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
		Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
	}
}
