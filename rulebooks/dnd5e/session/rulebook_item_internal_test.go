// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

func TestRulebookItemByRefResolvesEachEquipmentType(t *testing.T) {
	for _, tc := range []struct {
		ref, id string
		kind    shared.EquipmentType
	}{
		{"dnd5e:weapons:longsword", "longsword", shared.EquipmentTypeWeapon},
		{"dnd5e:armor:leather", "leather", shared.EquipmentTypeArmor},
		{"dnd5e:equipment:explorer-pack", "explorer-pack", shared.EquipmentTypePack},
		{"dnd5e:equipment:hempen-rope", "hempen-rope", shared.EquipmentTypeItem},
		{"dnd5e:equipment:arrows-20", "arrows-20", shared.EquipmentTypeAmmunition},
		{"dnd5e:tools:thieves-tools", "thieves-tools", shared.EquipmentTypeTool},
		{"dnd5e:equipment:thieves-tools", "thieves-tools", shared.EquipmentTypeTool},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			entry, err := rulebookItemByRef(tc.ref)
			require.NoError(t, err)
			require.Equal(t, tc.id, entry.EquipmentID())
			require.Equal(t, tc.kind, entry.EquipmentType())
		})
	}
}

func TestRulebookItemByRefNamesTheRefItRefuses(t *testing.T) {
	for _, tc := range []struct {
		name, ref string
		kind      error
	}{
		{"wrong type", "dnd5e:weapons:thieves-tools", ErrUnknownContent},
		{"unknown id", "dnd5e:weapons:nosuch", ErrUnknownContent},
		{"wrong module", "other:weapons:longsword", ErrUnknownContent},
		{"missing ref", "thieves-tools", ErrBadRef},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := rulebookItemByRef(tc.ref)
			require.ErrorIs(t, err, tc.kind)
			require.ErrorContains(t, err, tc.ref)
			require.Nil(t, entry)
		})
	}
}
