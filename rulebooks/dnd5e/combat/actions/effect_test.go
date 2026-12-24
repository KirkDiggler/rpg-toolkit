// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// EffectProfileSuite covers the fourth body: an action that does something to
// someone without a weapon and without a spell.
type EffectProfileSuite struct {
	suite.Suite
}

func TestEffectProfileSuite(t *testing.T) { suite.Run(t, new(EffectProfileSuite)) }

func (s *EffectProfileSuite) ref(id string) core.Ref {
	return core.Ref{Module: "dnd5e", Type: "features", ID: id}
}

func (s *EffectProfileSuite) healingDeclaration() *healing.Declaration {
	fighter := core.Ref{Module: "dnd5e", Type: "classes", ID: "fighter"}
	return &healing.Declaration{Dice: "1d10", Modifiers: []healing.Modifier{{
		Source: dnd5eEvents.RollSource{Ref: &fighter, Name: "Fighter", Label: "Fighter level", SourceID: "hero"},
		Amount: 3,
	}}}
}

func (s *EffectProfileSuite) effect() actions.Definition {
	return actions.Definition{
		Ref: s.ref("second_wind"), Name: "Second Wind", Description: "Catch your breath.",
		Effect: &actions.EffectProfile{To: actions.EffectSelf, Healing: s.healingDeclaration()},
	}
}

func (s *EffectProfileSuite) attackProfile() *actions.AttackProfile {
	return &actions.AttackProfile{
		Category: actions.AttackCategoryWeapon,
		Delivery: actions.AttackDelivery{Melee: &actions.MeleeDelivery{ReachFeet: 5}},
		Damage:   []damage.Damage{{Dice: "1d8", Type: damage.Bludgeoning}},
	}
}

func (s *EffectProfileSuite) TestAnEffectAloneIsADefinition() {
	s.Require().NoError(s.effect().Validate())
}

func (s *EffectProfileSuite) TestAnEffectAndAnAttackAreRefused() {
	definition := s.effect()
	definition.Attack = s.attackProfile()

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "exactly one")
}

func (s *EffectProfileSuite) TestNoBodyAtAllIsRefused() {
	definition := s.effect()
	definition.Effect = nil

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "exactly one")
}

func (s *EffectProfileSuite) TestAnEffectThatDoesNothingIsRefused() {
	definition := s.effect()
	definition.Effect.Healing = nil

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "exactly one thing: a heal, a condition or a status, and it has none of them")
}

func (s *EffectProfileSuite) TestAnEffectOnSomeoneElseIsRefusedNamingSelf() {
	definition := s.effect()
	definition.Effect.To = "ally"

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), string(actions.EffectSelf))
}

func (s *EffectProfileSuite) TestMalformedHealingDiceCarryTheDeclarationsOwnMessage() {
	definition := s.effect()
	definition.Effect.Healing.Dice = "ten"
	own := definition.Effect.Healing.Validate()
	s.Require().Error(own)

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), own.Error())
}

func (s *EffectProfileSuite) TestCloneDetachesTheHealingModifiers() {
	original := s.effect()

	clone := original.Clone()
	clone.Effect.Healing.Modifiers[0].Amount = 99
	clone.Effect.Healing.Modifiers[0].Source.Ref.ID = "changed"
	clone.Effect.Healing.Dice = "9d9"
	clone.Effect.To = "ally"

	s.Equal(3, original.Effect.Healing.Modifiers[0].Amount)
	s.Equal("fighter", original.Effect.Healing.Modifiers[0].Source.Ref.ID)
	s.Equal("1d10", original.Effect.Healing.Dice)
	s.Equal(actions.EffectSelf, original.Effect.To)
	s.NotSame(original.Effect, clone.Effect)
}

func (s *EffectProfileSuite) TestTheDefinitionRoundTripsThroughJSON() {
	original := s.effect()

	data, err := json.Marshal(original)
	s.Require().NoError(err)
	s.Contains(string(data), `"effect"`)
	s.NotContains(string(data), `"attack"`)
	var loaded actions.Definition
	s.Require().NoError(json.Unmarshal(data, &loaded))

	s.Equal(original, loaded)
	s.Require().NoError(loaded.Validate())
}

// A healing spell with no attack answers Describe with its prose and no
// attack facts; an effect answers the same way: its prose, and no damage,
// grip or delivery, without being refused.
func (s *EffectProfileSuite) TestDescribeAnswersAsForAHealingSpellWithNoAttack() {
	out, err := actions.Describe(&actions.DescribeInput{Definition: s.effect()})

	s.Require().NoError(err)
	s.Equal("Catch your breath.", out.Description)
	s.Empty(out.Facts.Damage)
	s.Equal(actions.GripNone, out.Facts.Grip)
	s.Nil(out.Facts.Melee)
	s.Nil(out.Facts.Ranged)
	s.Nil(out.Facts.Cast, "an effect is not a cast and states no cast facts")
}

