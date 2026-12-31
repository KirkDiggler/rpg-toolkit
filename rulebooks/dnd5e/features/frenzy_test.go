// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FrenzySuite pins Frenzy, the Berserker's level 3 feature (rpg-project#2014),
// at this package's doors: its description ([Frenzy.Definition]), its own
// code refusing ([Frenzy.Activate], [Frenzy.CanActivate]), the factory, and
// the named-ability table's turn rule ([NeedsATurn]). What its status does is
// the status package's; carrying it through a game is resolution's
// (rpg-project#2016).
type FrenzySuite struct {
	suite.Suite
	ctx    context.Context
	frenzy *Frenzy
}

func TestFrenzySuite(t *testing.T) { suite.Run(t, new(FrenzySuite)) }

func (s *FrenzySuite) SetupTest() {
	s.ctx = context.Background()
	created, err := CreateFromRef(&CreateFromRefInput{Ref: refs.Features.Frenzy().String(), CharacterID: "berserker-1"})
	s.Require().NoError(err, "the factory builds Frenzy by its ref")
	frenzy, ok := created.Feature.(*Frenzy)
	s.Require().True(ok, "the factory's Frenzy is a *Frenzy")
	s.frenzy = frenzy
}

// Door: Frenzy.Definition. Frenzy costs what Rage costs, a bonus action and
// one rage charge, and gives frenzied with her rage bonus.
func (s *FrenzySuite) TestFrenzyCostsABonusActionAndARageCharge() {
	definition, err := s.frenzy.Definition(newStubEntityWithRage("berserker-1", 3))

	s.Require().NoError(err)
	s.Equal(*refs.Features.Frenzy(), definition.Ref)
	s.Equal("Frenzy", definition.Name)
	s.Equal(s.frenzy.Description(), definition.Description)
	s.Require().NotNil(definition.Cost)
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, definition.Cost.Slots)
	s.Equal(map[coreResources.ResourceKey]int{resources.RageCharges: 1}, definition.Cost.Pools)
	s.Nil(definition.Attack)
	s.Nil(definition.Cast)
	s.Nil(definition.Sequence)
	s.Require().NotNil(definition.Effect)
	s.Equal(actions.EffectSelf, definition.Effect.To)
	s.Nil(definition.Effect.Healing)
	s.Require().NotNil(definition.Effect.Status)
	s.Equal(refs.Statuses.Frenzied().ID, definition.Effect.Status.ID)
	s.Require().NoError(definition.Validate())
}

// Door: Frenzy.Definition. A barbarian 20's rages are unlimited, and so are
// her frenzies: no charge is named.
func (s *FrenzySuite) TestAtLevel20FrenzyCostsNoCharge() {
	definition, err := s.frenzy.Definition(newStubEntityWithRage("berserker-1", 20))

	s.Require().NoError(err)
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, definition.Cost.Slots)
	s.Empty(definition.Cost.Pools)
}

// Door: Frenzy.Definition. The frenzy carries the rage bonus of her level,
// which frenzied passes on to the raging it gives: 2, 3 from 9th, 4 from
// 16th.
func (s *FrenzySuite) TestFrenzyGivesFrenziedWithTheRageBonus() {
	for level, bonus := range map[int]int{3: 2, 8: 2, 9: 3, 15: 3, 16: 4, 20: 4} {
		definition, err := s.frenzy.Definition(newStubEntityWithRage("berserker-1", level))
		s.Require().NoError(err, "level %d", level)
		s.Equal(map[string]any{"damage_bonus": bonus}, definition.Effect.Status.With, "level %d", level)
	}
}

// Door: Frenzy.Definition and CanActivate. A barbarian already raging
// cannot frenzy: the frenzy is chosen as the rage begins.
func (s *FrenzySuite) TestFrenzyIsRefusedWhileRaging() {
	owner := newStubEntityWithRage("berserker-1", 3)
	owner.statuses = []status.Data{{ID: "raging", With: map[string]any{"damage_bonus": 2}}}

	_, err := s.frenzy.Definition(owner)
	s.Require().Error(err)
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
	s.Contains(err.Error(), "already raging")

	err = s.frenzy.CanActivate(s.ctx, owner, FeatureInput{})
	s.Require().Error(err)
	s.Contains(err.Error(), "already raging")
}

