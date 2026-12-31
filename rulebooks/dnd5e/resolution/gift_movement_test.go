// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A description that is only its price may bank capacity
// (rpg-project#1986): Step of the Wind's Dash spends a ki point and a bonus
// action and banks the monk's speed in movement. The door pays and banks in
// one combat.Pay; the gift machine checks the payment banks exactly what the
// description says, and reports it.

// dashWords is what the monk's Dash reports.
const dashWords = "30 feet of movement"

// dashOption is Step of the Wind's Dash, compiled from monk's sheet.
func (s *ActivateStatusTestSuite) dashOption(monk *character.Data) *combatActions.Definition {
	sheet, err := character.Load(s.ctx, monk)
	s.Require().NoError(err)
	option, err := sheet.AbilityOptionDefinition(&character.AbilityOptionInput{
		Ref: *refs.Features.StepOfTheWind(), Option: "dash",
	})
	s.Require().NoError(err)
	s.Require().True(option.Definition.OnlyItsPrice(), "the Dash is only its price")
	return option.Definition
}

// payDash resolves the monk's Dash at the door with payment as its price,
// on her first turn at speed 30.
func (s *ActivateStatusTestSuite) payDash(monk *character.Data, payment *combat.SpendProfile) (*Output, error) {
	machine, err := NewAction(&ActionInput{Definition: *s.dashOption(monk), AttackerID: heroID})
	s.Require().NoError(err)
	cost := &Cost{PayerID: heroID, Profile: payment, Turn: &Turn{Number: 1, Speed: 30}}
	return s.resolve(machine, dice.NewRoller(), cost, s.scene(monk)...)
}

// movementOf is the movement the sheet out wrote back for the hero has.
func movementOf(out *Output) int {
	return dirty(out, heroID).ActionEconomy.MovementRemaining
}

// TestAGiftThatBanksMovementReportsIt: the monk's Dash, paid with its own
// cost, spends the ki point and the bonus action, banks 30 feet on top of
// her turn's 30, and reports "30 feet of movement" as one capacity-granted
// effect naming her.
func (s *ActivateStatusTestSuite) TestAGiftThatBanksMovementReportsIt() {
	monk := s.fixtures.monk(2)
	out, err := s.payDash(monk, s.dashOption(monk).Cost)
	s.Require().NoError(err)

	paid := dirty(out, heroID)
	s.Equal(1, paid.Resources[resources.Ki].Current, "the ki point is spent")
	s.Equal(0, paid.ActionEconomy.BonusActionsRemaining, "and the bonus action")
	s.Equal(60, movementOf(out), "her turn's 30 and the Dash's 30")
	outcome, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok, "an ActivationOutcome, not %T", out.Outcome)
	s.Equal(refs.Features.StepOfTheWind().String(), outcome.Ability)
	s.Equal(dashWords, outcome.GrantedCapacity)
	s.Equal([]ActivationEffect{{Kind: EffectCapacityGranted, TargetID: heroID, Description: dashWords}}, outcome.Effects)
}

// dashPaidWith is the Dash's own cost with its banked capacity, its one
// speed of movement, replaced by grants in feet (nil: banks nothing).
func (s *ActivateStatusTestSuite) dashPaidWith(monk *character.Data, grants map[combat.CapacityType]int) *combat.SpendProfile {
	own := s.dashOption(monk).Cost
	payment := *own
	payment.Slots = maps.Clone(own.Slots)
	payment.Pools = maps.Clone(own.Pools)
	payment.Grants = grants
	payment.GrantsInSpeeds = nil
	return &payment
}

