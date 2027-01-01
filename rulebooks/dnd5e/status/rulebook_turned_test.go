// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TurnedSuite holds the rulebook's turned status (rpg-project#1949, the
// cleric's Turn Undead; the paladin's Turn the Unholy is its second
// giver): its turn is compelled by the word "turned" from the one who
// turned it, it cannot react, it lasts ten rounds, it ends when its
// holder takes damage, and a second turning starts it over.
type TurnedSuite struct {
	suite.Suite
	game *status.Game
}

func TestTurnedSuite(t *testing.T) { suite.Run(t, new(TurnedSuite)) }

func (s *TurnedSuite) SetupTest() { s.game = status.RulebookGame() }

// turned is a creature that holds nothing turned by the cleric c1,
// given through Take as the courier gives it, and what the giving did.
func (s *TurnedSuite) turned() ([]status.Do, status.Held) {
	dos, held, gone := took(s.T(), status.Held{}, given(s.T(), s.game, "turned", map[string]any{"giver": "c1"}))
	s.Require().Empty(gone)
	return dos, held
}

// Catches a turned creature whose turn is its own: the sheet says it is
// compelled by the word turned, by the one who turned it, and that it
// cannot react; it may still move and act (it runs, and Dashes).
func (s *TurnedSuite) TestTheSheetSaysItIsCompelledAndCannotReact() {
	_, held := s.turned()
	read, err := status.ReadSheet(held, status.SheetFacts{})
	s.Require().NoError(err)
	s.Require().NotNil(read.Compelled)
	s.Equal(status.Compelled{Word: "turned", By: "c1", Direction: status.CompelAway, Pace: status.PaceDash, Cornered: status.CorneredDodge}, *read.Compelled)
	s.Equal("turned", read.CompelledBy)
	s.Equal(map[effects.Value][]string{status.CanReact: {"turned"}}, read.Cannot,
		"reacting is taken, moving and acting are not")
}

// Catches a turning that never runs out: the giving starts a ten-round
// count called turned, and that count running out ends it as expired;
// another count running out, and its turn ends, do not.
func (s *TurnedSuite) TestTenRoundsRunItOut() {
	dos, held := s.turned()
	s.Equal([]status.Do{status.Count{Name: "turned", Rounds: 10}}, dos)
	_, held, gone := held.Hear(event(status.TurnEnd, nil))
	s.Empty(gone, "a turn end does not end it")
	_, held, gone = held.Hear(event(status.Lapsed, facts{status.FacetCount: "rage"}))
	s.Empty(gone, "another count is not the turning's")
	_, held, gone = held.Hear(event(status.Lapsed, facts{status.FacetCount: "turned"}))
	s.Equal([]effects.Gone{{Status: "turned", Why: status.ReasonExpired}}, gone)
	s.Empty(held)
}

// Catches a turned creature that keeps running after it is hurt: any
// damage its holder takes ends it, as damaged.
func (s *TurnedSuite) TestItsHoldersDamageEndsIt() {
	_, held := s.turned()
	_, _, gone := held.Hear(event(status.Hurt, nil))
	s.Equal([]effects.Gone{{Status: "turned", Why: status.ReasonDamaged}}, gone)
}

// Catches a second turning stacking beside the first, or ignored: a
// second turning replaces the first, so its ten rounds start over.
func (s *TurnedSuite) TestASecondTurningStartsOver() {
	_, held := s.turned()
	dos, after, gone := took(s.T(), held, given(s.T(), s.game, "turned", map[string]any{"giver": "c2"}))
	s.Equal([]status.Do{status.Count{Name: "turned", Rounds: 10}}, dos)
	s.Equal([]string{"turned"}, heldNames(after))
	s.Len(gone, 1)
	read, err := status.ReadSheet(after, status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal(status.Compelled{Word: "turned", By: "c2", Direction: status.CompelAway, Pace: status.PaceDash, Cornered: status.CorneredDodge}, *read.Compelled, "the later cleric is who it runs from")
}

// Catches acting taken without reacting: a status that takes acting away
// (surprised) takes reacting with it, since acting is actions, bonus
// actions and reactions; one that takes reacting alone (turned) leaves
// acting.
func (s *TurnedSuite) TestActingTakenTakesReactingWithIt() {
	surprised := status.Held{given(s.T(), s.game, "surprised", nil)}
	read, err := status.ReadSheet(surprised, status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal([]string{"surprised"}, read.Cannot[status.CanReact])
	limits, err := s.game.ReadLimits([]status.Data{{ID: "surprised"}}, nil)
	s.Require().NoError(err)
	s.Equal(&status.CannotReactOutput{CannotReact: true, Sources: []string{"Surprised"}}, status.CannotReactOf(limits))

	limits, err = s.game.ReadLimits([]status.Data{{ID: "turned", With: map[string]any{"giver": "c1"}}}, nil)
	s.Require().NoError(err)
	s.Equal(&status.CannotReactOutput{CannotReact: true, Sources: []string{"Turned"}}, status.CannotReactOf(limits))
	s.False(status.CannotActOf(limits).CannotAct, "turned may act")
	none, err := s.game.ReadLimits(nil, nil)
	s.Require().NoError(err)
	s.Equal(&status.CannotReactOutput{}, status.CannotReactOf(none))
}

// Catches a reaction asked of the Can question with no answer for it: a
// status may write react in a when on Can, and its words say so.
func (s *TurnedSuite) TestReactIsAWordOfTheCanQuestion() {
	st := decoded(s.T(), `{"title":"Rattled","again":"ignore","effects":[{"name":"rattled","on":["can"],"when":[{"what":["react"]}],"do":[{"kind":"cannot","what":["react"]}]}]}`)
	dos := asked(status.Held{st}, event(status.Can, facts{status.FacetWhat: status.CanReact}))
	s.Equal([]status.Do{status.Cannot{What: []effects.Value{status.CanReact}}}, dos)
	s.Equal("It is about reacting", status.RulebookGame().WhyInWords(status.Answer{
		State: effects.DoesNotApply, Facet: status.FacetWhat, Got: status.CanReact}, ""))
}
