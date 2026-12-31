// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// toldSite are site statuses whose step gives another status outside any
// door that tells its givings (rpg-project#2015): each ends by its own
// rule, and on its way out (its Ends) gives its holder a status.
//
//	parting  ends at its holder's turn end; gives keepsake
//	wearing  ends at its holder's turn end; gives exhaustion (deepens)
//	resting  ends on its holder's long or short rest; gives keepsake
//	falling  ends when its holder drops to 0; gives keepsake
//	keepsake what they give
const toldSite = `"parting": {"again": "replace", "ends": [{"on": ["turn_end"], "why": "expired"}],
    "effects": [{"on": ["ends"], "do": [{"kind": "apply", "status": "keepsake", "to": "holder"}]}]},
  "wearing": {"again": "replace", "ends": [{"on": ["turn_end"], "why": "expired"}],
    "effects": [{"on": ["ends"], "do": [{"kind": "apply", "status": "exhaustion", "to": "holder"}]}]},
  "resting": {"again": "replace", "ends": [{"on": ["long_rest", "short_rest"], "why": "rested"}],
    "effects": [{"on": ["ends"], "do": [{"kind": "apply", "status": "keepsake", "to": "holder"}]}]},
  "falling": {"again": "replace", "ends": [{"on": ["dropped_to_zero"], "why": "dropped_to_zero"}],
    "effects": [{"on": ["ends"], "do": [{"kind": "apply", "status": "keepsake", "to": "holder"}]}]},
  "keepsake": {"title": "Keepsake", "again": "replace"},
  `

// givenOf is the giving of id to holder among given, or nil.
func givenOf(given []ImposedEffect, holder, id string) *ImposedEffect {
	for i, g := range given {
		if g.Kind == ImposedStatusGiven && g.RecipientID == holder && g.Address.Status == id {
			return &given[i]
		}
	}
	return nil
}

// ToldGivingsTestSuite drives a giving a held status's step makes at a
// boundary, a rest and inside a strike's damage through their real doors,
// and asks that the table is told it once.
type ToldGivingsTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *CourierTestSuite
}

func TestToldGivingsSuite(t *testing.T) {
	suite.Run(t, new(ToldGivingsTestSuite))
}

func (s *ToldGivingsTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.scenes.game = s.scenes.gameOf(strings.Replace(boundarySite, `"dispel":`, toldSite+`"dispel":`, 1))
}

// cross resolves one boundary over cast.
func (s *ToldGivingsTestSuite) cross(in *BoundaryInput, cast ...Participant) (*Output, error) {
	machine, err := NewBoundary(in)
	s.Require().NoError(err)
	return s.scenes.resolve(machine, cast...)
}

// turnEnd is the hero's turn end over the hero holding held and the ally.
func (s *ToldGivingsTestSuite) turnEnd(held ...status.Data) BoundaryOutcome {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}},
		s.scenes.member(heroID, held...), s.scenes.member(allyID))
	s.Require().NoError(err)
	boundary, ok := out.Outcome.(BoundaryOutcome)
	s.Require().True(ok)
	s.Empty(out.Given, "a boundary tells its givings on its own outcome, once")
	return boundary
}

// Door: Boundary. A status ending at its holder's turn end gives another
// on its way out; the boundary names the giving, its holder and address.
func (s *ToldGivingsTestSuite) TestABoundaryTellsAStatusAStepGave() {
	boundary := s.turnEnd(status.Data{ID: "parting", Link: "p-1"})

	told := givenOf(boundary.Given, heroID, "keepsake")
	s.Require().NotNil(told, "the keepsake its ending gave is told")
	s.Equal(*status.RefOf("keepsake"), *told.Ref)
	s.Equal("Keepsake", told.Description)
	s.Equal(status.Address{Holder: heroID, Status: "keepsake", Link: ""}, told.Address)
	s.Nil(told.Deepened)
}