// Door: Frenzy.Definition. A barbarian already frenzied cannot frenzy, even
// in the gap named on rpg-project#2013 (frenzied held with no raging).
func (s *FrenzySuite) TestFrenzyIsRefusedWhileFrenzied() {
	owner := newStubEntityWithRage("berserker-1", 3)
	owner.statuses = []status.Data{{ID: "frenzied", With: map[string]any{"damage_bonus": 2, "link": "rage-1"}}}

	_, err := s.frenzy.Definition(owner)
	s.Require().Error(err)
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
	s.Contains(err.Error(), "already holding Frenzied")
}

// Door: Frenzy.Definition. Whether rages are unlimited is asked of the
// owner, never assumed: an owner with no barbarian level is refused.
func (s *FrenzySuite) TestFrenzyRefusesAnOwnerWithNoBarbarianLevel() {
	owner := newStubEntityWithRage("fighter-1", 3)
	owner.levels = map[classes.Class]int{classes.Fighter: 3}

	_, err := s.frenzy.Definition(owner)
	s.Require().Error(err)
}

// Door: CanActivate. With no charge left Frenzy is unavailable below
// barbarian 20, as Rage is.
func (s *FrenzySuite) TestFrenzyIsUnavailableWithNoChargeLeft() {
	owner := newStubEntityWithRage("berserker-1", 3)
	owner.resources[resources.RageCharges] = 0

	err := s.frenzy.CanActivate(s.ctx, owner, FeatureInput{})
	s.Require().Error(err)
	s.Equal(rpgerr.CodeResourceExhausted, rpgerr.GetCode(err))

	s.NoError(s.frenzy.CanActivate(s.ctx, newStubEntityWithRage("berserker-1", 3), FeatureInput{}))
}

// Door: Frenzy.Activate. Frenzy is used from its description.
func (s *FrenzySuite) TestFrenzyIsUsedFromItsDescription() {
	err := s.frenzy.Activate(s.ctx, newStubEntityWithRage("berserker-1", 3), FeatureInput{})

	s.True(errors.Is(err, ErrUsedFromItsDescription))
}

// Door: NeedsATurn. Frenzy's rage ends on its holder's turn end and its
// bonus attack is a turn's: off a turn it is not offered, as Rage is not.
func (s *FrenzySuite) TestFrenzyNeedsATurn() {
	s.True(NeedsATurn(*refs.Features.Frenzy()))
}

// Door: the feature's JSON. Frenzy saves its ref, id and name and loads
// them back.
func (s *FrenzySuite) TestFrenzySavesAndLoads() {
	raw, err := s.frenzy.ToJSON()
	s.Require().NoError(err)
	loaded, err := LoadJSON(raw)
	s.Require().NoError(err)
	again, ok := loaded.(*Frenzy)
	s.Require().True(ok)
	s.Equal(s.frenzy.GetID(), again.GetID())
	s.Equal("Frenzy", again.Name())
}

// Door: Rage.Definition. Rage is unchanged by the Berserker: its description
// at levels 3 and 20 is byte-identical to the one before Frenzy existed.
func (s *FrenzySuite) TestRageIsUnchanged() {
	for level, want := range map[int]string{
		3:  `{"description":"Spend a rage charge to enter a rage. While raging you add bonus damage to Strength melee weapon attacks, have advantage on Strength checks and saving throws, and resist bludgeoning, piercing and slashing damage.","ref":"dnd5e:features:rage","name":"Rage","cost":{"slots":{"bonus_action":1},"pools":{"rage_charges":1}},"effect":{"to":"self","status":{"id":"raging","with":{"damage_bonus":2}}}}`,
		20: `{"description":"Spend a rage charge to enter a rage. While raging you add bonus damage to Strength melee weapon attacks, have advantage on Strength checks and saving throws, and resist bludgeoning, piercing and slashing damage.","ref":"dnd5e:features:rage","name":"Rage","cost":{"slots":{"bonus_action":1}},"effect":{"to":"self","status":{"id":"raging","with":{"damage_bonus":4}}}}`,
	} {
		definition, err := newRageForTest("rage-feature").Definition(newStubEntityWithRage("barbarian-1", level))
		s.Require().NoError(err)
		raw, err := json.Marshal(definition)
		s.Require().NoError(err)
		s.Equal(want, string(raw), "level %d", level)
	}
}

