// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// CheckGateSuite covers the check gate: a description's effect that lands only
// when its user passes an ability check. Nothing here rolls.
type CheckGateSuite struct {
	suite.Suite
}

func TestCheckGateSuite(t *testing.T) { suite.Run(t, new(CheckGateSuite)) }

func (s *CheckGateSuite) watchers() *actions.CheckGate {
	return &actions.CheckGate{
		Skill: skills.Stealth,
		Against: actions.CheckAgainst{Passive: &actions.PassiveScore{
			Skill: skills.Perception, Of: actions.CheckOfWatchers,
		}},
	}
}

// hide is a Hide-shaped description: a bonus action whose body is hidden on
// its user, behind Stealth against the watchers' passive Perception.
func (s *CheckGateSuite) hide() actions.Definition {
	return actions.Definition{
		Ref:  core.Ref{Module: "dnd5e", Type: "features", ID: "cunning_action"},
		Name: "Cunning Action: Hide",
		Cost: &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}},
		Effect: &actions.EffectProfile{
			To:     actions.EffectSelf,
			Status: &actions.StatusGiving{ID: "hidden"},
			Test:   &actions.EffectTest{Check: s.watchers()},
		},
	}
}

// medicine is a gate against a number on a heal: the gate does not care what
// the body is.
func (s *CheckGateSuite) medicine() actions.Definition {
	return actions.Definition{
		Ref:  core.Ref{Module: "dnd5e", Type: "features", ID: "field_dressing"},
		Name: "Field Dressing",
		Effect: &actions.EffectProfile{
			To:      actions.EffectSelf,
			Healing: &healing.Declaration{Dice: "1d4"},
			Test:    &actions.EffectTest{Check: &actions.CheckGate{Skill: skills.Medicine, Against: actions.CheckAgainst{DC: 10}}},
		},
	}
}

// Door: Definition.Validate. Stealth against the watchers' passive Perception
// is a check gate a description may carry.
func (s *CheckGateSuite) TestADescriptionMayGateItsEffectOnACheckAgainstWatchers() {
	s.NoError(s.hide().Validate())
}

// Door: Definition.Validate. Medicine against DC 10 gates a heal.
func (s *CheckGateSuite) TestACheckGateAgainstANumberValidates() {
	s.NoError(s.medicine().Validate())
}

// Door: Definition.Validate. A gate is against exactly one thing: both a
// number and a passive score, or neither, are refused, each in its own words.
func (s *CheckGateSuite) TestACheckGateNeedsExactlyOneAgainst() {
	both := s.hide()
	both.Effect.Test.Check.Against.DC = 12
	s.EqualError(both.Validate(), "effect profile is invalid: effect check is invalid: "+
		"it is against both a DC and a passive score; name one")

	neither := s.hide()
	neither.Effect.Test.Check.Against = actions.CheckAgainst{}
	s.EqualError(neither.Validate(), "effect profile is invalid: effect check is invalid: "+
		"it is against nothing; name a DC or a passive score")
}

// Door: Definition.Validate. What the user rolls is named, and is one of the
// rulebook's skills; so is the passive score's.
func (s *CheckGateSuite) TestACheckGateRefusesAnUnknownSkill() {
	none := s.hide()
	none.Effect.Test.Check.Skill = ""
	s.EqualError(none.Validate(), "effect profile is invalid: effect check is invalid: "+
		"it names no skill to roll")

	unknown := s.hide()
	unknown.Effect.Test.Check.Skill = "sneaking"
	s.EqualError(unknown.Validate(), "effect profile is invalid: effect check is invalid: "+
		`"sneaking" is not one of the rulebook's skills`)

	passiveNone := s.hide()
	passiveNone.Effect.Test.Check.Against.Passive.Skill = ""
	s.EqualError(passiveNone.Validate(), "effect profile is invalid: effect check is invalid: "+
		"its passive score names no skill")

	passiveUnknown := s.hide()
	passiveUnknown.Effect.Test.Check.Against.Passive.Skill = "noticing"
	s.EqualError(passiveUnknown.Validate(), "effect profile is invalid: effect check is invalid: "+
		`its passive score's "noticing" is not one of the rulebook's skills`)
}

