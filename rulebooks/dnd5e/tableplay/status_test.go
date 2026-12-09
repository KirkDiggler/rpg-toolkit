// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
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
	s.Game.Authored.Play.On = []game.Effect{failEffect(tableplay.KindGiveStatus, `{"id":"`+contestStatus+`"}`)}
}

func drinkGiving(t *testing.T, data tableplay.SittingData, member string, statuses tableplay.Statuses, totals ...int) (*tableplay.PlayOutput, *saveChecker, error) {
	t.Helper()
	checker := newSaveChecker(t, map[string][]int{member: totals})
	out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
		Data: data, Member: member, Move: contestMove, Host: tableplay.HostOf(checker, openDoor(), statuses),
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
		s.Game.Authored.Play.On = []game.Effect{failEffect(tableplay.KindGiveStatus, `{"id":"stupor"}`)} // (placeholder)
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

// threePlayers is a contest of alice, bram and cara with the button alice's and
// the guards unfunded (placeholder), so only players are dealt in.
func threePlayers(t *testing.T) tableplay.SittingData {
	t.Helper()
	settings := contestSettings()
	tipsyOnFail(&settings)
	for i := range settings.Seats {
		settings.Seats[i].Purse = currency.Money{}
	}
	data := newTable(t, settings, "alice", "bram", "cara")
	data.Button = "alice"
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"alice": 100, "bram": 100, "cara": 100}), nil),
	})
	require.NoError(t, err)
	return dealt.Data
}

// A REFUSED STATUS MUST NOT LET ANYONE RE-ROLL (the lead's ruling): the failed
// save stands, the seat is out, the verb succeeds, and the refusal is written
// down. An error from the host that is no refusal (its store failing) is handled
// the same way, for failing the verb would let the seat roll again.
func TestARefusedStatusLeavesTheFailedSaveStanding(t *testing.T) {
	data := threePlayers(t)
	hostErr := errors.New("the site declares no such status (placeholder)")
	refusing := &giveLog{err: hostErr}

	out, checker, err := drinkGiving(t, data, "alice", refusing, 1)
	require.NoError(t, err, "the verb succeeds")
	require.Len(t, checker.asks, 1, "one save was rolled")
	assert.Equal(t, []tableplay.StepKind{
		tableplay.StepSaved, tableplay.StepFolded, tableplay.StepTurn, tableplay.StepStatusRefused,
	}, kinds(out.Steps), "she is out, the go passes, and the refusal is written after")
	refused := out.Steps[3]
	assert.Equal(t, "alice", refused.Seat)
	assert.True(t, refused.RecordOnly, "the refusal is the record's, told to no one")
	require.NotEmpty(t, refused.Detail)
	assert.Contains(t, refused.Detail[0], contestStatus, "it names the status")
	assert.Contains(t, refused.Detail[0], hostErr.Error(), "and the host's reason")
	require.Len(t, refusing.calls, 1, "the status was asked for once")

	// a retry, with a total that would pass, is refused by its reason and rolls nothing.
	again := newSaveChecker(t, map[string][]int{"alice": {15}})
	retry, err := tableplay.Play(ctx(), &tableplay.PlayInput{
		Data: out.Data, Member: "alice", Move: contestMove, Host: tableplay.HostOf(again, openDoor(), refusing),
	})
	require.ErrorIs(t, err, tableplay.ErrNotSeated)
	assert.Contains(t, err.Error(), "not in this hand", "she is out of the hand")
	assert.Nil(t, retry)
	assert.Empty(t, again.asks, "no second roll reaches the Checker")
	view, err := tableplay.ViewOf(out.Data, allKinds)
	require.NoError(t, err)
	assert.Len(t, view.Hand.Seats, 2, "positive: the hand goes on without her")
}

func TestALaterRefusalInTheSameVerbCannotUndoAnEarlierFailure(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "alice", nil), map[string][]int{
		"alice": {1}, "guard-a": {contestBarAt - 5}, "guard-b": {contestBarAt},
	})
	d.statuses.err = errors.New("immune (placeholder)")
	dealt, err := d.deal(t)
	require.NoError(t, err)

	out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
		Data: dealt.Data, Member: "alice", Move: contestMove, Host: tableplay.HostOf(d.checker,
			openDoor(), d.statuses), Teller: d.teller,
	})
	require.NoError(t, err, "guard-a's refused give does not fail the verb")
	var folded, refused []string
	for _, st := range out.Steps {
		switch st.Kind {
		case tableplay.StepFolded:
			folded = append(folded, st.Seat)
		case tableplay.StepStatusRefused:
			refused = append(refused, st.Seat)
		}
	}
	assert.Equal(t, []string{"alice", "guard-a"}, folded, "alice's failure stands beside his")
	assert.Equal(t, []string{"alice", "guard-a"}, refused, "both refusals are written")
	view, err := tableplay.ViewOf(out.Data, allKinds)
	require.NoError(t, err)
	assert.Nil(t, view.Hand, "guard-b is the last one in and the hand is settled")
	require.NotNil(t, view.Last)
	assert.Equal(t, []string{"guard-b"}, view.Last.Winners, "alice did not get to roll again")
	assert.Len(t, d.checker.asks, 3, "three saves in all: alice's, guard-a's and guard-b's")
}

