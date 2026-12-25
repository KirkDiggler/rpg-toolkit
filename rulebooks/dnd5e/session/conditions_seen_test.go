// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"math"

	"context"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
)

// ConditionSeamSuite holds the conditions answer the session gives the
// composition: what each member holds, read from the sheets this verb holds.
type ConditionSeamSuite struct {
	suite.Suite
	data  *SessionData
	chars *equipmentCharacters
	seam  equipmentSeam
}

func TestConditionSeamSuite(t *testing.T) { suite.Run(t, new(ConditionSeamSuite)) }

func (s *ConditionSeamSuite) SetupTest() {
	s.data = &SessionData{}
	s.chars = &equipmentCharacters{byID: map[string]*character.Data{}}
	s.seam = equipmentBeside(standingSeam{
		ctx: context.Background(), sheets: storeOf(s.chars), data: s.data,
		kinds: map[string]encounter.MemberKind{
			"player": encounter.KindPlayer, "ghost": encounter.KindPlayer,
			"goblin": encounter.KindMonster, "unsheeted": encounter.KindMonster,
			"door": encounter.KindWorld,
		},
	})
}

func (s *ConditionSeamSuite) TestConditionSeamReportsSheets() {
	s.chars.byID["player"] = &character.Data{ID: "player", Statuses: []status.Data{
		{ID: "prone"}, {ID: "faerie_fire", Link: "cleric-ff"}, {ID: "opportunity_attack"},
	}}
	s.data.NPCs = []monster.Data{{ID: "goblin", Statuses: []status.Data{
		{ID: "vulnerability"}, {ID: "dodging", Link: "goblin-dodge"}, {ID: "opportunity_attack"},
	}}}

	got, err := s.seam.Conditions([]encounter.MemberID{"player", "goblin", "door", "ghost", "unsheeted"})
	s.Require().NoError(err)

	s.Equal(map[encounter.MemberID]*encounter.ConditionSet{
		"player": {Conditions: []encounter.SeenCondition{
			{ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:prone"}},
			{ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:faerie_fire", SourceID: "cleric-ff"}},
			{ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:opportunity_attack"}},
		}},
		"goblin": {Conditions: []encounter.SeenCondition{
			{ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:vulnerability"}},
			{ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:dodging", SourceID: "goblin-dodge"}},
			{ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:opportunity_attack"}},
		}},
		"door":      nil,
		"ghost":     nil,
		"unsheeted": nil,
	}, got, "exactly the stored list, in sheet order, a free reaction included because the sheet names it; no sheet is nothing to observe")
}

// TestASheetHoldingNothingIsSeenHoldingNothing: a sheet with nothing stored is
// an observation, and what it observes is the stored record and nothing more.
// A combatant's free reactions are written into its sheet when it is made, so
// the reader adds none of its own.
func (s *ConditionSeamSuite) TestASheetHoldingNothingIsSeenHoldingNothing() {
	s.chars.byID["player"] = &character.Data{ID: "player"}

	got, err := s.seam.Conditions([]encounter.MemberID{"player"})
	s.Require().NoError(err)

	s.Require().NotNil(got["player"], "a sheet was read: an observation, not an absence")
	s.Empty(got["player"].Conditions, "the reader does not add what the sheet does not say")
}

func (s *ConditionSeamSuite) TestAnswersOnlyForWhoWasAsked() {
	s.chars.byID["player"] = &character.Data{ID: "player"}
	s.chars.byID["stranger"] = &character.Data{ID: "stranger"}

	got, err := s.seam.Conditions([]encounter.MemberID{"player"})
	s.Require().NoError(err)

	s.Contains(got, encounter.MemberID("player"))
	s.NotContains(got, encounter.MemberID("stranger"),
		"the store holds strangers; the answer names only the asked")
}

func (s *ConditionSeamSuite) TestAMemberWithNoRosterKindIsRefused() {
	_, err := s.seam.Conditions([]encounter.MemberID{"nobody"})
	s.ErrorIs(err, ErrInvalidSession)
}

// TestAnUnwritableStatusMakesTheMemberUnknown: a sheet holding a status
// whose with cannot be written is nothing observed, never a list claiming
// that status is absent.
func (s *ConditionSeamSuite) TestAnUnwritableStatusMakesTheMemberUnknown() {
	s.chars.byID["player"] = &character.Data{ID: "player", Statuses: []status.Data{
		{ID: "prone"}, {ID: "vulnerability", With: map[string]any{"type": math.Inf(1)}},
	}}

	got, err := s.seam.Conditions([]encounter.MemberID{"player"})
	s.Require().NoError(err, "the seam reports unknown; refusing the sheet is the strict loaders' job")

	s.Contains(got, encounter.MemberID("player"))
	s.Nil(got["player"])
}
