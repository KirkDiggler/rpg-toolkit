// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// CastContentSuite covers supported cast profiles and unsupported catalog entries.
type CastContentSuite struct {
	suite.Suite
}

func TestCastContentSuite(t *testing.T) {
	suite.Run(t, new(CastContentSuite))
}

func (s *CastContentSuite) TestBlessDeclaresKnownTargetsAndOwnedConcentration() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bless})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(*refs.Spells.Bless(), d.Ref)
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(actions.CastTargetKnownCreature, d.Cast.Target)
	s.Equal(30, d.Cast.RangeFeet)
	s.Equal(1, d.Cast.MinTargets)
	s.Equal(3, d.Cast.MaxTargets)
	s.Nil(d.Cast.Save)
	s.Empty(d.Cast.Damage)
	s.Nil(d.Cast.Healing)
	s.Require().Len(d.Cast.Effects, 1)
	s.Equal(actions.CastRecipientTarget, d.Cast.Effects[0].Recipient)
	s.Equal("blessed", d.Cast.Effects[0].Status.ID)
	s.Empty(d.Cast.Effects[0].CounterpartHole, "the giver is the courier's to fill")
	s.assertMaintenance(d.Cast, 10)
	clone := d.Clone()
	clone.Cast.Effects[0].Status.ID = "wrong"
	clone.Cast.Lasting.With[status.NumberRounds] = -1
	s.Equal("blessed", d.Cast.Effects[0].Status.ID)
	s.assertMaintenance(d.Cast, 10)
	for _, bounds := range [][2]int{{0, 3}, {2, 1}} {
		invalid := d.Clone()
		invalid.Cast.MinTargets, invalid.Cast.MaxTargets = bounds[0], bounds[1]
		s.Error(invalid.Validate())
	}
}

func (s *CastContentSuite) TestGuidanceDeclaresTouchAndOwnedConcentration() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Guidance})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(*refs.Spells.Guidance(), d.Ref)
	s.Equal(0, d.Cast.Casting.Level, "a cantrip, not a leveled spell")
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Empty(d.Cost.Pools, "a cantrip spends no slot")
	s.Equal(actions.CastTargetTouch, d.Cast.Target, "self is a legal touch recipient, unlike CastTargetSelf")
	s.Equal(5, d.Cast.RangeFeet)
	s.Equal(1, d.Cast.MinTargets)
	s.Equal(1, d.Cast.MaxTargets)
	s.Nil(d.Cast.Save)
	s.Empty(d.Cast.Damage)
	s.Nil(d.Cast.Healing)
	s.Require().Len(d.Cast.Effects, 1)
	s.Equal(actions.CastRecipientTarget, d.Cast.Effects[0].Recipient)
	s.Equal("guided", d.Cast.Effects[0].Status.ID)
	s.assertMaintenance(d.Cast, 10)
	clone := d.Clone()
	clone.Cast.Effects[0].Status.ID = "wrong"
	clone.Cast.Lasting.With[status.NumberRounds] = -1
	s.NotEqual("wrong", d.Cast.Effects[0].Status.ID)
	s.assertMaintenance(d.Cast, 10)
	raw, err := json.Marshal(d)
	s.Require().NoError(err)
	var reloaded actions.Definition
	s.Require().NoError(json.Unmarshal(raw, &reloaded))
	s.Require().NoError(reloaded.Validate())
	s.Equal(d, &reloaded)
}

func (s *CastContentSuite) TestResistanceDeclaresTouchAndOwnedConcentration() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Resistance})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(*refs.Spells.Resistance(), d.Ref)
	s.Equal(0, d.Cast.Casting.Level, "a cantrip, not a leveled spell")
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Empty(d.Cost.Pools, "a cantrip spends no slot")
	s.Equal(actions.CastTargetTouch, d.Cast.Target, "self is a legal touch recipient, unlike CastTargetSelf")
	s.Equal(5, d.Cast.RangeFeet)
	s.Equal(1, d.Cast.MinTargets)
	s.Equal(1, d.Cast.MaxTargets)
	s.Nil(d.Cast.Save, "the saving throw the die joins is the saver's own, not this cast's gate")
	s.Empty(d.Cast.Damage)
	s.Nil(d.Cast.Healing)
	s.Require().Len(d.Cast.Effects, 1)
	s.Equal(actions.CastRecipientTarget, d.Cast.Effects[0].Recipient)
	s.Equal("resistance", d.Cast.Effects[0].Status.ID)
	s.assertMaintenance(d.Cast, 10)
	clone := d.Clone()
	clone.Cast.Effects[0].Status.ID = "wrong"
	clone.Cast.Lasting.With[status.NumberRounds] = -1
	s.NotEqual("wrong", d.Cast.Effects[0].Status.ID)
	s.assertMaintenance(d.Cast, 10)
	raw, err := json.Marshal(d)
	s.Require().NoError(err)
	var reloaded actions.Definition
	s.Require().NoError(json.Unmarshal(raw, &reloaded))
	s.Require().NoError(reloaded.Validate())
	s.Equal(d, &reloaded)
}

func (s *CastContentSuite) TestSanctuaryDeclaresTouchBonusActionAndOwnedConcentration() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Sanctuary, SpellSaveDC: 13})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(*refs.Spells.Sanctuary(), d.Ref)
	s.Equal(1, d.Cast.Casting.Level, "a leveled spell, not a cantrip")
	s.Equal(combat.SpellCastingBonusAction, d.Cast.Casting.Time)
	s.Equal(1, d.Cost.Slots[coreCombat.ActionBonus])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(actions.CastTargetTouch, d.Cast.Target, "self is a legal touch recipient, unlike CastTargetSelf")
	s.Equal(5, d.Cast.RangeFeet)
	s.Equal(1, d.Cast.MinTargets)
	s.Equal(1, d.Cast.MaxTargets)
	s.Nil(d.Cast.Save, "the ward save is the ATTACKER's own, rolled in resolution, not this cast's gate")
	s.Empty(d.Cast.Damage)
	s.Nil(d.Cast.Healing)
	s.Require().Len(d.Cast.Effects, 2)
	s.Equal("sanctuary_immune", d.Cast.Effects[1].Status.ID)
	s.Equal(actions.CastRecipientTarget, d.Cast.Effects[1].Recipient)
	s.True(d.Cast.Effects[1].IndependentDuration)
	s.Equal(actions.CastRecipientTarget, d.Cast.Effects[0].Recipient)
	s.Equal("sanctuary", d.Cast.Effects[0].Status.ID)
	s.Equal(13, d.Cast.Effects[0].Status.With[status.NumberCasterSaveDC], "the ward records the caster's DC when it lands")
	s.Empty(d.Cast.Effects[1].Status.With, "the immunity rolls nothing and keeps no DC")
	s.assertMaintenance(d.Cast, 10)
	clone := d.Clone()
	clone.Cast.Effects[0].Status.ID = "wrong"
	clone.Cast.Lasting.With[status.NumberRounds] = -1
	s.NotEqual("wrong", d.Cast.Effects[0].Status.ID)
	s.assertMaintenance(d.Cast, 10)
	raw, err := json.Marshal(d)
	s.Require().NoError(err)
	var reloaded actions.Definition
	s.Require().NoError(json.Unmarshal(raw, &reloaded))
	s.Require().NoError(reloaded.Validate())
	s.Equal(d, &reloaded)
}

