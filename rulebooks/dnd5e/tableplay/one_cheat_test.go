// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// cheatInside is a hand with member to act and rolled [3 3 5 2 6] under the cup.
func cheatInside(t *testing.T, member string, usesPerHand int) (*work, *insideDoor) {
	t.Helper()
	w, door := insideWork(t, insideSettings(usesPerHand), member)
	w.rollInside(t, member, []int{3, 3, 5, 2, 6})

	return w, door
}

// TestAGuardsCheatIsThePlayersCheat: a guard's turn of a die and a player's go
// through the one w.cheat. The use is asked of the Door and paid from the
// game's budget before the skill is rolled; the die is turned; the skill is
// rolled through the Checker; the table compares it and tells it.
func TestAGuardsCheatIsThePlayersCheat(t *testing.T) {
	for _, member := range []string{"ana", "guard-a"} {
		t.Run(member+" turns", func(t *testing.T) {
			w, door := cheatInside(t, member, 2)
			chk := &insideChecker{}

			require.NoError(t, w.with(chk).cheat(context.Background(), member, 2, 3))

			require.Equal(t, []string{"can " + member + " Palm", "pay " + member + " Palm"}, door.log, "asked, then paid, before the roll")
			require.Equal(t, []string{"skill " + member + " sleight-of-hand"}, chk.log)
			require.Equal(t, []int{0}, chk.imposed)
			uses, err := w.table.Score("Palm-uses", core.EntityID(member))
			require.NoError(t, err)
			require.Equal(t, 1, uses, "one use of two was spent")
			faces, err := w.rolledFaces(member)
			require.NoError(t, err)
			require.Equal(t, []int{3, 3, 3, 2, 6}, faces, "the fifth die turned to a three")
			require.Equal(t, []StepKind{StepTurned, StepCompared}, kindsOf(w.steps))
			turned := w.steps[0]
			require.Equal(t, member, turned.Seat)
			require.Equal(t, []string{member}, turned.Told, "the turn is told to the turner alone")
			require.Equal(t, 5, turned.From)
			require.Equal(t, 3, turned.To)
			require.Equal(t, 3, turned.Die)
			require.True(t, w.steps[1].RecordOnly)
			require.Equal(t, 10, w.steps[1].Total)
		})

		t.Run(member+" the Door will not pay", func(t *testing.T) {
			w, door := cheatInside(t, member, 2)
			door.refuseUse = true
			chk := &insideChecker{}

			err := w.with(chk).cheat(context.Background(), member, 2, 3)

			require.ErrorIs(t, err, ErrCannotPay, "the one path refuses; a guard's caller makes no turn of it")
			require.Equal(t, []string{"can " + member + " Palm"}, door.log, "nothing was paid")
			require.Empty(t, chk.log, "no skill roll was drawn")
			faces, ferr := w.rolledFaces(member)
			require.NoError(t, ferr)
			require.Equal(t, []int{3, 3, 5, 2, 6}, faces, "no die moved")
			require.Empty(t, w.steps)
		})

		t.Run(member+" none left", func(t *testing.T) {
			w, door := cheatInside(t, member, 1)
			require.NoError(t, w.with(&insideChecker{}).cheat(context.Background(), member, 2, 3))
			door.log = nil
			chk := &insideChecker{}

			err := w.with(chk).cheat(context.Background(), member, 0, 1)

			require.ErrorIs(t, err, ErrAlreadyTurned)
			require.Empty(t, door.log, "the refusal comes before the Door is asked")
			require.Empty(t, chk.log)
		})
	}
}

func kindsOf(steps []Step) []StepKind {
	out := make([]StepKind, len(steps))
	for i, s := range steps {
		out[i] = s.Kind
	}

	return out
}
