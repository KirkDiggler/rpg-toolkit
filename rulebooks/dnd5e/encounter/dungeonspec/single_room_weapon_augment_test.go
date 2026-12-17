// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestSingleRoomWeaponAugmentStrictDecode accepts the two carrier keys and
// keeps strict decoding: a near-miss remains an author-facing refusal.
func TestSingleRoomWeaponAugmentStrictDecode(t *testing.T) {
	raw, err := os.ReadFile(castleKitchen)
	require.NoError(t, err)

	t.Run("accepts both keys", func(t *testing.T) {
		source := strings.Replace(string(raw), "    weapons: [dnd5e:weapons:spear]", "    weapons: [dnd5e:weapons:spear]\n    addWeapons: [dnd5e:weapons:crossbow]\n    removeWeapons: [dnd5e:weapons:spear]", 1)
		decoded, err := DecodeSingleRoom(SingleRoomDecodeInput{Source: []byte(source)})
		require.NoError(t, err)
		require.Equal(t, []string{"dnd5e:weapons:crossbow"}, decoded.Spec.Templates["guard"].AddWeapons)
		require.Equal(t, []string{"dnd5e:weapons:spear"}, decoded.Spec.Templates["guard"].RemoveWeapons)
	})

	t.Run("misspelled key refuses by name", func(t *testing.T) {
		source := strings.Replace(string(raw), "    weapons: [dnd5e:weapons:spear]", "    addWeapon: [dnd5e:weapons:crossbow]", 1)
		_, err := DecodeSingleRoom(SingleRoomDecodeInput{Source: []byte(source)})
		require.ErrorIs(t, err, ErrBadSpec)
		var validation *ValidationError
		require.ErrorAs(t, err, &validation)
		require.Contains(t, validation.Errors, FieldError{Path: "templates.guard.addWeapon", Message: `"addWeapon" is not a key this build reads: they are abilities, addWeapons, armor, base, experience, hitDice, lets, name, proficiency, removeWeapons, skills, weapons`})
	})
}

// TestSingleRoomWeaponAugmentRefusesNonWeapon carries the same field-path
// grammar refusal that weapons has at both new carrier locations.
func TestSingleRoomWeaponAugmentRefusesNonWeapon(t *testing.T) {
	raw, err := os.ReadFile(castleKitchen)
	require.NoError(t, err)

	cases := []struct {
		name, source, path string
	}{
		{
			name: "template add", path: "templates.guard.addWeapons[0]",
			source: strings.Replace(string(raw), "    weapons: [dnd5e:weapons:spear]", "    addWeapons: [dnd5e:armor:shield]", 1),
		},
		{
			name: "binding remove", path: "room.room.monsterBindings.guard-1.removeWeapons[0]",
			source: strings.Replace(string(raw), "      guard-1: {faction: watch}", "      guard-1: {faction: watch, removeWeapons: [dnd5e:armor:shield]}", 1),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DecodeSingleRoom(SingleRoomDecodeInput{Source: []byte(tc.source)})
			require.ErrorIs(t, err, ErrBadSpec)
			var validation *ValidationError
			require.ErrorAs(t, err, &validation)
			require.Contains(t, validation.Errors, FieldError{Path: tc.path, Message: `"dnd5e:armor:shield" is not a weapon: write a weapon reference as dnd5e:weapons:<id>`})
		})
	}
}