func (s *CastContentSuite) TestHealingWordDeclaresRangedBonusActionHealing() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.HealingWord})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(*refs.Spells.HealingWord(), d.Ref)
	s.Equal(1, d.Cost.Slots[coreCombat.ActionBonus])
	s.Zero(d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(&combat.SpellCasting{Level: 1, Time: combat.SpellCastingBonusAction}, d.Cast.Casting)
	s.Equal(60, d.Cast.RangeFeet)
	s.Equal(actions.CastTargetOneCreature, d.Cast.Target)
	s.Equal(1, d.Cast.MinTargets)
	s.Equal(1, d.Cast.MaxTargets)
	s.Require().NotNil(d.Cast.Healing)
	s.Equal("1d4", d.Cast.Healing.Dice)
	s.Equal([]string{"undead", "construct"}, d.Cast.HealingExcludes)
	s.Nil(d.Cast.Save)
	s.Nil(d.Cast.Concentrating)
	s.Empty(d.Cast.Damage)
	s.Empty(d.Cast.Effects)
	// Neither callers nor a cloned definition can alter future compilations.
	clone := d.Clone()
	clone.Cast.Casting.Time = combat.SpellCastingReaction
	clone.Cast.Healing.Dice = "9d9"
	clone.Cost.Slots[coreCombat.ActionBonus] = 0
	s.Equal(combat.SpellCastingBonusAction, d.Cast.Casting.Time)
	s.Equal("1d4", d.Cast.Healing.Dice)
	s.Equal(1, d.Cost.Slots[coreCombat.ActionBonus])
	d.Cast.Casting.Level = 9
	again := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.HealingWord})
	s.Equal(1, again.Cast.Casting.Level)
}

func (s *CastContentSuite) TestEveryCompiledSpellCarriesRuleClassification() {
	for id, level := range map[spells.Spell]int{
		spells.HealingWord: 1, spells.CureWounds: 1, spells.Bane: 1, spells.Bless: 1,
		spells.Thunderwave: 1, spells.DissonantWhispers: 1, spells.Command: 1,
		spells.SacredFlame: 0, spells.SpareTheDying: 0, spells.BladeWard: 0, spells.TrueStrike: 0,
		spells.ViciousMockery: 0, spells.Thunderclap: 0,
	} {
		d := spells.CastDefinition(spells.CastDefinitionInput{Spell: id, SpellSaveDC: 13})
		s.Require().NotNil(d, "%s", id)
		s.Require().NoError(d.Validate(), "%s", id)
		s.Require().NotNil(d.Cast.Casting, "%s", id)
		s.Equal(level, d.Cast.Casting.Level, "%s", id)
		if id == spells.HealingWord {
			s.Equal(combat.SpellCastingBonusAction, d.Cast.Casting.Time)
		} else {
			s.Equal(combat.SpellCastingAction, d.Cast.Casting.Time, "%s", id)
		}
	}
	bonus := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.HealingWord}).Cast.Casting
	state, err := (combat.SpellTurnState{}).AfterCast("turn", *bonus)
	s.Require().NoError(err)
	cantrip := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.SacredFlame}).Cast.Casting
	_, err = state.AfterCast("turn", *cantrip)
	s.NoError(err)
	leveled := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.CureWounds}).Cast.Casting
	_, err = state.AfterCast("turn", *leveled)
	s.ErrorIs(err, combat.ErrBonusActionSpell)
}

func (s *CastContentSuite) TestBaneCompilesItsCompleteLevelOneProfile() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: 13})

	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Equal(*refs.Spells.Bane(), definition.Ref)
	s.Require().NotNil(definition.Cost)
	s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, definition.Cost.Pools[resources.SpellSlotLevel1])

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(30, profile.RangeFeet)
	s.Equal(actions.CastTargetOneCreature, profile.Target)
	s.Equal(1, profile.MinTargets)
	s.Equal(3, profile.MaxTargets)
	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.CHA}, profile.Save.Abilities)
	s.Equal(13, profile.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Negated, profile.Save.OnSuccess)
	s.Equal(saves.RecurrenceNone, profile.Save.Recurrence)
	s.Require().Len(profile.Effects, 1)
	s.Equal(actions.CastRecipientTarget, profile.Effects[0].Recipient)
	s.Equal("baned", profile.Effects[0].Status.ID)
	s.assertMaintenance(profile, 10)
	s.True(spells.HasCastProfile(spells.Bane))
	s.Equal([]spells.Spell{spells.Bane}, spells.Castable([]spells.Spell{spells.CharmPerson, spells.Bane}))
}

func (s *CastContentSuite) TestSacredFlameCarriesOnlyItsSaveAndRadiantDamage() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.SacredFlame, SpellSaveDC: 14})
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Equal(refs.Spells.SacredFlame().String(), definition.Ref.String())
	s.Equal("Sacred Flame", definition.Name)
	s.Nil(definition.Attack)
	s.Require().NotNil(definition.Cost)
	s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard])
	s.Empty(definition.Cost.Pools, "cantrips spend no spell-slot pool")

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(60, profile.RangeFeet)
	s.Equal(actions.CastTargetOneCreature, profile.Target)
	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.DEX}, profile.Save.Abilities)
	s.Equal(14, profile.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Negated, profile.Save.OnSuccess)
	s.Equal(saves.RecurrenceNone, profile.Save.Recurrence)
	s.Require().Len(profile.Damage, 1)
	s.Equal("1d8", profile.Damage[0].Dice)
	s.Equal(damage.Radiant, profile.Damage[0].Type)
	s.Empty(profile.Effects, "Sacred Flame leaves no condition behind")
	s.Nil(profile.Concentrating)
}

