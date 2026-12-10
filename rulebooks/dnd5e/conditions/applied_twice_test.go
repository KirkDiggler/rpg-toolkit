// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions_test

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

const sheetID = "barbarian"

// AppliedTwiceSuite applies each bearing condition twice through a real
// character sheet's door — a ConditionAppliedEvent on its bus, the path a
// directly activated ability takes — and lists effect rows afterwards.
type AppliedTwiceSuite struct {
	suite.Suite
	ctx  context.Context
	bus  events.EventBus
	char *character.Character
}

func TestAppliedTwiceSuite(t *testing.T) { suite.Run(t, new(AppliedTwiceSuite)) }

func (s *AppliedTwiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	char, err := character.LoadFromData(s.ctx, &character.Data{
		ID: sheetID, PlayerID: "player-1", Name: "Twice", Level: 1, ProficiencyBonus: 2,
		ClassID: classes.Barbarian, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints: 14, MaxHitPoints: 14,
	}, s.bus)
	s.Require().NoError(err)
	s.char = char
}

func (s *AppliedTwiceSuite) must(condition dnd5eEvents.ConditionBehavior, err error) dnd5eEvents.ConditionBehavior {
	s.Require().NoError(err)
	return condition
}

// fixtures builds one instance of each bearing condition, keyed by its loader
// ref. TestEveryBearingEntryHasAFixture holds this set equal to the
// registry, so a new bearing type without a fixture fails.
func (s *AppliedTwiceSuite) fixtures() map[string]func() dnd5eEvents.ConditionBehavior {
	id := sheetID
	return map[string]func() dnd5eEvents.ConditionBehavior{
		refs.Conditions.LinkedEffects().String(): func() dnd5eEvents.ConditionBehavior {
			// Local payload replacement remains a keeper contract; application admission is tested separately.
			out, err := conditions.CreateFromRef(&conditions.CreateFromRefInput{Ref: refs.Conditions.LinkedEffects().String(), MemberID: id,
				Origin: &dnd5eEvents.ConditionOrigin{Ref: *refs.Spells.Bless(), EntityID: "caster"},
				Config: json.RawMessage(`{"application_id":"application","role":"recipient","address_source_id":"caster","bindings":{"name":"Blessed","member_key":"payload","owner":{"member_id":"caster","condition_ref":"dnd5e:conditions:linked-effects","source_id":"application"},"parts":[{"key":"dice","kind":"roll_modifier","params":{"dice":"1d4","group":"bless","rolls":["attack","saving_throw"]},"on_terminal":"part"}]}}`)})
			s.Require().NoError(err)
			return out.Condition
		},
		refs.Conditions.Raging().String(): func() dnd5eEvents.ConditionBehavior {
			out, err := conditions.CreateFromRef(&conditions.CreateFromRefInput{Ref: refs.Conditions.Raging().String(), MemberID: id, Origin: &dnd5eEvents.ConditionOrigin{Ref: *refs.Features.Rage(), EntityID: id}, Config: json.RawMessage(`{"damage_bonus":{"barbarian_level":true}}`)})
			s.Require().NoError(err)
			return out.Condition
		},
		refs.Conditions.SneakAttack().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewSneakAttackCondition(conditions.SneakAttackInput{MemberID: id})
		},
		refs.Conditions.Blessed().String(): func() dnd5eEvents.ConditionBehavior {
			return s.namedPayload(refs.Conditions.Blessed().String(), "cleric", refs.Spells.Bless().String())
		},
		refs.Conditions.Baned().String(): func() dnd5eEvents.ConditionBehavior {
			return s.namedPayload(refs.Conditions.Baned().String(), "cultist", refs.Spells.Bane().String())
		},
		refs.Conditions.Poisoned().String(): func() dnd5eEvents.ConditionBehavior {
			return s.namedPayload(refs.Conditions.Poisoned().String(), "viper", "site:givers:poison")
		},
		refs.Conditions.Inspired().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewInspiredCondition(id, "bard", "")
		},
		refs.Conditions.Shillelagh().String(): func() dnd5eEvents.ConditionBehavior {
			return s.must(conditions.NewShillelaghCondition(id, conditions.ShillelaghConfig{
				Weapons:    []conditions.HeldWeapon{{Slot: "main_hand", ItemID: "club"}},
				WeaponSlot: "main_hand", Ability: abilities.WIS}))
		},
		refs.Conditions.BrutalCritical().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewBrutalCriticalCondition(conditions.BrutalCriticalInput{MemberID: id})
		},
		refs.Conditions.FightingStyleArchery().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewFightingStyleArcheryCondition(id)
		},
		refs.Conditions.FightingStyleDueling().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewFightingStyleDuelingCondition(id)
		},
		refs.Conditions.FightingStyleGreatWeaponFighting().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewFightingStyleGreatWeaponFightingCondition(id, nil)
		},
		refs.Conditions.FightingStyleTwoWeaponFighting().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewFightingStyleTwoWeaponFightingCondition(id)
		},
		refs.Conditions.ImprovedCritical().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewImprovedCriticalCondition(conditions.ImprovedCriticalInput{MemberID: id, Threshold: 19})
		},
		refs.Conditions.RecklessAttack().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewRecklessAttackCondition(id)
		},
		refs.Conditions.MartialArts().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewMartialArtsCondition(conditions.MartialArtsInput{MemberID: id})
		},
		refs.Conditions.Prone().String():  func() dnd5eEvents.ConditionBehavior { return conditions.NewProneCondition(id) },
		refs.Conditions.Hidden().String(): func() dnd5eEvents.ConditionBehavior { return conditions.NewHiddenCondition(id) },
		refs.Conditions.Helped().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewHelpedCondition(id, "cleric")
		},
		refs.Conditions.TrueStrike().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewTrueStrikeCondition(id, "goblin", refs.Spells.TrueStrike().String())
		},
		refs.Conditions.ViciousMockery().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.NewViciousMockeryCondition(id, "bard", refs.Spells.ViciousMockery().String())
		},
		refs.Conditions.DivineFavor().String(): func() dnd5eEvents.ConditionBehavior {
			return s.must(conditions.NewDivineFavorCondition(conditions.NewDivineFavorConditionInput{
				MemberID: id, SourceID: id, SourceRef: refs.Spells.DivineFavor()}))
		},
		refs.MonsterTraits.PackTactics().String(): func() dnd5eEvents.ConditionBehavior {
			return conditions.PackTactics(id)
		},
		refs.Conditions.Sanctuary().String(): func() dnd5eEvents.ConditionBehavior {
			return s.must(conditions.NewSanctuaryCondition(conditions.NewSanctuaryConditionInput{
				MemberID: id, SourceID: "cleric", SourceRef: refs.Spells.Sanctuary(), SaveDC: 13}))
		},
	}
}

