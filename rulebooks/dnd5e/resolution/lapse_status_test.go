// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// lapseHeld is a status an author gave for three rounds, as the status
// compiler writes it: the ending is on the giving, not in the status.
func (s *GiveStatusTestSuite) lapseHeld() json.RawMessage {
	out, err := status.Compile(&status.CompileInput{
		ID:     "held",
		Status: json.RawMessage(`{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`),
		Until:  &status.Until{Rounds: 3},
	})
	s.Require().NoError(err)
	return out.Library
}

// heldBoth gives hero and bard the timed hold and returns both sheets' interaction.
//
// Rounds of world time pass only when someone acts or waits (a Wait act is its
// own story, rpg-project#1079); these tests hand resolution the lapse the
// session's timer would, none counts rounds.
func (s *GiveStatusTestSuite) heldBoth() (*ContestDamageTestSuite, *Input) {
	fixtures := s.fixtures()
	library := s.lapseHeld()
	give := func(interaction *Input, member, application string) *Output {
		out, err := GiveStatus(s.ctx, &GiveStatusInput{
			Interaction: interaction, Member: member,
			Library: library, StatusID: "held",
			SourceID: "hall-1", Source: cookRef(), ApplicationID: application,
		})
		s.Require().NoError(err)
		return out.Resolved
	}
	hero := fixtures.sheet(give(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}), heroID, "held:hero"), heroID)
	bard := fixtures.sheet(give(s.interaction(fixtures,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)}), bardID, "held:bard"), bardID)
	s.Require().NotEmpty(hero.Conditions)
	s.Require().NotEmpty(bard.Conditions)
	return fixtures, s.interaction(fixtures, Participant{Character: hero}, Participant{Character: bard})
}

func (s *GiveStatusTestSuite) boundary(interaction *Input, in *BoundaryInput) *Output {
	machine, err := NewBoundary(in)
	s.Require().NoError(err)
	interaction.Machine = machine
	out, err := Resolve(s.ctx, interaction)
	s.Require().NoError(err)
	s.Empty(out.StatusRoundCountChanges, "these boundaries do not give a condition or start or scale a count")
	return out
}

func (s *GiveStatusTestSuite) TestNewBoundaryRefusesNothingToAnnounceAndABlankLapse() {
	_, err := NewBoundary(&BoundaryInput{})
	s.ErrorIs(err, ErrBadBoundary)
	_, err = NewBoundary(&BoundaryInput{Lapses: []Lapse{}})
	s.ErrorIs(err, ErrBadBoundary)
	_, err = NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: "", ApplicationID: "held:hero"}}})
	s.ErrorIs(err, ErrBadBoundary, "a lapse needs its holder")
	_, err = NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: " "}}})
	s.ErrorIs(err, ErrBadBoundary, "a lapse needs its application")
}