// Door: Definition.Validate. Whose passive score is named by a word this
// rulebook knows; only "watchers" is built.
func (s *CheckGateSuite) TestACheckGateRefusesAnUnknownOf() {
	for _, of := range []actions.CheckOf{"", "the_target"} {
		definition := s.hide()
		definition.Effect.Test.Check.Against.Passive.Of = of
		s.EqualError(definition.Validate(), "effect profile is invalid: effect check is invalid: "+
			`its passive score is of "`+string(of)+`", which names nobody this rulebook knows; `+
			`the one it knows is "watchers"`, "of %q", of)
	}
}

// Door: Definition.Validate. A number to beat is at least 1, the authored
// check's law; zero reads as no number at all.
func (s *CheckGateSuite) TestACheckGateRefusesADCBelowOne() {
	definition := s.medicine()
	definition.Effect.Test.Check.Against.DC = -3
	s.EqualError(definition.Validate(), "effect profile is invalid: effect check is invalid: "+
		"its DC is -3; a check with nothing to beat is not a check")
}

// Door: Definition.Validate. A gate on an effect that gives nothing is
// refused: the effect does nothing, whatever it waits on.
func (s *CheckGateSuite) TestAGateOnAnEffectThatGivesNothingIsRefused() {
	definition := s.hide()
	definition.Effect.Status = nil
	s.EqualError(definition.Validate(), "effect profile is invalid: "+
		"effect must do exactly one thing: a heal or a status, and it has neither")
}

// Door: JSON through Definition, and Definition.Clone. The gate survives a
// round trip, and a clone's gate shares nothing with the original's.
func (s *CheckGateSuite) TestACheckGateSurvivesJSONAndClone() {
	for _, original := range []actions.Definition{s.hide(), s.medicine()} {
		data, err := json.Marshal(original)
		s.Require().NoError(err)
		s.Contains(string(data), `"test":{"check":{"skill":`)
		var loaded actions.Definition
		s.Require().NoError(json.Unmarshal(data, &loaded))
		s.Equal(original, loaded)
		s.Require().NoError(loaded.Validate())
	}

	original := s.hide()
	clone := original.Clone()
	clone.Effect.Test.Check.Skill = skills.Athletics
	clone.Effect.Test.Check.Against.DC = 99
	clone.Effect.Test.Check.Against.Passive.Skill = skills.Insight
	s.Equal(skills.Stealth, original.Effect.Test.Check.Skill)
	s.Zero(original.Effect.Test.Check.Against.DC)
	s.Equal(skills.Perception, original.Effect.Test.Check.Against.Passive.Skill)
}

// Door: Definition.StatusOnUser. A gated hidden is still the status its user
// would hold, so "she already holds it" asks about hidden.
func (s *CheckGateSuite) TestAGatedStatusIsStillTheStatusOnItsUser() {
	id, ok := s.hide().StatusOnUser()
	s.True(ok)
	s.Equal("hidden", id)
}

// Door: Definition.Validate. An effect's test is a one-of: an empty test
// names no arm and is refused. The check is its one built arm.
func (s *CheckGateSuite) TestAnEmptyTestIsRefused() {
	definition := s.hide()
	definition.Effect.Test = &actions.EffectTest{}
	s.EqualError(definition.Validate(), "effect profile is invalid: "+
		"effect test is empty: name the check its user makes")
}

// Door: EffectTest.Words. A test reads as its arm does.
func (s *CheckGateSuite) TestATestReadsAsItsArm() {
	s.Equal("Medicine against DC 10", s.medicine().Effect.Test.Words())
}