func (s *CastContentSuite) TestTollTheDeadCarriesBothDamagePoolsWISAndNecrotic() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.TollTheDead, SpellSaveDC: 14})
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Equal(refs.Spells.TollTheDead().String(), definition.Ref.String())
	s.Equal("Toll the Dead", definition.Name)
	s.Nil(definition.Attack)
	s.Require().NotNil(definition.Cost)
	s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard])
	s.Empty(definition.Cost.Pools, "cantrips spend no spell-slot pool")

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(60, profile.RangeFeet)
	s.Equal(actions.CastTargetOneCreature, profile.Target)
	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.WIS}, profile.Save.Abilities,
		"a Wisdom save, unlike Sacred Flame's Dexterity one")
	s.Equal(14, profile.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Negated, profile.Save.OnSuccess)
	s.Equal(saves.RecurrenceNone, profile.Save.Recurrence)
	s.Require().Len(profile.Damage, 1)
	s.Equal("1d8", profile.Damage[0].Dice, "the uninjured pool")
	s.Equal(damage.Necrotic, profile.Damage[0].Type)
	s.Require().Len(profile.DamageIfInjured, 1)
	s.Equal("1d12", profile.DamageIfInjured[0].Dice, "the larger pool, RAW's own wording")
	s.Equal(damage.Necrotic, profile.DamageIfInjured[0].Type)
	s.Empty(profile.Effects, "Toll the Dead leaves no condition behind")
	s.Nil(profile.Concentrating)
}

func (s *CastContentSuite) TestWordOfRadianceCarriesItsBurstConstitutionSaveAndRadiantDamage() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.WordOfRadiance, SpellSaveDC: 14})
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Equal(refs.Spells.WordOfRadiance().String(), definition.Ref.String())
	s.Equal("Word of Radiance", definition.Name)
	s.Nil(definition.Attack)
	s.Require().NotNil(definition.Cost)
	s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard])
	s.Empty(definition.Cost.Pools, "cantrips spend no spell-slot pool")

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(5, profile.RangeFeet, "each creature you can see within 5 feet of you")
	s.Equal(actions.CastTargetOneCreature, profile.Target, "Bane's chooser shape, not an area burst")
	s.Equal(1, profile.MinTargets)
	s.Equal(32, profile.MaxTargets, "a wire-schema ceiling deliberately wider than RAW's own, not a rule")
	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.CON}, profile.Save.Abilities)
	s.Equal(14, profile.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Negated, profile.Save.OnSuccess)
	s.Equal(saves.RecurrenceNone, profile.Save.Recurrence)
	s.Require().Len(profile.Damage, 1)
	s.Equal("1d6", profile.Damage[0].Dice)
	s.Equal(damage.Radiant, profile.Damage[0].Type)
	s.Empty(profile.DamageIfInjured)
	s.Empty(profile.Effects)
	s.Nil(profile.Concentrating)
}

func (s *CastContentSuite) TestClericCastableSubsetDoesNotEnableOtherKnownCantrips() {
	s.Equal([]spells.Spell{spells.Guidance, spells.SacredFlame, spells.SpareTheDying},
		spells.Castable([]spells.Spell{spells.Guidance, spells.SacredFlame, spells.Light, spells.SpareTheDying}))
}

func (s *CastContentSuite) TestSpareTheDyingDeclaresOnlyAnActionAndTouchStabilization() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.SpareTheDying, SpellSaveDC: 14})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(*refs.Spells.SpareTheDying(), d.Ref)
	s.Equal("Spare the Dying", d.Name)
	s.Equal(&combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}, d.Cost)
	s.Equal(&actions.CastProfile{
		Casting:   &combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		RangeFeet: 5, Target: actions.CastTargetTouch, MinTargets: 1, MaxTargets: 1, Stabilize: true,
	}, d.Cast)
	raw, err := json.Marshal(d)
	s.Require().NoError(err)
	var reloaded actions.Definition
	s.Require().NoError(json.Unmarshal(raw, &reloaded))
	s.Require().NoError(reloaded.Validate())
	s.Equal(d, &reloaded)
	clone := d.Clone()
	clone.Cast.Stabilize = false
	clone.Cast.Casting.Level = 1
	clone.Cost.Slots[coreCombat.ActionStandard] = 0
	s.Equal(d, spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.SpareTheDying}))
	bonus := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.HealingWord})
	turn, err := (combat.SpellTurnState{}).AfterCast("turn", *bonus.Cast.Casting)
	s.Require().NoError(err)
	_, err = turn.AfterCast("turn", *d.Cast.Casting)
	s.NoError(err, "one-action cantrip remains legal after a bonus-action spell")
}

func (s *CastContentSuite) TestViciousMockeryCarriesItsSaveGateAndDamage() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: 13})

	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Equal(refs.Spells.ViciousMockery().String(), definition.Ref.String())
	s.Equal("Vicious Mockery", definition.Name)

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(spells.ViciousMockeryRangeFeet, profile.RangeFeet)
	s.Equal(actions.CastTargetOneCreature, profile.Target)

	s.Require().NotNil(profile.Save, "the target contests it")
	s.Equal([]abilities.Ability{abilities.WIS}, profile.Save.Abilities)
	s.Equal(saves.Negated, profile.Save.OnSuccess)
	s.Equal(saves.RecurrenceNone, profile.Save.Recurrence)
	s.Equal(saves.DCKindStatic, profile.Save.DC.Kind())
	s.Equal(13, profile.Save.DC.DC(saves.DCInput{}), "the caster's own DC, written in")

	s.Require().Len(profile.Damage, 1)
	s.Equal(spells.ViciousMockeryDamage, profile.Damage[0].Dice)
	s.Equal(damage.Psychic, profile.Damage[0].Type)

	s.Require().Len(profile.Effects, 1)
	s.Equal(actions.CastRecipientTarget, profile.Effects[0].Recipient)
	s.Equal("vicious_mockery", profile.Effects[0].Status.ID)
	s.Empty(profile.Effects[0].CounterpartHole, "the bard is its giver, the courier's to fill")
}

