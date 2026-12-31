// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const guidedCheckerID = "rogue-1"

type CheckPoseTestSuite struct {
	suite.Suite

	ctx    context.Context
	roller *scriptedRoller
}

func (s *CheckPoseTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.roller = &scriptedRoller{single: straightRoll}
}

// checker is a lone WIS 12 (+1) rogue, proficient in Perception (+3), with
// PROFICIENCYBonus 2 — arithmetic chosen so a offered 1d4 lands on a visibly
// different total from the straight roll.
func (s *CheckPoseTestSuite) checker(held ...status.Data) *character.Data {
	return &character.Data{
		ID:       guidedCheckerID,
		PlayerID: "player-1",
		Name:     "Fen",
		Level:    1,
		ClassID:  classes.Rogue,
		RaceID:   races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 14, abilities.CON: 12,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 10,
		},
		HitPoints:        9,
		MaxHitPoints:     9,
		ProficiencyBonus: 2,
		Skills:           map[skills.Skill]shared.ProficiencyLevel{skills.Perception: shared.Proficient},
		Statuses:         held,
	}
}

// guided is a Guidance die the cleric gave the checker.
func (s *CheckPoseTestSuite) guided() status.Data {
	return status.Data{ID: "guided", With: map[string]any{status.GiverHole: "cleric-1"}, Have: map[string]int{"die": 1}}
}

func (s *CheckPoseTestSuite) check(data *character.Data) (*CheckOutput, error) {
	return MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  data,
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Roller:     s.roller,
	})
}

// TestAPlainCheckerNeverPoses is the no-offer regression: nothing about
// ordinary checks changes when nobody holds a die.
func (s *CheckPoseTestSuite) TestAPlainCheckerNeverPoses() {
	out, err := s.check(s.checker())
	s.Require().NoError(err)

	s.Nil(out.Posed)
	s.Require().NotNil(out.Result)
	s.Equal(straightRoll+3, out.Result.Total, "WIS +1, proficiency +2")
	s.Require().NotNil(out.Calculation)
	s.Equal(out.Result.Total, out.Calculation.Total, "the sourced total agrees with the bare one")
}

// TestAGuidedCheckerPoses is the whole mechanism: the checker's own held die
// stops the check instead of finishing it.
func (s *CheckPoseTestSuite) TestAGuidedCheckerPoses() {
	out, err := s.check(s.checker(s.guided()))
	s.Require().NoError(err)

	s.Require().Nil(out.Result, "a posed check carries no result yet")
	s.Require().NotNil(out.Posed)
	s.Equal(guidedCheckerID, out.Posed.Ask.Audience)
	s.Equal(status.RefOf("guided").String(), out.Posed.Ask.Offer.Ref.String())
	s.Equal(straightRoll, out.Posed.Ask.Roll)
	s.Equal(straightRoll+3, out.Posed.Ask.Total, "the offer is against the pre-offer total")
	s.NotEmpty(out.Posed.Frozen)
}

// TestSpendingAppendsTheDieAndEndsTheCondition is the spend half: the die
// joins the total exactly once, and the reloaded condition reacts to its own
// die was taken.
func (s *CheckPoseTestSuite) TestSpendingAppendsTheDieAndEndsTheCondition() {
	posed, err := s.check(s.checker(s.guided()))
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed)

	dieRoller := &scriptedRoller{single: 2, pair: []int{2}}
	out, err := ResumeCheck(s.ctx, &CheckResumeInput{Game: rulebookGame(),
		Pause:     *posed.Posed,
		Answer:    Take(""),
		Character: s.checker(s.guided()),
		Roller:    dieRoller,
	})
	s.Require().NoError(err)

	s.Require().NotNil(out.Result)
	s.Equal(straightRoll, out.Result.Roll, "the frozen d20, not a re-roll")
	s.Equal(straightRoll+3+2, out.Result.Total, "the base total plus the offered face")
	s.False(out.Result.Success, "3+3+2=8 still misses DC 10 — the die helped without saving the roll")
	s.Require().NotNil(out.Calculation)
	s.Equal(out.Result.Total, out.Calculation.Total)
	s.Require().Len(out.Calculation.Components, 3, "d20, modifier, and the offered die")

	s.Require().NotNil(out.DirtyCharacter, "the spent condition's removal is a sheet change")
}

// TestKeepingLeavesTheDieUnspent is the decline half: nothing is rolled or
// published, so the frozen d20 stands alone and the condition survives for
// the checker's next check.
func (s *CheckPoseTestSuite) TestKeepingLeavesTheDieUnspent() {
	posed, err := s.check(s.checker(s.guided()))
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed)

	out, err := ResumeCheck(s.ctx, &CheckResumeInput{Game: rulebookGame(),
		Pause:     *posed.Posed,
		Answer:    Decline(),
		Character: s.checker(s.guided()),
	})
	s.Require().NoError(err)

	s.Require().NotNil(out.Result)
	s.Equal(straightRoll+3, out.Result.Total, "unchanged from the frozen total")
	s.Require().Len(out.Calculation.Components, 2, "no offered-die component was appended")
	s.Nil(out.DirtyCharacter, "declining touches nothing on the sheet")
}

