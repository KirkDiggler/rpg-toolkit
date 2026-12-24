// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
)

// CastStatusSuite covers a cast that gives statuses: by id with the numbers
// the description knows, a counterpart hole, what each option adds, and a
// spell attack's on-hit status.
type CastStatusSuite struct {
	suite.Suite
}

func TestCastStatusSuite(t *testing.T) { suite.Run(t, new(CastStatusSuite)) }

// command is a one-creature cast with three words, each written into the
// commanded status through WithByOption.
func (s *CastStatusSuite) command() actions.CastProfile {
	return actions.CastProfile{
		RangeFeet: 60, Target: actions.CastTargetOneCreature, MinTargets: 1, MaxTargets: 1,
		Options: []actions.CastOption{{ID: "approach", Label: "Approach"}, {ID: "flee", Label: "Flee"}},
		Effects: []actions.CastEffect{{
			Recipient: actions.CastRecipientTarget,
			Status:    &actions.StatusGiving{ID: "commanded", With: map[string]any{"turn_ends": 1}},
			WithByOption: map[string]map[string]any{
				"approach": {"word": "approach"}, "flee": {"word": "flee"},
			},
		}},
	}
}

func (s *CastStatusSuite) TestACastGivesAStatusWithWhatEachOptionAdds() {
	s.Require().NoError(s.command().Validate())
}

func (s *CastStatusSuite) TestAnOptionNotCoveredIsRefused() {
	profile := s.command()
	profile.Options = append(profile.Options, actions.CastOption{ID: "grovel", Label: "Grovel"})

	err := profile.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), `effect status "commanded" must say what each of the cast's options adds`)
}

func (s *CastStatusSuite) TestOptionsReadWithNoMenuAreRefused() {
	profile := s.command()
	profile.Options = nil

	err := profile.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), `effect status "commanded" reads options but the cast declares none`)
}

func (s *CastStatusSuite) TestAStatusAloneCarriesNoConditionWords() {
	for name, change := range map[string]func(*actions.CastEffect){
		"parameters":      func(e *actions.CastEffect) { e.Parameters = json.RawMessage(`{"turn_ends":1}`) },
		"save dc key":     func(e *actions.CastEffect) { e.SaveDCKey = "save_dc" },
		"option key":      func(e *actions.CastEffect) { e.OptionKey = "word" },
		"counterpart key": func(e *actions.CastEffect) { e.CounterpartKey = "caster_id" },
	} {
		profile := s.command()
		change(&profile.Effects[0])

		err := profile.Validate()

		s.Require().Error(err, name)
		s.Contains(err.Error(), "a status alone carries its numbers in its with", name)
	}
}

// commandBeside is command's effect as the root module gives it until its
// flip: the old condition with its bindings, and the status beside it.
func (s *CastStatusSuite) commandBeside() actions.CastProfile {
	profile := s.command()
	effect := &profile.Effects[0]
	effect.Ref = core.Ref{Module: "dnd5e", Type: "conditions", ID: "commanded"}
	effect.Parameters = json.RawMessage(`{"turn_ends":1}`)
	effect.CounterpartKey = "caster_id"
	effect.OptionKey = "word"
	return profile
}

func (s *CastStatusSuite) TestAStatusStandsBesideItsCondition() {
	s.Require().NoError(s.commandBeside().Validate())
}

func (s *CastStatusSuite) TestTheConditionBesideAStatusIsStillJudged() {
	profile := s.commandBeside()
	profile.Effects[0].Ref = core.Ref{Module: "dnd5e", Type: "features", ID: "commanded"}

	err := profile.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "condition ref must use dnd5e:conditions")
}

func (s *CastStatusSuite) TestTheCounterpartFillsAHoleTheWithLeavesOpen() {
	profile := actions.CastProfile{
		RangeFeet: 120, Target: actions.CastTargetOneCreature, MinTargets: 1, MaxTargets: 1,
		Effects: []actions.CastEffect{{
			Recipient: actions.CastRecipientCaster, CounterpartHole: "target",
			Status: &actions.StatusGiving{ID: "true_strike"},
		}},
	}
	s.Require().NoError(profile.Validate())

	profile.Effects[0].Status.With = map[string]any{"target": "goblin-1"}
	err := profile.Validate()
	s.Require().Error(err)
	s.Contains(err.Error(), `its with already fills "target", the counterpart's hole`)
}