func (s *CastContentSuite) TestTheDCIsTheCastersRatherThanTheSpells() {
	twelve := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: 12})
	fifteen := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: 15})

	s.Require().NotNil(twelve)
	s.Require().NotNil(fifteen)
	s.Equal(12, twelve.Cast.Save.DC.DC(saves.DCInput{}))
	s.Equal(15, fifteen.Cast.Save.DC.DC(saves.DCInput{}))
}

func (s *CastContentSuite) TestTrueStrikeCarriesNoSave() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.TrueStrike, SpellSaveDC: 13})

	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Equal(refs.Spells.TrueStrike().String(), definition.Ref.String())

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Nil(profile.Save, "nobody resists True Strike")
	s.Empty(profile.Damage, "and it deals none")
	s.Equal(spells.TrueStrikeRangeFeet, profile.RangeFeet)

	s.Require().Len(profile.Effects, 1)
	s.Equal(actions.CastRecipientCaster, profile.Effects[0].Recipient,
		"the advantage lands on the caster, not the creature named")
	s.Equal("true_strike", profile.Effects[0].Status.ID)
	s.Equal(spells.TrueStrikeTargetHole, profile.Effects[0].CounterpartHole)
}

// True Strike IS a concentration cantrip (rpg-project#407 R8), and its two
// turn ends are its status's own clock (rpg-project#1932): it gives
// concentrating and no spell_lasting.
func (s *CastContentSuite) TestTrueStrikeDeclaresConcentration() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.TrueStrike, SpellSaveDC: 13})

	s.Require().NotNil(definition)
	s.Require().NotNil(definition.Cast.Concentrating)
	s.Nil(definition.Cast.Lasting, "the status counts its own turn ends")
	s.Equal(2, spells.TrueStrikeTurnEnds,
		"the end of the casting turn, then the end of the next one")
}

func (s *CastContentSuite) TestViciousMockeryDeclaresNone() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: 13})

	s.Require().NotNil(definition)
	s.Nil(definition.Cast.Concentrating, "an insult that landed needs nobody to hold it")
}

func (s *CastContentSuite) TestACantripWithNoContentMintsNothing() {
	for _, id := range []spells.Spell{spells.MageHand, spells.Light, spells.Prestidigitation} {
		s.Nil(spells.CastDefinition(spells.CastDefinitionInput{Spell: id, SpellSaveDC: 13}), "%s has no cast content in this build", id)
		s.False(spells.HasCastProfile(id))
	}
}

func (s *CastContentSuite) TestASpellThisBuildNeverHeardOfMintsNothing() {
	s.Nil(spells.CastDefinition(spells.CastDefinitionInput{Spell: "song-of-nothing", SpellSaveDC: 13}))
	s.False(spells.HasCastProfile("song-of-nothing"))
}

// TestTheBardsListHoldsWhatThisBuildOffers deliberately does NOT pin the list's
// length.
//
// It used to (s.Len(BardCantrips, 11)), and that assertion tested nothing about
// the list while making every future addition an edit to a test that was never
// about the addition. What is worth pinning is that a named cantrip is present.
func (s *CastContentSuite) TestTheBardsListHoldsWhatThisBuildOffers() {
	s.Contains(spells.BardCantrips, spells.TrueStrike)
	s.Contains(spells.BardCantrips, spells.ViciousMockery)
	s.Contains(spells.BardCantrips, spells.MageHand)
	s.Contains(spells.BardCantrips, spells.Thunderclap)
}

// Castable is the subset of a class's list that has cast content, in the order
// the list gave. Named for the property rather than for a count: the count is
// the part that changes every time a cantrip grows a profile, and a test whose
// NAME goes stale is a test people stop trusting.
//
// Blade Ward leads because spells.BardCantrips opens in book order, and its
// arrival is the moment the bard's cantrip pick stops being "choose 2 of 2".
// Thunderclap trails because it is not on the 2014 book list at all: the list
// is what THIS BUILD offers a bard, book order first and additions after.
func (s *CastContentSuite) TestCastableIsTheSubsetWithProfilesInListOrder() {
	s.Equal([]spells.Spell{spells.BladeWard, spells.TrueStrike, spells.ViciousMockery, spells.Thunderclap},
		spells.Castable(spells.BardCantrips))
}

// TestThunderclapDeclaresAShapeRatherThanATarget is the first content in this
// build that names a region of space instead of a creature.
//
// Everything else the toolkit can cast, it casts at somebody a caller picked.
// This one says WHERE and lets the engine work out WHO — which is the whole
// capability, and the reason the spell is here at all.
func (s *CastContentSuite) TestThunderclapDeclaresAShapeRatherThanATarget() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{
		Spell: spells.Thunderclap, SpellSaveDC: 13,
	})
	s.Require().NotNil(definition, "a spell missing from the byID map mints a nil definition, silently")
	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Require().NoError(profile.Validate())

	s.Equal(actions.CastTargetArea, profile.Target)
	s.Zero(profile.MinTargets, "the caller names nobody")
	s.Zero(profile.MaxTargets)

	s.Require().NotNil(profile.Area)
	s.Equal(actions.AreaRadius, profile.Area.Footprint.Shape)
	s.Equal(spells.ThunderclapRadiusFeet, profile.Area.Footprint.SizeFeet)
	s.Equal(actions.AreaOriginCaster, profile.Area.Footprint.Origin)
	s.Equal(actions.AreaCatchesOthers, profile.Area.Catches,
		`"each creature other than you" — the caster stands in their own burst`)

	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.CON}, profile.Save.Abilities)
	s.Require().Len(profile.Damage, 1)
	s.Equal(damage.Thunder, profile.Damage[0].Type)
	s.Equal(spells.ThunderclapDamage, profile.Damage[0].Dice)
}

func (s *CastContentSuite) TestEveryCastableCantripHasAValidDefinition() {
	for _, id := range spells.Castable(spells.BardCantrips) {
		definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: id, SpellSaveDC: 13})
		s.Require().NotNil(definition, "%s", id)
		s.Require().NoError(definition.Validate(), "%s", id)
		s.Nil(definition.Attack, "%s declares a cast, not an attack", id)
		s.Require().NotNil(definition.Cost, "%s", id)
		s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard], "%s", id)
		s.Empty(definition.Cost.Pools, "%s is a cantrip", id)
	}
}

