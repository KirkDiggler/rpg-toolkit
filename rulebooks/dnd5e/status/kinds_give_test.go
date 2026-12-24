// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GiveSuite is the bench's give_test.go: statuses written with holes,
// filled at a giving.
type GiveSuite struct {
	suite.Suite
	game *status.Game
}

func TestGiveSuite(t *testing.T) { suite.Run(t, new(GiveSuite)) }

func (s *GiveSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Site: map[string]json.RawMessage{
		"armor of agathys": json.RawMessage(benchArmorOfAgathysTemplate),
		"rage damage":      json.RawMessage(benchRageDamageTemplate),
		"sneak attack":     json.RawMessage(benchSneakAttackTemplate),
	}})
	s.Require().NoError(err)
	s.game = g
}

// Whoever casts armor of agathys works the numbers out and gives them.
func (s *GiveSuite) TestArmorOfAgathysBySlot() {
	clawed := effects.Event{Subject: status.Damaged, Facts: facts{status.FacetReach: status.Melee}, Numbers: map[string]int{"damage": 1}}
	for slot := 1; slot <= 3; slot++ {
		spell := given(s.T(), s.game, "armor of agathys", map[string]any{"ward": 5 * slot, "cold": 5 * slot})
		s.Equal(5*slot, spell.Resources["ward"].Have, "slot %d: ward", slot)
		s.Equal([]status.DealDamage{{Amount: 5 * slot, Type: status.Cold, To: "attacker"}},
			status.Of[status.DealDamage](asked(status.Held{spell}, clawed)), "slot %d: back at the attacker", slot)
	}
}

// Rage's damage and sneak attack's dice grow by level, as holes.
func (s *GiveSuite) TestNumbersThatGrowByLevel() {
	swing := event(status.Damage, facts{status.FacetReach: status.Melee, status.FacetAbility: status.Str})
	for _, bonus := range []int{2, 3, 4} {
		rage := given(s.T(), s.game, "rage damage", map[string]any{"rage_damage": bonus})
		s.Equal(bonus, bonusAmount(asked(status.Held{rage}, swing)), "rage given +%d", bonus)
	}

	stab := event(status.Damage, facts{status.FacetFinesse: status.Yes, status.FacetMode: status.ModeAdvantage})
	sneak := given(s.T(), s.game, "sneak attack", map[string]any{"dice": "2d6"})
	s.Equal([]string{"2d6"}, bonusDice(asked(status.Held{sneak}, stab)))
}

// A giving names the status by its id and remembers what filled it.
func (s *GiveSuite) TestAGivingIsNamed() {
	with := map[string]any{"dice": "2d6"}
	sneak := given(s.T(), s.game, "sneak attack", with)
	s.Equal("sneak attack", sneak.Name)
	s.Equal(with, sneak.Given)
	s.Empty(sneak.Link)
}

func (s *GiveSuite) TestRefusals() {
	_, err := s.game.Give(&status.GiveInput{ID: "armor of agathys", With: map[string]any{"ward": 5}})
	s.EqualError(err, `armor of agathys: nothing given for "$cold"`, "given no cold")

	_, err = s.game.Give(&status.GiveInput{ID: "armor of agathys", With: map[string]any{"ward": "lots", "cold": 5}})
	s.Require().Error(err, "given a word for a number")
	s.Contains(err.Error(), "armor of agathys: decode status: json: cannot unmarshal string into Go struct field")
	s.Contains(err.Error(), "resources.ward.max of type int")

	_, err = s.game.Give(&status.GiveInput{ID: "mage armor"})
	s.EqualError(err, `no status called "mage armor"`)

	_, err = s.game.Give(nil)
	s.Require().Error(err)
}
