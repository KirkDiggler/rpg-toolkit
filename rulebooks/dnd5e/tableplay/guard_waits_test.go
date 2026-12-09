// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

var dealtAt = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

// TestAGuardsRollWaitsUnderHisCup: the deal that passes a guard the turn rolls
// his dice (once, and only his first roll), puts them under his cup stamped with
// the deal's time, and stops. Positive first: the roll IS made and told to him.
func TestAGuardsRollWaitsUnderHisCup(t *testing.T) {
	settings := messHall()
	settings.Game.RollBeatSeconds = 3
	data := newTable(t, settings, "ana")
	roller := newRoller(t, guardAFour()[0])
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", At: dealtAt, Roller: roller, Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil),
	})
	require.NoError(t, err)
	roller.assertDone()

	assertSteps(require.New(t), out.Steps, []want{
		{kind: tableplay.StepDealt, seat: "ana", amount: 60},
		{kind: tableplay.StepTurn, seat: "guard-a"},
		{kind: tableplay.StepRolled, seat: "guard-a", faces: []int{3, 3, 5, 2, 6}},
		{kind: tableplay.StepCupped, seat: "guard-a"},
	})
	require.NotNil(t, out.Data.Cup)
	require.Equal(t, "guard-a", out.Data.Cup.Seat)
	require.Equal(t, dealtAt, out.Data.Cup.RolledAt, "stamped with the move's own time")
	view := mustView(out.Data)
	require.Equal(t, "guard-a", view.Hand.Active, "his go is still in progress")
}
