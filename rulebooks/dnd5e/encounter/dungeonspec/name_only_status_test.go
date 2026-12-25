// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// name_only_status_test.go is A STATUS THAT IS ONLY A NAME AND AN END
// (rpg-project#1653, rulings 34-36 on rpg-project#851): "there's no effect,
// it's just status". It is a mark a guard or a row's condition reads, and it
// lasts until the end its author wrote. The id `rested` is the vault
// fixture's and the name "Drunk" is OUR placeholder, not the operator's
// content.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// nameOnly is the placeholder mark: a name and an end, nothing else.
const nameOnly = "statuses:\n  rested:\n    name: Drunk (placeholder)\n    maintenance:\n      - ends_on: rest\n"

func TestAStatusThatIsOnlyANameAndAnEndCompiles(t *testing.T) {
	c := loadSource(t, vaultWithAStatus(t, vaultStatus, nameOnly))
	var given int
	for _, o := range monsterNamed(t, c, "captain").Options {
		for _, g := range o.Grants {
			if g.Consequence.ApplyStatus == nil {
				continue
			}
			given++
			require.Equal(t, "rested", g.Consequence.ApplyStatus.ID)
			require.JSONEq(t, `{"name":"Drunk (placeholder)","maintenance":[{"ends_on":"rest"}]}`,
				string(c.Statuses[g.Consequence.ApplyStatus.ID]), "listed in the author's words, and nothing added")
		}
	}
	require.Equal(t, 1, given, "the row that gives it carries it")
}

// A mark may say what a second giving does, as a status with changes must:
// the word is carried in the author's words.
func TestAMarkMayWriteWhatASecondGivingDoes(t *testing.T) {
	c := loadSource(t, vaultWithAStatus(t, vaultStatus, nameOnly+"    again: starts over\n"))
	var given int
	for _, o := range monsterNamed(t, c, "captain").Options {
		for _, g := range o.Grants {
			if g.Consequence.ApplyStatus == nil {
				continue
			}
			given++
			require.JSONEq(t, `{"name":"Drunk (placeholder)","maintenance":[{"ends_on":"rest"}],"again":"starts over"}`,
				string(c.Statuses[g.Consequence.ApplyStatus.ID]))
		}
	}
	require.Equal(t, 1, given)
}

func TestTheNameOnlyStatusIsHashedByItsWords(t *testing.T) {
	t.Parallel()
	source := vaultWithAStatus(t, vaultStatus, nameOnly)
	h := contentHashOf(t, source)
	require.Equal(t, h, contentHashOf(t, source), "two compiles of one file")
	require.NotEqual(t, h, contentHashOf(t, hashEdited(t, source, "ends_on: rest", "ends_on: run")), "its end")
	require.NotEqual(t, h, contentHashOf(t, hashEdited(t, source, "Drunk (placeholder)", "Sober (placeholder)")), "its name")
	_ = encounter.ContentHash("")
}