// A sequence step that names an effect definition is passed as a cast
// component is: resolved, and a clone of the repertoire's own definition.
func (s *EffectProfileSuite) TestASequenceStepMayNameAnEffect() {
	effect := s.effect()
	swing := actions.Definition{Ref: s.ref("swing"), Name: "Swing", Attack: s.attackProfile()}
	script := actions.Definition{
		Ref: s.ref("flurry"), Name: "Flurry",
		Sequence: &actions.SequenceProfile{Steps: []actions.SequenceStep{{Action: effect.Ref}, {Action: swing.Ref}}},
	}

	components, err := actions.ResolveSequence(script, []actions.Definition{script, effect, swing})

	s.Require().NoError(err)
	s.Require().Len(components, 2)
	s.Require().NotNil(components[0].Definition.Effect)
	s.NotSame(effect.Effect, components[0].Definition.Effect, "the component is a clone")
	s.Equal(effect.Effect, components[0].Definition.Effect)
}

func (s *EffectProfileSuite) conditionRef(id string) core.Ref {
	return core.Ref{Module: "dnd5e", Type: "conditions", ID: id}
}

// raging is Rage's status as the description says it: the raging condition
// with its bonus read from the barbarian's level (conditions.RagingBindings).
func (s *EffectProfileSuite) raging() *actions.ConditionApplication {
	return &actions.ConditionApplication{
		Ref:        s.conditionRef("raging"),
		Parameters: json.RawMessage(`{"damage_bonus":{"barbarian_level":true}}`),
	}
}

func (s *EffectProfileSuite) statusDefinition() actions.Definition {
	return actions.Definition{
		Ref: s.ref("rage"), Name: "Rage", Description: "Enter a rage.",
		Effect: &actions.EffectProfile{To: actions.EffectSelf, Condition: s.raging()},
	}
}

func (s *EffectProfileSuite) TestAStatusAloneIsAnEffect() {
	s.Require().NoError(s.statusDefinition().Effect.Validate())
	s.Require().NoError(s.statusDefinition().Validate())
}

func (s *EffectProfileSuite) TestNeitherAHealNorAStatusIsRefused() {
	definition := s.statusDefinition()
	definition.Effect.Condition = nil

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "effect must do exactly one thing: a heal, a condition or a status, and it has none of them")
}

func (s *EffectProfileSuite) TestBothAHealAndAStatusAreRefused() {
	definition := s.statusDefinition()
	definition.Effect.Healing = s.healingDeclaration()

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "effect must do exactly one thing: a heal, a condition or a status, and it has more than one of them")
}

func (s *EffectProfileSuite) TestAStatusOnItsUserIsNotSavedAgainst() {
	definition := s.statusDefinition()
	definition.Effect.Condition.Save = &saves.SaveGate{
		Abilities: []abilities.Ability{abilities.CON}, DC: saves.DCStatic(10), OnSuccess: saves.Negated,
	}

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "an effect on its user is not saved against")
}

func (s *EffectProfileSuite) TestAStatusOnItsUserNamesNoCounterpart() {
	definition := s.statusDefinition()
	definition.Effect.Condition.CounterpartKey = "source_id"

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "an effect on its user names no counterpart")
}

func (s *EffectProfileSuite) TestAStatusThatIsNotAConditionRefIsRefused() {
	definition := s.statusDefinition()
	definition.Effect.Condition.Ref = s.ref("rage")

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "effect status is invalid: condition ref must use dnd5e:conditions, got dnd5e:features:rage")
}

func (s *EffectProfileSuite) TestStatusValuesThatAreNotJSONAreRefused() {
	definition := s.statusDefinition()
	definition.Effect.Condition.Parameters = json.RawMessage(`{"damage_bonus":`)

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "effect status is invalid: condition parameters must be valid JSON")
}

func (s *EffectProfileSuite) TestACloneOfAStatusIsIndependent() {
	original := s.statusDefinition()

	clone := original.Clone()
	clone.Effect.Condition.Parameters[2] = 'X'
	clone.Effect.Condition.Ref.ID = "changed"

	s.Equal(`{"damage_bonus":{"barbarian_level":true}}`, string(original.Effect.Condition.Parameters))
	s.Equal("raging", original.Effect.Condition.Ref.ID)
	s.NotSame(original.Effect.Condition, clone.Effect.Condition)
}

