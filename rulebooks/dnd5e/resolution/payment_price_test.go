// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	coreCombatType "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// payment_price_test.go: a described ability's payment is held to its
// description's price, with an effect or without (rpg-project#2011). The
// door asks the price itself (combat.SpendProfile.Differs); a refusal is
// ErrBadAction and nothing is paid. Tests name the error kind and one
// part's word, never the rulebook's whole sentence.

// rogue is the hero as a rogue holding Cunning Action, in combat.
func (s *ActivationTestSuite) rogue() *character.Data {
	cunning, err := json.Marshal(features.CunningActionData{
		Ref: refs.Features.CunningAction(), ID: heroID + "-cunning-action", Name: "Cunning Action", CharacterID: heroID,
	})
	s.Require().NoError(err)
	data := s.barbarian(0)
	data.Name = "Vex"
	data.ClassID = classes.Rogue
	data.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{}
	data.Features = []json.RawMessage{cunning}
	return data
}

// option is the named option of feature, compiled from hero's sheet.
func (s *ActivateStatusTestSuite) option(hero *character.Data, feature string, key string) *combatActions.Definition {
	sheet, err := character.Load(s.ctx, hero)
	s.Require().NoError(err)
	ref := *refs.Features.StepOfTheWind()
	if feature == "cunning" {
		ref = *refs.Features.CunningAction()
	}
	out, err := sheet.AbilityOptionDefinition(&character.AbilityOptionInput{Ref: ref, Option: key})
	s.Require().NoError(err)
	return out.Definition
}

// payDescribed resolves definition at the door for hero, paid with payment.
func (s *ActivateStatusTestSuite) payDescribed(hero *character.Data, definition *combatActions.Definition, payment *combat.SpendProfile) (*Output, error) {
	roller := facedRoller{d20: 20, other: 1}
	machine, err := NewAction(&ActionInput{Definition: *definition, AttackerID: hero.ID, StatusApplicationID: useLink, Roller: roller})
	s.Require().NoError(err)
	cost := &Cost{PayerID: hero.ID, Profile: payment, Turn: &Turn{Number: 1, Speed: 30}}
	return s.resolve(machine, roller, cost, s.scene(hero)...)
}

// refusedForItsPrice asserts hero's description paid with payment is
// refused as a bad action naming word, before anything is paid: her ki,
// bonus action and action are as they were and nothing is given.
func (s *ActivateStatusTestSuite) refusedForItsPrice(hero *character.Data, definition *combatActions.Definition, payment *combat.SpendProfile, word string) {
	ki := hero.Resources[resources.Ki].Current
	out, err := s.payDescribed(hero, definition, payment)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), word)
	s.Nil(out, "nothing comes back to save")
	s.Equal(ki, hero.Resources[resources.Ki].Current, "no ki is spent")
	s.Equal(1, hero.ActionEconomy.BonusActionsRemaining, "nor the bonus action")
	s.Equal(1, hero.ActionEconomy.ActionsRemaining, "nor the action")
}

// paidWith is price with its slots and pools replaced (nil: none).
func paidWith(price *combat.SpendProfile, slots map[coreCombatType.ActionType]int, pools map[coreResources.ResourceKey]int) *combat.SpendProfile {
	payment := *price
	payment.Slots, payment.Pools = slots, pools
	payment.Grants = maps.Clone(price.Grants)
	return &payment
}

// TestStepOfTheWindsDisengagePaidWithNoKiIsRefused: the Disengage paid with
// its bonus action and no ki would give disengaging free of ki. Refused,
// nothing paid.
func (s *ActivateStatusTestSuite) TestStepOfTheWindsDisengagePaidWithNoKiIsRefused() {
	monk := s.fixtures.monk(2)
	disengage := s.option(monk, "step", "disengage")
	s.refusedForItsPrice(monk, disengage,
		paidWith(disengage.Cost, map[coreCombatType.ActionType]int{coreCombatType.ActionBonus: 1}, nil), "ki")
}

// TestStepOfTheWindsDisengagePaidWithTheActionIsRefused: paid with the
// action where it charges the bonus action. Refused, nothing paid.
func (s *ActivateStatusTestSuite) TestStepOfTheWindsDisengagePaidWithTheActionIsRefused() {
	monk := s.fixtures.monk(2)
	disengage := s.option(monk, "step", "disengage")
	s.refusedForItsPrice(monk, disengage, paidWith(disengage.Cost,
		map[coreCombatType.ActionType]int{coreCombatType.ActionStandard: 1}, maps.Clone(disengage.Cost.Pools)), "bonus action")
}

// TestCunningActionsDisengagePaidWithAKiPointIsRefused: the rogue's
// Disengage charges a bonus action and no ki; a payment that also spends a
// ki point is refused, nothing paid.
func (s *ActivateStatusTestSuite) TestCunningActionsDisengagePaidWithAKiPointIsRefused() {
	rogue := s.fixtures.rogue()
	rogue.Resources[resources.Ki] = character.RecoverableResourceData{Current: 2, Maximum: 2}
	disengage := s.option(rogue, "cunning", "disengage")
	s.refusedForItsPrice(rogue, disengage, paidWith(disengage.Cost, maps.Clone(disengage.Cost.Slots),
		map[coreResources.ResourceKey]int{resources.Ki: 1}), "ki")
}