// TestThunderwaveDeclaresACubeAndAPush is the first content in this build that
// MOVES a creature that did not choose to move.
//
// Thunderclap proved a cast can say WHERE and let the engine work out WHO.
// This one proves a cast can say what happens to them afterwards without
// naming a single cell: a policy, a budget, and the layer that owns the map
// deciding where the body actually stops.
func (s *CastContentSuite) TestThunderwaveDeclaresACubeAndAPush() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{
		Spell: spells.Thunderwave, SpellSaveDC: 13,
	})
	s.Require().NotNil(definition, "a spell missing from the byID map mints a nil definition, silently")
	s.Equal(*refs.Spells.Thunderwave(), definition.Ref)
	s.Require().NoError(definition.Validate())

	s.Require().NotNil(definition.Cost)
	s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, definition.Cost.Pools[resources.SpellSlotLevel1], "a levelled spell spends a level-1 slot")

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(actions.CastTargetArea, profile.Target)
	s.Zero(profile.MinTargets, "the caller names nobody")
	s.Zero(profile.MaxTargets)

	s.Require().NotNil(profile.Area)
	s.Equal(actions.AreaBox, profile.Area.Footprint.Shape)
	s.Equal(spells.ThunderwaveCubeFeet, profile.Area.Footprint.SizeFeet)
	s.Equal(actions.AreaOriginCasterEdge, profile.Area.Footprint.Origin,
		`"a 15-foot cube originating from you" — the caster is never under it`)
	s.Equal(actions.AreaCatchesOthers, profile.Area.Catches)

	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.CON}, profile.Save.Abilities)
	s.Equal(13, profile.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Half, profile.Save.OnSuccess, "half exists now; the row promised to flip")

	s.Require().Len(profile.Damage, 1)
	s.Equal(damage.Thunder, profile.Damage[0].Type)
	s.Equal(spells.ThunderwaveDamage, profile.Damage[0].Dice)

	s.Require().NotNil(profile.Move)
	s.Equal(actions.MoveLine, profile.Move.Policy, "straight away from the caster; a shove looks for nothing better")
	s.Equal(spells.ThunderwavePushCells, profile.Move.Cells)
	s.False(profile.Move.Speed, "a fixed ten feet, not the mover's own legs")
	s.Equal(actions.PaysNothing, profile.Move.Pays, "being shoved costs the creature nothing")
	s.False(profile.Move.Provokes, "and fires nobody's reaction on the way")
}

// TestDissonantWhispersRunsTheTargetAwayAndChargesItForIt is the first content
// in this build that makes a creature MOVE ITSELF.
//
// Thunderwave proved a cast can shove a body along a line for free. This one
// proves the other kind: the target is not thrown, it runs — as far as its own
// legs carry it, away from the caster by the ruler, paying its reaction for the
// privilege and drawing every opportunity attack on the way out. Three fields
// Thunderwave left at zero, all non-zero here, and each of them a rule the
// spell's text actually states.
func (s *CastContentSuite) TestDissonantWhispersRunsTheTargetAwayAndChargesItForIt() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{
		Spell: spells.DissonantWhispers, SpellSaveDC: 13,
	})
	s.Require().NotNil(definition, "a spell missing from the byID map mints a nil definition, silently")
	s.Equal(*refs.Spells.DissonantWhispers(), definition.Ref)
	s.Require().NoError(definition.Validate())

	s.Require().NotNil(definition.Cost)
	s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, definition.Cost.Pools[resources.SpellSlotLevel1], "a levelled spell spends a level-1 slot")

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(spells.DissonantWhispersRangeFeet, profile.RangeFeet)
	s.Equal(actions.CastTargetOneCreature, profile.Target)
	s.Equal(1, profile.MinTargets, "one creature, named by the caster")
	s.Equal(1, profile.MaxTargets)
	s.Nil(profile.Area, "a named creature is not an area")

	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.WIS}, profile.Save.Abilities)
	s.Equal(13, profile.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Half, profile.Save.OnSuccess, "a made save still hears the whisper, just quieter")
	s.Equal(saves.RecurrenceNone, profile.Save.Recurrence, "one save, at the moment it lands")

	s.Require().Len(profile.Damage, 1)
	s.Equal(damage.Psychic, profile.Damage[0].Type)
	s.Equal(spells.DissonantWhispersDamage, profile.Damage[0].Dice)
	s.Empty(profile.Effects, "it delivers no condition, which is what lets its save buy half")

	s.Require().NotNil(profile.Move)
	s.Equal(actions.MoveAway, profile.Move.Policy, "as far from the caster as the ruler measures")
	s.True(profile.Move.Speed, "the budget is the mover's own legs, which content cannot know")
	s.Zero(profile.Move.Cells, "and therefore not a fixed count")
	s.Equal(actions.PaysReaction, profile.Move.Pays, "the flight costs the target its reaction")
	s.True(profile.Move.Provokes, "running is running: everyone in reach gets their swing")
}

// TestEveryLevelOneSpellSpendsTheSameSlot — the slot cost is a function of the
// spell's LEVEL and nothing else, so unrelated level-1 spells declare it
// through one call rather than through hand-written profiles that could drift
// apart.
func (s *CastContentSuite) TestEveryLevelOneSpellSpendsTheSameSlot() {
	for _, id := range []spells.Spell{spells.Bane, spells.Thunderwave, spells.DissonantWhispers} {
		definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: id, SpellSaveDC: 13})
		s.Require().NotNil(definition, "%s", id)
		s.Require().NotNil(definition.Cost, "%s", id)
		s.Equal(1, definition.Cost.Pools[resources.SpellSlotLevel1], "%s", id)
		s.Len(definition.Cost.Pools, 1, "%s spends one pool and no other", id)
	}
}