// Door: Frenzy.Description and Frenzy.Definition. Frenzy says, in the
// player's voice, exactly what rpg-project#2014 gives it, and its description
// carries it.
func (s *FrenzySuite) TestFrenzySaysWhatItDoes() {
	want := "Enter a rage and go into a frenzy. While frenzied you can make a single melee weapon attack as a bonus action " +
		"on each of your turns after this one. When the rage ends, you suffer one level of exhaustion."
	s.Equal(want, s.frenzy.Description())
	definition, err := s.frenzy.Definition(newStubEntityWithRage("berserker-1", 3))
	s.Require().NoError(err)
	s.Equal(want, definition.Description)
}

// Door: NamedAbility, NamedAbilities and AbilityWords. Frenzy's entry is
// unlisted: it adds no word an author can write with `use`; the Berserker's
// row reaches it by ref.
func (s *FrenzySuite) TestFrenzyAddsNoWordToAnyVocabulary() {
	_, ok := NamedAbility("frenzy")
	s.False(ok)
	s.NotContains(NamedAbilities(), "frenzy")
	for _, word := range AbilityWords(&AbilityWordsInput{}).Words {
		s.NotEqual("frenzy", word.Name)
	}
}

// Door: LoadJSON, then Frenzy.Definition. A saved name is the description's
// name: the button reads what the sheet was saved with (rpg-toolkit#3215
// closure nit).
func (s *FrenzySuite) TestASavedNameNamesTheDescription() {
	loaded, err := LoadJSON(json.RawMessage(`{"ref": "` + refs.Features.Frenzy().String() +
		`", "id": "berserker-1-frenzy", "name": "Mindless Frenzy"}`))
	s.Require().NoError(err)

	definition, err := loaded.(*Frenzy).Definition(newStubEntityWithRage("berserker-1", 3))
	s.Require().NoError(err)
	s.Equal("Mindless Frenzy", definition.Name)
}

// Door: DescribeFromRef. Frenzy's entry takes Rage's values through its own
// door, not only through validate-by-ref (rpg-toolkit#3215 closure nit): a
// fixed bonus gives frenzied with it; a value Rage refuses, Frenzy refuses
// in Rage's words.
func (s *FrenzySuite) TestItsEntryReadsRagesValues() {
	giver := testGiver()
	fixed, err := DescribeFromRef(&DescribeFromRefInput{
		Ref: *refs.Features.Frenzy(), Parameters: json.RawMessage(`{"damage_bonus": 3}`), Giver: giver,
		Pools: map[coreResources.ResourceKey]int{resources.RageCharges: 1},
	})
	s.Require().NoError(err)
	s.Equal(frenziedGiving(3), fixed.Effect.Status)

	for raw, says := range map[string]string{
		`{"damage_bonus": 0}`:       "rage damage_bonus 0 must be at least 1",
		`{"damage_bonus": "level"}`: `rage damage_bonus "level" must be at least 1`,
		`{"bonus": 2}`:              "rage takes only damage_bonus",
	} {
		_, err := DescribeFromRef(&DescribeFromRefInput{
			Ref: *refs.Features.Frenzy(), Parameters: json.RawMessage(raw), Giver: giver,
			Pools: map[coreResources.ResourceKey]int{resources.RageCharges: 1},
		})
		s.Require().Error(err, raw)
		s.Contains(err.Error(), says, raw)
	}

	// Content asks by ref only: Rage's check refuses what Rage refuses, and
	// Rage's values table refuses the barbarian's own "barbarian level",
	// which only the feature may write.
	s.NoError(ValidateParameters(&ValidateParametersInput{
		Ref: *refs.Features.Frenzy(), Parameters: json.RawMessage(`{"damage_bonus": 2}`),
	}))
	for _, raw := range []string{`{"bonus": 2}`, `{"damage_bonus": "barbarian level"}`} {
		s.Error(ValidateParameters(&ValidateParametersInput{
			Ref: *refs.Features.Frenzy(), Parameters: json.RawMessage(raw),
		}), raw)
	}
}
