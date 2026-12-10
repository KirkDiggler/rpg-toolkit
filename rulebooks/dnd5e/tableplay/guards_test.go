// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// momentTeller tells nobody anything of note: it notes every telling in a log
// and answers that a guard cannot act at the moments it is set to.
type momentTeller struct {
	log    *[]string
	cannot map[string]bool // guard -> cannot act when his turn comes
}

func (m *momentTeller) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	*m.log = append(*m.log, "told:"+in.Member+":"+string(in.Moment))
	if in.Moment == tableplay.MomentTurn && m.cannot[in.Member] {
		return &tableplay.Told{CannotAct: true}, nil
	}
	return nil, nil
}

// guardTable is a contest of alice and two guards with 300 copper purses
// (placeholder), with the button at the member given: whoever has it goes first.
func guardTable(t *testing.T, button string, mut func(*tableplay.Settings)) tableplay.SittingData {
	t.Helper()
	settings := contestSettings()
	tipsyOnFail(&settings)
	if mut != nil {
		mut(&settings)
	}
	data := newTable(t, settings, "alice")
	data.Button = core.EntityID(button)
	return data
}

type guardDeal struct {
	data     tableplay.SittingData
	checker  *saveChecker
	teller   *momentTeller
	told     *scriptTeller // when set, the teller instead (S27a): it answers by script and records every telling
	statuses *giveLog
	log      *[]string
}

func newGuardDeal(t *testing.T, data tableplay.SittingData, totals map[string][]int) *guardDeal {
	t.Helper()
	log := &[]string{}
	d := &guardDeal{data: data, statuses: &giveLog{}, log: log, teller: &momentTeller{log: log, cannot: map[string]bool{}}}
	d.checker = newSaveChecker(t, totals)
	d.checker.log = log
	return d
}

// tellerOf is the teller the deal is handed: the script's when there is one.
func (d *guardDeal) tellerOf() tableplay.Teller {
	if d.told != nil {
		return d.told
	}

	return d.teller
}

func (d *guardDeal) deal(t *testing.T) (*tableplay.DealOutput, error) {
	t.Helper()
	door := doorFor(d.data, map[string]int{"alice": 100})
	return tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: d.data, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(d.checker, door,
			d.statuses), Teller: d.tellerOf(),
	})
}

func (d *guardDeal) turnsAndSaves() []string {
	var out []string
	for _, line := range *d.log {
		if strings.HasPrefix(line, "save:") || strings.HasSuffix(line, ":turn") {
			out = append(out, line)
		}
	}
	return out
}

func TestAGuardDrinksWhenItIsHisGo(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-a": {14}, "guard-b": {14}})
	out, err := d.deal(t)
	require.NoError(t, err)

	assert.Equal(t, []tableplay.StepKind{
		tableplay.StepDealt, tableplay.StepTurn, tableplay.StepMoved, tableplay.StepSaved,
		tableplay.StepTurn, tableplay.StepMoved, tableplay.StepSaved, tableplay.StepTurn,
	}, kinds(out.Steps), "each guard drinks in his go (the record says the default was played), and the go reaches alice")
	assert.Equal(t, "guard-a", out.Steps[3].Seat)
	assert.Equal(t, 14, out.Steps[3].Total)
	assert.Equal(t, contestMove, out.Steps[3].Move)
	assert.Equal(t, "guard-b", out.Steps[6].Seat)
	assert.Equal(t, "alice", out.Steps[7].Seat)
	assert.Equal(t, []tableplay.SaveAsk{
		{Member: "guard-a", Ability: "constitution"}, {Member: "guard-b", Ability: "constitution"},
	}, d.checker.asks)
	assert.Equal(t, []string{
		"told:guard-a:turn", "save:guard-a", "told:guard-b:turn", "save:guard-b",
	}, d.turnsAndSaves(), "each guard is told his turn, then drinks, as a player is told his turn")
	assert.Empty(t, d.statuses.calls, "passed saves ask for no status")
}

