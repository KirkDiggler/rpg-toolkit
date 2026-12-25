// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/events"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// savesMatch checks the exact list in roll order, against the raw outcomes
// without using the converter under test.
func (s *GiveStatusTestSuite) savesMatch(saved []SaveToTell, rolls ...FollowUpOutcome) {
	s.T().Helper()
	if len(saved) != len(rolls) {
		s.T().Fatalf("Saved: got %d entries, want %d", len(saved), len(rolls))
	}
	for i, rolled := range rolls {
		s.Require().NotNil(rolled.Save.Result)
		result := rolled.Save.Result
		s.Equal(rolled.Source, saved[i].Source)
		s.Equal(encounter.MemberID(rolled.SaverID), saved[i].Save.Saver)
		s.Equal(string(rolled.Ability), saved[i].Save.Ability)
		s.Equal(result.Roll, saved[i].Save.Roll)
		s.Equal(result.Total, saved[i].Save.Total)
		s.Equal(result.DC, saved[i].Save.DC)
		s.Equal(result.Success, saved[i].Save.Succeeded)
	}
}

func (s *GiveStatusTestSuite) logSaved(label string, saved []SaveToTell) {
	s.T().Helper()
	proof, err := json.Marshal(saved)
	s.Require().NoError(err)
	s.T().Logf("%s: %s", label, proof)
}

func (s *GiveStatusTestSuite) TestSavedAtTurnEnd() {
	for _, tc := range []struct {
		name string
		face int
		pass bool
	}{{"failed", failingFace, false}, {"passed", passingFace, true}} {
		s.Run(tc.name, func() {
			fixtures := s.fixtures()
			hero := s.held(fixtures, fixtures.saver(14), map[string]json.RawMessage{
				heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}}),
			}, heldFastID)
			out, err := s.endsTurn(fixtures, hero, heroID, fixedRoller{face: tc.face})
			s.Require().NoError(err)
			boundary := s.said(out)
			s.Require().Len(boundary.FollowUps, 1)
			s.Require().Equal(tc.pass, boundary.FollowUps[0].Save.Result.Success)
			s.savesMatch(boundary.Saved, boundary.FollowUps...)
			if !tc.pass {
				s.logSaved("Failed turn-end save", boundary.Saved)
			}
		})
	}
}

func (s *GiveStatusTestSuite) TestSavedOncePerSequenceStrikeInOrder() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "fear", aFear)
	out, err := resolveSequenceAgainst(s.T(), twoClaws(), []combatActions.Definition{validMeleeDefinition()}, held.hero,
		&actionRoller{singles: []int{hitsAnyone, failsEverySave, passesEverySave}, pairs: [][]int{{18, 17}}, damage: [][]int{{1}, {1}}})
	s.Require().NoError(err)
	sequence, ok := out.Outcome.(SequenceOutcome)
	s.Require().True(ok)
	s.Require().Len(sequence.Steps, 2)
	first, second := sequence.Steps[0].Strike.FollowUps, sequence.Steps[1].Strike.FollowUps
	s.Require().Len(first, 1)
	s.Require().Len(second, 1)
	s.Require().Equal([]FollowUpOutcome{first[0], second[0]}, sequence.FollowUps)
	s.savesMatch(out.Saved, first[0], second[0])
}

func (s *GiveStatusTestSuite) TestSavedOnceFromAMovementReaction() {
	held := s.holdsOnTheHero(s.fixtures(), "fear", aFear)
	roller := &actionRoller{singles: []int{hitsAnyone, failsEverySave}, damage: [][]int{{1}}}
	out, err := heroStepsPastWolf(s.T(), held.hero, monsters.NewWolf(wolfID).ToData(), heroStep(s.T(), &everyoneSwings{}, roller))
	s.Require().NoError(err)
	moved, ok := out.Outcome.(MovementOutcome)
	s.Require().True(ok)
	s.Require().Len(moved.Reactions, 1)
	rolls := moved.Reactions[0].Struck.FollowUps
	s.Require().Len(rolls, 1)
	s.savesMatch(out.Saved, rolls...)
}

func (s *GiveStatusTestSuite) TestSavedOnceFromARetaliation() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "fear", aFear)
	definition := validMeleeDefinition()
	definition.Attack.Delivery.Melee.ReachFeet = 10
	in := s.interaction(fixtures, Participant{Character: held.hero}, Participant{Character: held.bard})
	in.Machine = NewStrike(&StrikeInput{
		AttackerID: heroID, TargetID: bardID, Definition: definition,
		Roller: &actionRoller{pairs: [][]int{{19, 18}}, damage: [][]int{{1}}},
	})
	bus := events.NewEventBus()
	postHitOnce(s.T(), bus)
	paused, err := resolveOn(s.ctx, in, newSurface(bus))
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	s.Require().Equal(PausePostHit, paused.Posed.Kind)

	resumed := s.interaction(fixtures, Participant{Character: s.sheetOr(fixtures, paused, heroID, held.hero)},
		Participant{Character: s.sheetOr(fixtures, paused, bardID, held.bard)})
	resumed.World = paused.World
	resumed.Machine, err = Resume(&ResumeInput{
		Pause: *paused.Posed, Answer: Take("zap"), Roller: &actionRoller{singles: []int{failsEverySave, passesEverySave}, damage: [][]int{{1}}},
	})
	s.Require().NoError(err)
	out, err := Resolve(s.ctx, resumed)
	s.Require().NoError(err)
	strike := s.struckBy(out)
	s.Require().NotNil(strike.Retaliation)
	rolls := strike.Retaliation.Result.FollowUps
	s.Require().Len(rolls, 1, "the retaliation's primary Dex save is not the follow-up")
	s.savesMatch(out.Saved, rolls...)
}