// TestResumeRefusesABadAnswer pins the same refusals [Resume] pins, adapted
// to checks: no answer at all, and an option a choiceless offer never listed.
func (s *CheckPoseTestSuite) TestResumeRefusesABadAnswer() {
	posed, err := s.check(s.checker(s.guided()))
	s.Require().NoError(err)

	for _, answer := range []Answer{{}, Take("maybe")} {
		_, err = ResumeCheck(s.ctx, &CheckResumeInput{Game: rulebookGame(),
			Pause: *posed.Posed, Answer: answer, Character: s.checker(s.guided()),
		})
		s.Require().ErrorIs(err, ErrNotOffered)
	}
}

func (s *CheckPoseTestSuite) TestResumeRefusesGarbageFrozenBytes() {
	_, err := ResumeCheck(s.ctx, &CheckResumeInput{Game: rulebookGame(),
		Pause: Pause{Kind: PauseCheckRoll, Frozen: []byte("not json")}, Answer: Decline(), Character: s.checker(s.guided()),
	})
	s.Require().ErrorIs(err, ErrBadFrozen)
}

// TestResumeCheckRefusesAnyOtherMachine: ResumeCheck answers the one pause
// MakeCheck poses, and a strike's header — current version and all — is not
// that pause.
func (s *CheckPoseTestSuite) TestResumeCheckRefusesAnyOtherMachine() {
	posed, err := s.check(s.checker(s.guided()))
	s.Require().NoError(err)
	h, err := readFrozen(posed.Posed.Frozen)
	s.Require().NoError(err)
	foreign, err := writeFrozen("strike.post_roll", PauseCheckRoll, h.State)
	s.Require().NoError(err)
	pause := *posed.Posed
	pause.Frozen = foreign

	_, err = ResumeCheck(s.ctx, &CheckResumeInput{Game: rulebookGame(), Pause: pause, Answer: Decline(), Character: s.checker(s.guided())})
	s.Require().ErrorIs(err, ErrBadFrozen)
}

func (s *CheckPoseTestSuite) TestResumeRefusesTheWrongCheckersSheet() {
	posed, err := s.check(s.checker(s.guided()))
	s.Require().NoError(err)

	other := s.checker()
	other.ID = "somebody-else"
	_, err = ResumeCheck(s.ctx, &CheckResumeInput{Game: rulebookGame(),
		Pause: *posed.Posed, Answer: Decline(), Character: other,
	})
	s.Require().ErrorIs(err, ErrBadParticipant)
}

func TestCheckPoseSuite(t *testing.T) {
	suite.Run(t, new(CheckPoseTestSuite))
}

// TestASituationSurvivesAPause pins that a situational disadvantage on the
// frozen d20 stays recorded through a pause and the d20 is never rolled twice.
func (s *CheckPoseTestSuite) TestASituationSurvivesAPause() {
	roller := &scriptedRoller{single: straightRoll, pair: []int{18, 5}}
	posed, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  s.checker(s.guided()),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Imposed:    []dnd5eEvents.CheckModifierSource{situation("Watching and cheating at once", guidedCheckerID)},
		Roller:     roller,
	})
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed)
	s.Equal(5, posed.Posed.Ask.Roll, "the d20 was rolled at disadvantage")

	out, err := ResumeCheck(s.ctx, &CheckResumeInput{Game: rulebookGame(),
		Pause:     *posed.Posed,
		Answer:    Take(""),
		Character: s.checker(s.guided()),
		Roller:    &scriptedRoller{single: 2, pair: []int{2}},
	})
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	s.Equal(5, out.Result.Roll, "the frozen d20, not a re-roll")

	d20 := out.Calculation.Components[0].Dice
	s.Require().NotNil(d20)
	s.Equal([]int{18, 5}, d20.FinalRolls)
	s.Require().NotNil(d20.Keep)
	s.Equal(dnd5eEvents.KeepDisadvantage, d20.Keep.Rule)
	s.Require().Len(d20.Keep.Imposed, 1)
	s.Equal("Watching and cheating at once", d20.Keep.Imposed[0].Name)
}

// Door: MakeCheck that pauses, then ResumeCheck. Wearying gives the
// checker exhaustion as she rolls, before Guidance (no chooser) pauses the
// check: the paused output tells that giving on CheckOutput.Given, and the
// resume does not tell it again.
func (s *CheckPoseTestSuite) TestAPausedCheckTellsWhatItGaveBeforeThePause() {
	game, err := rulebookGame().WithShapes(map[string]json.RawMessage{"wearying": json.RawMessage(wearyingShape)})
	s.Require().NoError(err)
	held := []status.Data{{ID: "wearying"}, s.guided()}

	posed, err := MakeCheck(s.ctx, &CheckInput{Game: game,
		Character: s.checker(held...), Approaches: []encounter.CheckApproach{route(skills.Perception, 10)}, Roller: s.roller,
	})
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed, "Guidance pauses the check")
	s.Require().Len(posed.Given, 1, "the pause tells the exhaustion given before it")
	s.Equal(guidedCheckerID, posed.Given[0].RecipientID)
	s.Equal(exhaustionID, posed.Given[0].Address.Status)

	out, err := ResumeCheck(s.ctx, &CheckResumeInput{Game: game,
		Pause: *posed.Posed, Answer: Decline(), Character: posed.DirtyCharacter, Roller: s.roller,
	})
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	s.Empty(out.Given, "the resume does not tell it again")
}