func TestAPlayersDrinkPlaysTheGuardsOnToHerNextGo(t *testing.T) {
	data := guardTable(t, "alice", nil)
	d := newGuardDeal(t, data, map[string][]int{"alice": {14}, "guard-a": {14}, "guard-b": {13}})
	dealt, err := d.deal(t)
	require.NoError(t, err)
	assert.Equal(t, []tableplay.StepKind{tableplay.StepDealt, tableplay.StepTurn}, kinds(dealt.Steps),
		"positive first: the deal stops at alice, whose go it is")

	out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
		Data: dealt.Data, Member: "alice", Move: contestMove, Host: tableplay.HostOf(d.checker,
			openDoor(), d.statuses), Teller: d.teller,
	})
	require.NoError(t, err)
	assert.Equal(t, []tableplay.StepKind{
		tableplay.StepSaved, tableplay.StepTurn, tableplay.StepMoved, tableplay.StepSaved,
		tableplay.StepTurn, tableplay.StepMoved, tableplay.StepSaved, tableplay.StepTurn,
	}, kinds(out.Steps))
	assert.Equal(t, []string{"alice", "guard-a", "guard-b"}, []string{out.Steps[0].Seat, out.Steps[3].Seat, out.Steps[6].Seat})
	view, err := tableplay.ViewOf(out.Data, allKinds)
	require.NoError(t, err)
	assert.Equal(t, "alice", view.Hand.Active, "the round is over and alice is to drink again")
}

func TestAGuardWhoFailsHisSaveIsOutAndAsksForHisStatus(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-a": {contestBarAt - 4}, "guard-b": {contestBarAt}})
	out, err := d.deal(t)
	require.NoError(t, err)

	assert.Equal(t, []tableplay.StepKind{
		tableplay.StepDealt, tableplay.StepTurn, tableplay.StepMoved, tableplay.StepSaved, tableplay.StepOut,
		tableplay.StepTurn, tableplay.StepMoved, tableplay.StepSaved, tableplay.StepTurn,
	}, kinds(out.Steps), "guard-a is out, guard-b passes at the bar")
	assert.Equal(t, "guard-a", out.Steps[4].Seat)
	require.Len(t, d.statuses.calls, 1, "only the guard who failed")
	assert.Equal(t, tableplay.GiveStatus{
		Member: "guard-a", Status: contestStatus, Why: d.statuses.calls[0].Why,
	}, d.statuses.calls[0])
	assert.Contains(t, d.statuses.calls[0].Why, contestMove)
}

func TestAGuardWhoCannotActIsFoldedAndNotAskedToDrink(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-b": {14}})
	d.teller.cannot["guard-a"] = true
	out, err := d.deal(t)
	require.NoError(t, err)

	assert.Equal(t, []tableplay.SaveAsk{{Member: "guard-b", Ability: "constitution"}}, d.checker.asks,
		"positive first: the other guard drinks; guard-a rolled nothing")
	assert.Contains(t, kinds(out.Steps), tableplay.StepFolded)
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepFolded {
			assert.Equal(t, "guard-a", st.Seat)
		}
	}
	assert.Empty(t, d.statuses.calls, "a seat that cannot act is let go, not failed")
}

// TestAGuardWithNoOnTurnMoveIsFoldedAndTheReasonRecorded is the old "several
// moves" test, rewritten on purpose (S23c): a guard offered several moves now
// makes the first, so the fold is for a guard the game offers no on-turn move.
func TestAGuardWithNoOnTurnMoveIsFoldedAndTheReasonRecorded(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", func(s *tableplay.Settings) {
		s.Game.Authored.Play.Moves[0].Uses = contestDrinks // (placeholder) a count of zero: nothing is offered him
	}), map[string][]int{})
	out, err := d.deal(t)
	require.NoError(t, err)

	assert.Empty(t, d.checker.asks, "a guard is never asked to make a move that is not his go's")
	var folded, moved []tableplay.Step
	for _, st := range out.Steps {
		switch st.Kind {
		case tableplay.StepFolded:
			folded = append(folded, st)
		case tableplay.StepMoved:
			moved = append(moved, st)
		}
	}
	require.Len(t, folded, 2, "both guards are out")
	require.NotEmpty(t, moved)
	assert.True(t, moved[0].RecordOnly, "the reason is the record's, told to no one")
	assert.Contains(t, moved[0].Detail[0], "no default", "and says why")
	assert.Contains(t, moved[0].Detail[0], "no on-turn move", "and the reason is that the game offers him none")
}

