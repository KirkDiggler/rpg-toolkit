// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/require"
)

// refContractTable is one live instance of every condition [LoadJSON] can
// route. Kept honest by TestRefContractCoversEveryLoadedCondition.
func refContractTable() map[string]dnd5eEvents.ConditionBehavior {
	roller := dice.NewRoller()
	baned, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Baned(),
		MemberID: "m1", SourceID: "bard-1", SourceRef: refs.Spells.Bane(),
	})
	if err != nil {
		panic(err)
	}
	poisoned, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Poisoned(),
		MemberID: "m1", SourceID: "viper-1", SourceRef: &core.Ref{Module: "site", Type: "givers", ID: "poison"},
	})
	if err != nil {
		panic(err)
	}
	commanded, err := NewCommandedCondition("m1", "", "bard-1", "flee", 1)
	if err != nil {
		panic(err)
	}
	blessed, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Blessed(),
		MemberID: "m1", SourceID: "cleric-1", SourceRef: refs.Spells.Bless(),
	})
	if err != nil {
		panic(err)
	}
	divineFavor, err := NewDivineFavorCondition(NewDivineFavorConditionInput{
		MemberID: "m1", SourceID: "m1", SourceRef: refs.Spells.DivineFavor(),
	})
	if err != nil {
		panic(err)
	}
	faerieFire, err := NewFaerieFireCondition(NewFaerieFireConditionInput{
		MemberID: "m1", SourceID: "cleric-1", SourceRef: refs.Spells.FaerieFire(),
	})
	if err != nil {
		panic(err)
	}
	shieldOfFaith, err := NewShieldOfFaithCondition(NewShieldOfFaithConditionInput{
		MemberID: "m1", SourceID: "cleric-1", SourceRef: refs.Spells.ShieldOfFaith(),
	})
	if err != nil {
		panic(err)
	}
	guided, err := NewGuidedCondition(NewGuidedConditionInput{
		MemberID: "m1", SourceID: "cleric-1", SourceRef: refs.Spells.Guidance(),
	})
	if err != nil {
		panic(err)
	}
	resistance, err := NewResistanceCondition(NewResistanceConditionInput{
		MemberID: "m1", SourceID: "cleric-1", SourceRef: refs.Spells.Resistance(),
	})
	if err != nil {
		panic(err)
	}
	sanctuary, err := NewSanctuaryCondition(NewSanctuaryConditionInput{
		MemberID: "m1", SourceID: "cleric-1", SourceRef: refs.Spells.Sanctuary(), SaveDC: 13,
	})
	if err != nil {
		panic(err)
	}
	sanctuaryImmune, err := NewSanctuaryImmuneCondition(NewSanctuaryImmuneConditionInput{
		MemberID: "goblin-1", SourceID: "cleric-1", SourceRef: refs.Spells.Sanctuary(),
	})
	if err != nil {
		panic(err)
	}

	guidingBolt, err := NewGuidingBoltCondition(NewGuidingBoltConditionInput{MemberID: "goblin-1", SourceID: "cleric-1", SourceRef: refs.Spells.GuidingBolt()})
	if err != nil {
		panic(err)
	}
	return map[string]dnd5eEvents.ConditionBehavior{
		refs.Conditions.LinkedEffects().String(): linkedForTest("m1"),
		"shillelagh":                             &ShillelaghCondition{MemberID: "m1", Weapon: HeldWeapon{Slot: "main_hand", ItemID: "club"}, Ability: "wis", TurnEndsLeft: 10},
		"faerie_fire":                            faerieFire,
		"shield_of_faith":                        shieldOfFaith,
		"divine_favor":                           divineFavor,
		"guiding_bolt":                           guidingBolt,
		"raging":                                 composedRageForTest("m1"),
		"brutal_critical":                        NewBrutalCriticalCondition(BrutalCriticalInput{MemberID: "m1", Roller: roller}),
		"unarmored_defense":                      NewUnarmoredDefenseCondition(UnarmoredDefenseInput{MemberID: "m1", Type: UnarmoredDefenseBarbarian}),
		"fs_archery":                             NewFightingStyleArcheryCondition("m1"),
		"fs_defense":                             NewFightingStyleDefenseCondition("m1"),
		"fs_dueling":                             NewFightingStyleDuelingCondition("m1"),
		"fs_gwf":                                 NewFightingStyleGreatWeaponFightingCondition("m1", roller),
		"fs_protection":                          NewFightingStyleProtectionCondition("m1"),
		"fs_twf":                                 NewFightingStyleTwoWeaponFightingCondition("m1"),
		"improved_critical":                      NewImprovedCriticalCondition(ImprovedCriticalInput{MemberID: "m1"}),
		"reckless_attack":                        NewRecklessAttackCondition("m1"),
		"martial_arts":                           NewMartialArtsCondition(MartialArtsInput{MemberID: "m1"}),
		"sneak_attack":                           NewSneakAttackCondition(SneakAttackInput{MemberID: "m1", Roller: roller}),
		"disengaging":                            NewDisengagingCondition("m1"),
		"dodging":                                NewDodgingCondition("m1"),
		"prone":                                  NewProneCondition("m1"),
		"hidden":                                 NewHiddenCondition("m1"),
		"helped":                                 NewHelpedCondition("m1", "helper-1"),
		"inspired":                               NewInspiredCondition("m1", "bard-1", InspiredDie),
		"blade_ward":                             NewBladeWardCondition("m1", "", 2),
		"commanded":                              commanded,
		"true_strike":                            NewTrueStrikeCondition("m1", "goblin-1", ""),
		"baned":                                  baned,
		"poisoned":                               poisoned,
		"blessed":                                blessed,
		"guided":                                 guided,
		"resistance":                             resistance,
		"sanctuary":                              sanctuary,
		"sanctuary_immune":                       sanctuaryImmune,
		"vicious_mockery":                        NewViciousMockeryCondition("m1", "bard-1", ""),
		"opportunity":                            NewOpportunityAttackCondition("m1"),
		"immunity":                               Immunity("m1", damage.Poison),
		"vulnerability":                          Vulnerability("m1", damage.Bludgeoning),
		"pack_tactics":                           PackTactics("m1"),
		"undead_fortitude":                       UndeadFortitude("m1", 3, roller),
		"nimble_escape":                          NimbleEscape("m1"),
	}
}