// refusedUnpaid asserts payment for the monk's Dash is refused as a bad
// action before anything is paid: her ki, bonus action and movement are
// as they were.
func (s *ActivateStatusTestSuite) refusedUnpaid(payment *combat.SpendProfile) {
	monk := s.fixtures.monk(2)
	monk.ActionEconomy.MovementRemaining = 30
	out, err := s.payDash(monk, payment)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), "movement", "the part that differs")
	s.Nil(out, "nothing comes back to save")
	s.Equal(2, monk.Resources[resources.Ki].Current, "the ki is not spent")
	s.Equal(1, monk.ActionEconomy.BonusActionsRemaining, "nor the bonus action")
	s.Equal(30, monk.ActionEconomy.MovementRemaining, "and nothing is banked")
}

// TestAGiftPaymentWithoutItsMovementIsRefused: the Dash's cost with its
// movement grant removed would spend the ki and bank nothing while the
// Dash reports 30 feet. It is refused, nothing paid.
func (s *ActivateStatusTestSuite) TestAGiftPaymentWithoutItsMovementIsRefused() {
	s.refusedUnpaid(s.dashPaidWith(s.fixtures.monk(2), nil))
}

// TestAGiftPaymentBankingOtherCapacityIsRefused: a payment banking 60 feet
// where the Dash banks 30 would leave her 90 while it reports 30. It is
// refused, nothing paid; so is a payment banking an attack beside the 30.
func (s *ActivateStatusTestSuite) TestAGiftPaymentBankingOtherCapacityIsRefused() {
	s.refusedUnpaid(s.dashPaidWith(s.fixtures.monk(2), map[combat.CapacityType]int{combat.CapacityMovement: 60}))
	s.refusedUnpaid(s.dashPaidWith(s.fixtures.monk(2), map[combat.CapacityType]int{
		combat.CapacityMovement: 30, combat.CapacityAttack: 1,
	}))
}

// TestActionSurgeGiftIsUnchanged: Action Surge, a gift of a slot with no
// banked capacity, still reports "1 action" as one capacity-granted effect,
// and a payment that also banks movement is refused.
func (s *ActivationTestSuite) TestActionSurgeGiftIsUnchanged() {
	data := s.surgeFighter()
	definition := s.actionSurgeDescription(data)
	s.Require().Empty(definition.Cost.Grants, "Action Surge banks nothing")

	machine, err := NewAction(&ActionInput{Definition: *definition, AttackerID: activationFighterID})
	s.Require().NoError(err)
	out, err := s.resolveOnBus(events.NewEventBus(), machine, s.effectWorld(),
		[]Participant{{Character: data}, s.wolfParticipant()}, s.effectCost(definition, activationFighterID))
	s.Require().NoError(err)
	s.Equal(ActivationOutcome{
		Ability: refs.Features.ActionSurge().String(), GrantedCapacity: "1 action",
		Effects: []ActivationEffect{{Kind: EffectCapacityGranted, TargetID: activationFighterID, Description: "1 action"}},
	}, out.Outcome)
	s.Equal(2, dirty(out, activationFighterID).ActionEconomy.ActionsRemaining)

	banking := *definition.Cost
	banking.Grants = map[combat.CapacityType]int{combat.CapacityMovement: 30}
	refused := s.surgeFighter()
	_, err = s.resolveOnBus(events.NewEventBus(), machine, s.effectWorld(),
		[]Participant{{Character: refused}, s.wolfParticipant()}, &Cost{
			PayerID: activationFighterID, Profile: &banking, Turn: &Turn{Number: 1, Speed: 30},
		})
	s.Require().ErrorIs(err, ErrBadAction)
	s.Equal(1, refused.ActionEconomy.ActionsRemaining, "nothing is paid or given")
}