// The ref reads as a string, "dnd5e:conditions:raging", as core.Ref marshals.
func (s *EffectProfileSuite) TestAStatusRoundTripsThroughJSON() {
	original := s.statusDefinition()

	data, err := json.Marshal(original.Effect)
	s.Require().NoError(err)
	s.Equal(`{"to":"self","condition":{"ref":"dnd5e:conditions:raging",`+
		`"parameters":{"damage_bonus":{"barbarian_level":true}}}}`, string(data))
	var loaded actions.EffectProfile
	s.Require().NoError(json.Unmarshal(data, &loaded))

	s.Equal(*original.Effect, loaded)
	s.Require().NoError(loaded.Validate())
}

// A heal-only effect says nothing of a status: its bytes are what they were
// before the field existed.
func (s *EffectProfileSuite) TestAHealOnlyEffectsJSONCarriesNoCondition() {
	data, err := json.Marshal(s.effect().Effect)

	s.Require().NoError(err)
	s.Equal(`{"to":"self","healing":{"Dice":"1d10","Modifiers":[{"Source":{"Ref":"dnd5e:classes:fighter",`+
		`"Name":"Fighter","Label":"Fighter level","SourceID":"hero"},"Amount":3}]}}`, string(data))
}

// Test 7: the third kind. A given status alone is an effect; each pair with it
// is refused with the sentence that is true of two kinds as of three; nothing
// at all is refused.

func (s *EffectProfileSuite) bullsStrength() *actions.StatusGiving {
	return &actions.StatusGiving{
		ID:      "bulls-strength",
		Defined: json.RawMessage(`{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`),
		Rounds:  10,
	}
}

func (s *EffectProfileSuite) givenStatusDefinition() actions.Definition {
	return actions.Definition{
		Ref: core.Ref{Module: "dnd5e", Type: "actions", ID: "status"}, Name: "Bull's strength",
		Effect: &actions.EffectProfile{To: actions.EffectSelf, Status: s.bullsStrength()},
	}
}

func (s *EffectProfileSuite) TestAGivenStatusAloneIsAnEffect() {
	s.Require().NoError(s.givenStatusDefinition().Effect.Validate())
	s.Require().NoError(s.givenStatusDefinition().Validate())
}

func (s *EffectProfileSuite) TestAGivenStatusWithAHealIsRefused() {
	definition := s.givenStatusDefinition()
	s.Require().NoError(definition.Validate(), "the status alone is valid, so the refusal below is the heal's")
	definition.Effect.Healing = s.healingDeclaration()

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "effect must do exactly one thing: a heal, a condition or a status, and it has more than one of them")
}

func (s *EffectProfileSuite) TestAGivenStatusWithAConditionIsRefused() {
	definition := s.givenStatusDefinition()
	s.Require().NoError(definition.Validate(), "the status alone is valid, so the refusal below is the condition's")
	definition.Effect.Condition = s.statusDefinition().Effect.Condition

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "effect must do exactly one thing: a heal, a condition or a status, and it has more than one of them")
}

func (s *EffectProfileSuite) TestAnEffectOfNothingIsRefusedWhenItsStatusIsTaken() {
	definition := s.givenStatusDefinition()
	s.Require().NoError(definition.Validate(), "with the status it is valid")
	definition.Effect.Status = nil

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), "effect must do exactly one thing: a heal, a condition or a status, and it has none of them")
}

func (s *EffectProfileSuite) TestAGivenStatusWithNoIdOrNoBlockIsRefusedBySaying() {
	noID := s.givenStatusDefinition()
	noID.Effect.Status.ID = ""
	err := noID.Validate()
	s.Require().Error(err)
	s.Contains(err.Error(), "effect status is invalid: it names no id")

	// A giving with no block names a rulebook status, which counts its own
	// rounds: the author's ten rounds with no block are refused.
	noBlock := s.givenStatusDefinition()
	noBlock.Effect.Status.Defined = nil
	err = noBlock.Validate()
	s.Require().Error(err)
	s.Contains(err.Error(), `effect status "bulls-strength" is invalid: a rulebook status counts its own rounds, so rounds is left out`)

	negative := s.givenStatusDefinition()
	negative.Effect.Status.Rounds = -1
	err = negative.Validate()
	s.Require().Error(err)
	s.Contains(err.Error(), `effect status "bulls-strength" is invalid: rounds is -1; it is left out or at least 1`)
}

func (s *EffectProfileSuite) TestACloneOfAGivenStatusIsIndependent() {
	original := s.givenStatusDefinition()

	clone := original.Clone()
	clone.Effect.Status.Defined[2] = 'X'
	clone.Effect.Status.ID = "changed"

	s.Contains(string(original.Effect.Status.Defined), `{"name":"Bull's`)
	s.Equal("bulls-strength", original.Effect.Status.ID)
	s.NotSame(original.Effect.Status, clone.Effect.Status)
}

