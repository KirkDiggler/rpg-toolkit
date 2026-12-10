// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A host that cannot SAY whether it would make a guard's change is a fault, not a
// refusal: the verb fails, and the guard is neither folded nor sent to his second
// move (the review of S23d part 1).
func TestAHostFaultOnWouldInAGuardsPickFailsTheVerb(t *testing.T) {
	deal := func(fault bool) (*tableplay.DealOutput, *guardDeal, error) {
		d := newGuardDeal(t, guardTable(t, "guard-a", twoMovesListed(contestMove, gulpMove)),
			map[string][]int{"guard-a": {14}, "guard-b": {14}})
		host := newRecordingHost(tableplay.HostOf(d.checker, openDoor(), d.statuses))
		if fault {
			host.wouldFault = map[string]error{tableplay.KindGiveStatus: errors.New("the store is down (placeholder)")}
		}
		out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: d.data, Member: "alice", Roller: newRoller(t), Host: host, Teller: d.teller,
		})
		return out, d, err
	}

	out, d, err := deal(false)
	require.NoError(t, err, "positive first: with no fault the guards make their moves")
	require.NotEmpty(t, guardMoves(out))
	require.NotEmpty(t, d.checker.asks)

	out, d, err = deal(true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "the store is down (placeholder)", "the host's own reason reaches the caller")
	assert.NotErrorIs(t, err, tableplay.ErrRefused, "a fault is no refusal")
	assert.Nil(t, out)
	assert.Empty(t, d.checker.asks, "and nothing was rolled")
}

// A failed save of the toast's bluff gives the status exactly once, and so does a
// guard's failed drink: one change asked of the host per failed save.
func TestAFailedBluffAndAGuardsFailedDrinkEachGiveTheStatusOnce(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "alice", func(s *tableplay.Settings) { s.Game = toastGame(t) }),
		map[string][]int{"alice": {contestBarAt - 6}, "guard-a": {contestBarAt - 6}, "guard-b": {contestBarAt + 3}})
	dealt, err := d.deal(t)
	require.NoError(t, err)
	host := newRecordingHost(tableplay.HostOf(d.checker, openDoor(), d.statuses))
	out, err := tableplay.Play(ctx(), &tableplay.PlayInput{Data: dealt.Data, Member: "alice", Move: toastBluff, Host: host, Teller: d.teller})
	require.NoError(t, err)

	assert.Contains(t, kinds(out.Steps), tableplay.StepFolded, "positive first: the failed bluff put her out")
	assert.Equal(t, 2, host.count("do", tableplay.KindGiveStatus), "two changes in all: one for the bluff, one for the guard's drink")
	assert.Equal(t, 1, countFor(host, "alice"), "the bluff gave the status once")
	assert.Equal(t, 1, countFor(host, "guard-a"), "and the guard's drink once")
	var given []string
	for _, c := range d.statuses.calls {
		given = append(given, c.Member)
	}
	assert.Equal(t, []string{"alice", "guard-a"}, given, "each failed save gave it once, to the seat that failed")
}

func countFor(h *recordingHost, member string) int {
	n := 0
	for _, r := range h.dos {
		if r.Kind == tableplay.KindGiveStatus && r.Member == member {
			n++
		}
	}
	return n
}