func (s *CastStatusSuite) TestAConditionAloneHasNoCounterpartHole() {
	profile := s.commandBeside()
	profile.Effects[0].Status = nil
	profile.Effects[0].WithByOption = nil
	profile.Effects[0].CounterpartHole = "target"

	err := profile.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "only a status reads with_by_option or a counterpart hole")
}

func (s *CastStatusSuite) TestConcentrationIsGivenAndJudged() {
	profile := s.command()
	profile.Concentrating = &actions.StatusGiving{ID: "concentrating", With: map[string]any{"ability": "con"}}
	s.Require().NoError(profile.Validate())

	clone := profile.Clone()
	clone.Concentrating.With["ability"] = "wis"
	s.Equal("con", profile.Concentrating.With["ability"])

	profile.Concentrating.Rounds = 3
	err := profile.Validate()
	s.Require().Error(err)
	s.Contains(err.Error(), "cast concentrating is invalid")
}

func (s *CastStatusSuite) TestAWholeNumberReadsBackWhole() {
	giving := actions.StatusGiving{ID: "sanctuary", With: map[string]any{"caster_save_dc": 13, "half": 0.5}}

	raw, err := json.Marshal(giving)
	s.Require().NoError(err)
	var restored actions.StatusGiving
	s.Require().NoError(json.Unmarshal(raw, &restored))

	s.Equal(giving, restored)
}

func (s *CastStatusSuite) TestOnlyAStatusReadsWithByOption() {
	profile := s.commandBeside()
	profile.Effects[0].Status = nil

	err := profile.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "only a status reads with_by_option")
}

func (s *CastStatusSuite) TestACloneSharesNoStatusOrOption() {
	original := s.command()

	clone := original.Clone()
	clone.Effects[0].Status.With["turn_ends"] = 9
	clone.Effects[0].WithByOption["flee"]["word"] = "grovel"

	s.Equal(1, original.Effects[0].Status.With["turn_ends"])
	s.Equal("flee", original.Effects[0].WithByOption["flee"]["word"])
}

func (s *CastStatusSuite) TestAHitMayGiveAStatusAlone() {
	profile := actions.AttackProfile{
		Category:      actions.AttackCategorySpell,
		Delivery:      actions.AttackDelivery{Ranged: &actions.RangedDelivery{NormalFeet: 120, LongFeet: 120}},
		Damage:        []damage.Damage{{Dice: "4d6", Type: damage.Radiant}},
		OnHitStatuses: []actions.StatusGiving{{ID: "guiding_bolt"}},
	}
	s.Require().NoError(profile.Validate())

	clone := profile.Clone()
	clone.OnHitStatuses[0].ID = "changed"
	s.Equal("guiding_bolt", profile.OnHitStatuses[0].ID)

	profile.OnHitStatuses[0].ID = ""
	err := profile.Validate()
	s.Require().Error(err)
	s.Contains(err.Error(), "on-hit status 0 is invalid: effect status is invalid: it names no id")
}

func (s *CastStatusSuite) TestAStatusEffectRoundTripsWithNoRef() {
	original := s.command()

	raw, err := json.Marshal(original)
	s.Require().NoError(err)
	s.NotContains(string(raw), `"ref"`, "a status effect names no condition on the wire")
	var restored actions.CastProfile
	s.Require().NoError(json.Unmarshal(raw, &restored))

	s.Require().NoError(restored.Validate())
	s.Equal("commanded", restored.Effects[0].Status.ID)
	s.Equal("flee", restored.Effects[0].WithByOption["flee"]["word"])
}

func (s *CastStatusSuite) TestARulebookStatusStandsBesideItsConditionOnTheUser() {
	effect := actions.EffectProfile{
		To:        actions.EffectSelf,
		Condition: &actions.ConditionApplication{Ref: core.Ref{Module: "dnd5e", Type: "conditions", ID: "raging"}},
		Status:    &actions.StatusGiving{ID: "raging", With: map[string]any{"damage_bonus": 2}},
	}
	s.Require().NoError(effect.Validate())

	effect.Status.Rounds = 10
	err := effect.Validate()
	s.Require().Error(err, "the status beside is still judged")
	s.Contains(err.Error(), "a rulebook status counts its own rounds")

	effect.Status.Rounds = 0
	effect.To = actions.EffectOther
	err = effect.Validate()
	s.Require().Error(err, "the condition beside still lands only on its user")
	s.Contains(err.Error(), "is for a status only")
}