// Door: json.Unmarshal into Definition. An effect decodes only the fields it
// has, all the way down: a misspelt part is refused, never read as an effect
// without it (a "chek" would otherwise be an ungated Hide).
func (s *CheckGateSuite) TestAnEffectRefusesAnUnknownFieldAtDecode() {
	for name, raw := range map[string]string{
		"a misspelt test":          `{"to":"self","status":{"id":"hidden"},"tset":{"check":{"skill":"stealth","against":{"dc":10}}}}`,
		"a misspelt arm":           `{"to":"self","status":{"id":"hidden"},"test":{"chek":{"skill":"stealth","against":{"dc":10}}}}`,
		"an unknown gate field":    `{"to":"self","status":{"id":"hidden"},"test":{"check":{"skill":"stealth","against":{"dc":10},"advantage":true}}}`,
		"an unknown against arm":   `{"to":"self","status":{"id":"hidden"},"test":{"check":{"skill":"stealth","against":{"highest":10}}}}`,
		"an unknown passive field": `{"to":"self","status":{"id":"hidden"},"test":{"check":{"skill":"stealth","against":{"passive":{"skill":"perception","of":"watchers","plus":5}}}}}`,
		"an unknown status field":  `{"to":"self","status":{"id":"hidden","round":2}}`,
		"an unknown healing field": `{"to":"self","healing":{"Dice":"1d4","Bonus":2}}`,
	} {
		var effect actions.EffectProfile
		err := json.Unmarshal([]byte(raw), &effect)
		s.Error(err, name)
		s.Contains(err.Error(), "unknown field", name)
	}
	var definition actions.Definition
	s.Require().NoError(json.Unmarshal([]byte(`{"ref":"dnd5e:features:x","name":"X","effect":{"to":"self","status":{"id":"hidden","with":{"die":"1d6"},"rounds":2},"test":{"check":{"skill":"stealth","against":{"passive":{"skill":"perception","of":"watchers"}}}}}}`), &definition))
	s.Require().NoError(definition.Validate())
	s.Equal(map[string]any{"die": "1d6"}, definition.Effect.Status.With)
}

// Door: CheckGate.Words. The gate reads in a player's words.
func (s *CheckGateSuite) TestTheGateReadsInPlayerWords() {
	s.Equal("Stealth against the passive Perception of everyone not on your side who can see you", s.watchers().Words())
	s.Equal("Medicine against DC 10", s.medicine().Effect.Test.Check.Words())
	s.Equal("Sleight of Hand against DC 15",
		actions.CheckGate{Skill: skills.SleightOfHand, Against: actions.CheckAgainst{DC: 15}}.Words())
}

// Door: Describe. A gated description states its gate as a fact, a copy that
// shares nothing with the description; an ungated one states none.
func (s *CheckGateSuite) TestDescribeStatesTheGate() {
	definition := s.hide()
	out, err := actions.Describe(&actions.DescribeInput{Definition: definition})
	s.Require().NoError(err)
	s.Require().NotNil(out.Facts.Test)
	s.Require().NotNil(out.Facts.Test.Check)
	s.Equal(*s.watchers(), *out.Facts.Test.Check)
	out.Facts.Test.Check.Against.Passive.Skill = skills.Insight
	s.Equal(skills.Perception, definition.Effect.Test.Check.Against.Passive.Skill)

	ungated := s.hide()
	ungated.Effect.Test = nil
	out, err = actions.Describe(&actions.DescribeInput{Definition: ungated})
	s.Require().NoError(err)
	s.Nil(out.Facts.Test)
}

// Door: EffectProfile.Parts. A runner asks which parts an effect carries, so a
// part it does not read is refused rather than ignored.
func (s *CheckGateSuite) TestAnEffectSaysItsParts() {
	s.Equal([]actions.EffectPart{actions.EffectPartStatus, actions.EffectPartTest}, s.hide().Effect.Parts())
	s.Equal([]actions.EffectPart{actions.EffectPartHealing, actions.EffectPartTest}, s.medicine().Effect.Parts())
	plain := s.hide()
	plain.Effect.Test = nil
	s.Equal([]actions.EffectPart{actions.EffectPartStatus}, plain.Effect.Parts())
}

