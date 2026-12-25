// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package weapons_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// MonkWeaponSuite pins weapons.IsMonkWeapon, the monk-weapon rule moved out of
// the martial arts condition (task M1).
type MonkWeaponSuite struct{ suite.Suite }

func TestMonkWeaponSuite(t *testing.T) { suite.Run(t, new(MonkWeaponSuite)) }

func (s *MonkWeaponSuite) TestTheMonkWeapons() {
	for id, want := range map[weapons.WeaponID]bool{
		weapons.Shortsword: true, weapons.Quarterstaff: true, weapons.Club: true, weapons.Dagger: true,
		weapons.Greatclub: false, weapons.Dart: false, weapons.Scimitar: false, weapons.Longsword: false,
		weapons.UnarmedStrike: false, "no-such-weapon": false,
	} {
		s.Equal(want, weapons.IsMonkWeapon(id), id)
	}
}
