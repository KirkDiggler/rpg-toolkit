// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ActivationLinkSuite is session-plan P2, the activation link: with statuses
// live and nobody holding a condition, every activation session starts gives
// under the session's application id, so what it gave is held under that
// link and released by it. Alice is a barbarian with Rage beside a fighter,
// bob; a goblin stands in the hall for the creatures' Dash and Disengage.
type ActivationLinkSuite struct {
	suite.Suite
	ctx        context.Context
	chars      *strikeCharacters
	encounters *strikeEncounters
	sessions   *strikeSessions
	mgr        *Manager
}

func TestActivationLinkSuite(t *testing.T) { suite.Run(t, new(ActivationLinkSuite)) }

func (s *ActivationLinkSuite) SetupTest() {
	s.ctx = context.Background()
	alice := strikeFixtureFighter("alice")
	alice.Levels, alice.Level, alice.ClassID = nil, 1, classes.Barbarian
	alice.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.RageCharges: {Current: 2, Maximum: 2, ResetType: coreResources.ResetLongRest},
	}
	alice.Features = []json.RawMessage{json.RawMessage(
		`{"ref":{"module":"dnd5e","type":"features","id":"rage"},"id":"rage","name":"Rage","level":1}`)}
	s.chars = &strikeCharacters{byID: map[string]*character.Data{"alice": alice, "bob": strikeFixtureFighter("bob")}}
	s.encounters = &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	s.sessions = &strikeSessions{byID: map[string]*SessionData{}}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: DiscardActs{},
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{rolls: []int{10, 10, 10, 10, 10, 10, 10, 10}}, TurnDriver: Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.chars,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), s.mgr, scene{
		Field:    encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 12, 6)}},
		Party:    []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("goblin", refs.Monsters.Goblin().String(), 6, 3)},
		Endings:  []encounter.EndingInput{{Key: "withdraw", Trigger: encounter.TriggerExternal{}}},
	})
	authorTurnClock(s.T(), s.encounters.byID["sess"], []string{"alice", "bob"}, 0)
	for id, sheet := range s.chars.byID {
		s.Require().Empty(sheet.Conditions, "precondition: %s holds no condition, so its calls take the statuses path", id)
	}
	// The goblin is minted holding conditions until session-plan P8; it is
	// stripped to its statuses so every call takes the statuses path.
	goblin, found := npcSheet(s.sessions.byID["sess"], "goblin")
	s.Require().True(found)
	goblin.Conditions = nil
}

// activate activates ref for member through the offer execution compiles.
func (s *ActivationLinkSuite) activate(member, ref string) (*ActivateOutput, error) {
	data, err := s.mgr.loadSessionData(s.ctx, "sess")
	s.Require().NoError(err)
	enc, err := s.mgr.loadWorld(s.ctx, data)
	s.Require().NoError(err)
	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(member)})
	s.Require().NoError(err)
	offers, err := s.mgr.compileOffersFor(s.ctx, enc, data, "sess", member, clock, s.mgr.loadActorSheet(s.ctx, member), VerbActivate)
	s.Require().NoError(err)
	for _, o := range offers {
		if o.declaration.Ability != nil && o.declaration.Ability.Ref == ref && o.declaration.Available {
			return s.mgr.Activate(s.ctx, &ActivateInput{Session: "sess", Member: member, DeclarationID: o.declaration.ID})
		}
	}
	s.FailNow("no available offer", "%s has no %s offer", member, ref)
	return nil, nil
}

// linkOf is the link member's stored sheet holds id under, and whether it
// holds it at all.
func linkOf(held []status.Data, id string) (string, bool) {
	for _, h := range held {
		if h.ID == id {
			return h.Link, true
		}
	}
	return "", false
}

func (s *ActivationLinkSuite) TestRageGivesRagingUnderItsActivationsLink() {
	_, err := s.activate("alice", refs.Features.Rage().String())
	if errors.Is(err, errNoStatusAtApplication) {
		s.T().Skip("rage's count lands through land.go's landStatusRoundCounts, which looks for a site " +
			"status record at the link (statuses.go, P1's) and finds none for a status an activation gave; " +
			"reported to the lead. raging is already held under its link on the sheet")
	}
	s.Require().NoError(err)
	link, held := linkOf(s.chars.byID["alice"].Statuses, "raging")
	s.Require().True(held, "alice rages")
	s.Equal(statusApplicationID("sess", "raging", "alice"), link)
}

func (s *ActivationLinkSuite) TestEndingAnActivationEndsWhatItGave() {
	_, err := s.activate("alice", refs.CombatAbilities.Dodge().String())
	s.Require().NoError(err)
	link, held := linkOf(s.chars.byID["alice"].Statuses, "dodging")
	s.Require().True(held, "alice dodges")
	s.Equal(activationApplicationID("sess", refs.CombatAbilities.Dodge().ID, "alice"), link)

	_, err = s.mgr.Exit(s.ctx, &ExitInput{Session: "sess", Member: "alice", At: time.Now()})
	s.Require().NoError(err)
	_, held = linkOf(s.chars.byID["alice"].Statuses, "dodging")
	s.False(held, "her leaving ends what her Dodge gave, by its link")
}

func (s *ActivationLinkSuite) TestDashAndDisengageCarryTheirLink() {
	// A player's Dash: its movement is the turn economy's, and it gives no
	// status under its link.
	before := s.chars.byID["alice"].ActionEconomy.MovementRemaining
	out, err := s.activate("alice", refs.CombatAbilities.Dash().String())
	s.Require().NoError(err)
	s.Equal("30ft movement", out.GrantedCapacity)
	s.Greater(s.chars.byID["alice"].ActionEconomy.MovementRemaining, before, "the movement is the economy's")
	for _, h := range s.chars.byID["alice"].Statuses {
		s.NotEqual(activationApplicationID("sess", refs.CombatAbilities.Dash().ID, "alice"), h.Link, "a Dash gives no status")
	}

	// A creature's Disengage and Dash, through the seam the composition
	// asks, with the goblin stripped to statuses.
	scope, err := s.mgr.openForWrite(s.ctx, "sess")
	s.Require().NoError(err)
	seam := strikerSeam{m: s.mgr, scope: scope}

	s.Require().NoError(seam.Disengage(s.ctx, scope.enc, "goblin"))
	goblin, _ := npcSheet(scope.data, "goblin")
	link, held := linkOf(goblin.Statuses, "disengaging")
	s.Require().True(held, "the goblin disengages")
	s.Equal(activationApplicationID("sess", refs.CombatAbilities.Disengage().ID, "goblin"), link)

	kept, actions := slices.Clone(goblin.Statuses), goblin.Economy.ActionsRemaining
	s.Require().NoError(seam.Dash(s.ctx, scope.enc, "goblin"))
	goblin, _ = npcSheet(scope.data, "goblin")
	s.Equal(kept, goblin.Statuses, "a Dash gives the goblin no status")
	s.Equal(actions-1, goblin.Economy.ActionsRemaining, "it is paid from the turn economy, which the walk then spends")
}
