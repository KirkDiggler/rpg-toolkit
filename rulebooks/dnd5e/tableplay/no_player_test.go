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
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: players[0], At: dealtAt, Door: door, Roller: roller})
	require.NoError(t, err)
	require.NotNil(t, out.Data.Cup, "a guard's cup is down")
	return out.Data, door, roller
}

// THE LAST PLAYER LEAVES: nobody is seated to watch or to nudge, so a guard's go
// is not held: it plays through inside the verb, as it did before guards waited,
// and the hand settles with the same result and the same draws as at the tag.
func TestTheLastPlayerLeavingDuringAWaitSettlesTheHand(t *testing.T) {
	data, door, roller := aloneWaiting(t, "ana")
	out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "ana", At: dealtAt, Door: door, Roller: roller})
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
	out, err := tableplay.Unseat(ctx(), &tableplay.UnseatInput{Data: data, Member: "ana", At: dealtAt, Door: door, Roller: roller})
	require.NoError(t, err)
	require.Nil(t, mustView(out.Data).Hand)
	require.Nil(t, out.Data.Cup)
	require.Equal(t, tagDraws, roller.log)
}

// While another player is seated the wait stands: the one who stays can nudge.
func TestOnePlayerLeavingDuringAWaitLeavesTheWaitForTheOther(t *testing.T) {
	data, door, roller := aloneWaiting(t, "ana", "bo")
	out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "ana", At: dealtAt, Door: door, Roller: roller})
	require.NoError(t, err)
	require.NotNil(t, out.Data.Cup, "the guard's cup is still down")
	offer, ok := playOnOf(offeredOf(t, out.Data, "bo"))
	require.True(t, ok, "and bo is offered the nudge")
	require.Equal(t, dealtAt.Add(3*time.Second), offer.NotBefore)
	nudged, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Data: out.Data, Member: "bo", At: offer.NotBefore, Door: door, Roller: roller})
	require.NoError(t, err)
	require.NotEmpty(t, nudged.Steps)
}

// A last player who sits out stays seated, so he is still offered the nudge and
// the table cannot stick.
func TestTheLastPlayerSittingOutIsStillOfferedTheNudge(t *testing.T) {
	data, door, roller := aloneWaiting(t, "ana")
	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Data: data, Member: "ana", Out: true, Door: door})
	require.NoError(t, err)
	offer, ok := playOnOf(offeredOf(t, out.Data, "ana"))
	require.True(t, ok, "he is seated: offered")
	nudged, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Data: out.Data, Member: "ana", At: offer.NotBefore, Door: door, Roller: roller})
	require.NoError(t, err)
	require.NotEmpty(t, nudged.Steps)
}

// THE TABLE CANNOT GET STUCK, as a property of the walk: at every point of 150
// seeded tables of every size, whenever a hand is open and a guard's go is held,
// some seated member is offered the nudge (stuckTable fails the test otherwise).
func TestTheTableCannotGetStuck(t *testing.T) {
	stuckTableChecks, leftDuringWait = 0, 0
	for seed := uint32(1); seed <= 150; seed++ {
		w := newSeatsWalker(t, seed)
		for op := 0; op < 40; op++ {
			stuckTable(t, w.data, fmt.Sprintf("seed %d op %d", seed, op))
			w.move()
		}
	}
	require.Positive(t, leftDuringWait, "and players left while a guard's roll waited")
	t.Logf("held-go points %d, leaves during a wait %d", stuckTableChecks, leftDuringWait)
	require.Greater(t, stuckTableChecks, 100, "positive first: the walk stood at many points where a guard's go was held")
}
