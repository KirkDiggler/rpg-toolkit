// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combatabilities

import (
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// DescribedAsSuite pins describedAs, the one builder a base action's
// description goes through (rpg-project#2033), and Hide.Definition on it.
type DescribedAsSuite struct{ suite.Suite }

func TestDescribedAsSuite(t *testing.T) { suite.Run(t, new(DescribedAsSuite)) }

// Door: Hide.Definition. The base Hide is one action giving HideGiving.
func (s *DescribedAsSuite) TestHideIsOneActionGivingHiddenThroughItsCheck() {
	definition, err := NewHide("hide-1").Definition(nil)

	s.Require().NoError(err)
	s.Equal(&actions.Definition{
		Ref:         *refs.CombatAbilities.Hide(),
		Name:        "Hide",
		Description: "Make a Stealth check: if it succeeds, you are hidden.",
		Cost:        &dnd5eCombat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
		Effect:      func() *actions.EffectProfile { e := HideGiving(); return &e }(),
	}, definition)
}

// Door: LoadJSON, then Hide.Definition. A loaded Hide says the same words as
// a new one, and neither says whom she hides from: the check's own words do
// (Facts.Test, "everyone not on your side who can see you"), so the prose
// cannot contradict it (rpg-project#2051).
func (s *DescribedAsSuite) TestALoadedHideSaysTheSameWordsAndNotWhoWatches() {
	raw, err := NewHide("hide-1").ToJSON()
	s.Require().NoError(err)
	loaded, err := LoadJSON(raw)
	s.Require().NoError(err)

	s.Equal("Make a Stealth check: if it succeeds, you are hidden.", loaded.Description())
	s.NotContains(loaded.Description(), "see you")
}

// Door: describedAs. The builder reads everything from the action it is
// handed and its giving, nothing from Hide: Dodge through it is Dodge's
// ref, name, words and slot, giving dodging. That is the whole of Dodge's
// description the day it is wanted (one Definition method calling this);
// it is not wired here, and the sheet does not describe Dodge.
func (s *DescribedAsSuite) TestTheBuilderDescribesAnyBaseActionFromItself() {
	dodge := NewDodge("dodge-1")

	definition, err := describedAs(dodge, dodge.StatusGiven())

	s.Require().NoError(err)
	s.Equal(&actions.Definition{
		Ref:         *refs.CombatAbilities.Dodge(),
		Name:        dodge.Name(),
		Description: dodge.Description(),
		Cost:        &dnd5eCombat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
		Effect:      &actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: dodgingStatus}},
	}, definition)
	s.Equal("Dodge", definition.Name)
}

// Door: describedAs. A body that does not validate is refused in the
// action's name, never handed out.
func (s *DescribedAsSuite) TestABodyThatDoesNotValidateIsRefused() {
	_, err := describedAs(NewHide("hide-1"), actions.EffectProfile{To: actions.EffectSelf})

	s.Require().Error(err)
	s.Contains(err.Error(), "Hide description is invalid")
}
