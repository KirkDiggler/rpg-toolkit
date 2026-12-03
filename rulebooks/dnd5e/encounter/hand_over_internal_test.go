// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// hand_over_internal_test.go is A ROW HANDS A HELD THING OVER (rpg-project#1496,
// story #1448), the encounter's refusals: a grant that hands a prop over, or a
// requirement that asks who holds one, that nobody could ever meet is refused
// when the run is built, in a sentence, and never silently dropped. The site's
// own tests (castletest) play the hand-over itself.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// handOverLine is a creature's line whose one success row carries the grant.
func handOverLine(c Consequence, requires ...Trigger) Option {
	return Option{
		ID: "hand", Say: "Here.", Requires: requires,
		Success: []Answer{{Weight: 1, Say: "Take it."}}, Grants: []RowGrant{{Row: 0, Consequence: c}},
	}
}

func TestAHandOverIsRefusedWhereItCannotBeMet(t *testing.T) {
	no := false
	for name, tc := range map[string]struct {
		build   func(in *SetupInput)
		message string
	}{
		"a give of a prop the field does not have": {func(in *SetupInput) {
			guardSays(in, []Option{handOverLine(Consequence{Prop: "no-such-key"})})
		}, `hands over "no-such-key", which is not a prop of this site`},
		"a take of a prop nobody can pick up": {func(in *SetupInput) {
			in.Field.Props = append(in.Field.Props, PropInput{
				ID: "scenery", Ref: "dnd5e:props:test:scenery", At: spatial.Position{X: 6, Y: 2}, BlocksMovement: &no, BlocksLineOfSight: &no,
			})
			guardSays(in, []Option{handOverLine(Consequence{Take: &TakeGrant{Prop: "scenery"}})})
		}, `hands over "scenery", which nobody can pick up`},
		"a take of a prop and coins in one grant": {func(in *SetupInput) {
			guardSays(in, []Option{handOverLine(Consequence{Take: &TakeGrant{Prop: hkServant, Coins: "5 gp"}})})
		}, `takes a prop and coins: one take is one thing`},
		"a give of a prop and an item in one grant": {func(in *SetupInput) {
			guardSays(in, []Option{handOverLine(Consequence{Prop: hkServant, Coins: "5 gp"})})
		}, `is of two kinds: one grant is one kind`},
		"a prop's own line that hands a thing over": {func(in *SetupInput) {
			for i := range in.Field.Props {
				if in.Field.Props[i].ID == hkServant {
					in.Field.Props[i].Options = []Option{handOverLine(Consequence{Prop: hkCellar})}
				}
			}
		}, `a prop cannot hand a thing over`},
		"a requirement that the creature holds a prop nobody can pick up": {func(in *SetupInput) {
			guardSays(in, []Option{handOverLine(Consequence{Prop: hkServant}, TriggerSpokenToHolds{Prop: "no-such-key"})})
		}, `requires the one spoken to to hold "no-such-key", and no prop has that id`},
		"a requirement that names no prop": {func(in *SetupInput) {
			guardSays(in, []Option{handOverLine(Consequence{Prop: hkServant}, TriggerSpokenToHolds{})})
		}, `names none`},
	} {
		t.Run(name, func(t *testing.T) {
			in, _ := chInput(t, hkServant)
			tc.build(in)

			_, err := NewEncounter(in)

			require.Error(t, err)
			require.Contains(t, err.Error(), tc.message)
		})
	}
}

// guardSays gives the guard the lines.
func guardSays(in *SetupInput, lines []Option) {
	for i := range in.Members {
		if in.Members[i].ID == lwG1 {
			in.Members[i].Options = lines
		}
	}
}
