// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// giveLog is a Statuses that records every status it is asked to give, and
// refuses them all when err is set. It never builds a status: the table only asks.
type giveLog struct {
	calls []tableplay.GiveStatus
	err   error
}

var _ tableplay.Statuses = (*giveLog)(nil)

func (g *giveLog) Give(_ context.Context, in *tableplay.GiveStatus) error {
	g.calls = append(g.calls, *in)
	return g.err
}

// tipsyOnFail is the contest whose drink asks for the (placeholder) status
// "tipsy" when its save fails.
func tipsyOnFail(s *tableplay.Settings) {
	s.Game.Authored.FailStatus = map[string]string{contestMove: contestStatus}
}

func drinkGiving(t *testing.T, data tableplay.SittingData, member string, statuses tableplay.Statuses, totals ...int) (*tableplay.PlayOutput, *saveChecker, error) {
	t.Helper()
	checker := newSaveChecker(t, map[string][]int{member: totals})
	out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
		Data: data, Member: member, Move: contestMove, Checker: checker, Door: openDoor(), Statuses: statuses,
	})
	return out, checker, err
}

func TestAFailedSaveAsksForItsStatus(t *testing.T) {
	data, _ := contestPlayers(t, tipsyOnFail)

	// positive first: a save that passes is a drink that happened, and asks nothing.
	given := &giveLog{}
	passed, _, err := drinkGiving(t, data, "alice", given, contestBarAt)
	require.NoError(t, err)
	require.Contains(t, kinds(passed.Steps), tableplay.StepSaved)
	assert.Empty(t, given.calls, "a passed save asks for no status")

	out, _, err := drinkGiving(t, passed.Data, "bram", given, contestBarAt-1)
	require.NoError(t, err)
	require.Contains(t, kinds(out.Steps), tableplay.StepFolded)
	require.Len(t, given.calls, 1, "a failed save asks for its status, once")
	call := given.calls[0]
	assert.Equal(t, "bram", call.Member, "for the seat that failed")
	assert.Equal(t, contestStatus, call.Status, "the status the game's move names, as the game spells it")
	assert.Contains(t, call.Why, contestMove, "with why: the move that put him out")
	assert.Contains(t, call.Why, "drinking-contest", "and the game")
}

func TestTheStatusIsWhateverTheGameNames(t *testing.T) {
	// the table names no status: another game's word is asked for as written.
	data, _ := contestPlayers(t, func(s *tableplay.Settings) {
		s.Game.Authored.FailStatus = map[string]string{contestMove: "stupor"} // (placeholder)
	})
	given := &giveLog{}
	_, _, err := drinkGiving(t, data, "alice", given, 1)
	require.NoError(t, err)
	require.Len(t, given.calls, 1)
	assert.Equal(t, "stupor", given.calls[0].Status)

	// and a game whose move names none asks for none, whatever the save.
	data, _ = contestPlayers(t, nil)
	given = &giveLog{}
	out, _, err := drinkGiving(t, data, "alice", given, 1)
	require.NoError(t, err)
	require.Contains(t, kinds(out.Steps), tableplay.StepFolded, "positive first: the seat is out")
	assert.Empty(t, given.calls)
}

func TestAStatusRefusalEndsTheVerbAndChangesNothing(t *testing.T) {
	data, _ := contestPlayers(t, tipsyOnFail)
	before := marshal(t, data)
	hostErr := errors.New("the site declares no such status (placeholder)")

	refusing := &giveLog{err: hostErr}
	out, _, err := drinkGiving(t, data, "alice", refusing, 1)
	require.ErrorIs(t, err, tableplay.ErrCannotGive)
	require.ErrorIs(t, err, hostErr, "the host's reason stays reachable")
	assert.Contains(t, err.Error(), contestStatus, "and the reason names the status")
	assert.Nil(t, out, "the verb returns nothing")
	require.Len(t, refusing.calls, 1, "the status was asked for before the verb ended")
	assert.Equal(t, before, marshal(t, data), "the caller's data is unchanged")

	// a fresh request, with a Statuses that gives: the same drink goes through,
	// so the refusal left nothing behind.
	given := &giveLog{}
	again, _, err := drinkGiving(t, data, "alice", given, 1)
	require.NoError(t, err)
	assert.Contains(t, kinds(again.Steps), tableplay.StepFolded)
	assert.Len(t, given.calls, 1)
}

func TestAMoveThatGivesAStatusNeedsStatusesBeforeAnythingIsRolled(t *testing.T) {
	data, _ := contestPlayers(t, tipsyOnFail)
	before := marshal(t, data)
	out, checker, err := drinkGiving(t, data, "alice", nil, 1)
	require.ErrorIs(t, err, tableplay.ErrNilInput)
	assert.Contains(t, err.Error(), contestStatus, "the reason names the status")
	assert.Nil(t, out)
	assert.Empty(t, checker.asks, "no save was rolled")
	assert.Equal(t, before, marshal(t, data))

	// a game that names no status needs none.
	plain, _ := contestPlayers(t, nil)
	_, _, err = drinkGiving(t, plain, "alice", nil, 1)
	require.NoError(t, err)
}

func TestAFailStatusMustNameAMoveThatCanPutAnAskerOut(t *testing.T) {
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: func() tableplay.Settings {
		s := contestSettings()
		tipsyOnFail(&s)
		return s
	}()})
	require.NoError(t, err, "positive first: a status on the move that is out below the bar")

	for name, fail := range map[string]map[string]string{
		"a move the game does not have": {"no-such-move": contestStatus},
		"a move with no out_below":      nil, // filled below
		"a status with no name":         {contestMove: ""},
	} {
		t.Run(name, func(t *testing.T) {
			s := contestSettings()
			s.Game.Authored.FailStatus = fail
			if name == "a move with no out_below" {
				s.Game.Authored.Play.Moves[0].OutBelow = ""
				s.Game.Authored.FailStatus = map[string]string{contestMove: contestStatus}
			}
			_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s})
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			assert.Contains(t, err.Error(), "fail_status", "the message names the field")
		})
	}
}

func TestTheSittingDoesNotShareItsFailStatusWithItsSource(t *testing.T) {
	settings := contestSettings()
	tipsyOnFail(&settings)
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings})
	require.NoError(t, err)
	before := marshal(t, out.Data)

	settings.Game.Authored.FailStatus[contestMove] = "tampered"
	assert.Equal(t, before, marshal(t, out.Data), "the sitting holds a copy")

	view, err := tableplay.ViewOf(out.Data)
	require.NoError(t, err)
	view.Game.Authored.FailStatus[contestMove] = "tampered"
	assert.Equal(t, before, marshal(t, out.Data), "and so does each view")
}

func TestNoFailStatusSavesNoFailStatusKey(t *testing.T) {
	assert.NotContains(t, marshal(t, contestAlice(t)), "fail_status", "older tables load and save unchanged")
	settings := contestSettings()
	tipsyOnFail(&settings)
	assert.Contains(t, marshal(t, settings), "fail_status", "positive: a status the game names is written")
}
