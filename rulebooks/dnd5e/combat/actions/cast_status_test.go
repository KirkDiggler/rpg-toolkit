// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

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

func (s *CastStatusSuite) TestAnEffectThatGivesNoStatusIsRefused() {
	profile := s.command()
	profile.Effects[0].Status = nil
	profile.Effects[0].WithByOption = nil

	err := profile.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "cast effect 0 is invalid: effect gives no status")
}

func (s *CastStatusSuite) TestAConditionsWordsOnAnEffectDoNotRead() {
	for _, word := range []string{
		`"ref":{"module":"dnd5e","type":"conditions","id":"commanded"}`,
		`"parameters":{"turn_ends":1}`, `"save_dc_key":"save_dc"`,
		`"option_key":"word"`, `"counterpart_key":"caster_id"`,
	} {
		raw := `{"range_feet":60,"target":"one_creature","effects":[{"recipient":"target",` +
			`"status":{"id":"commanded"},` + word + `}]}`
		var profile actions.CastProfile

		err := json.Unmarshal([]byte(raw), &profile)

		s.Require().Error(err, word)
		s.Contains(err.Error(), "unknown", word)
	}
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