func (s *AppliedTwiceSuite) TestEveryBearingEntryHasAFixture() {
	s.ElementsMatch(conditions.ActionBearingRefs(), slices.Collect(maps.Keys(s.fixtures())),
		"every condition the registry bears as answering or not yet answering needs a fixture here, and no other")
}

// TestEveryBearingConditionAppliedTwiceLeavesOne: applying each bearing
// condition twice through the sheet's door leaves one, the first instance is
// detached, and the effect rows still list.
func (s *AppliedTwiceSuite) TestEveryBearingConditionAppliedTwiceLeavesOne() {
	fixtures := s.fixtures()
	for _, ref := range conditions.ActionBearingRefs() {
		build, ok := fixtures[ref]
		s.Require().True(ok, "%s has no fixture", ref)
		s.SetupTest()
		first, second := build(), build()
		s.apply(first)
		s.apply(second)

		address := conditions.ConditionAddressOf(sheetID, second)
		held := 0
		for _, condition := range s.char.GetConditions() {
			if conditions.ConditionAddressOf(sheetID, condition) == address {
				held++
			}
		}
		s.Equal(1, held, ref)
		s.False(first.IsApplied(), "%s: the replaced instance is detached", ref)

		out, err := conditions.AssessActionEffects(&conditions.AssessActionEffectsInput{
			Conditions: s.char.GetConditions(),
			Frame: contributions.Frame{
				Actor: sheetID,
				// Every class-scaled effect is applied to this one sheet, so its
				// frame carries a level in each scaling class.
				ActorClassLevels: contributions.KnownClassLevels(
					contributions.ClassLevel{Class: classes.Barbarian, Levels: 1},
					contributions.ClassLevel{Class: classes.Monk, Levels: 1},
					contributions.ClassLevel{Class: classes.Rogue, Levels: 1}),
				Target: contributions.Known("goblin"),
				Action: contributions.ActionFacts{
					Roll:       contributions.Known(contributions.RollKindAttack),
					Ability:    contributions.Known(abilities.STR),
					Melee:      contributions.Known(true),
					WeaponPool: contributions.Known(true),
					Advantage:  contributions.Known(false),
				},
			},
		})
		s.Require().NoError(err, "%s: effect rows list without a duplicate id", ref)
		s.Require().NotNil(out, ref)
	}
}

func (s *AppliedTwiceSuite) namedPayload(ref, source, sourceRef string) dnd5eEvents.ConditionBehavior {
	origin, err := core.ParseString(sourceRef)
	s.Require().NoError(err)
	owner := dnd5eEvents.ConditionAddress{MemberID: source, ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "application:" + source}
	raw, err := json.Marshal(conditions.LinkedConditionConfig{ApplicationID: owner.SourceID, AddressSourceID: source, Role: conditions.LinkedRecipient,
		Bindings: &conditions.LinkedBindings{Name: "Roll modifier", Owner: &owner, MemberKey: sheetID}})
	s.Require().NoError(err)
	out, err := conditions.CreateFromRef(&conditions.CreateFromRefInput{Ref: ref, MemberID: sheetID,
		Origin: &dnd5eEvents.ConditionOrigin{Ref: *origin, EntityID: source}, Config: raw})
	s.Require().NoError(err)
	return out.Condition
}

func (s *AppliedTwiceSuite) apply(condition dnd5eEvents.ConditionBehavior) {
	s.Require().NoError(dnd5eEvents.ConditionAppliedTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.ConditionAppliedEvent{
		Target: s.char,
		Source: dnd5eEvents.ConditionSourceCombatAbility, Condition: condition,
	}))
}
