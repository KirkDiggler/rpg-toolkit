// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

type actionBearingSuite struct{ suite.Suite }

func TestActionBearingSuite(t *testing.T) { suite.Run(t, new(actionBearingSuite)) }

func (s *actionBearingSuite) TestAnsweringLoadersImplementAnInformationCapability() {
	fixtures := map[string]dnd5eEvents.ConditionBehavior{
		refs.Conditions.LinkedEffects().String(): linkedForTest("rogue"),
		refs.Conditions.Raging().String():        composedRageForTest("barb"),
		refs.Conditions.SneakAttack().String():   NewSneakAttackCondition(SneakAttackInput{MemberID: "rogue"}),
		refs.Conditions.Inspired().String():      NewInspiredCondition("rogue", "bard", ""),

		refs.Conditions.Prone().String():                            NewProneCondition("rogue"),
		refs.Conditions.Hidden().String():                           NewHiddenCondition("rogue"),
		refs.Conditions.Helped().String():                           NewHelpedCondition("rogue", "cleric"),
		refs.Conditions.TrueStrike().String():                       NewTrueStrikeCondition("rogue", "goblin", refs.Spells.TrueStrike().String()),
		refs.Conditions.ViciousMockery().String():                   NewViciousMockeryCondition("rogue", "bard", refs.Spells.ViciousMockery().String()),
		refs.Conditions.ImprovedCritical().String():                 NewImprovedCriticalCondition(ImprovedCriticalInput{MemberID: "rogue", Threshold: 19}),
		refs.Conditions.FightingStyleArchery().String():             NewFightingStyleArcheryCondition("rogue"),
		refs.Conditions.BrutalCritical().String():                   NewBrutalCriticalCondition(BrutalCriticalInput{MemberID: "rogue"}),
		refs.Conditions.MartialArts().String():                      NewMartialArtsCondition(MartialArtsInput{MemberID: "rogue"}),
		refs.Conditions.FightingStyleDueling().String():             NewFightingStyleDuelingCondition("rogue"),
		refs.Conditions.FightingStyleGreatWeaponFighting().String(): NewFightingStyleGreatWeaponFightingCondition("rogue", nil),
		refs.Conditions.FightingStyleTwoWeaponFighting().String():   NewFightingStyleTwoWeaponFightingCondition("rogue"),
		refs.Conditions.RecklessAttack().String():                   NewRecklessAttackCondition("rogue"),
	}
	blessed, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Blessed(),
		MemberID: "rogue", SourceID: "cleric", SourceRef: refs.Spells.Bless(),
	})
	s.Require().NoError(err)
	fixtures[refs.Conditions.Blessed().String()] = blessed
	baned, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Baned(),
		MemberID: "rogue", SourceID: "cultist", SourceRef: refs.Spells.Bane(),
	})
	s.Require().NoError(err)
	fixtures[refs.Conditions.Baned().String()] = baned
	poisoned, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Poisoned(),
		MemberID: "rogue", SourceID: "viper", SourceRef: &core.Ref{Module: "site", Type: "givers", ID: "poison"},
	})
	s.Require().NoError(err)
	fixtures[refs.Conditions.Poisoned().String()] = poisoned
	favored, err := NewDivineFavorCondition(NewDivineFavorConditionInput{
		MemberID: "rogue", SourceID: "rogue", SourceRef: refs.Spells.DivineFavor(),
	})
	s.Require().NoError(err)
	fixtures[refs.Conditions.DivineFavor().String()] = favored
	enchanted, err := NewShillelaghCondition("rogue", testShillelaghConfig())
	s.Require().NoError(err)
	fixtures[refs.Conditions.Shillelagh().String()] = enchanted

	var answering []string
	for ref, entry := range registry {
		if entry.ownAction.kind == bearingAnswers {
			answering = append(answering, ref)
		}
	}
	s.ElementsMatch(answering, slices.Collect(maps.Keys(fixtures)), "one fixture per answering ref")

	for ref, fixture := range fixtures {
		data, err := fixture.ToJSON()
		s.Require().NoError(err)
		loaded, err := LoadJSON(data)
		s.Require().NoError(err, ref)
		s.Equal(ref, loaded.Ref().String())
		_, single := loaded.(contributions.ActionAssessor)
		_, plural := loaded.(contributions.ActionEffectsAssessor)
		s.True(single || plural, "%s is registered as answering but has no information capability", ref)
	}
}

