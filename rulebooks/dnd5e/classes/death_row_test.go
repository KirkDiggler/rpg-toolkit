// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
)

// The Death Domain's row gives martial weapons at 1 and nothing else
// (rpg-project#2083). Death is not offered, so no sheet or offer pins it.
func TestTheDeathDomainsRowGivesMartialWeapons(t *testing.T) {
	assert.Equal(t, classes.Grant{Level: 1, WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponMartial}},
		classes.GetSubclassGrants(classes.DeathDomain)[0], "its row at 1, before its domain spells")
}