// TestCommandCarriesItsMenuAndBindsBothKeys — Command is the first spell whose
// caster makes a choice at cast time, and the first whose delivered condition
// needs two things filled in by the engine: who cast it, and which word was
// picked.
func (s *CastContentSuite) TestCommandCarriesItsMenuAndBindsBothKeys() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Command, SpellSaveDC: 13})

	s.Require().NotNil(definition, "a spell missing from the byID map mints a nil definition, silently")
	s.Equal(*refs.Spells.Command(), definition.Ref)
	s.Require().NoError(definition.Validate())

	s.Require().NotNil(definition.Cost)
	s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, definition.Cost.Pools[resources.SpellSlotLevel1], "a levelled spell spends a level-1 slot")

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(spells.CommandRangeFeet, profile.RangeFeet)
	s.Equal(actions.CastTargetOneCreature, profile.Target)
	s.Equal(1, profile.MinTargets, "one creature, named by the caster")
	s.Equal(1, profile.MaxTargets)
	s.Nil(profile.Area, "a named creature is not an area")
	s.Nil(profile.Move, "the spell moves nobody: the condition it leaves is what drives the turn")
	s.Empty(profile.Damage, "a one-word command deals none")

	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.WIS}, profile.Save.Abilities)
	s.Equal(13, profile.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Negated, profile.Save.OnSuccess, "you obey or you do not; there is no half a word")
	s.Equal(saves.RecurrenceNone, profile.Save.Recurrence, "one save, at the moment it lands")

	// THE PAIRING, not just the presence. An id and the label beside it are
	// two halves of one word: the picker draws the label and the condition
	// stores the id, which the layer driving the compelled turn switches on.
	// Swap two ids and every other assertion here still passes, while a player
	// pressing Approach gets a creature that runs. Asserted as the whole slice
	// because the ORDER is what a picker draws top to bottom.
	// The prose beside each word is asserted by its own test; this one claims
	// only the pairing, so descriptions are cleared on a copy.
	pairs := make([]actions.CastOption, 0, len(profile.Options))
	for _, option := range profile.Options {
		option.Description = ""
		pairs = append(pairs, option)
	}
	s.Equal([]actions.CastOption{
		{ID: spells.CommandWordApproach, Label: "Approach"},
		{ID: spells.CommandWordFlee, Label: "Flee"},
		{ID: spells.CommandWordGrovel, Label: "Grovel"},
	}, pairs)
	s.Equal("approach", spells.CommandWordApproach, "the id the request sends back and the condition stores")
	s.Equal("flee", spells.CommandWordFlee)
	s.Equal("grovel", spells.CommandWordGrovel)

	s.True(profile.HasOption(spells.CommandWordApproach))
	s.True(profile.HasOption(spells.CommandWordFlee))
	s.True(profile.HasOption(spells.CommandWordGrovel))
	s.False(profile.HasOption("halt"),
		"Halt is a one-row addition and is not in this slice: it is the word with no route and no effect")

	s.Require().Len(profile.Effects, 1)
	effect := profile.Effects[0]
	s.Equal(actions.CastRecipientTarget, effect.Recipient, "the compulsion lands on whoever failed")
	s.Equal("commanded", effect.Status.ID)
	s.Empty(effect.CounterpartHole, "the caster, whom Approach and Flee measure from, is its giver")
	// Each option writes its word and its compulsion as data (call 21b):
	// approach walks toward, flee dashes away ("by the fastest available
	// means", 2014), each standing when it can get no farther; grovel is an
	// act, so it writes no way at all.
	s.Equal(map[string]any{spells.CommandWordParameter: spells.CommandWordApproach,
		spells.CommandDirectionParameter: "toward", spells.CommandPaceParameter: "walk", spells.CommandCorneredParameter: "stand"},
		effect.WithByOption[spells.CommandWordApproach])
	s.Equal(map[string]any{spells.CommandWordParameter: spells.CommandWordFlee,
		spells.CommandDirectionParameter: "away", spells.CommandPaceParameter: "dash", spells.CommandCorneredParameter: "stand"},
		effect.WithByOption[spells.CommandWordFlee])
	s.Equal(map[string]any{spells.CommandWordParameter: spells.CommandWordGrovel,
		spells.CommandDirectionParameter: "", spells.CommandPaceParameter: "", spells.CommandCorneredParameter: ""},
		effect.WithByOption[spells.CommandWordGrovel])
}

// TestEveryCommandOptionIsLabelledForAPersonToRead — the client draws what it
// was sent and infers nothing, so a missing label is a blank button and a
// derived one would be this spell's words written somewhere that does not own
// them.
func (s *CastContentSuite) TestEveryCommandOptionIsLabelledForAPersonToRead() {
	profile := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Command, SpellSaveDC: 13}).Cast

	for _, option := range profile.Options {
		s.NotEmpty(option.ID, "an option the request could not name")
		s.NotEmpty(option.Label, "%s has nothing to draw on a button", option.ID)
	}
}

// TestOnlyDeclaredChoiceSpellsOfferAMenu prevents accidental menus on other spells.
func (s *CastContentSuite) TestOnlyDeclaredChoiceSpellsOfferAMenu() {
	for id := range spells.SpellData {
		definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: id, SpellSaveDC: 13})
		if definition == nil || id == spells.Command || id == spells.Thornwhip {
			continue
		}
		s.Require().NotNil(definition.Cast, "%s minted a definition with no cast profile", id)
		s.Empty(definition.Cast.Options, "%s declares a menu nobody asked it for", id)
		for _, effect := range definition.Cast.Effects {
			s.Nil(effect.WithByOption, "%s reads an option it never offers", id)
		}
	}
}

func (s *CastContentSuite) TestGuidingBoltDeclaresSpellAttackAndOnHitLight() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.GuidingBolt, SpellAttackBonus: 5})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(120, d.Cast.RangeFeet)
	s.Nil(d.Cast.Concentrating)
	s.Nil(d.Cast.Save)
	a := d.Cast.Attack
	s.Require().NotNil(a)
	s.Equal(actions.AttackCategorySpell, a.Category)
	s.Equal(5, a.AttackBonus)
	s.Nil(a.Weapon)
	s.Nil(a.Ability)
	s.Equal([]damage.Damage{{Dice: "4d6", Type: damage.Radiant}}, a.Damage)
	s.Require().Len(a.OnHitStatuses, 1)
	s.Equal("guiding_bolt", a.OnHitStatuses[0].ID)
}

func (s *CastContentSuite) TestInflictWoundsDeclaresTouchSpellAttack() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.InflictWounds, SpellAttackBonus: 5})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(5, d.Cast.RangeFeet)
	s.Equal(actions.CastTargetTouch, d.Cast.Target)
	s.Nil(d.Cast.Attack.Delivery.Ranged)
	s.Equal(5, d.Cast.Attack.Delivery.Melee.ReachFeet)
	s.Nil(d.Cast.Concentrating)
	s.Nil(d.Cast.Save)
	a := d.Cast.Attack
	s.Require().NotNil(a)
	s.Equal(actions.AttackCategorySpell, a.Category)
	s.Equal(5, a.AttackBonus)
	s.Nil(a.Weapon)
	s.Nil(a.Ability)
	s.Equal([]damage.Damage{{Dice: "3d10", Type: damage.Necrotic}}, a.Damage)
}

