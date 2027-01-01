// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// rulebookFill is a value each hole a rulebook status names can be given:
// a number for a level, a count or a bonus, a die for a die, and so on. A
// hole this does not know is given a number, and a giving that refuses it
// fails the test naming the status, so a new hole is taught here rather
// than skipped.
func rulebookFill(key string) any {
	switch key {
	case "die", "weapon_die", "damage":
		return "1d6"
	case "ability":
		return "str"
	case "mod":
		return "wis"
	case "with_shield":
		return "no"
	case "slot":
		return "main_hand"
	case "from":
		return "member:giver-1"
	case "giver", "target", "item", "link", "place":
		return "x-" + key
	case "word":
		return "flee" // a bridge word whose way is away, as direction is
	case "direction":
		return string(CompelAway)
	case "pace":
		return string(PaceDash)
	case "cornered":
		return string(CorneredDodge)
	default:
		return 2
	}
}

var everyDamageType = []DamageType{
	Acid, Bludgeoning, Cold, Fire, Force, Lightning, Necrotic, Piercing,
	Poison, Psychic, Radiant, Slashing, Thunder,
}

// rulebookGivings is one giving of every rulebook status, every hole
// filled, and a typed status ("type") given once with each damage type.
func rulebookGivings(t *testing.T) []GiveInput {
	t.Helper()
	g := RulebookGame()
	var out []GiveInput
	for _, st := range Rulebook() {
		tm, _, err := g.lookup(st.Name)
		require.NoError(t, err, st.Name)
		with := map[string]any{}
		for key := range tm.keys {
			with[key] = rulebookFill(key)
		}
		for _, key := range g.hostRead[st.Name] {
			with[key] = "x-" + key
		}
		if !tm.keys["type"] {
			out = append(out, GiveInput{ID: st.Name, With: with})
			continue
		}
		for _, typ := range everyDamageType {
			typed := map[string]any{}
			for k, v := range with {
				typed[k] = v
			}
			typed["type"] = string(typ)
			out = append(out, GiveInput{ID: st.Name, With: typed})
		}
	}
	return out
}

// A rulebook status shown under the title the rulebook gives it saves no
// title (rpg-project#2073): every one, a typed one under each damage type
// ("Fire Immunity") included, since the rulebook is code and its title goes
// with its id. A held copy's save is what it always was.
func TestNoRulebookStatusSavesATitle(t *testing.T) {
	typed := 0
	for _, in := range rulebookGivings(t) {
		given, err := RulebookGame().Give(&in)
		require.NoError(t, err, "%s %v", in.ID, in.With)
		if given.Status.Title != rulebookTitles()[in.ID] {
			typed++
		}
		saved, err := ToData(given.Status)
		require.NoError(t, err, in.ID)
		require.Empty(t, saved.Title, "%s %v is shown under %q", in.ID, in.With, given.Status.Title)
	}
	require.Positive(t, typed, "control: some copies are titled by their type, not the template")
}
