// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SorcererSuite holds the sorcerer's statuses: draconic_resilience, the
// Draconic Bloodline's level 1 feature (rpg-project#2004).
type SorcererSuite struct{ suite.Suite }

func TestSorcererSuite(t *testing.T) { suite.Run(t, new(SorcererSuite)) }

// resilient is what a creature holding only draconic_resilience holds.
func resilient(t *testing.T) status.Held {
	t.Helper()
	g, err := status.NewGame(&status.GameInput{Rulebook: rulebookFamily(t, rulebookSorcerer)})
	require.NoError(t, err)
	_, held, gone := took(t, status.Held{}, given(t, g, refs.Statuses.DraconicResilience().ID, nil))
	require.Empty(t, gone)
	return held
}

// sheetAC is the armor class a sheet read gives held over sheet, unarmored
// or not, with or without a shield.
func (s *SorcererSuite) sheetAC(held status.Held, sheet int, armored, shield bool) int {
	say := func(b bool) status.Said {
		if b {
			return status.SaysYes
		}
		return status.SaysNo
	}
	read, err := status.ReadSheet(held, status.SheetFacts{
		Sheet: sheet, Armored: say(armored), Shield: say(shield),
		Numbers: map[string]int{"sorcerer_level": 1, "dex_mod": 2},
	})
	s.Require().NoError(err)
	return read.ArmorClass
}

// TestDraconicResilienceRaisesUnarmoredArmorClassByThree: 13 + Dexterity is
// the unarmored sheet's 10 + Dexterity plus 3, and the sheet already counts
// a shield, so a Bonus keeps the shield where a Base would drop it.
func (s *SorcererSuite) TestDraconicResilienceRaisesUnarmoredArmorClassByThree() {
	held := resilient(s.T())

	s.Equal(15, s.sheetAC(held, 12, false, false), "unarmored, Dex +2: 13 + 2")
	s.Equal(17, s.sheetAC(held, 14, false, true), "unarmored with a shield: 13 + 2 + 2")
	s.Equal(16, s.sheetAC(held, 16, true, false), "in armor the 2014 rule gives nothing")
	s.Equal(18, s.sheetAC(held, 18, true, true), "in armor with a shield, nothing either")
}

func (s *SorcererSuite) TestDraconicResilienceRaisesMaxHitPointsBySorcererLevel() {
	held := resilient(s.T())

	read, err := status.ReadSheet(held, status.SheetFacts{
		Sheet: 12, Armored: status.SaysNo, Shield: status.SaysNo,
		Numbers: map[string]int{"sorcerer_level": 3, "dex_mod": 2},
	})

	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "draconic_resilience", Title: "Draconic Resilience", Amount: 3}}, read.MaxHitPoints)
}

func (s *SorcererSuite) TestDraconicResilienceRefusesAHolderWithNoSorcererLevel() {
	_, err := status.ReadSheet(resilient(s.T()), status.SheetFacts{
		Sheet: 12, Armored: status.SaysNo, Shield: status.SaysNo,
		Numbers: map[string]int{"dex_mod": 2},
	})

	s.ErrorContains(err, `no number called "sorcerer_level"`, "no level is not level 0: a maximum must not be guessed")
}