// TestADescribedAbilityPaidWithNothingIsRefused: Rage paid with a cost
// whose profile is nil, where its description charges a bonus action and
// a use, is refused, nothing paid.
func (s *ActivateStatusTestSuite) TestADescribedAbilityPaidWithNothingIsRefused() {
	hero := s.fixtures.barbarian(2)
	rage := s.fixtures.herRageDescription(hero)
	s.refusedForItsPrice(hero, rage, nil, "bonus action")
	s.Equal(2, hero.Resources[resources.RageCharges].Current, "no use is spent")
}

// TestADescribedAbilityRunWithNoCostIsRefused: Rage's description charges
// a bonus action and a use. Run with no cost at all, it is refused as a
// bad action before anything loads or is paid: a nil cost is free only
// for a description whose price charges nothing (rpg-project#2035).
func (s *ActivateStatusTestSuite) TestADescribedAbilityRunWithNoCostIsRefused() {
	hero := s.fixtures.barbarian(2)
	rage := s.fixtures.herRageDescription(hero)
	machine, err := NewAction(&ActionInput{Definition: *rage, AttackerID: heroID, StatusApplicationID: useLink})
	s.Require().NoError(err)
	out, err := s.resolve(machine, dice.NewRoller(), nil, s.scene(hero)...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), "no payment")
	s.Nil(out, "nothing comes back to save")
	s.Equal(2, hero.Resources[resources.RageCharges].Current, "no use is spent")
	s.Equal(1, hero.ActionEconomy.BonusActionsRemaining, "nor the bonus action")
}

// TestAFreeDescriptionRunsWithNoCost: a description whose price charges
// nothing (Rage's effect written with no cost) runs with a nil cost, and
// still gives its status: a nil cost is the door's free action for it.
func (s *ActivateStatusTestSuite) TestAFreeDescriptionRunsWithNoCost() {
	hero := s.fixtures.barbarian(2)
	free := *s.fixtures.herRageDescription(hero)
	free.Cost = nil
	machine, err := NewAction(&ActionInput{Definition: free, AttackerID: heroID, StatusApplicationID: useLink})
	s.Require().NoError(err)
	out, err := s.resolve(machine, dice.NewRoller(), nil, s.scene(hero)...)
	s.Require().NoError(err, "a free description runs with no cost")
	saved := dirty(out, heroID)
	s.Require().NotNil(saved)
	s.Equal(2, saved.Resources[resources.RageCharges].Current, "nothing is charged")
	s.Equal(1, saved.ActionEconomy.BonusActionsRemaining, "nor the bonus action")
	s.Contains(heldIDs(out, heroID), "raging", "the effect still gives its status")
}

// TestADescribedAbilityPaidByAnotherIsRefused: the hero runs Rage and the
// ally, another barbarian in the fight with uses and a bonus action of her
// own, is named to pay its exact price. An effect is paid by the one who
// uses it, as a gift and a cast are: refused as a bad action before
// anything is paid, on either sheet.
func (s *ActivateStatusTestSuite) TestADescribedAbilityPaidByAnotherIsRefused() {
	hero := s.fixtures.barbarian(2)
	ally := s.fixtures.barbarian(2)
	ally.ID, ally.Name = allyID, "Brann"
	rage := s.fixtures.herRageDescription(hero)
	machine, err := NewAction(&ActionInput{Definition: *rage, AttackerID: heroID, StatusApplicationID: useLink})
	s.Require().NoError(err)
	cost := &Cost{PayerID: allyID, Profile: combatActions.CloneSpendProfile(rage.Cost), Turn: &Turn{Number: 1, Speed: 30}}
	hero.Statuses = nil
	out, err := s.resolve(machine, dice.NewRoller(), cost,
		Participant{Character: hero}, Participant{Character: ally}, s.scenes.member(courierClericID, status.Data{ID: "marker"}))
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), allyID)
	s.Nil(out, "nothing comes back to save")
	s.Equal(2, ally.Resources[resources.RageCharges].Current, "the ally spends no use")
	s.Equal(1, ally.ActionEconomy.BonusActionsRemaining, "nor her bonus action")
	s.Equal(2, hero.Resources[resources.RageCharges].Current, "nor the hero")
}

