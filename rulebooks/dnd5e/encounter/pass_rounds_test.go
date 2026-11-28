// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// pass_rounds_test.go pins ROUNDS PASSING WITHOUT A MOVE (rpg-project#989,
// slice 6c2): [encounter.Encounter.PassRounds] pays rounds as a relocation's
// cause pays its own, and nothing else. The fixture is wait_test.go's
// TestAWaitWakesWhoIsDue (a vendor goblin that walks whenever it has time);
// the relocation's own rounds test is relocate_test.go's
// TestRoundsPassWithTheMove. Three of its cases that need the engine's own
// state (a member the guards hold, a sneak, a held walk) are in
// show_test.go, an internal file.

// passHall is alice alone with a goblin that walks to (20,6) whenever it has time.
func (s *WorldTimeSuite) passHall() *encounter.Encounter {
	return s.hallWith(
		[]encounter.DispositionInput{{
			Between: [2]encounter.FactionID{"vendors", encounter.FactionParty},
			Stance:  encounter.StanceNeutral,
		}},
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Faction: "vendors",
			Position: spatial.Position{X: 25, Y: 6}, Behaviors: ordinaryBehavior(walksTo(cellAt(20, 6)))},
	)
}

// passBeatKinds is the kind of every beat in alice's story, in order.
func (s *WorldTimeSuite) passBeatKinds(enc *encounter.Encounter) []string {
	s.T().Helper()
	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	var kinds []string
	for _, entry := range story {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		kind, _ := beat["beat"].(string)
		kinds = append(kinds, kind)
	}
	return kinds
}

// TestPassRoundsPassesTheWorldsRounds: three rounds for a lone player raise
// the clock by three, move nobody, write no relocated and no stayed entry, and
// wake the creature that fell due.
func (s *WorldTimeSuite) TestPassRoundsPassesTheWorldsRounds() {
	enc := s.passHall()
	before := s.reading(enc)
	started := whereIs(s.T(), enc, goblin)
	mine := whereIs(s.T(), enc, alice)

	_, err := enc.PassRounds(&encounter.PassRoundsInput{Members: []encounter.MemberID{alice}, Rounds: 3})
	s.Require().NoError(err)

	s.Equal(before+3, s.reading(enc))
	s.Equal(mine, whereIs(s.T(), enc, alice), "alice has not moved")
	s.NotEqual(started, whereIs(s.T(), enc, goblin), "the creature that fell due acted")
	s.Nil(s.beatOf(enc, encounter.BeatRelocated, alice))
	s.Nil(s.beatOf(enc, encounter.BeatStayed, alice), "no entry of its own: the ticks are the record")
}

// TestPassRoundsAndARelocationsRoundsAreTheSameThing: one run relocates alice
// with three rounds in its cause; the other relocates her with none and then
// passes three rounds for her. The clock, the creature and the story's beats
// are equal.
func (s *WorldTimeSuite) TestPassRoundsAndARelocationsRoundsAreTheSameThing() {
	to := cellAt(4, 3)
	cause := relCause

	together := s.passHall()
	cause.Rounds = 3
	_, err := together.Relocate(&encounter.RelocateInput{Moves: []encounter.Relocation{{Member: alice, To: to}}, Cause: cause})
	s.Require().NoError(err)

	apart := s.passHall()
	cause.Rounds = 0
	_, err = apart.Relocate(&encounter.RelocateInput{Moves: []encounter.Relocation{{Member: alice, To: to}}, Cause: cause})
	s.Require().NoError(err)
	_, err = apart.PassRounds(&encounter.PassRoundsInput{Members: []encounter.MemberID{alice}, Rounds: 3})
	s.Require().NoError(err)

	s.Equal(together.ToData().Clock, apart.ToData().Clock)
	s.Equal(whereIs(s.T(), together, goblin), whereIs(s.T(), apart, goblin), "the creature did the same")
	s.Equal(whereIs(s.T(), together, alice), whereIs(s.T(), apart, alice))
	s.Equal(s.passBeatKinds(together), s.passBeatKinds(apart), "the same beats in the same order")
}

// TestPassRoundsRefuses: each refusal in the order the verb asks, with its
// sentence, and nothing passes.
func (s *WorldTimeSuite) TestPassRoundsRefuses() {
	one := []encounter.MemberID{alice}
	closed := s.passHall()
	_, err := closed.End(&encounter.EndInput{Ending: "withdrawn"})
	s.Require().NoError(err)

	fight := s.hall(
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 1}},
	)
	on, err := fight.ClockOf(&encounter.ClockOfInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Equal(encounter.ClockTurn, on.Kind, "precondition: a fight")

	for name, tc := range map[string]struct {
		enc  *encounter.Encounter
		in   *encounter.PassRoundsInput
		want error
		say  string
	}{
		"nil":            {s.passHall(), nil, encounter.ErrNilInput, "pass rounds: "},
		"closed":         {closed, &encounter.PassRoundsInput{Members: one, Rounds: 1}, encounter.ErrClosed, "pass rounds: "},
		"no members":     {s.passHall(), &encounter.PassRoundsInput{Rounds: 1}, encounter.ErrNoMember, "no member they pass for"},
		"an empty one":   {s.passHall(), &encounter.PassRoundsInput{Members: []encounter.MemberID{""}, Rounds: 1}, encounter.ErrNoMember, "an empty member"},
		"no rounds":      {s.passHall(), &encounter.PassRoundsInput{Members: one}, encounter.ErrInvalidData, "0 rounds"},
		"negative":       {s.passHall(), &encounter.PassRoundsInput{Members: one, Rounds: -2}, encounter.ErrInvalidData, "-2 rounds"},
		"a member twice": {s.passHall(), &encounter.PassRoundsInput{Members: []encounter.MemberID{alice, alice}, Rounds: 1}, encounter.ErrInvalidData, "twice"},
		"not a member":   {s.passHall(), &encounter.PassRoundsInput{Members: []encounter.MemberID{"ghost"}, Rounds: 1}, encounter.ErrNotMember, `pass rounds "ghost"`},
		"in a fight":     {fight, &encounter.PassRoundsInput{Members: one, Rounds: 1}, encounter.ErrInBubble, "in a fight"},
	} {
		s.Run(name, func() {
			before := s.reading(tc.enc)
			out, err := tc.enc.PassRounds(tc.in)
			s.Require().ErrorIs(err, tc.want)
			s.Contains(err.Error(), tc.say)
			s.Nil(out)
			s.Equal(before, s.reading(tc.enc), "no round passed")
		})
	}
}
