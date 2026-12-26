// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"
)

// RollOriginSuite holds the act stream's roll to the composition's record:
// a source that came from a held status names the status as its ref and,
// beside it, where the status came from as two strings (the kind and the
// id), on every part of the roll a source can stand on.
type RollOriginSuite struct {
	suite.Suite
}

func TestRollOriginSuite(t *testing.T) { suite.Run(t, new(RollOriginSuite)) }

// TestEveryRollPartCarriesItsSourcesOrigin: Bless's d4 (a term), a
// flat-bonus status (a modifier) and a helped advantage (an influence)
// each carry their origin; the weapon die, which came from no status,
// carries none.
func (s *RollOriginSuite) TestEveryRollPartCarriesItsSourcesOrigin() {
	calc := json.RawMessage(`{"components":[` +
		`{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword","source_id":"bob"},"dice":{"notation":"2d20","die_size":20,"original_rolls":[7,15],"final_rolls":[7,15],"kept_indices":[1],` +
		`"keep":{"rule":"advantage","granted":[{"ref":"dnd5e:statuses:helped","name":"Helped","source_id":"carol","origin":"member:carol"}]},"subtotal":15}},` +
		`{"source":{"ref":"dnd5e:statuses:blessed","name":"Blessed","source_id":"carol","origin":"ref:dnd5e:spells:bless"},"dice":{"notation":"1d4","die_size":4,"original_rolls":[4],"final_rolls":[4],"subtotal":4}},` +
		`{"source":{"ref":"dnd5e:statuses:shrine_favor","name":"Shrine Favor","origin":"place:shrine"},"modifier":1}],"total":20}`)

	roll, err := rollOf(calc, nil, 20, nil, nil)
	s.Require().NoError(err)

	s.Require().Len(roll.Terms, 2)
	s.Empty(roll.Terms[0].OriginKind, "the weapon die came from no status")
	s.Empty(roll.Terms[0].OriginID)
	s.Equal("dnd5e:statuses:blessed", roll.Terms[1].SourceRef, "the source is the status")
	s.Equal("ref", roll.Terms[1].OriginKind, "and beside it where the status came from")
	s.Equal("dnd5e:spells:bless", roll.Terms[1].OriginID)

	s.Require().Len(roll.Modifiers, 1)
	s.Equal("place", roll.Modifiers[0].OriginKind)
	s.Equal("shrine", roll.Modifiers[0].OriginID)

	s.Require().Len(roll.Influences, 1)
	s.Equal(InfluenceAdvantage, roll.Influences[0].Kind)
	s.Equal("member", roll.Influences[0].OriginKind)
	s.Equal("carol", roll.Influences[0].OriginID)
}

// TestARollWithABadOriginIsNoRoll: a recorded source whose origin is not an
// origin's text makes the calculation unreadable, so no roll is told.
func (s *RollOriginSuite) TestARollWithABadOriginIsNoRoll() {
	calc := json.RawMessage(`{"components":[` +
		`{"source":{"ref":"dnd5e:statuses:shrine_favor","name":"Shrine Favor","origin":"altar"},"modifier":1}],"total":1}`)

	_, err := rollOf(calc, nil, 1, nil, nil)
	s.ErrorIs(err, errCalculation)
}
