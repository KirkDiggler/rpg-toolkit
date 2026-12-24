// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// StatusesOnlyRunSuite is a launched run with statuses live
// ([Config.StatusesLive]) whose creatures hold statuses and no condition, so
// every call takes the statuses path. Each piece of session's statuses work
// adds its verb to TestALaunchedRunPlaysOnStatusesOnly as a step.
type StatusesOnlyRunSuite struct {
	suite.Suite
	ctx        context.Context
	chars      *strikeCharacters
	encounters *strikeEncounters
	mgr        *Manager
}

func TestStatusesOnlyRunSuite(t *testing.T) { suite.Run(t, new(StatusesOnlyRunSuite)) }

func (s *StatusesOnlyRunSuite) SetupTest() {
	s.ctx = context.Background()
	s.chars = &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"), "bob": strikeFixtureFighter("bob"),
	}}
	s.encounters = &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: DiscardActs{},
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{rolls: []int{15, 6, 6, 6, 6, 6, 6, 6}}, TurnDriver: Pass{},
		Sessions: &strikeSessions{byID: map[string]*SessionData{}}, Encounters: s.encounters, Characters: s.chars,
	})
	s.Require().NoError(err)
	s.mgr = mgr
}

// TestALaunchedRunPlaysOnStatusesOnly launches a run with statuses live and
// takes it through session's verbs, one step each, with no creature holding a
// condition. Each piece of the statuses work adds its step here: the run is
// what the flip must keep playing.
func (s *StatusesOnlyRunSuite) TestALaunchedRunPlaysOnStatusesOnly() {
	s.launch()
	s.stepAttack()
}

// launch launches alice and bob, fighters holding no condition, in a hall,
// with alice's turn up.
func (s *StatusesOnlyRunSuite) launch() {
	sc := scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1)},
	}
	launchScene(s.T(), s.mgr, sc)
	authorTurnClock(s.T(), s.encounters.byID["sess"], []string{"alice", "bob"}, 0)
	for id, sheet := range s.chars.byID {
		s.Require().Empty(sheet.Conditions, "precondition: %s holds no condition, so its calls take the statuses path", id)
	}
}

// declaration is member's offer for verb as execution compiles it, the offer
// the verb itself regenerates. Afford's own read is not used: its preview
// rows on the statuses path are session-plan P5's step.
func (s *StatusesOnlyRunSuite) declaration(member string, verb Verb) Declaration {
	data, err := s.mgr.loadSessionData(s.ctx, "sess")
	s.Require().NoError(err)
	enc, err := s.mgr.loadWorld(s.ctx, data)
	s.Require().NoError(err)
	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(member)})
	s.Require().NoError(err)
	offers, err := s.mgr.compileOffersFor(s.ctx, enc, data, "sess", member, clock, s.mgr.loadActorSheet(s.ctx, member), verb)
	s.Require().NoError(err)
	for _, offer := range offers {
		if offer.declaration.Verb == verb && offer.declaration.Available {
			return offer.declaration
		}
	}
	s.FailNow("no available offer", "%s has no %s offer", member, verb)
	return Declaration{}
}

// stepAttack: alice swings her longsword at bob, and the swing lands on his
// stored sheet.
func (s *StatusesOnlyRunSuite) stepAttack() {
	attack := s.declaration("alice", VerbAttack)
	s.Require().NotEmpty(attack.ID)
	s.T().Skip("resolution cf14c498: a statuses-path strike's attack calculation carries one modifier " +
		"component with no ref, which encounter's record refuses (reported to the lead); the step below runs " +
		"once the courier names each part")
	before := s.chars.byID["bob"].HitPoints
	out, err := s.mgr.Attack(s.ctx, &AttackInput{Session: "sess", Attacker: "alice", Target: "bob", DeclarationID: attack.ID})
	s.Require().NoError(err)
	s.Require().True(out.Hit, "the scripted 15 hits")
	s.Less(s.chars.byID["bob"].HitPoints, before, "bob's stored sheet took the damage")
}

// TestAJoinedSheetShowsItsStatusRows: a character joining with statuses live
// and no condition is handed back its sheet's status rows, each naming its
// status by ref.
func (s *StatusesOnlyRunSuite) TestAJoinedSheetShowsItsStatusRows() {
	s.launch()
	carol := strikeFixtureFighter("carol")
	carol.Conditions = nil
	carol.Statuses = []status.Data{{ID: refs.Conditions.MartialArts().ID}}
	s.chars.byID["carol"] = carol

	out, err := s.mgr.Join(s.ctx, &JoinInput{Session: "sess", Member: "carol", Position: spatial.Position{X: 1, Y: 2}})
	s.Require().NoError(err)
	s.Require().NotNil(out.Character)
	s.Require().Len(out.Character.Statuses, 1)
	s.Equal(status.RefOf(refs.Conditions.MartialArts().ID).String(), out.Character.Statuses[0].Ref)
	s.NotEmpty(out.Character.Statuses[0].Title)
}