// Test 8: a clone of a given status carries what a second giving does, and
// shares no byte with the original.
func (s *EffectProfileSuite) TestACloneOfAGivenStatusCarriesWhatASecondGivingDoes() {
	original := s.givenStatusDefinition()
	original.Effect.Status.Again = actions.StatusAgainStartsOver

	clone := original.Clone()
	s.Equal(actions.StatusAgainStartsOver, clone.Effect.Status.Again)

	clone.Effect.Status.Again = actions.StatusAgainIgnored
	s.Equal(actions.StatusAgainStartsOver, original.Effect.Status.Again, "changing the clone leaves the original")
}

// A status given for no number of rounds leaves `rounds` out; the others'
// bytes carry no `status`.
func (s *EffectProfileSuite) TestAGivenStatusRoundTripsAndLeavesRoundsOutWhenNone() {
	original := s.givenStatusDefinition()
	data, err := json.Marshal(original.Effect)
	s.Require().NoError(err)
	s.Contains(string(data), `"rounds"`, "the reader shows the rounds when there are some")
	s.Contains(string(data), `"status"`, "and shows the status, by the same reader the heal's bytes are read with below")
	var loaded actions.EffectProfile
	s.Require().NoError(json.Unmarshal(data, &loaded))
	s.Equal(*original.Effect, loaded)

	original.Effect.Status.Rounds = 0
	data, err = json.Marshal(original.Effect)
	s.Require().NoError(err)
	s.NotContains(string(data), `"rounds"`)

	heal, err := json.Marshal(s.effect().Effect)
	s.Require().NoError(err)
	s.NotContains(string(heal), `"status"`)
}

// Test 9: a rulebook status is given by its id alone, with the numbers its
// holes need; it may land on another creature, which nothing else may.

func (s *EffectProfileSuite) ragingGiving() actions.Definition {
	return actions.Definition{
		Ref: core.Ref{Module: "dnd5e", Type: "features", ID: "rage"}, Name: "Rage",
		Effect: &actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{
			ID: "raging", With: map[string]any{"damage_bonus": 2},
		}},
	}
}

func (s *EffectProfileSuite) TestARulebookStatusIsGivenByIDWithItsNumbers() {
	definition := s.ragingGiving()

	s.Require().NoError(definition.Validate())
	s.True(definition.Effect.Status.Rulebook())
	id, ok := definition.RulebookStatusOnUser()
	s.True(ok)
	s.Equal("raging", id)
}

func (s *EffectProfileSuite) TestARulebookStatusCarriesNoAgainOfItsOwn() {
	definition := s.ragingGiving()
	definition.Effect.Status.Again = actions.StatusAgainStartsOver

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), `effect status "raging" is invalid: a rulebook status says its own again, so again is left out`)
}

func (s *EffectProfileSuite) TestAWithNamesNoEmptyHole() {
	definition := s.ragingGiving()
	definition.Effect.Status.With[""] = 1

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), `effect status "raging" is invalid: its with names an empty hole`)
}

func (s *EffectProfileSuite) TestAnAuthorsStatusIsNotARulebookStatusOnItsUser() {
	_, ok := s.givenStatusDefinition().RulebookStatusOnUser()
	s.False(ok, "an author's status says its own again; it is not refused as held")
}

func (s *EffectProfileSuite) TestAStatusMayLandOnAnother() {
	definition := s.ragingGiving()
	definition.Effect.To = actions.EffectOther

	s.Require().NoError(definition.Validate())
	_, ok := definition.RulebookStatusOnUser()
	s.False(ok, "a status given to another is not the user's to hold")
}

func (s *EffectProfileSuite) TestAHealMayNotLandOnAnother() {
	definition := s.effect()
	definition.Effect.To = actions.EffectOther

	err := definition.Validate()

	s.Require().Error(err)
	s.Contains(err.Error(), `effect target "other" is for a status only; a heal or a condition lands on "self"`)
}

func (s *EffectProfileSuite) TestACloneOfAGivingsWithIsIndependent() {
	original := s.ragingGiving()
	original.Effect.Status.With["nested"] = map[string]any{"die": "1d6"}

	clone := original.Clone()
	clone.Effect.Status.With["damage_bonus"] = 4
	clone.Effect.Status.With["nested"].(map[string]any)["die"] = "1d8"

	s.Equal(2, original.Effect.Status.With["damage_bonus"])
	s.Equal("1d6", original.Effect.Status.With["nested"].(map[string]any)["die"])
}

func (s *EffectProfileSuite) TestARulebookGivingRoundTripsWithNoDefinition() {
	data, err := json.Marshal(s.ragingGiving().Effect)
	s.Require().NoError(err)
	s.Equal(`{"to":"self","status":{"id":"raging","with":{"damage_bonus":2}}}`, string(data))
}