// TestEveryConditionRefMatchesItsToJSON pins the contract both keepers now
// depend on: [dnd5eEvents.ConditionBehavior.Ref] returns the same ref that
// condition's ToJSON embeds.
//
// It is the paired half of rpg-project#319 Phase 6's filter conversion. Before
// it, the character keeper recovered a condition's ref by round-tripping the
// condition through ToJSON on every removal, so the two could not disagree —
// the JSON was the only answer either keeper asked for. Both keepers now ask
// Ref() directly, which is cheaper and cannot fail mid-list, and the price of
// that is that a condition whose Ref() drifted from its ToJSON would stop
// matching its own removals. Silently, and only in production.
//
// So the disagreement is checked here instead, where it is loud, and for EVERY
// condition rather than the seven that publish removals: any of them can sit in
// a keeper's list and be removed by ref, and a monster's attach loads every blob
// through LoadJSON, so a monster can carry any of them too.
func TestEveryConditionRefMatchesItsToJSON(t *testing.T) {
	for name, condition := range refContractTable() {
		t.Run(name, func(t *testing.T) {
			ref := condition.Ref()
			require.NotNil(t, ref, "Ref() must never be nil: a keeper cannot match a removal against nothing")

			blob, err := condition.ToJSON()
			require.NoError(t, err)

			var embedded struct {
				Ref core.Ref `json:"ref"`
			}
			require.NoError(t, json.Unmarshal(blob, &embedded))

			require.Equal(t, ref.String(), embedded.Ref.String(),
				"Ref() and the ref ToJSON embeds must agree, or this condition cannot be removed by ref")
		})
	}
}

// TestRefContractCoversEveryLoadedCondition keeps that table honest.
//
// A condition added to the registry but not to the table would leave
// the contract unchecked for exactly the conditions most likely to be new.
func TestRefContractCoversEveryLoadedCondition(t *testing.T) {
	table := refContractTable()
	seen := map[string]string{}
	for name, condition := range table {
		refString := condition.Ref().String()
		if other, dup := seen[refString]; dup {
			t.Fatalf("table entries %q and %q are both %s, so the set can match without covering everything",
				other, name, refString)
		}
		seen[refString] = name
	}

	require.ElementsMatch(t,
		RegisteredRefs(),
		slices.Collect(maps.Keys(seen)),
		"the registry and ref contract table must name the same conditions",
	)
}

// TestEveryRegisteredConditionLoadsItsOwnBlob: the registry key is the ref the
// type names itself by, so a blob the type wrote routes back to the same type
// through the registry.
func TestEveryRegisteredConditionLoadsItsOwnBlob(t *testing.T) {
	for name, condition := range refContractTable() {
		t.Run(name, func(t *testing.T) {
			blob, err := condition.ToJSON()
			require.NoError(t, err)

			loaded, err := LoadJSON(blob)
			require.NoError(t, err)
			require.Equal(t, condition.Ref().String(), loaded.Ref().String())
			require.IsType(t, condition, loaded)
		})
	}
}
