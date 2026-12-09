// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// EVERY VERB THAT PASSES A GUARD THE TURN STAMPS HIS CUP WITH ITS OWN At: Deal,
// and Keep, Leave, FoldSeat and Unseat of the player whose go it was. Without the
// stamp a guard's wait vanishes (the cup would be stamped with the zero time, and
// the nudge due at once), most of all after a player's keep. For each: the cup is
// the guard's and RolledAt is the verb's time, the nudge is offered at that time
// plus the beat, a nudge a nanosecond before changes nothing, and one at it plays on.
func TestEveryVerbThatPassesAGuardTheTurnStampsHisCup(t *testing.T) {
	const beat = 3 * time.Second
	t1 := dealtAt.Add(time.Hour)

	// bo has the button, so bo is on the go and guard-a is next after him.
	onTheGo := func(t *testing.T) (tableplay.SittingData, *testDoor) {
		settings := messHall()
		settings.Game.RollBeatSeconds = 3
		data := newTable(t, settings, "ana", "bo")
		data.Button = core.EntityID("bo")
		door := doorFor(data, map[string]int{"ana": 100, "bo": 100})
		dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(nil, door, nil), Roller: threes{}})
		require.NoError(t, err)
		require.Equal(t, "bo", mustView(dealt.Data).Hand.Active)
		require.Nil(t, dealt.Data.Cup, "positive first: a player is on the go, and no guard's cup is down")
		return dealt.Data, door
	}
	rolledByBo := func(t *testing.T, data tableplay.SittingData, door *testDoor) tableplay.SittingData {
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: data, Member: "bo", At: dealtAt, Host: tableplay.HostOf(nil, door, nil), Roller: threes{}})
		require.NoError(t, err)
		shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: rolled.Data, Member: "bo", At: dealtAt.Add(beat), Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		return shown.Data
	}

	verbs := map[string]func(t *testing.T) tableplay.SittingData{
		"deal": func(t *testing.T) tableplay.SittingData {
			data := newTable(t, messHall(), "ana", "bo")
			data.Settings.Game.RollBeatSeconds = 3
			out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
				Data: data, Member: "ana", At: t1, Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: threes{},
			})
			require.NoError(t, err)
			return out.Data
		},
		"keep": func(t *testing.T) tableplay.SittingData {
			data, door := onTheGo(t)
			out, err := tableplay.Keep(ctx(), &tableplay.KeepInput{
				Data: rolledByBo(t, data, door), Member: "bo", Picks: []int{0, 1, 2, 3, 4}, At: t1, Host: tableplay.HostOf(nil, door, nil), Roller: threes{},
			})
			require.NoError(t, err)
			return out.Data
		},
		"leave": func(t *testing.T) tableplay.SittingData {
			data, door := onTheGo(t)
			out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "bo", At: t1, Host: tableplay.HostOf(nil, door, nil), Roller: threes{}})
			require.NoError(t, err)
			return out.Data
		},
		"fold": func(t *testing.T) tableplay.SittingData {
			data, door := onTheGo(t)
			out, err := tableplay.FoldSeat(ctx(), &tableplay.FoldSeatInput{Data: data, Member: "bo", At: t1, Host: tableplay.HostOf(nil, door, nil), Roller: threes{}})
			require.NoError(t, err)
			return out.Data
		},
		"unseat": func(t *testing.T) tableplay.SittingData {
			data, door := onTheGo(t)
			out, err := tableplay.Unseat(ctx(), &tableplay.UnseatInput{Data: data, Member: "bo", At: t1, Host: tableplay.HostOf(nil, door, nil), Roller: threes{}})
			require.NoError(t, err)
			return out.Data
		},
	}
	for name, make := range verbs {
		t.Run(name, func(t *testing.T) {
			data := make(t)
			require.NotNil(t, data.Cup, "a guard's cup is down")
			require.Equal(t, "guard-a", data.Cup.Seat)
			require.Equal(t, t1, data.Cup.RolledAt, "stamped with the verb's own time")
			offer, ok := playOnOf(offeredOf(t, data, "ana"))
			require.True(t, ok)
			require.Equal(t, t1.Add(beat), offer.NotBefore)

			nudge := func(at time.Time) *tableplay.PlayOnOutput {
				out, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Data: data, Member: "ana", At: at, Host: tableplay.HostOf(nil, openDoor(), nil), Roller: threes{}})
				require.NoError(t, err)
				return out
			}
			early := nudge(offer.NotBefore.Add(-time.Nanosecond))
			require.Empty(t, early.Steps, "a nanosecond before the wait ends it changes nothing")
			require.Equal(t, marshal(t, data), marshal(t, early.Data))
			require.NotEmpty(t, nudge(offer.NotBefore).Steps, "positive first: at the end of the wait it plays on")
		})
	}
}