func (s *actionBearingSuite) TestNotYetAnsweringYieldsUnavailableRow() {
	out, err := AssessActionEffects(&AssessActionEffectsInput{
		Conditions: []dnd5eEvents.ConditionBehavior{s.sanctuary()},
		Frame:      rogueFrame(false),
	})
	s.Require().NoError(err)
	s.Require().Len(out.Effects, 1)
	effect := out.Effects[0]
	s.Equal(refs.Conditions.Sanctuary().String()+"@cleric", effect.ID)
	s.Equal(contributions.StateUnavailable, effect.State)
	s.Equal("This effect cannot yet say whether it applies to this action", effect.Reason)
	s.Equal(registry[refs.Conditions.Sanctuary().String()].display.Detail, effect.Description)
	s.Equal(SanctuaryName, effect.Source.Name)
	s.Equal(contributions.ContributesNow, effect.Participation)
	s.Empty(effect.Benefit)
}

// sanctuary is a ward on the rogue, an effect whose rule cannot yet answer.
func (s *actionBearingSuite) sanctuary() *SanctuaryCondition {
	ward, err := NewSanctuaryCondition(NewSanctuaryConditionInput{
		MemberID: "rogue", SourceID: "cleric", SourceRef: refs.Spells.Sanctuary(), SaveDC: 13,
	})
	s.Require().NoError(err)
	return ward
}

// testShillelaghConfig enchants the club in the main hand with Wisdom.
func testShillelaghConfig() ShillelaghConfig {
	return ShillelaghConfig{
		Weapons:    []HeldWeapon{{Slot: "main_hand", ItemID: "club"}},
		WeaponSlot: "main_hand",
		Ability:    abilities.WIS,
	}
}

func (s *actionBearingSuite) TestNotBearingYieldsNoRow() {
	out, err := AssessActionEffects(&AssessActionEffectsInput{
		Conditions: []dnd5eEvents.ConditionBehavior{&UnarmoredDefenseCondition{MemberID: "rogue"}},
		Frame:      rogueFrame(false),
	})
	s.Require().NoError(err)
	s.Empty(out.Effects, "Unarmored Defense bears on AC only, so it shows no row")

	frame := rogueFrame(false)
	frame.Held = []contributions.MemberHeld{{Member: "goblin", Conditions: []contributions.HeldCondition{
		{Ref: refs.Conditions.UnarmoredDefense().String()},
	}}}
	held, err := AssessTargetHeldEffects(&AssessTargetHeldEffectsInput{Frame: frame})
	s.Require().NoError(err)
	s.Empty(held.Effects, "a target's AC is not the attacker's to know, so no row (R21)")
}

func (s *actionBearingSuite) TestEffectIDsUniqueAndDeterministic() {
	held := func() []dnd5eEvents.ConditionBehavior {
		a, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Blessed(), MemberID: "rogue", SourceID: "a", SourceRef: refs.Spells.Bless()})
		s.Require().NoError(err)
		b, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Blessed(), MemberID: "rogue", SourceID: "b", SourceRef: refs.Spells.Bless()})
		s.Require().NoError(err)
		return []dnd5eEvents.ConditionBehavior{
			a, b,
			NewSneakAttackCondition(SneakAttackInput{MemberID: "rogue"}),
			NewFightingStyleArcheryCondition("rogue"),
		}
	}
	ids := func() []string {
		out, err := AssessActionEffects(&AssessActionEffectsInput{Conditions: held(), Frame: rogueFrame(false)})
		s.Require().NoError(err)
		var listed []string
		for _, effect := range out.Effects {
			listed = append(listed, effect.ID)
		}
		return listed
	}

	first := ids()
	s.Require().Len(first, 4)
	s.NotEmpty(first[0])
	s.NotEmpty(first[1])
	s.NotEqual(first[0], first[1], "independent Bless instances cannot collide")
	s.Equal([]string{refs.Conditions.SneakAttack().String(), refs.Conditions.FightingStyleArchery().String()}, first[2:])
	s.Equal(first, ids(), "the same conditions give the same ids in the same order")
}