// TestEveryClassesDescribedAbilitiesArePaidWithTheirOwnPrice: every
// description each class's fixture holds (Rage, Second Wind, Action Surge,
// Step of the Wind's options, Cunning Action's options), found by walking
// the sheet's features, each paid with its own price on a fresh sheet, is
// accepted.
func (s *ActivateStatusTestSuite) TestEveryClassesDescribedAbilitiesArePaidWithTheirOwnPrice() {
	makers := map[string]func() *character.Data{
		"barbarian": func() *character.Data { return s.fixtures.barbarian(2) },
		"fighter": func() *character.Data {
			data := s.fixtures.surgeFighter()
			data.HitPoints = 5
			return data
		},
		"monk":  func() *character.Data { return s.fixtures.monk(2) },
		"rogue": s.fixtures.rogue,
	}
	driven := 0
	for class, maker := range makers {
		sheet, err := character.Load(s.ctx, maker())
		s.Require().NoError(err)
		for _, feature := range sheet.GetFeatures() {
			var definitions []*combatActions.Definition
			switch described := feature.(type) {
			case features.Described:
				definition, err := described.Definition(sheet)
				s.Require().NoError(err)
				definitions = append(definitions, definition)
			case features.DescribesOptions:
				options, err := described.Options(sheet)
				s.Require().NoError(err)
				for _, option := range options {
					definitions = append(definitions, option.Definition)
				}
			}
			for _, definition := range definitions {
				s.Run(class+"/"+definition.Name, func() {
					out, err := s.payDescribed(maker(), definition, combatActions.CloneSpendProfile(definition.Cost))
					s.Require().NoError(err, "paid with its own price")
					s.NotNil(out)
				})
				driven++
			}
		}
	}
	s.GreaterOrEqual(driven, 7, "Rage, Second Wind, Action Surge, and two options each of Step of the Wind and Cunning Action")
}

// TestACastPaidWithoutItsSlotIsRefused: Healing Word, whose description
// charges a bonus action and a level-1 slot, paid with the bonus action
// alone, is refused before anything is paid or rolled.
func (s *CastActionTestSuite) TestACastPaidWithoutItsSlotIsRefused() {
	caster := baneCaster(1)
	caster.ActionEconomy.BonusActionsRemaining = 1
	slots := caster.Resources[resources.SpellSlotLevel1].Current
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.HealingWord})
	s.Require().NotEmpty(d.Cost.Pools, "Healing Word charges a slot")
	roll := &countingCastRoller{facedRoller: facedRoller{other: 4}}
	payment := paidWith(d.Cost, maps.Clone(d.Cost.Slots), nil)

	out, err := s.spellAttempt(caster, d, &Cost{PayerID: bardID, Profile: payment, SpellTurn: "run/1/bard"}, roll)

	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), "spell_slot_level_1")
	s.Nil(out)
	s.Zero(roll.calls, "nothing is rolled")
	s.Equal(slots, caster.Resources[resources.SpellSlotLevel1].Current, "no slot is spent")
	s.Equal(1, caster.ActionEconomy.BonusActionsRemaining, "nor the bonus action")

	out, err = s.spellAttempt(caster, d, &Cost{PayerID: bardID, Profile: combatActions.CloneSpendProfile(d.Cost), SpellTurn: "run/1/bard"}, roll)
	s.Require().NoError(err, "paid with its own price")
	s.NotNil(out)
}

// TestACastPaidWithAnotherSlotLevelIsRefused: Healing Word, whose
// description charges a bonus action and a level-1 slot, paid with the
// bonus action and a level-2 slot, is refused before anything is paid or
// rolled: a slot of another level is another price.
func (s *CastActionTestSuite) TestACastPaidWithAnotherSlotLevelIsRefused() {
	caster := baneCaster(1)
	caster.ActionEconomy.BonusActionsRemaining = 1
	caster.Resources[resources.SpellSlotLevel2] = character.RecoverableResourceData{Current: 1, Maximum: 1}
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.HealingWord})
	s.Require().Equal(map[coreResources.ResourceKey]int{resources.SpellSlotLevel1: 1}, d.Cost.Pools,
		"Healing Word charges one level-1 slot")
	roll := &countingCastRoller{facedRoller: facedRoller{other: 4}}
	payment := paidWith(d.Cost, maps.Clone(d.Cost.Slots), map[coreResources.ResourceKey]int{resources.SpellSlotLevel2: 1})

	out, err := s.spellAttempt(caster, d, &Cost{PayerID: bardID, Profile: payment, SpellTurn: "run/1/bard"}, roll)

	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), "spell_slot_level_")
	s.Nil(out)
	s.Zero(roll.calls, "nothing is rolled")
	s.Equal(2, caster.Resources[resources.SpellSlotLevel1].Current, "no level-1 slot is spent")
	s.Equal(1, caster.Resources[resources.SpellSlotLevel2].Current, "nor the level-2 slot")
	s.Equal(1, caster.ActionEconomy.BonusActionsRemaining, "nor the bonus action")
}

// TestADescribedPaymentWithAZeroEntryIsRefusedInTheCostsWords: Rage paid
// with its price and an attack banked at 0 is a malformed cost, refused in
// the cost's own words before it is compared.
func (s *ActivateStatusTestSuite) TestADescribedPaymentWithAZeroEntryIsRefusedInTheCostsWords() {
	hero := s.fixtures.barbarian(2)
	rage := s.fixtures.herRageDescription(hero)
	payment := combatActions.CloneSpendProfile(rage.Cost)
	payment.Grants = map[combat.CapacityType]int{combat.CapacityAttack: 0}
	out, err := s.payDescribed(hero, rage, payment)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Require().ErrorIs(err, ErrBadCost, "the cost's own refusal")
	s.Nil(out)
}
