// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/internal/notinplay"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FlurryWholeTurnSuite plays a monk's whole Flurry of Blows turn with
// Flurry taken off the not-in-play list for the test only
// ([notinplay.Unlist]), so the flip (rpg-project#2060) is proven before it
// is made: everything below is what the sheet does the day Flurry leaves the
// list, through the doors resolution will use.
type FlurryWholeTurnSuite struct {
	suite.Suite
	ctx context.Context
}

func TestFlurryWholeTurnSuite(t *testing.T) { suite.Run(t, new(FlurryWholeTurnSuite)) }

func (s *FlurryWholeTurnSuite) SetupTest() {
	s.ctx = context.Background()
	s.T().Cleanup(notinplay.Unlist(refs.Features.FlurryOfBlows().ID))
}

// monkAt is a monk created through the draft and advanced to level, taking
// the Way of the Open Hand when level 3 asks for a tradition, then saved
// and loaded wearing armour when armoured.
func (s *FlurryWholeTurnSuite) monkAt(level int, armoured bool) *Character {
	char, err := levelOneDraftOf(s.T(), classes.Monk).ToCharacter(s.ctx, "flurry-monk", events.NewEventBus())
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(level)
	for char.GetLevel() < level {
		var answers []choices.ChoiceData
		if char.NextLevelRequirements().Subclass != nil {
			answers = append(answers, monasticTradition(classes.OpenHand))
		}
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage, Choices: answers})
		s.Require().NoError(err)
	}
	if armoured {
		data := mustToData(s.T(), char)
		data.Inventory = append(data.Inventory, InventoryItemData{Type: shared.EquipmentTypeArmor, ID: armor.Leather, Quantity: 1})
		if data.EquipmentSlots == nil {
			data.EquipmentSlots = EquipmentSlots{}
		}
		data.EquipmentSlots[SlotArmor] = armor.Leather
		char, err = Load(s.ctx, data)
		s.Require().NoError(err)
	}
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	return char
}

// press is char pressing Flurry of Blows from its sheet.
func (s *FlurryWholeTurnSuite) press(char *Character) *ActivateAbilityOutput {
	out, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.FlurryOfBlows()})
	s.Require().NoError(err)
	return out
}

// takeTheAttackAction pays one swing's price, the Attack action and its
// first strike, as resolution pays it.
func (s *FlurryWholeTurnSuite) takeTheAttackAction(char *Character) {
	swing, err := CostOfSwing(char)
	s.Require().NoError(err)
	s.Require().NoError(combat.Pay(char, swing))
}

// flurryRow is the flurry strike's row of the capacity table.
func (s *FlurryWholeTurnSuite) flurryRow(char *Character) (AttackCapacityRow, bool) {
	rows, err := char.AttackCapacityRows()
	s.Require().NoError(err)
	for _, row := range rows {
		if row.Capacity == combat.CapacityFlurryStrike {
			return row, true
		}
	}
	return AttackCapacityRow{}, false
}

// The whole turn, at monk 2 and 3: pressed before the Attack action it is
// refused in true words and spends nothing; after it, it spends 1 ki and the
// bonus action and banks two flurry strikes; each strike is the table's
// flurry row, the unarmed strike, paid at the gate and rolling the Martial
// Arts die; the third is refused "no flurry strike left"; the turn's end
// takes the bank and the record, and the next turn starts with neither.
func (s *FlurryWholeTurnSuite) TestAMonksWholeFlurryTurn() {
	for _, level := range []int{2, 3} {
		s.Run(fmt.Sprintf("monk %d", level), func() {
			char := s.monkAt(level, false)

			ki := heldPool(char, resources.Ki).Have
			s.Equal(level, ki, "a monk holds its level in ki")
			early := s.press(char)
			s.False(early.Success)
			s.Equal("Flurry of Blows comes right after you take the Attack action this turn", early.Error)
			s.Equal(ki, heldPool(char, resources.Ki).Have)
			s.Equal(1, char.SlotsLeft(coreCombat.ActionBonus))

			s.takeTheAttackAction(char)
			s.Equal(1, char.CapacityLeft(combat.CapacityAttackActionTaken))
			out := s.press(char)
			s.Require().True(out.Success, out.Error)
			s.Equal(ki-1, heldPool(char, resources.Ki).Have, "1 ki")
			s.Zero(char.SlotsLeft(coreCombat.ActionBonus), "the bonus action")
			s.Equal(2, char.CapacityLeft(combat.CapacityFlurryStrike), "two strikes banked")

			for strike := 1; strike <= 2; strike++ {
				row, ok := s.flurryRow(char)
				s.Require().True(ok, "strike %d has its row", strike)
				s.Require().NoError(row.Definition.Validate())
				spent, err := row.Definition.SpentCapacity()
				s.Require().NoError(err)
				s.Equal(combat.CapacityFlurryStrike, spent)
				s.Require().NoError(combat.Pay(char, row.Definition.Cost), "strike %d", strike)
				s.Equal("1d4", s.martialArtsDie(char), "strike %d rolls the Martial Arts die", strike)
			}
			s.Zero(char.CapacityLeft(combat.CapacityFlurryStrike))
			price, err := CostOfFlurryStrike(char)
			s.Require().NoError(err)
			s.EqualError(combat.Pay(char, price), "no flurry strike left")

			_, err = char.EndTurn(s.ctx, &EndTurnInput{})
			s.Require().NoError(err)
			_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 2, Speed: 30})
			s.Require().NoError(err)
			s.Zero(char.CapacityLeft(combat.CapacityFlurryStrike), "the next turn starts with no strikes")
			s.Zero(char.CapacityLeft(combat.CapacityAttackActionTaken), "nor the Attack action's record")
			again := s.press(char)
			s.False(again.Success, "a new turn needs its own Attack action")
		})
	}
}

// A monk in armour banks no Martial Arts bonus attack when it takes the
// Attack action, and may still press: the press reads that the Attack
// action was taken (rpg-toolkit#3239's review), not the Martial Arts bank.
func (s *FlurryWholeTurnSuite) TestAnArmouredMonkFlurriesAfterTheAttackAction() {
	char := s.monkAt(2, true)

	s.takeTheAttackAction(char)

	s.Zero(char.CapacityLeft(combat.CapacityMartialArtsBonusAttack), "armour banks no Martial Arts bonus attack")
	out := s.press(char)
	s.Require().True(out.Success, out.Error)
	s.Equal(2, char.CapacityLeft(combat.CapacityFlurryStrike))
}

// martialArtsDie is the dice a flurry strike rolls on its primary damage: the
// unarmed strike read through the holder's statuses, as resolution reads it.
func (s *FlurryWholeTurnSuite) martialArtsDie(char *Character) string {
	held, err := status.RulebookGame().LoadHeld(char.Statuses())
	s.Require().NoError(err)
	uses, err := status.ReadWield(held, status.WieldFacts{Slot: string(SlotMainHand), Unarmed: true}, char.Numbers())
	s.Require().NoError(err)
	use, err := status.UseOf(uses)
	s.Require().NoError(err)
	dice, err := use.DamageDice("1d1")
	s.Require().NoError(err)
	return dice
}