// Door: Boundary. The same giving onto exhaustion already held at 2 is
// told as deepened to 3, at the held copy's address.
func (s *ToldGivingsTestSuite) TestABoundaryTellsADeepening() {
	boundary := s.turnEnd(status.Data{ID: "wearing", Link: "w-1"},
		status.Data{ID: "exhaustion", Link: "ex-1", Have: map[string]int{status.ExhaustionLevel: 2}})

	told := givenOf(boundary.Given, heroID, "exhaustion")
	s.Require().NotNil(told, "the exhaustion its ending gave is told")
	s.Require().NotNil(told.Deepened, "told as a deepening")
	s.Equal(2, told.Deepened.Before)
	s.Equal(3, told.Deepened.After)
	s.Equal("ex-1", told.Address.Link, "the held copy's address")
}

// Door: LongRest. A status ending on its holder's long rest gives another
// on its way out; the rest tells it.
func (s *ToldGivingsTestSuite) TestALongRestTellsAStatusAStepGave() {
	long, err := LongRest(s.ctx, &LongRestInput{
		Character: s.scenes.member(heroID, status.Data{ID: "resting", Link: "r-1"}).Character, Game: s.scenes.game,
	})
	s.Require().NoError(err)
	s.NotNil(givenOf(long.Given, heroID, "keepsake"), "the long rest tells the keepsake")
}

// Door: ShortRest. The same on a short rest.
func (s *ToldGivingsTestSuite) TestAShortRestTellsAStatusAStepGave() {
	short, err := ShortRest(s.ctx, &ShortRestInput{
		Character: s.scenes.member(heroID, status.Data{ID: "resting", Link: "r-1"}).Character, Game: s.scenes.game,
	})
	s.Require().NoError(err)
	s.NotNil(givenOf(short.Given, heroID, "keepsake"), "the short rest tells the keepsake")
}

// ToldStrikeGivingsTestSuite is a strike whose damage ends a status that
// gives another on its way out.
type ToldStrikeGivingsTestSuite struct {
	strikeScenes
}

func TestToldStrikeGivingsSuite(t *testing.T) {
	suite.Run(t, new(ToldStrikeGivingsTestSuite))
}

func (s *ToldStrikeGivingsTestSuite) SetupTest() {
	s.strikeScenes.SetupTest()
	s.game = s.gameOf(strings.Replace(courierSite, `"watchful":`, toldSite+`"watchful":`, 1))
}

// Door: a strike. The blow drops the ally to 0, falling ends on it and
// gives the keepsake: no on-hit mark covers that giving, and the call
// tells it on Output.Given (rpg-project#2015 R4: before this, untold).
func (s *ToldStrikeGivingsTestSuite) TestAStrikeThatEndsAStatusTellsWhatItsEndingGave() {
	ally := s.member(allyID, status.Data{ID: "falling", Link: "f-1"})
	ally.Character.HitPoints = 1
	s.roll(15, 3)
	o, out := s.strikeAt(s.strike(), s.member(heroID), ally, s.member(courierClericID))
	s.Require().True(o.Hit)
	s.Contains(heldIDs(out, allyID), "keepsake", "falling's ending gave it")
	s.Empty(o.Statuses, "the dagger gives nothing on a hit")
	s.NotNil(givenOf(out.Given, allyID, "keepsake"), "the call tells what the ending gave")
}

// Door: a strike. A giving the strike's on-hit already tells is not told
// again on Output.Given: one teller per giving.
func (s *ToldStrikeGivingsTestSuite) TestAGivingTheOutcomeTellsIsNotToldTwice() {
	in := s.strike()
	in.Definition = knockdown()
	s.roll(15, 3, 2)
	o, out := s.strikeAt(in, s.three(nil, nil, nil)...)
	s.Require().Len(o.Statuses, 1)
	s.Require().True(o.Statuses[0].Given, "prone is told on the strike's outcome")
	s.Nil(givenOf(out.Given, allyID, "prone"), "and nowhere else")
}