func TestAMoveThatGivesAStatusNeedsAHostThatAnswersTheKindBeforeAnythingIsRolled(t *testing.T) {
	data, _ := contestPlayers(t, tipsyOnFail)
	before := marshal(t, data)
	checker := newSaveChecker(t, map[string][]int{"alice": {1}})
	lacking := newRecordingHost(tableplay.HostOf(checker, openDoor(), &giveLog{})).without(tableplay.KindGiveStatus)
	out, err := drinkVia(t, data, "alice", lacking)
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), `"`+tableplay.KindGiveStatus+`"`, "the reason names the kind")
	assert.Nil(t, out)
	assert.Empty(t, checker.asks, "no save was rolled")
	assert.Equal(t, before, marshal(t, data))

	// a game that names no status needs no host that gives one.
	plain, _ := contestPlayers(t, nil)
	plainHost := newRecordingHost(tableplay.HostOf(newSaveChecker(t, map[string][]int{"alice": {1}}), openDoor(), nil)).without(tableplay.KindGiveStatus)
	_, err = drinkVia(t, plain, "alice", plainHost)
	require.NoError(t, err)
}

func TestAGiveStatusEffectMustBeOneTheTableCanCarryOut(t *testing.T) {
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: func() tableplay.Settings {
		s := contestSettings()
		tipsyOnFail(&s)
		return s
	}(), Host: anyHost})
	require.NoError(t, err, "positive first: a status on the move that is out below the bar")

	good := failEffect(tableplay.KindGiveStatus, `{"id":"`+contestStatus+`"}`)
	for name, c := range map[string]struct {
		on     []game.Effect
		reason string
	}{
		"a move the game does not have": {
			[]game.Effect{func() game.Effect { e := good; e.Move = "no-such-move"; return e }()}, "no-such-move"},
		"a move with no out_below": {
			[]game.Effect{good}, "out_below"},
		"a moment that is not the ask failing": {
			[]game.Effect{func() game.Effect { e := good; e.Moment = game.AskAnswered; return e }()}, "ask failing"},
		"a receiver that is not the player": {
			[]game.Effect{func() game.Effect { e := good; e.To = game.EveryoneIn; return e }()}, "ask failing"},
	} {
		t.Run(name, func(t *testing.T) {
			s := contestSettings()
			s.Game.Authored.Play.On = c.on
			if name == "a move with no out_below" {
				s.Game.Authored.Play.Moves[0].OutBelow = ""
			}
			_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s, Host: anyHost})
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			assert.Contains(t, err.Error(), c.reason, "the reason it gives")
		})
	}
}

func TestTheSittingDoesNotShareItsEffectsWithItsSource(t *testing.T) {
	settings := contestSettings()
	tipsyOnFail(&settings)
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err)
	before := marshal(t, out.Data)

	settings.Game.Authored.Play.On[0].Request.Body[len(`{"id":"`)] = 'X'
	settings.Game.Authored.Play.Moves[0].Ask.Kind = "tampered"
	assert.Equal(t, before, marshal(t, out.Data), "the sitting holds a copy")

	view, err := tableplay.ViewOf(out.Data, allKinds)
	require.NoError(t, err)
	view.Game.Authored.Play.On[0].Request.Body[len(`{"id":"`)] = 'X'
	view.Game.Authored.Play.Moves[0].Ask.Kind = "tampered"
	assert.Equal(t, before, marshal(t, out.Data), "and so does each view")
}

func TestNoEffectSavesNoEffectKey(t *testing.T) {
	assert.NotContains(t, marshal(t, contestAlice(t)), `"on":`, "older tables load and save unchanged")
	assert.NotContains(t, marshal(t, contestAlice(t)), "fail_status")
	settings := contestSettings()
	tipsyOnFail(&settings)
	assert.Contains(t, marshal(t, settings), `"on":`, "positive: an effect the game names is written")
}