// TestSingleRoomWeaponAugmentRoundTrip preserves both ordered weapon deltas on
// templates and bindings as authored carrier data.
func TestSingleRoomWeaponAugmentRoundTrip(t *testing.T) {
	raw, err := os.ReadFile(castleKitchen)
	require.NoError(t, err)
	source := strings.Replace(string(raw), "    weapons: [dnd5e:weapons:spear]", "    weapons: [dnd5e:weapons:spear]\n    addWeapons: [dnd5e:weapons:crossbow, dnd5e:weapons:dagger]\n    removeWeapons: [dnd5e:weapons:spear]", 1)
	source = strings.Replace(source, "      guard-1: {faction: watch}", "      guard-1: {faction: watch, addWeapons: [dnd5e:weapons:crossbow, dnd5e:weapons:dagger], removeWeapons: [dnd5e:weapons:spear]}", 1)

	decoded, err := DecodeSingleRoom(SingleRoomDecodeInput{Source: []byte(source)})
	require.NoError(t, err)
	encodedTemplate, err := yaml.Marshal(decoded.Spec.Templates["guard"])
	require.NoError(t, err)
	var template TemplateSpec
	require.NoError(t, yaml.Unmarshal(encodedTemplate, &template))
	require.Equal(t, decoded.Spec.Templates["guard"].AddWeapons, template.AddWeapons)
	require.Equal(t, decoded.Spec.Templates["guard"].RemoveWeapons, template.RemoveWeapons)
	encodedBinding, err := yaml.Marshal(decoded.Spec.Room.Gameplay.MonsterBindings["guard-1"])
	require.NoError(t, err)
	var binding RoomMonsterBinding
	require.NoError(t, yaml.Unmarshal(encodedBinding, &binding))
	require.Equal(t, decoded.Spec.Room.Gameplay.MonsterBindings["guard-1"].AddWeapons, binding.AddWeapons)
	require.Equal(t, decoded.Spec.Room.Gameplay.MonsterBindings["guard-1"].RemoveWeapons, binding.RemoveWeapons)
}

// TestSingleRoomWeaponAugmentCompileCarries keeps weapon deltas at the
// dungeonspec-to-session boundary without resolving their rulebook meaning.
func TestSingleRoomWeaponAugmentCompileCarries(t *testing.T) {
	raw, err := os.ReadFile(castleKitchen)
	require.NoError(t, err)
	source := strings.Replace(string(raw), "    weapons: [dnd5e:weapons:spear]", "    addWeapons: [dnd5e:weapons:crossbow]\n    removeWeapons: [dnd5e:weapons:spear]", 1)
	source = strings.Replace(source, "      guard-1: {faction: watch}", "      guard-1: {faction: watch, addWeapons: [dnd5e:weapons:crossbow], removeWeapons: [dnd5e:weapons:club]}", 1)

	compiled, err := Load([]byte(source))
	require.NoError(t, err)
	require.Equal(t, []string{"dnd5e:weapons:crossbow"}, compiled.Templates["guard"].AddWeapons)
	require.Equal(t, []string{"dnd5e:weapons:spear"}, compiled.Templates["guard"].RemoveWeapons)
	require.Equal(t, []string{"dnd5e:weapons:crossbow"}, compiled.Monsters[0].AddWeapons)
	require.Equal(t, []string{"dnd5e:weapons:club"}, compiled.Monsters[0].RemoveWeapons)
}

// TestSingleRoomWeaponAugmentNothingStatedPreservesExistingOutput proves that
// omitted carrier fields neither serialize nor alter existing compiled output.
func TestSingleRoomWeaponAugmentNothingStatedPreservesExistingOutput(t *testing.T) {
	raw, err := os.ReadFile(castleKitchen)
	require.NoError(t, err)
	decoded, err := DecodeSingleRoom(SingleRoomDecodeInput{Source: raw})
	require.NoError(t, err)
	encoded, err := yaml.Marshal(decoded.Spec)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "addWeapons:")
	require.NotContains(t, string(encoded), "removeWeapons:")

	compiled, err := CompileSingleRoom(CompileSingleRoomInput{Spec: decoded.Spec})
	require.NoError(t, err)
	require.Nil(t, compiled.Templates["guard"].AddWeapons)
	require.Nil(t, compiled.Templates["guard"].RemoveWeapons)
	require.Nil(t, compiled.Monsters[0].AddWeapons)
	require.Nil(t, compiled.Monsters[0].RemoveWeapons)
}
