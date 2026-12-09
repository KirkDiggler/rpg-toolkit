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
				string(g.Consequence.ApplyStatus.Status), "carried in the author's words, and nothing added")
		}
	}
	require.Equal(t, 1, given, "the row that gives it carries it")
}

// A status with no end is refused, by its reason, at the end it lacks; and
// what stays illegal stays illegal.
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
				string(g.Consequence.ApplyStatus.Status))
		}
	}
	require.Equal(t, 1, given)
}

func TestANameOnlyStatusWithNoEndIsRefused(t *testing.T) {
	const (
		noEnd    = "a status that changes nothing needs an end: write maintenance, what ends it"
		emptyEnd = "a status needs maintenance as a non-empty list: what ends the status"
		noName   = "a status needs a name: the words a player sees"
	)
	head := "statuses:\n  rested:\n"
	name := "    name: Drunk (placeholder)\n"
	end := "    maintenance:\n      - ends_on: rest\n"
	at := "statuses.rested."
	for name_, tc := range map[string]struct {
		status, path, message string
	}{
		"no end":                 {head + name, at + "maintenance", noEnd},
		"an empty end":           {head + name + "    maintenance: []\n", at + "maintenance", emptyEnd},
		"an end that is no list": {head + name + "    maintenance: { ends_on: rest }\n", at + "maintenance", emptyEnd},
		"no name":                {head + end, at + "name", noName},
	} {
		t.Run(name_, func(t *testing.T) {
			// positive first: the same status with a name and an end compiles.
			_ = loadSource(t, vaultWithAStatus(t, vaultStatus, nameOnly))
			errs := refusals(t, vaultWithAStatus(t, vaultStatus, tc.status))
			requireExactDefect(t, errs, tc.path, tc.message)
			for _, e := range errs {
				if len(e.Path) >= len(at) && e.Path[:len(at)] == at {
					require.Equal(t, tc.path, e.Path, "one reason, said once: %s", e.Message)
				}
			}
		})
	}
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
