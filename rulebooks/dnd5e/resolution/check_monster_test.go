// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

const guardID = "guard-1"

type MonsterCheckTestSuite struct {
	suite.Suite

	ctx    context.Context
	roller *scriptedRoller
}

func TestMonsterCheckSuite(t *testing.T) { suite.Run(t, new(MonsterCheckTestSuite)) }

func (s *MonsterCheckTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.roller = &scriptedRoller{single: straightRoll, pair: []int{straightRoll, advantageRoll}}
}

// guard is a human base with WIS 14 (+2) and CHA 12 (+1), trained in
// Perception and Deception, at proficiency 2.
func (s *MonsterCheckTestSuite) guard(conds ...json.RawMessage) *monster.Data {
	m, err := monster.FromTemplate(&monster.FromTemplateInput{
		ID:  guardID,
		Ref: &core.Ref{Module: "test", Type: "monsters", ID: "guard"},
		Template: monster.Template{
			Base:      refs.Monsters.Human(),
			Abilities: map[abilities.Ability]int{abilities.WIS: 14, abilities.CHA: 12},
			Skills:    []skills.Skill{skills.Perception, skills.Deception},
			Actions:   []weapons.WeaponID{weapons.Mace},
		},
		Base: monsters.Human,
	})
	s.Require().NoError(err)
	data := m.ToData()
	data.Conditions = append(data.Conditions, conds...)
	return data
}

func (s *MonsterCheckTestSuite) check(data *monster.Data, approach encounter.CheckApproach) (*CheckOutput, error) {
	return MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Monster:    data,
		Approaches: []encounter.CheckApproach{approach},
		Roller:     s.roller,
	})
}

func (s *MonsterCheckTestSuite) TestAMonsterChecksWithItsStatBlock() {
	out, err := s.check(s.guard(), route(skills.Perception, 5))
	s.Require().NoError(err)

	s.Equal(straightRoll, out.Result.Roll)
	s.Equal(7, out.Result.Total, "3 + WIS 2 + trained 2")
	s.True(out.Result.Success)
	s.Equal("perception", out.Applied.Ability)
	s.Equal("1d20", dieOf(s.T(), out.Calculation).Notation)
}

func (s *MonsterCheckTestSuite) TestAMonsterUntrainedRollsTheAbilityAlone() {
	out, err := s.check(s.guard(), route(skills.Persuasion, 5))
	s.Require().NoError(err)

	s.Equal(4, out.Result.Total, "3 + CHA 1, no plus and no penalty")
	s.Nil(keepOf(s.T(), out.Calculation), "no untrained source anywhere")
	s.Equal("1d20", dieOf(s.T(), out.Calculation).Notation)
}

func (s *MonsterCheckTestSuite) TestTheRollNamesTheMonster() {
	out, err := s.check(s.guard(), route(skills.Perception, 5))
	s.Require().NoError(err)

	d20 := out.Calculation.Components[0]
	s.Equal(guardID, d20.Source.SourceID)
	s.Equal("Perception", d20.Source.Name)
}

func (s *MonsterCheckTestSuite) TestAMonstersOwnConditionReachesItsCheck() {
	raging, err := ragingForTest(s.T(), guardID).ToJSON()
	s.Require().NoError(err)

	out, err := s.check(s.guard(raging), route(skills.Athletics, 10))
	s.Require().NoError(err)

	keep := keepOf(s.T(), out.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepAdvantage, keep.Rule)
	s.Require().Len(keep.Granted, 1)
	s.Equal("Raging", keep.Granted[0].Name)
	s.Equal(advantageRoll, out.Result.Roll)
}

func (s *MonsterCheckTestSuite) TestTheSituationReachesAMonstersCheck() {
	out, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Monster:    s.guard(),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 5)},
		Imposed:    []dnd5eEvents.CheckModifierSource{situation("Watching and cheating at once", guardID)},
		Roller:     s.roller,
	})
	s.Require().NoError(err)

	keep := keepOf(s.T(), out.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepDisadvantage, keep.Rule)
	s.Equal("2d20", dieOf(s.T(), out.Calculation).Notation)
	s.Require().Len(keep.Imposed, 1)
	s.Equal("Watching and cheating at once", keep.Imposed[0].Name)
}

// failingRoller fails the test on any roll.
type failingRoller struct{ t *testing.T }

func (r failingRoller) Roll(context.Context, int) (int, error) {
	r.t.Fatal("a refused check rolled a die")
	return 0, nil
}

func (r failingRoller) RollN(context.Context, int, int) ([]int, error) {
	r.t.Fatal("a refused check rolled dice")
	return nil, nil
}

func (s *MonsterCheckTestSuite) TestBothCheckersAtOnceIsRefused() {
	out, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  (&CheckTestSuite{}).seeker(),
		Monster:    s.guard(),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 5)},
		Roller:     failingRoller{s.T()},
	})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.Nil(out)
}

func (s *MonsterCheckTestSuite) TestNoCheckerIsRefused() {
	out, err := MakeCheck(s.ctx, &CheckInput{Game: rulebookGame(),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 5)},
		Roller:     failingRoller{s.T()},
	})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.Nil(out)
}

func (s *MonsterCheckTestSuite) TestAMonsterIsNeverPosed() {
	condition, err := conditions.NewGuidedCondition(conditions.NewGuidedConditionInput{
		MemberID: guardID, SourceID: "cleric-1", SourceRef: refs.Spells.Guidance(),
	})
	s.Require().NoError(err)
	guided, err := condition.ToJSON()
	s.Require().NoError(err)

	inner := events.NewEventBus()
	out, err := makeCheckOn(s.ctx, &CheckInput{Game: rulebookGame(),
		Monster:    s.guard(guided),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 5)},
		Roller:     s.roller,
	}, newSurface(inner))
	s.Require().ErrorIs(err, ErrNotOffered)
	s.Contains(err.Error(), guardID)
	s.Nil(out)

	// The guard's Guidance answered this chain while the check ran; if the
	// refusal had not torn the bus down, it would answer again here.
	event := &dnd5eEvents.PostCheckRollOfferEvent{CheckerID: guardID, Roll: straightRoll, Total: 7}
	chain := events.NewStagedChain[*dnd5eEvents.PostCheckRollOfferEvent](combat.ModifierStages)
	modified, err := dnd5eEvents.PostCheckRollOfferChain.On(inner).PublishWithChain(s.ctx, event, chain)
	s.Require().NoError(err)
	folded, err := modified.Execute(s.ctx, event)
	s.Require().NoError(err)
	s.Empty(folded.Offers, "nothing is left on the bus")
}

// No fixture makes a monster checker's sheet dirty: the only condition that
// changes a sheet on a check is Guidance, which a monster is never offered.
// So this pins the untouched case: a check that changes nothing returns no
// sheet, and a monster checker never fills DirtyCharacter.
func (s *MonsterCheckTestSuite) TestAMonsterCheckerThatChangedNothingReturnsNoSheet() {
	raging, err := ragingForTest(s.T(), guardID).ToJSON()
	s.Require().NoError(err)

	out, err := s.check(s.guard(raging), route(skills.Athletics, 10))
	s.Require().NoError(err)

	s.Nil(out.DirtyCharacter, "the checker is a monster")
	s.Empty(out.DirtyCharacters)
	s.Empty(out.DirtyMonsters, "nothing on the guard's sheet changed")
}
