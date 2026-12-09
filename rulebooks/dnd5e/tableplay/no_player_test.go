// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tagDraws is every draw of the hand of TestTheLastPlayerLeavingDuringAWaitSettlesTheHand
// as the table at tag rulebooks/dnd5e/v0.283.9 drew them (the deal played both
// guards through, the leave settled the hand), captured by running that test's
// moves on that tag: the same seeded roller (state 99), the same table.
var tagDraws = []string{
	"5 d6 [4 4 3 4 3]", "3 d6 [1 1 5]", "1 d6 [1]", "5 d6 [3 6 3 1 5]", "2 d6 [5 1]", "1 d6 [5]",
}

// recorder writes down every draw of a seeded roller.
type recorder struct {
	in  *seeded
	log []string
}

func (r *recorder) RollN(c context.Context, n, s int) ([]int, error) {
	out, err := r.in.RollN(c, n, s)
	r.log = append(r.log, fmt.Sprintf("%d d%d %v", n, s, out))
	return out, err
}

// aloneWaiting is one player dealt in against the two guards, with the first
// guard's roll under his cup.
func aloneWaiting(t *testing.T, players ...string) (tableplay.SittingData, *testDoor, *recorder) {
	t.Helper()
	settings := messHall()
	settings.Game.RollBeatSeconds = 3
	data := newTable(t, settings, players...)
	wallets := map[string]int{}
	for _, p := range players {
		wallets[p] = 100
	}
	door := doorFor(data, wallets)
	roller := &recorder{in: &seeded{state: 99}}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: players[0], At: dealtAt, Host: tableplay.HostOf(nil, door, nil), Roller: roller})
	require.NoError(t, err)
	require.NotNil(t, out.Data.Cup, "a guard's cup is down")
	return out.Data, door, roller
}

// THE LAST PLAYER LEAVES: nobody is seated to watch or to nudge, so a guard's go
// is not held: it plays through inside the verb, as it did before guards waited,
// and the hand settles with the same result and the same draws as at the tag.
func TestTheLastPlayerLeavingDuringAWaitSettlesTheHand(t *testing.T) {
	data, door, roller := aloneWaiting(t, "ana")
	out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(nil, door, nil), Roller: roller})
	require.NoError(t, err)
	require.Nil(t, mustView(out.Data).Hand, "the hand is not left open with nobody to nudge it")
	require.Nil(t, out.Data.Cup)
	require.Equal(t, 1, out.Data.Hands)
	require.Equal(t, []tableplay.WalletChange{{Member: "guard-a", Delta: 60}}, out.Wallets, "the same result as at the tag")
	require.Equal(t, tagDraws, roller.log, "and the same draws, in the same order")
	require.Contains(t, kinds(out.Steps), tableplay.StepSettled)
}

// The host unseating the last player does the same.
func TestUnseatingTheLastPlayerDuringAWaitSettlesTheHand(t *testing.T) {
	data, door, roller := aloneWaiting(t, "ana")
	out, err := tableplay.Unseat(ctx(), &tableplay.UnseatInput{Data: data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(nil, door, nil), Roller: roller})
	require.NoError(t, err)
	require.Nil(t, mustView(out.Data).Hand)
	require.Nil(t, out.Data.Cup)
	require.Equal(t, tagDraws, roller.log)
}

// While another player is seated the wait stands: the one who stays can nudge.
func TestOnePlayerLeavingDuringAWaitLeavesTheWaitForTheOther(t *testing.T) {
	data, door, roller := aloneWaiting(t, "ana", "bo")
	out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(nil, door, nil), Roller: roller})
	require.NoError(t, err)
	require.NotNil(t, out.Data.Cup, "the guard's cup is still down")
	offer, ok := playOnOf(offeredOf(t, out.Data, "bo"))
	require.True(t, ok, "and bo is offered the nudge")
	require.Equal(t, dealtAt.Add(3*time.Second), offer.NotBefore)
	nudged, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Data: out.Data, Member: "bo", At: offer.NotBefore, Host: tableplay.HostOf(nil, door, nil), Roller: roller})
	require.NoError(t, err)
	require.NotEmpty(t, nudged.Steps)
}

// A last player who sits out stays seated, so he is still offered the nudge and
// the table cannot stick.
func TestTheLastPlayerSittingOutIsStillOfferedTheNudge(t *testing.T) {
	data, door, roller := aloneWaiting(t, "ana")
	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Data: data, Member: "ana", Out: true, Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	offer, ok := playOnOf(offeredOf(t, out.Data, "ana"))
	require.True(t, ok, "he is seated: offered")
	nudged, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Data: out.Data, Member: "ana", At: offer.NotBefore, Host: tableplay.HostOf(nil, door, nil), Roller: roller})
	require.NoError(t, err)
	require.NotEmpty(t, nudged.Steps)
}

// THE TABLE CANNOT GET STUCK, as a property of the walk: at every point of a few
// seeded tables, whenever a hand is open and a guard's go is held, some seated
// member is offered the nudge (stuckTable fails the test otherwise). While a
// guard's roll waits the walk makes players leave, be unseated by the host, or sit
// out, half the time; the seeds are ones that reach every case below (found by
// walking 150), kept few so the test is fast, and the test says so if they stop.
func TestTheTableCannotGetStuck(t *testing.T) {
	stuckTableChecks, leftDuringWait = 0, 0
	midWait = map[string]int{}
	for _, seed := range []uint32{15, 32, 39, 58} {
		w := newSeatsWalker(t, seed)
		for op := 0; op < 25; op++ {
			stuckTable(t, w.data, fmt.Sprintf("seed %d op %d", seed, op))
			if w.data.Cup != nil && w.pick(2) == 0 {
				w.midWait()
			} else {
				w.move()
			}
		}
	}
	require.Greater(t, stuckTableChecks, 20, "positive first: the walk stood at points where a guard's go was held")
	for _, kind := range []string{
		"a last player leaving mid-wait", "a last player unseated mid-wait", "a last player sitting out mid-wait",
		"one of several leaving mid-wait",
	} {
		require.Positive(t, midWait[kind], "the walk reached %s", kind)
	}
}

// A player who sits out is still seated, so he can nudge: while the only players
// seated are sitting out, a guard's roll still WAITS (it is not played through as
// it is with no one seated).
func TestAGuardStillWaitsWhenTheOnlyPlayersSeatedAreSittingOut(t *testing.T) {
	data, door, roller := aloneWaiting(t, "ana", "bo")
	for _, m := range []string{"ana", "bo"} {
		out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Data: data, Member: m, Out: true, Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		data = out.Data
	}
	_, ok := playOnOf(offeredOf(t, data, "ana"))
	require.True(t, ok, "positive first: a seated player sitting out is offered the nudge")

	// a verb that plays guards on, with a guard's roll down and only sitting-out players seated.
	out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "bo", At: dealtAt, Host: tableplay.HostOf(nil, door, nil), Roller: roller})
	require.NoError(t, err)
	require.NotNil(t, out.Data.Cup, "the guard's cup is still down: he waits")
	require.Equal(t, "guard-a", out.Data.Cup.Seat)
	require.Len(t, roller.log, 1, "and nothing was rolled for him past his first roll")
	offer, ok := playOnOf(offeredOf(t, out.Data, "ana"))
	require.True(t, ok, "the one who sits out can still nudge")
	require.Equal(t, dealtAt.Add(3*time.Second), offer.NotBefore)
}