func (s *CastContentSuite) TestShieldOfFaithDeclaresBonusActionAndOwnedProtection() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ShieldOfFaith})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(combat.SpellCastingBonusAction, d.Cast.Casting.Time)
	s.Equal(1, d.Cast.Casting.Level)
	s.Equal(1, d.Cost.Slots[coreCombat.ActionBonus])
	s.Zero(d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(60, d.Cast.RangeFeet)
	s.Equal(actions.CastTargetKnownCreature, d.Cast.Target)
	s.Equal(1, d.Cast.MinTargets)
	s.Equal(1, d.Cast.MaxTargets)
	s.Require().Len(d.Cast.Effects, 1)
	s.Equal("shield_of_faith", d.Cast.Effects[0].Status.ID)
	s.assertMaintenance(d.Cast, 100)
	s.Nil(d.Cast.Attack)
	s.Nil(d.Cast.Save)
}

func (s *CastContentSuite) TestDivineFavorDeclaresBonusActionAndOwnedProtection() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.DivineFavor})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(combat.SpellCastingBonusAction, d.Cast.Casting.Time)
	s.Equal(1, d.Cast.Casting.Level)
	s.Equal(1, d.Cost.Slots[coreCombat.ActionBonus])
	s.Zero(d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(5, d.Cast.RangeFeet)
	s.Equal(actions.CastTargetSelf, d.Cast.Target)
	s.Zero(d.Cast.MinTargets)
	s.Zero(d.Cast.MaxTargets)
	s.Require().Len(d.Cast.Effects, 1)
	s.Equal("divine_favor", d.Cast.Effects[0].Status.ID)
	s.Empty(d.Cast.Effects[0].CounterpartHole)
	s.Equal(actions.CastRecipientCaster, d.Cast.Effects[0].Recipient)
	s.assertMaintenance(d.Cast, 10)
	s.Nil(d.Cast.Attack)
	s.Nil(d.Cast.Save)
}

func (s *CastContentSuite) TestFogCloudDeclaresPersistentSightWithoutRecipientsOrDice() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FogCloud})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(120, d.Cast.RangeFeet)
	s.Equal(actions.CastTargetArea, d.Cast.Target)
	s.Equal(0, d.Cast.MinTargets)
	s.Equal(0, d.Cast.MaxTargets)
	s.Require().NotNil(d.Cast.Area)
	s.Equal(actions.AreaOriginPoint, d.Cast.Area.Footprint.Origin)
	s.Equal(20, d.Cast.Area.Footprint.SizeFeet)
	s.Require().NotNil(d.Cast.Area.Place, "the cloud is a place")
	s.Equal(status.FogCloudID, d.Cast.Area.Place.Status.ID)
	s.Equal(actions.PlaceAnchorPoint, d.Cast.Area.Place.Anchor)
	s.Equal("In Fog", d.Cast.Area.Place.Told)
	s.Require().NotNil(d.Cast.Concentrating, "the caster concentrates under the cast's link")
	s.Equal(status.ConcentratingID, d.Cast.Concentrating.ID)
	s.Require().NotNil(d.Cast.Lasting)
	s.Equal(map[string]any{status.NumberRounds: 600}, d.Cast.Lasting.With, "an hour of rounds")
	s.Empty(d.Cast.Damage)
	s.Empty(d.Cast.Effects)
	s.Nil(d.Cast.Save)
	s.Nil(d.Cast.Healing)
	clone := d.Clone()
	clone.Cast.Concentrating, clone.Cast.Lasting = nil, nil
	s.Error(clone.Validate(), "nothing would close the place")
	clone = d.Clone()
	clone.Cast.Area.Place.Status.ID = "changed"
	s.Equal(status.FogCloudID, d.Cast.Area.Place.Status.ID)
}

func (s *CastContentSuite) TestBurningHandsDeclaresTriangleAndDexterityHalfFire() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.BurningHands, SpellSaveDC: 13})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(actions.CastTargetArea, d.Cast.Target)
	s.Equal(actions.Footprint{Shape: actions.AreaTriangle, SizeFeet: 15, Origin: actions.AreaOriginCaster}, d.Cast.Area.Footprint)
	s.Equal(actions.AreaCatchesOthers, d.Cast.Area.Catches)
	s.Equal([]abilities.Ability{abilities.DEX}, d.Cast.Save.Abilities)
	s.Equal(13, d.Cast.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Half, d.Cast.Save.OnSuccess)
	s.Equal([]damage.Damage{{Dice: "3d6", Type: damage.Fire}}, d.Cast.Damage)
	s.Nil(d.Cast.Move)
	s.Nil(d.Cast.Concentrating)
	s.Contains(spells.Selectable([]spells.Spell{spells.BurningHands}), spells.BurningHands)
}

func (s *CastContentSuite) TestFaerieFireDeclaresSharedPointBoxSaveAndConcentration() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FaerieFire, SpellSaveDC: 13})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Equal(1, d.Cost.Pools[resources.SpellSlotLevel1])
	s.Equal(actions.CastTargetArea, d.Cast.Target)
	s.Equal(actions.Footprint{Shape: actions.AreaBox, SizeFeet: 20, Origin: actions.AreaOriginPoint}, d.Cast.Area.Footprint)
	s.Equal(actions.AreaCatchesEveryone, d.Cast.Area.Catches)
	s.Equal([]abilities.Ability{abilities.DEX}, d.Cast.Save.Abilities)
	s.Equal(13, d.Cast.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Negated, d.Cast.Save.OnSuccess)
	s.Empty(d.Cast.Damage)
	s.Equal(60, d.Cast.RangeFeet)
	s.Equal("faerie_fire", d.Cast.Effects[0].Status.ID)
	s.Nil(d.Cast.Move)
	s.assertMaintenance(d.Cast, 10)
	s.Contains(spells.Selectable([]spells.Spell{spells.FaerieFire}), spells.FaerieFire)
}