func TestAGuardWhoMustDrinkNeedsAHostThatAnswersTheKindsBeforeAnythingIsRolled(t *testing.T) {
	// the guard goes first, so the deal drinks for him.
	data := guardTable(t, "guard-a", nil)
	door := doorFor(data, map[string]int{"alice": 100})
	before := marshal(t, data)
	checker := newSaveChecker(t, nil)
	full := newRecordingHost(tableplay.HostOf(checker, door, &giveLog{}))

	for kind, where := range map[string]string{tableplay.KindSavingThrow: `move "` + contestMove + `"`, tableplay.KindGiveStatus: "on[0]"} {
		_, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "alice", Roller: newRoller(t), Host: full.without(kind)})
		require.ErrorIs(t, err, tableplay.ErrBadSettings, kind)
		assert.Contains(t, err.Error(), `"`+kind+`"`, "the reason names the kind")
		assert.Contains(t, err.Error(), where, "and where the game names it")
	}
	assert.Empty(t, checker.asks, "nothing was rolled")
	assert.Equal(t, before, marshal(t, data))

	// and a game that gives no status needs no host that gives one.
	plain := guardTable(t, "guard-a", func(s *tableplay.Settings) { s.Game.Authored.Play.On = nil })
	plainHost := newRecordingHost(tableplay.HostOf(newSaveChecker(t, map[string][]int{"guard-a": {14}, "guard-b": {14}}), doorFor(plain, map[string]int{"alice": 100}), nil))
	_, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: plain, Member: "alice", Roller: newRoller(t), Host: plainHost.without(tableplay.KindGiveStatus)})
	require.NoError(t, err)
}

func TestAContestOfAPlayerAndTwoGuardsPlaysToAWinner(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "alice", nil), map[string][]int{
		"alice": {14, 15}, "guard-a": {14, 10}, "guard-b": {13, 9}, // round one at 12, round two at 13 (placeholders)
	})
	dealt, err := d.deal(t)
	require.NoError(t, err)
	play := func(data tableplay.SittingData) *tableplay.PlayOutput {
		out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
			Data: data, Member: "alice", Move: contestMove, Host: tableplay.HostOf(d.checker,
				openDoor(), d.statuses), Teller: d.teller,
		})
		require.NoError(t, err)
		return out
	}
	one := play(dealt.Data)
	assert.Empty(t, d.statuses.calls, "round one: everyone passes")
	two := play(one.Data)

	assert.Equal(t, []tableplay.StepKind{
		tableplay.StepSaved, tableplay.StepTurn, tableplay.StepMoved, tableplay.StepSaved, tableplay.StepOut, tableplay.StepTurn,
		tableplay.StepMoved, tableplay.StepSaved, tableplay.StepOut, tableplay.StepPaid, tableplay.StepSettled, tableplay.StepButton,
	}, kinds(two.Steps), "alice passes, both guards fail, alice takes the pot")
	assert.Equal(t, []tableplay.WalletChange{{Member: "alice", Delta: 60}}, two.Wallets)
	require.Len(t, d.statuses.calls, 2)
	assert.Equal(t, []string{"guard-a", "guard-b"}, []string{d.statuses.calls[0].Member, d.statuses.calls[1].Member})
	view, err := tableplay.ViewOf(two.Data, allKinds)
	require.NoError(t, err)
	assert.Nil(t, view.Hand)
	require.NotNil(t, view.Last)
	assert.Equal(t, []string{"alice"}, view.Last.Winners)
}
