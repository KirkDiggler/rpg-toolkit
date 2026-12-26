// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// announcedBy is enc loaded back with ann announcing, over passHall's
// other capabilities.
func (s *WorldTimeSuite) announcedBy(enc *encounter.Encounter, ann encounter.Announcer) *encounter.Encounter {
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: enc.ToData(), Capabilities: encounter.Capabilities{
		Sight: everyoneSeesTheWholeMap{}, Equipment: encounter.UnobservedEquipment{}, HeldStatuses: encounter.UnobservedEquipment{},
		Sheets: walksThirty{}, Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: tableDriver(),
		Roller: rollsLowest{}, Actors: encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: ann},
	}})
	s.Require().NoError(err)
	return loaded
}

// TestALapseThatAsksHoldsTheWorldsCreatures: a round passes for alice, her
// status lapses with it, and its hearing asks somebody. The goblin that
// fell due in that round is not asked before the answer: it stands where
// it stood. Resumed, the round's pass goes on from the creatures, and the
// goblin walks, the round not passed again.
func (s *WorldTimeSuite) TestALapseThatAsksHoldsTheWorldsCreatures() {
	j := &journal{}
	enc := s.announcedBy(s.passHall(), &pausingAnnouncer{j: j, at: "status_lapsed:alice"})
	before := s.reading(enc)
	started := whereIs(s.T(), enc, goblin)
	s.Require().NoError(enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{Member: alice, Status: "bless", Application: "a1", Rounds: 1}))

	_, err := enc.PassRounds(&encounter.PassRoundsInput{Members: []encounter.MemberID{alice}, Rounds: 1})
	s.Require().NoError(err)
	kind, ok := enc.PauseKind()
	s.Require().True(ok)
	s.Equal(encounter.PauseBoundary, kind)
	s.Equal(started, whereIs(s.T(), enc, goblin), "nobody is asked before the answer")

	resumed, err := enc.Resume(context.Background())
	s.Require().NoError(err)
	s.False(resumed.Paused)
	s.NotEqual(started, whereIs(s.T(), enc, goblin), "the creature that fell due acts once the answer is in")
	s.Equal(before+1, s.reading(enc), "the round is not passed again")
	s.Equal(1, count(j, "status_lapsed:alice:r0"))

	// The same round with nobody asked: the story and the goblin are the
	// same, so the resumed pass wrote no second tick.
	quiet := s.passHall()
	s.Require().NoError(quiet.ArmStatusLapse(&encounter.ArmStatusLapseInput{Member: alice, Status: "bless", Application: "a1", Rounds: 1}))
	_, err = quiet.PassRounds(&encounter.PassRoundsInput{Members: []encounter.MemberID{alice}, Rounds: 1})
	s.Require().NoError(err)
	s.Equal(s.passBeatKinds(quiet), s.passBeatKinds(enc), "the paused round tells the story the unpaused one does")
	s.Equal(whereIs(s.T(), quiet, goblin), whereIs(s.T(), enc, goblin))
}