func (s *CastContentSuite) TestPoisonSprayCarriesOnlyItsSaveAndPoisonDamage() {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.PoisonSpray, SpellSaveDC: 14})
	s.Require().NotNil(definition)
	s.Require().NoError(definition.Validate())
	s.Equal(refs.Spells.PoisonSpray().String(), definition.Ref.String())
	s.Equal("Poison Spray", definition.Name)
	s.Nil(definition.Attack)
	s.Require().NotNil(definition.Cost)
	s.Equal(1, definition.Cost.Slots[coreCombat.ActionStandard])
	s.Empty(definition.Cost.Pools, "cantrips spend no spell-slot pool")

	profile := definition.Cast
	s.Require().NotNil(profile)
	s.Equal(10, profile.RangeFeet)
	s.Equal(actions.CastTargetOneCreature, profile.Target)
	s.Require().NotNil(profile.Save)
	s.Equal([]abilities.Ability{abilities.CON}, profile.Save.Abilities)
	s.Equal(14, profile.Save.DC.DC(saves.DCInput{}))
	s.Equal(saves.Negated, profile.Save.OnSuccess)
	s.Equal(saves.RecurrenceNone, profile.Save.Recurrence)
	s.Require().Len(profile.Damage, 1)
	s.Equal("1d12", profile.Damage[0].Dice)
	s.Equal(damage.Poison, profile.Damage[0].Type)
	s.Empty(profile.Effects, "Poison Spray leaves no condition behind")
	s.Nil(profile.Concentrating)
}

func (s *CastContentSuite) TestShillelaghRequiresHeldEligibleWeaponAndBindsOneOrOffersBoth() {
	input := spells.CastDefinitionInput{Spell: spells.Shillelagh, SpellcastingAbility: abilities.WIS}
	s.Nil(spells.CastDefinition(input))
	input.HeldWeapons = []spells.HeldWeapon{{Slot: "main_hand", ItemID: "sword", WeaponID: weapons.Longsword, Name: "Longsword"}}
	s.Nil(spells.CastDefinition(input))
	input.HeldWeapons = append(input.HeldWeapons, spells.HeldWeapon{Slot: "off_hand", ItemID: "club", WeaponID: weapons.Club, Name: "Club"})
	d := spells.CastDefinition(input)
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(1, d.Cost.Slots[coreCombat.ActionBonus])
	s.Empty(d.Cost.Pools)
	s.Equal(0, d.Cast.Casting.Level)
	s.Equal(combat.SpellCastingBonusAction, d.Cast.Casting.Time)
	s.Nil(d.Cast.Concentrating)
	s.Empty(d.Cast.Options)
	s.Empty(d.Cast.Damage)
	s.Nil(d.Cast.Attack)
	s.Equal(map[string]any{"ability": "wis", "slot": "off_hand", "item": "club"}, d.Cast.Effects[0].Status.With,
		"the one club in hand is the one enchanted")
	input.HeldWeapons[0] = spells.HeldWeapon{Slot: "main_hand", ItemID: "club", WeaponID: weapons.Club, Name: "Club"}
	d = spells.CastDefinition(input)
	s.Require().NoError(d.Validate())
	s.Require().Len(d.Cast.Options, 2)
	s.NotEqual(d.Cast.Options[0].ID, d.Cast.Options[1].ID, "identical catalog weapons remain distinct choices")
	s.Len(d.Cast.Effects[0].WithByOption, 2, "each hand is an option naming its own slot and item")
}

func (s *CastContentSuite) TestThornWhipDeclaresOptionalOnHitPull() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Thornwhip})
	s.Require().NotNil(d)
	s.Require().NoError(d.Validate())
	s.Equal(30, d.Cast.RangeFeet)
	s.Equal(1, d.Cost.Slots[coreCombat.ActionStandard])
	s.Empty(d.Cost.Pools)
	s.Nil(d.Cast.Save)
	s.Nil(d.Cast.Concentrating)
	s.Require().NotNil(d.Cast.Attack.Delivery.Melee)
	s.Equal(30, d.Cast.Attack.Delivery.Melee.ReachFeet)
	s.Equal(actions.MovePull, d.Cast.Move.Policy)
	s.Equal(actions.PaysNothing, d.Cast.Move.Pays)
	s.False(d.Cast.Move.Provokes)
	for option, cells := range map[string]int{"no-pull": 0, "pull-5": 1, "pull-10": 2} {
		move, err := d.Cast.Move.ForOption(option)
		if cells == 0 {
			s.Require().Nil(move)
			s.Require().ErrorIs(err, actions.ErrZeroDistance)
		} else {
			s.Require().NoError(err)
			s.Require().NotNil(move)
			s.Equal(cells, move.Cells)
		}
	}
	_, err := d.Cast.Move.ForOption("pull-15")
	s.Error(err)
	clone := d.Clone()
	clone.Cast.Move.CellsByOption["pull-10"] = 3
	s.Error(clone.Validate())
	s.Equal(2, d.Cast.Move.CellsByOption["pull-10"])
	clone = d.Clone()
	delete(clone.Cast.Move.CellsByOption, "no-pull")
	s.Error(clone.Validate())
}

// TestEachCommandWordCompelsAsData (door: the commanded status as a Command
// option gives it, read off the sheet): approach and flee compel as data
// (toward the caster walking, away from it dashing, standing when cornered), each
// with its word beside; grovel is an act and carries no way. Catches: an
// option whose holes do not reach the compulsion, or a word whose data
// says the wrong way.
func (s *CastContentSuite) TestEachCommandWordCompelsAsData() {
	profile := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Command, SpellSaveDC: 13}).Cast
	effect := profile.Effects[0]
	for word, want := range map[string]status.Compelled{
		spells.CommandWordApproach: {Word: "approach", By: "cleric-1", Direction: status.CompelToward, Pace: status.PaceWalk, Cornered: status.CorneredStand},
		spells.CommandWordFlee:     {Word: "flee", By: "cleric-1", Direction: status.CompelAway, Pace: status.PaceDash, Cornered: status.CorneredStand},
		spells.CommandWordGrovel:   {Word: "grovel", By: "cleric-1"},
	} {
		with := map[string]any{status.GiverHole: "cleric-1"}
		for k, v := range effect.Status.With {
			with[k] = v
		}
		for k, v := range effect.WithByOption[word] {
			with[k] = v
		}
		given, err := status.RulebookGame().Give(&status.GiveInput{ID: effect.Status.ID, With: with})
		s.Require().NoError(err, word)
		read, err := status.ReadSheet(status.Held{given.Status}, status.SheetFacts{})
		s.Require().NoError(err, word)
		s.Require().NotNil(read.Compelled, word)
		s.Equal(want, *read.Compelled, word)
	}
}
