// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// CastAffectsSuite holds who a cast lands on among its recipients
// ([actions.CastAffects], rpg-project#1949): the creature types it
// affects (Turn Undead's undead; Turn the Unholy's fiends and undead) and
// the senses by which a recipient must perceive the caster, any one
// enough (Turn Undead's "can see or hear"; Vicious Mockery's "can hear").
type CastAffectsSuite struct{ suite.Suite }

func TestCastAffectsSuite(t *testing.T) { suite.Run(t, new(CastAffectsSuite)) }

// turning is Turn Undead's shape: a 30-foot burst around the caster, a
// Wisdom save, and the turned status on a failure, affecting undead that
// see or hear her.
func turning(mutate func(*actions.CastProfile)) actions.CastProfile {
	p := actions.CastProfile{
		RangeFeet: 30, Target: actions.CastTargetArea,
		Area: &actions.CastArea{
			Footprint: actions.Footprint{Shape: actions.AreaRadius, SizeFeet: 30, Origin: actions.AreaOriginCaster},
			Catches:   actions.AreaCatchesOthers,
		},
		Save:    &saves.SaveGate{Abilities: []abilities.Ability{abilities.WIS}, DC: saves.DCStatic(13), OnSuccess: saves.Negated, Recurrence: saves.RecurrenceNone},
		Effects: []actions.CastEffect{{Recipient: actions.CastRecipientTarget, Status: &actions.StatusGiving{ID: "turned"}}},
		Affects: &actions.CastAffects{
			CreatureTypes:   []string{"undead"},
			PerceivesCaster: []actions.Sense{actions.SenseSight, actions.SenseHearing},
		},
	}
	if mutate != nil {
		mutate(&p)
	}
	return p
}

// Catches Turn Undead's shape refused, or its affects lost on the wire or
// shared by a clone: it validates, survives JSON, and its clone is its
// own.
func (s *CastAffectsSuite) TestTurnUndeadsShapeIsSayable() {
	p := turning(nil)
	s.Require().NoError(p.Validate())
	encoded, err := json.Marshal(p)
	s.Require().NoError(err)
	s.Contains(string(encoded), `"affects":{"creature_types":["undead"],"perceives_caster":["sight","hearing"]}`)
	var back actions.CastProfile
	s.Require().NoError(json.Unmarshal(encoded, &back))
	s.Equal(p, back)
	clone := p.Clone()
	clone.Affects.CreatureTypes[0] = "fiend"
	clone.Affects.PerceivesCaster[0] = actions.SenseHearing
	s.Equal("undead", p.Affects.CreatureTypes[0])
	s.Equal(actions.SenseSight, p.Affects.PerceivesCaster[0])
}

// Catches a named-target cast unable to say it: Vicious Mockery's one
// creature that must hear the caster validates, and so does healing that
// affects only some types.
func (s *CastAffectsSuite) TestANamedTargetMayCarryIt() {
	mockery := actions.CastProfile{
		RangeFeet: 60, Target: actions.CastTargetOneCreature, MinTargets: 1, MaxTargets: 1,
		Save:    &saves.SaveGate{Abilities: []abilities.Ability{abilities.WIS}, DC: saves.DCStatic(13), OnSuccess: saves.Negated, Recurrence: saves.RecurrenceNone},
		Effects: []actions.CastEffect{{Recipient: actions.CastRecipientTarget, Status: &actions.StatusGiving{ID: "mocked"}}},
		Affects: &actions.CastAffects{PerceivesCaster: []actions.Sense{actions.SenseHearing}},
	}
	s.NoError(mockery.Validate())
	mending := actions.CastProfile{
		RangeFeet: 5, Target: actions.CastTargetTouch, MinTargets: 1, MaxTargets: 1,
		Healing: &healing.Declaration{Dice: "1d8"},
		Affects: &actions.CastAffects{CreatureTypes: []string{"construct"}},
	}
	s.NoError(mending.Validate())
}

// Catches an affects that says nothing, or something no resolver can read:
// an empty one, an empty or repeated type, a type written with capitals or
// spaces, an unknown or repeated sense; and on a cast that opens a place
// or makes an attack, whose recipients it cannot narrow.
func (s *CastAffectsSuite) TestItRefusesWhatItCannotMean() {
	for name, mutate := range map[string]func(*actions.CastProfile){
		"empty":         func(p *actions.CastProfile) { p.Affects = &actions.CastAffects{} },
		"empty type":    func(p *actions.CastProfile) { p.Affects.CreatureTypes = []string{""} },
		"repeated type": func(p *actions.CastProfile) { p.Affects.CreatureTypes = []string{"undead", "undead"} },
		"capital type":  func(p *actions.CastProfile) { p.Affects.CreatureTypes = []string{"Undead"} },
		"spaced type":   func(p *actions.CastProfile) { p.Affects.CreatureTypes = []string{"un dead"} },
		"unknown sense": func(p *actions.CastProfile) { p.Affects.PerceivesCaster = []actions.Sense{"smell"} },
		"repeated sense": func(p *actions.CastProfile) {
			p.Affects.PerceivesCaster = []actions.Sense{actions.SenseSight, actions.SenseSight}
		},
	} {
		s.Error(turning(mutate).Validate(), name)
	}
	attack := actions.CastProfile{
		RangeFeet: 120, Target: actions.CastTargetOneCreature, MinTargets: 1, MaxTargets: 1,
		Attack:  &actions.AttackProfile{Category: actions.AttackCategorySpell},
		Affects: &actions.CastAffects{CreatureTypes: []string{"undead"}},
	}
	s.ErrorContains(attack.Validate(), "must carry only its attack")
	s.Require().NoError(placeProfile(nil).Validate())
	place := placeProfile(func(p *actions.CastProfile) { p.Affects = &actions.CastAffects{CreatureTypes: []string{"undead"}} })
	s.ErrorContains(place.Validate(), "opens a place", "what a place does is its status's")
}