// Door: the door's payment of a Dash (payAtTheDoorFrom, measuredAtSpeed;
// rpg-project#2072). Step of the Wind's Dash banks one of the monk's speed,
// measured at the door from what her statuses give: a level-2 monk's 30
// with none, Unarmored Movement's 40, and 20 once exhaustion 2 halves that. The
// activation reports the feet banked, and her movement is her turn's 30
// and the Dash's.
func (s *ActivateStatusTestSuite) TestADashBanksTheSpeedHerStatusesGive() {
	for _, c := range []struct {
		name  string
		held  []status.Data
		speed int
	}{
		{"no status", nil, 30},
		{"unarmored movement", []status.Data{{ID: "unarmored_movement"}}, 40},
		{"unarmored movement and exhaustion 2", []status.Data{{ID: "unarmored_movement"}, exhaustedAt(2, "")}, 20},
		// Speed 0: the ki and the bonus action are spent and nothing is
		// banked, and the player reads what they got (a pick Kirk may
		// change: the alternative tells no effect).
		{"unarmored movement and exhaustion 5", []status.Data{{ID: "unarmored_movement"}, exhaustedAt(5, "")}, 0},
	} {
		s.Run(c.name, func() {
			monk := s.fixtures.monk(2)
			// Unarmored Movement's +10 is from monk level 2.
			monk.Level = 2
			monk.Levels = []character.LevelEntry{
				{Level: 1, ClassID: classes.Monk, HitPointGain: 8, HitPointMethod: character.HitPointMethodMax},
				{Level: 2, ClassID: classes.Monk, HitPointGain: 8, HitPointMethod: character.HitPointMethodMax},
			}
			machine, err := NewAction(&ActionInput{Definition: *s.dashOption(monk), AttackerID: heroID})
			s.Require().NoError(err)
			cost := &Cost{PayerID: heroID, Profile: s.dashOption(monk).Cost, Turn: &Turn{Number: 1, Speed: 30}}
			out, err := s.resolve(machine, dice.NewRoller(), cost, s.scene(monk, c.held...)...)
			s.Require().NoError(err)

			s.Equal(30+c.speed, movementOf(out), "her turn's 30 and the Dash's %d", c.speed)
			outcome, ok := out.Outcome.(ActivationOutcome)
			s.Require().True(ok)
			s.Equal(fmt.Sprintf("%d feet of movement", c.speed), outcome.GrantedCapacity)
		})
	}
}

// Door: the door's payment of a Dash whose description and price were
// both CLONED on their way there (Definition.Clone and
// combatActions.CloneSpendProfile, as session clones the description's
// cost into the Cost it sends: session/activate.go). The clones keep the
// measure, so the door fills it: a level-2 monk with Unarmored Movement
// banks 40. A payment that lost the measure alone is refused as other than
// its price; a clone that dropped it from both would be a price Pay takes
// whole, the ki and the bonus action spent and nothing banked, with no
// error. This test is resolution's side of that guard.
func (s *ActivateStatusTestSuite) TestADashPriceClonedOnItsWayStillBanksHerSpeed() {
	monk := s.fixtures.monk(2)
	monk.Level = 2
	monk.Levels = []character.LevelEntry{
		{Level: 1, ClassID: classes.Monk, HitPointGain: 8, HitPointMethod: character.HitPointMethodMax},
		{Level: 2, ClassID: classes.Monk, HitPointGain: 8, HitPointMethod: character.HitPointMethodMax},
	}
	described := s.dashOption(monk)
	definition := described.Clone()
	sent := combatActions.CloneSpendProfile(definition.Cost)
	s.Require().Equal(described.Cost.GrantsInSpeeds, sent.GrantsInSpeeds, "the clones carry the measure")

	machine, err := NewAction(&ActionInput{Definition: definition, AttackerID: heroID})
	s.Require().NoError(err)
	cost := &Cost{PayerID: heroID, Profile: sent, Turn: &Turn{Number: 1, Speed: 30}}
	out, err := s.resolve(machine, dice.NewRoller(), cost, s.scene(monk, status.Data{ID: "unarmored_movement"})...)
	s.Require().NoError(err)

	paid := dirty(out, heroID)
	s.Equal(1, paid.Resources[resources.Ki].Current, "the ki point is spent")
	s.Equal(30+40, movementOf(out), "her turn's 30 and the Dash's 40")
	outcome, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok)
	s.Equal("40 feet of movement", outcome.GrantedCapacity)
}
