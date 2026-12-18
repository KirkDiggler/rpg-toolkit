// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

type longRestOutcome string

const (
	longRestRetain longRestOutcome = "retain"
	longRestReset  longRestOutcome = "reset"
	longRestRemove longRestOutcome = "remove"
)

type longRestCase struct {
	data                  json.RawMessage
	ownerID               string
	expectedRef           *core.Ref
	expectedSourceID      string
	expectedApplicationID string
	endedPart             string
	outcome               longRestOutcome
	removalReason         string
	endedState            string // explicit current-format state after removal, when represented
}

// longRestCases is deliberately authored independently of the registry.
// Its explicit persisted blobs and canonical refs make every loadable condition
// name its long-rest rule without deriving either the fixture or expectation
// from production dispatch.
var longRestCases = map[string]longRestCase{
	// This configured payload has no local rest rule; shared owner end policies
	// belong to linked-application transport verification, not inference by ref.
	refs.Conditions.LinkedEffects().String(): {
		data:    json.RawMessage(`{"ref":"dnd5e:conditions:linked-effects","member_id":"member-1","address_source_id":"caster","application_id":"application","role":"recipient","origin":{"ref":"dnd5e:spells:bless","entity_id":"caster"},"bindings":{"name":"Ward","owner":{"member_id":"caster","condition_ref":"dnd5e:conditions:linked-effects","source_id":"application"},"member_key":"payload","parts":[{"key":"resistance","kind":"resistance","params":{"types":["slashing"]},"on_terminal":"part"}]},"runtime":{"parts":{"parts":{"resistance":{"state":"active","bag":{}}}}}}`),
		ownerID: "member-1", expectedRef: refs.Conditions.LinkedEffects(), expectedSourceID: "caster", outcome: longRestRetain,
	},
	refs.Conditions.Shillelagh().String(): {
		data:    json.RawMessage(`{"ref":{"module":"dnd5e","type":"conditions","id":"shillelagh"},"member_id":"member-1","weapon":{"slot":"main_hand","item_id":"club"},"ability":"wis","turn_ends_left":10,"skip_first_turn_end":true}`),
		ownerID: "member-1", expectedRef: refs.Conditions.Shillelagh(), expectedSourceID: "member-1", outcome: longRestRemove, removalReason: "rest",
	},
	refs.Conditions.Raging().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"raging"},
			"member_id":"member-1",
   "origin":{"ref":"dnd5e:features:rage","entity_id":"member-1"},
   "bindings":{"damage_bonus":{"barbarian_level":true}},
   "runtime":{"state":"raging","bag":{
    "saw_turn_end":true,"round_activated":2,"turns_active":3,
    "was_hit_this_turn":true,"did_attack_this_turn":true
   }}
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.Raging(),
		outcome:       longRestRemove,
		removalReason: "rest",
		endedState:    "ended",
	},
	refs.Conditions.BrutalCritical().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"brutal_critical"},
			"member_id":"member-1","level":13,"extra_dice":2
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.BrutalCritical(),
		outcome:     longRestRetain,
	},
	refs.Conditions.UnarmoredDefense().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"unarmored_defense"},
			"type":"barbarian","member_id":"member-1","source":"dnd5e:classes:barbarian"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.UnarmoredDefense(),
		outcome:     longRestRetain,
	},
	refs.Conditions.FightingStyleArchery().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"fighting_style_archery"},
			"member_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.FightingStyleArchery(),
		outcome:     longRestRetain,
	},
	refs.Conditions.FightingStyleDefense().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"fighting_style_defense"},
			"member_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.FightingStyleDefense(),
		outcome:     longRestRetain,
	},
	refs.Conditions.FightingStyleDueling().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"fighting_style_dueling"},
			"member_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.FightingStyleDueling(),
		outcome:     longRestRetain,
	},
	refs.Conditions.FightingStyleGreatWeaponFighting().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"fighting_style_great_weapon_fighting"},
			"member_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.FightingStyleGreatWeaponFighting(),
		outcome:     longRestRetain,
	},
	refs.Conditions.FightingStyleProtection().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"fighting_style_protection"},
			"member_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.FightingStyleProtection(),
		outcome:     longRestRetain,
	},
	refs.Conditions.FightingStyleTwoWeaponFighting().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"fighting_style_two_weapon_fighting"},
			"member_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.FightingStyleTwoWeaponFighting(),
		outcome:     longRestRetain,
	},
	refs.Conditions.ImprovedCritical().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"improved_critical"},
			"member_id":"member-1","threshold":19
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.ImprovedCritical(),
		outcome:     longRestRetain,
	},
	refs.Conditions.RecklessAttack().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"reckless_attack"},
			"member_id":"member-1"
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.RecklessAttack(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	refs.Conditions.MartialArts().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"martial_arts"},
			"member_id":"member-1","monk_level":3
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.MartialArts(),
		outcome:     longRestRetain,
	},
	refs.Conditions.SneakAttack().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"sneak_attack"},
			"member_id":"member-1","level":3,"damage_dice":2,"used_this_turn":true
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.SneakAttack(),
		outcome:     longRestReset,
	},
	refs.Conditions.Disengaging().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"disengaging"},
			"member_id":"member-1"
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.Disengaging(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	refs.Conditions.Dodging().String(): {
		data:                  dodgingBlobForTest("member-1"),
		expectedSourceID:      "member-1",
		expectedApplicationID: "member-1-dodge", endedPart: "rest",
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.Dodging(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	refs.Conditions.Prone().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"prone"},
			"member_id":"member-1"
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.Prone(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	refs.Conditions.Hidden().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"hidden"},
			"member_id":"member-1"
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.Hidden(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	refs.Conditions.Helped().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"helped"},
			"member_id":"member-1","helper_id":"helper-1"
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.Helped(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	refs.Conditions.Inspired().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"inspired"},
			"member_id":"member-1","source_id":"bard-1","die":"1d6"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.Inspired(),
		outcome:     longRestRemove,
		// "rest", not "long rest": the die ends on ANY rest, so the handler
		// that removes it does not discriminate and its reason says so.
		removalReason: "rest",
	},
	// Retained rather than reset since 2026-09-11: the meter this used to
	// reset moved to the reactor's own keeper, so the condition itself has no
	// rest behaviour left to declare.
	refs.Conditions.OpportunityAttack().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"opportunity_attack"},
			"member_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.OpportunityAttack(),
		outcome:     longRestRetain,
	},
	refs.Conditions.Commanded().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"commanded"},
			"member_id":"member-1","source_ref":"dnd5e:spells:command",
			"caster_id":"bard-1","word":"flee","turn_ends_left":1
		}`),
		ownerID:     "member-1",
		expectedRef: refs.Conditions.Commanded(),
		// Source-qualified like Baned: the caster is part of this condition's
		// identity, so the removal the rest publishes names them too.
		expectedSourceID: "bard-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	refs.Conditions.Blessed().String(): {
		data:                  namedBlobForTest(namedFixtureInput{Ref: refs.Conditions.Blessed(), MemberID: "member-1", SourceID: "cleric-1", SourceRef: refs.Spells.Bless()}),
		expectedApplicationID: "application:cleric-1", endedPart: "rest",
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.Blessed(),
		expectedSourceID: "cleric-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	refs.Conditions.DivineFavor().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"divine_favor"},
			"member_id":"member-1","source_id":"member-1",
			"source_ref":{"module":"dnd5e","type":"spells","id":"divine-favor"}
		}`),
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.DivineFavor(),
		expectedSourceID: "member-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	refs.Conditions.FaerieFire().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"faerie_fire"},
			"member_id":"member-1","source_id":"cleric-1",
			"source_ref":{"module":"dnd5e","type":"spells","id":"faerie-fire"}
		}`),
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.FaerieFire(),
		expectedSourceID: "cleric-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	refs.Conditions.ShieldOfFaith().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"shield_of_faith"},
			"member_id":"member-1","source_id":"cleric-1",
			"source_ref":{"module":"dnd5e","type":"spells","id":"shield-of-faith"}
		}`),
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.ShieldOfFaith(),
		expectedSourceID: "cleric-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	refs.Conditions.Guided().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"guided"},
			"member_id":"member-1","source_id":"cleric-1",
			"source_ref":{"module":"dnd5e","type":"spells","id":"guidance"}
		}`),
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.Guided(),
		expectedSourceID: "cleric-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	refs.Conditions.Resistance().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"resistance"},
			"member_id":"member-1","source_id":"cleric-1",
			"source_ref":{"module":"dnd5e","type":"spells","id":"resistance"}
		}`),
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.Resistance(),
		expectedSourceID: "cleric-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	refs.Conditions.Sanctuary().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"sanctuary"},
			"member_id":"member-1","source_id":"cleric-1",
			"source_ref":{"module":"dnd5e","type":"spells","id":"sanctuary"},"save_dc":13
		}`),
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.Sanctuary(),
		expectedSourceID: "cleric-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	refs.Conditions.SanctuaryImmune().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"sanctuary_immune"},
			"member_id":"member-1","source_id":"cleric-1",
			"source_ref":{"module":"dnd5e","type":"spells","id":"sanctuary"},"turn_ends_left":15
		}`),
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.SanctuaryImmune(),
		expectedSourceID: "cleric-1",
		outcome:          longRestRemove,
		// "rest", not "long rest": the immunity ends on ANY rest, mirroring
		// Inspired's own divergence from a real-time RAW duration.
		removalReason: "rest",
	},
	refs.Conditions.GuidingBolt().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"guiding_bolt"},
			"member_id":"member-1","source_id":"cleric-1",
			"source_ref":{"module":"dnd5e","type":"spells","id":"guiding-bolt"},"turn_ends_left":2
		}`),
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.GuidingBolt(),
		expectedSourceID: "cleric-1",
		outcome:          longRestRemove,
		// "rest", not "long rest": the immunity ends on ANY rest, mirroring
		// Inspired's own divergence from a real-time RAW duration.
		removalReason: "rest",
	},
	refs.Conditions.Baned().String(): {
		data:                  namedBlobForTest(namedFixtureInput{Ref: refs.Conditions.Baned(), MemberID: "member-1", SourceID: "bard-1", SourceRef: refs.Spells.Bane()}),
		expectedApplicationID: "application:bard-1", endedPart: "rest",
		ownerID:          "member-1",
		expectedRef:      refs.Conditions.Baned(),
		expectedSourceID: "bard-1",
		outcome:          longRestRemove,
		removalReason:    "rest",
	},
	// Poisoned holds no length and no rest ending of its own: its giver says how
	// long it lasts, so a rest alone leaves it.
	refs.Conditions.Poisoned().String(): {
		data:                  namedBlobForTest(namedFixtureInput{Ref: refs.Conditions.Poisoned(), MemberID: "member-1", SourceID: "viper-1", SourceRef: &core.Ref{Module: "site", Type: "givers", ID: "poison"}}),
		expectedApplicationID: "application:viper-1",
		ownerID:               "member-1",
		expectedRef:           refs.Conditions.Poisoned(),
		expectedSourceID:      "viper-1",
		outcome:               longRestRetain,
	},
	refs.Conditions.BladeWard().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"blade_ward"},
			"member_id":"member-1","source_ref":"dnd5e:spells:blade-ward","turn_ends_left":2
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.BladeWard(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	refs.Conditions.TrueStrike().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"true_strike"},
			"member_id":"member-1","target_id":"goblin-1"
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.TrueStrike(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	refs.Conditions.ViciousMockery().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"conditions","id":"vicious_mockery"},
			"member_id":"member-1","source_id":"bard-1"
		}`),
		ownerID:       "member-1",
		expectedRef:   refs.Conditions.ViciousMockery(),
		outcome:       longRestRemove,
		removalReason: "rest",
	},
	// The four stat-block traits are conditions, authored on a stat block. A
	// rest touches none of them.
	refs.MonsterTraits.Immunity().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"monster_traits","id":"immunity"},
			"owner_id":"member-1","damage_type":"poison"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.MonsterTraits.Immunity(),
		outcome:     longRestRetain,
	},
	refs.MonsterTraits.Vulnerability().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"monster_traits","id":"vulnerability"},
			"owner_id":"member-1","damage_type":"bludgeoning"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.MonsterTraits.Vulnerability(),
		outcome:     longRestRetain,
	},
	refs.MonsterTraits.PackTactics().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"monster_traits","id":"pack_tactics"},
			"owner_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.MonsterTraits.PackTactics(),
		outcome:     longRestRetain,
	},
	refs.MonsterTraits.NimbleEscape().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"monster_traits","id":"nimble_escape"},
			"owner_id":"member-1"
		}`),
		ownerID:     "member-1",
		expectedRef: refs.MonsterTraits.NimbleEscape(),
		outcome:     longRestRetain,
	},
	refs.MonsterTraits.UndeadFortitude().String(): {
		data: json.RawMessage(`{
			"ref":{"module":"dnd5e","type":"monster_traits","id":"undead_fortitude"},
			"owner_id":"member-1","con_modifier":3
		}`),
		ownerID:     "member-1",
		expectedRef: refs.MonsterTraits.UndeadFortitude(),
		outcome:     longRestRetain,
	},
}

func TestLongRestRegistryIsExhaustive(t *testing.T) {
	require.ElementsMatch(t,
		RegisteredRefs(),
		slices.Collect(maps.Keys(longRestCases)),
	)
}

func TestLongRestRegistryBehavior(t *testing.T) {
	for refString, testCase := range longRestCases {
		t.Run(refString, func(t *testing.T) {
			ctx := context.Background()
			bus := events.NewEventBus()

			var removed []dnd5eEvents.ConditionRemovedEvent
			_, err := dnd5eEvents.ConditionRemovedTopic.On(bus).Subscribe(ctx,
				func(_ context.Context, event dnd5eEvents.ConditionRemovedEvent) error {
					removed = append(removed, event)
					return nil
				})
			require.NoError(t, err)

			var changed []dnd5eEvents.ConditionStateChangedEvent
			_, err = dnd5eEvents.ConditionStateChangedTopic.On(bus).Subscribe(ctx,
				func(_ context.Context, event dnd5eEvents.ConditionStateChangedEvent) error {
					changed = append(changed, event)
					return nil
				})
			require.NoError(t, err)

			condition, err := LoadJSON(testCase.data)
			require.NoError(t, err)
			require.Equal(t, testCase.expectedRef.String(), condition.Ref().String())

			before, err := condition.ToJSON()
			require.NoError(t, err)
			require.NoError(t, condition.Apply(ctx, bus))
			t.Cleanup(func() { require.NoError(t, condition.Remove(ctx, bus)) })

			require.NoError(t, dnd5eEvents.RestTopic.On(bus).Publish(ctx, dnd5eEvents.RestEvent{
				RestType:    coreResources.ResetLongRest,
				CharacterID: testCase.ownerID,
			}))

			after, err := condition.ToJSON()
			require.NoError(t, err)

			switch testCase.outcome {
			case longRestRetain:
				require.True(t, condition.IsApplied())
				require.JSONEq(t, string(before), string(after))
				require.Empty(t, removed)
				require.Empty(t, changed)

			case longRestReset:
				require.True(t, condition.IsApplied())
				require.Empty(t, removed)
				require.NotEmpty(t, changed)
				require.Equal(t, testCase.ownerID, changed[0].MemberID)
				require.Equal(t, testCase.expectedRef.String(), changed[0].ConditionRef.String())

				var state struct {
					UsedThisTurn bool `json:"used_this_turn"`
				}
				require.NoError(t, json.Unmarshal(after, &state))
				require.False(t, state.UsedThisTurn)

			case longRestRemove:
				require.False(t, condition.IsApplied())
				expected := before
				if testCase.endedState != "" {
					var data map[string]any
					require.NoError(t, json.Unmarshal(before, &data))
					runtime, ok := data["runtime"].(map[string]any)
					require.True(t, ok)
					runtime["state"] = testCase.endedState
					expected, err = json.Marshal(data)
					require.NoError(t, err)
				}
				if testCase.endedPart != "" {
					var data LinkedConditionData
					require.NoError(t, json.Unmarshal(before, &data))
					part := data.Runtime.Parts.Parts[testCase.endedPart]
					part.State = "ended"
					data.Runtime.Parts.Parts[testCase.endedPart] = part
					expected, err = json.Marshal(data)
					require.NoError(t, err)
				}
				require.JSONEq(t, string(expected), string(after))
				require.Equal(t, []dnd5eEvents.ConditionRemovedEvent{{
					MemberID:      testCase.ownerID,
					ConditionRef:  testCase.expectedRef.String(),
					SourceID:      testCase.expectedSourceID,
					ApplicationID: testCase.expectedApplicationID,
					Reason:        testCase.removalReason,
				}}, removed)
				require.Empty(t, changed)

			default:
				t.Fatalf("unknown long-rest outcome %q", testCase.outcome)
			}
		})
	}
}

// A short rest is an hour, and an hour ends a fight's conditions: every
// condition the long rest removes with reason "rest" is removed by a short
// rest too. One that keeps its own long-rest-only reason survives the short
// rest untouched (rpg-project#542).
func TestShortRestRegistryBehavior(t *testing.T) {
	for refString, testCase := range longRestCases {
		t.Run(refString, func(t *testing.T) {
			ctx := context.Background()
			bus := events.NewEventBus()

			var removed []dnd5eEvents.ConditionRemovedEvent
			_, err := dnd5eEvents.ConditionRemovedTopic.On(bus).Subscribe(ctx,
				func(_ context.Context, event dnd5eEvents.ConditionRemovedEvent) error {
					removed = append(removed, event)
					return nil
				})
			require.NoError(t, err)

			condition, err := LoadJSON(testCase.data)
			require.NoError(t, err)
			require.NoError(t, condition.Apply(ctx, bus))
			t.Cleanup(func() { require.NoError(t, condition.Remove(ctx, bus)) })

			require.NoError(t, dnd5eEvents.RestTopic.On(bus).Publish(ctx, dnd5eEvents.RestEvent{
				RestType:    coreResources.ResetShortRest,
				CharacterID: testCase.ownerID,
			}))

			if testCase.outcome == longRestRemove && testCase.removalReason == "rest" {
				require.False(t, condition.IsApplied(), "a short rest ends it")
				require.Equal(t, []dnd5eEvents.ConditionRemovedEvent{{
					MemberID:      testCase.ownerID,
					ConditionRef:  testCase.expectedRef.String(),
					SourceID:      testCase.expectedSourceID,
					ApplicationID: testCase.expectedApplicationID,
					Reason:        "rest",
				}}, removed)
				return
			}

			require.True(t, condition.IsApplied(), "a short rest leaves it")
			require.Empty(t, removed)
		})
	}
}
