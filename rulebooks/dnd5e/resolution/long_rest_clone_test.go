// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/customization"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestCloneCharacterDataOwnsEveryMutableField is the structural guard on the
// record copy shared by the LongRest and DeathSave write boundaries.
//
// Reflection makes the fixture exhaustive rather than exemplary: every map,
// slice, pointer, or interface field currently declared on character.Data must
// be populated and separately owned by the clone. A future mutable field starts
// nil here and fails until its fixture value and clone policy are both explicit.
func TestCloneCharacterDataOwnsEveryMutableField(t *testing.T) {
	hairColor := uint32(0x102030)
	source := &character.Data{
		Appearance: &customization.Appearance{
			Hair: &customization.HairCustomization{ColorSRGB: &hairColor},
		},
		AbilityScores: shared.AbilityScores{abilities.STR: 16},
		Levels: []character.LevelEntry{
			{Level: 1, ClassID: classes.Fighter, HitPointGain: 12, HitPointMethod: character.HitPointMethodMax},
		},
		DeathSaveState: &saves.DeathSaveState{Failures: 1},
		Skills: map[skills.Skill]shared.ProficiencyLevel{
			skills.Athletics: shared.Proficient,
		},
		SavingThrows: map[abilities.Ability]shared.ProficiencyLevel{
			abilities.STR: shared.Proficient,
		},
		Languages:           []languages.Language{languages.Common},
		ArmorProficiencies:  []proficiencies.Armor{proficiencies.ArmorLight},
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple},
		ToolProficiencies:   []proficiencies.Tool{proficiencies.ToolSmith},
		Inventory: []character.InventoryItemData{
			{Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1},
			{Authored: &magicitems.Data{
				ID: "cloak-1",
				Description: magicitems.Description{
					Name:  "Cloak",
					Slots: []string{"cloak"},
					Pools: map[string]magicitems.Pool{"charges": {Maximum: 3}},
				},
				Left: map[string]int{"charges": 2},
			}},
		},
		EquipmentSlots: character.EquipmentSlots{character.SlotMainHand: "longsword"},
		Resources: map[coreResources.ResourceKey]character.RecoverableResourceData{
			coreResources.ResourceKey("test-pool"): {
				Current: 0, Maximum: 1, ResetType: coreResources.ResetLongRest,
			},
		},
		KnownCantrips: []string{"dnd5e:spell:vicious-mockery"},
		KnownSpells:   []string{"dnd5e:spell:healing-word"},
		Features:      []json.RawMessage{json.RawMessage(`{"feature":true}`)},
		Statuses: []status.Data{{
			ID: "helped", Link: "l1", With: map[string]any{"giver": "ally", "list": []any{"a"}},
			Have: map[string]int{"uses": 1}, Marks: []string{"once help"},
		}},
		ActionEconomy: &character.ActionEconomyData{
			TurnNumber: 3,
			Granted:    map[character.GrantedActionKey]int{character.GrantedAttacks: 2},
		},
	}

	clone := cloneCharacterData(source)
	require.NotSame(t, source, clone)

	sourceValue := reflect.ValueOf(source).Elem()
	cloneValue := reflect.ValueOf(clone).Elem()
	dataType := sourceValue.Type()

	mutableFields := 0
	for i := 0; i < dataType.NumField(); i++ {
		field := dataType.Field(i)
		// An unexported field is the root's runtime state (a decoded sheet's
		// old conditions): the struct copy carries it, nothing here can
		// write it, and no fixture can set it.
		if !field.IsExported() || !isMutableCharacterDataKind(field.Type.Kind()) {
			continue
		}
		mutableFields++

		t.Run(field.Name, func(t *testing.T) {
			sourceField := sourceValue.Field(i)
			cloneField := cloneValue.Field(i)

			require.False(t, sourceField.IsNil(),
				"fixture must populate every mutable character.Data field; add %s and its clone policy",
				field.Name)
			require.False(t, cloneField.IsNil(),
				"cloneCharacterData dropped mutable field %s", field.Name)
			require.NotEqual(t,
				mutableCharacterDataIdentity(t, sourceField),
				mutableCharacterDataIdentity(t, cloneField),
				"cloneCharacterData shares mutable field %s with its source", field.Name)
		})
	}
	require.Positive(t, mutableFields, "character.Data unexpectedly has no mutable fields")

	// The three pointers carry mutable persistence state below them. Top-level
	// pointer ownership plus these writes guards appearance, DeathSave's
	// progress, and capacity debit from ever reaching its caller's input record.
	require.NotSame(t, source.Appearance.Hair, clone.Appearance.Hair)
	require.NotSame(t, source.Appearance.Hair.ColorSRGB, clone.Appearance.Hair.ColorSRGB)
	*clone.Appearance.Hair.ColorSRGB = 0
	require.Equal(t, uint32(0x102030), *source.Appearance.Hair.ColorSRGB,
		"mutating the clone's nested appearance must not reach the source")

	require.NotSame(t, source.DeathSaveState, clone.DeathSaveState)
	clone.DeathSaveState.Failures = 99
	require.Equal(t, 1, source.DeathSaveState.Failures,
		"mutating the clone's death-save state must not reach the source")

	// An authored row is a pointer to an item whose charges are a map; sharing
	// either is the fault that matters.
	require.NotSame(t, source.Inventory[1].Authored, clone.Inventory[1].Authored)

	// A saved status's filled holes are JSON values, lists included; the
	// clone owns them all the way down.
	clone.Statuses[0].With["list"].([]any)[0] = "changed"
	clone.Statuses[0].Have["uses"] = 0
	require.Equal(t, "a", source.Statuses[0].With["list"].([]any)[0],
		"mutating the clone's status holes must not reach the source")
	require.Equal(t, 1, source.Statuses[0].Have["uses"])
	clone.Inventory[1].Authored.Left["charges"] = 0
	require.Equal(t, 2, source.Inventory[1].Authored.Left["charges"],
		"spending the clone's item charges must not reach the source")
	source.Inventory[1].Authored.Left["charges"] = 1
	require.Equal(t, 0, clone.Inventory[1].Authored.Left["charges"],
		"spending the source's item charges must not reach the clone")
	source.Inventory[1].Authored.Left["charges"] = 2

	require.NotSame(t, source.ActionEconomy, clone.ActionEconomy)
	require.NotEqual(t,
		reflect.ValueOf(source.ActionEconomy.Granted).Pointer(),
		reflect.ValueOf(clone.ActionEconomy.Granted).Pointer(),
		"ActionEconomy.Granted must be separately owned")
	clone.ActionEconomy.Granted[character.GrantedAttacks] = 99
	require.Equal(t, 2, source.ActionEconomy.Granted[character.GrantedAttacks],
		"mutating the clone's nested grant bank must not reach the source")
}

func isMutableCharacterDataKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Map, reflect.Slice, reflect.Pointer, reflect.Interface:
		return true
	default:
		return false
	}
}

func mutableCharacterDataIdentity(t *testing.T, value reflect.Value) uintptr {
	t.Helper()

	for value.Kind() == reflect.Interface {
		require.False(t, value.IsNil(), "mutable interface fixture value must not be nil")
		value = value.Elem()
	}

	switch value.Kind() {
	case reflect.Map, reflect.Slice, reflect.Pointer:
		return value.Pointer()
	default:
		require.FailNowf(t, "mutable interface fixture has no identity",
			"got dynamic kind %s; populate it with a map, slice, or pointer", value.Kind())
		return 0
	}
}

// TestCloneCharacterDataKeepsNilInventoryNil pins that a character with no
// inventory copies to a character with none, not to an empty slice.
func TestCloneCharacterDataKeepsNilInventoryNil(t *testing.T) {
	clone := cloneCharacterData(&character.Data{ID: "no-items"})
	require.Nil(t, clone.Inventory)
}