// Door: EffectProfile.Parts, over the type itself. Every field of an effect
// other than To is a part, named by its JSON key: a field added to the type
// without a part fails here, so no runner can be handed a part it was never
// asked about.
func (s *CheckGateSuite) TestEveryFieldOfAnEffectIsAPart() {
	kind := reflect.TypeOf(actions.EffectProfile{})
	for i := 0; i < kind.NumField(); i++ {
		field := kind.Field(i)
		if field.Name == "To" {
			continue
		}
		var profile actions.EffectProfile
		value := reflect.ValueOf(&profile).Elem().Field(i)
		s.Require().Equal(reflect.Pointer, field.Type.Kind(), "%s is a part and is left out by nil", field.Name)
		value.Set(reflect.New(field.Type.Elem()))

		key := strings.Split(field.Tag.Get("json"), ",")[0]
		s.Equal([]actions.EffectPart{actions.EffectPart(key)}, profile.Parts(), "field %s", field.Name)
	}
}

// Door: CheckAgainst.Arm. A gate names the one arm it holds: Hide's is the
// passive score, Medicine's the DC. A runner switches on this answer and
// refuses an arm it does not know (rpg-project#2049).
func (s *CheckGateSuite) TestAGateNamesItsArm() {
	arm, err := s.hide().Effect.Test.Check.Against.Arm()
	s.Require().NoError(err)
	s.Equal(actions.CheckArmPassive, arm)

	arm, err = s.medicine().Effect.Test.Check.Against.Arm()
	s.Require().NoError(err)
	s.Equal(actions.CheckArmDC, arm)
}

// Door: CheckAgainst.Arm. Against nothing, or against two things, is no one
// arm: refused, never read as a DC.
func (s *CheckGateSuite) TestAGateWithNoneOrTwoArmsNamesNone() {
	_, err := actions.CheckAgainst{}.Arm()
	s.EqualError(err, "it is against nothing; name a DC or a passive score")

	_, err = actions.CheckAgainst{DC: 12, Passive: s.watchers().Against.Passive}.Arm()
	s.EqualError(err, "it is against both a DC and a passive score; name one")
}

// Door: CheckAgainst.Arm, over the type itself. Every field of CheckAgainst
// is an arm, named by its JSON key: a field added to the type without an arm
// fails here, so no runner reads an arm it was never told of as another.
func (s *CheckGateSuite) TestEveryFieldOfCheckAgainstIsAnArm() {
	kind := reflect.TypeOf(actions.CheckAgainst{})
	var arms []actions.CheckArm
	for i := 0; i < kind.NumField(); i++ {
		field := kind.Field(i)
		var against actions.CheckAgainst
		setField(reflect.ValueOf(&against).Elem().Field(i))

		arm, err := against.Arm()
		s.Require().NoError(err, "field %s", field.Name)
		key := strings.Split(field.Tag.Get("json"), ",")[0]
		s.Equal(actions.CheckArm(key), arm, "field %s", field.Name)
		arms = append(arms, arm)
	}
	s.Equal([]actions.CheckArm{actions.CheckArmDC, actions.CheckArmPassive}, arms,
		"the closed list of arms: a new one changes this line")
}

// setField sets a field of CheckAgainst to a value that holds its arm: a
// number of 1, or a new pointer.
func setField(value reflect.Value) {
	switch value.Kind() {
	case reflect.Int:
		value.SetInt(1)
	case reflect.Pointer:
		value.Set(reflect.New(value.Type().Elem()))
	default:
		panic("CheckAgainst field of kind " + value.Kind().String() + ": teach setField and Arm")
	}
}

// Door: CheckOfs. The words that name whose passive score a gate meets are
// a closed list the rulebook owns: each validates and reads in player words,
// and a new word changes this list. A runner switches on Of and refuses a
// word it does not know (rpg-project#2049).
func (s *CheckGateSuite) TestTheOfWordsAreAClosedList() {
	s.Equal([]actions.CheckOf{actions.CheckOfWatchers}, actions.CheckOfs(),
		"the closed list of Of words: a new one changes this line")
	for _, of := range actions.CheckOfs() {
		gate := s.watchers()
		gate.Against.Passive.Of = of
		definition := s.hide()
		definition.Effect.Test.Check = gate
		s.NoError(definition.Validate(), "of %q", of)
		s.False(strings.HasSuffix(gate.Words(), "of "), "of %q has player words: %q", of, gate.Words())
	}
}
