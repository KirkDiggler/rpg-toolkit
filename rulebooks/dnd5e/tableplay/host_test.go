// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// fullHost answers every kind through the old seams' fixtures.
func fullHost(t *testing.T, checker tableplay.Checker) *recordingHost {
	t.Helper()
	return newRecordingHost(tableplay.HostOf(checker, openDoor(), &giveLog{}))
}

func TestAHostThatAnswersNoKindTheGameNamesIsRefusedAtBuild(t *testing.T) {
	host := fullHost(t, newSaveChecker(t, nil))
	settings := contestSettings()
	tipsyOnFail(&settings)
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: host})
	require.NoError(t, err, "positive first: a host that answers every kind the game names")

	for kind, where := range map[string]string{
		tableplay.KindSavingThrow: `move "` + contestMove + `"`,
		tableplay.KindGiveStatus:  "Play.On[0]",
		tableplay.KindPay:         "stake",
	} {
		t.Run(kind, func(t *testing.T) {
			_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: host.without(kind)})
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			assert.Contains(t, err.Error(), `"`+kind+`"`, "the kind is named")
			assert.Contains(t, err.Error(), where, "and where the game names it")
		})
	}

	// a fresh request to a verb: the host handed to a verb is judged the same.
	data := newTable(t, settings, "alice", "bram")
	_, err = tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "alice", Roller: newRoller(t), Host: host.without(tableplay.KindSavingThrow),
	})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), `"`+tableplay.KindSavingThrow+`"`)
}

func TestAKindOfTheWrongSortIsRefusedAtBuildByName(t *testing.T) {
	host := fullHost(t, newSaveChecker(t, nil))
	// a move's ask is a read, and an effect's request is a change.
	asksAChange := contestSettings()
	asksAChange.Game.Authored.Play.Moves[0].Ask = &game.Request{Kind: tableplay.KindGiveStatus, Body: []byte(`{"id":"x"}`)}
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: asksAChange, Host: host})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), `"`+tableplay.KindGiveStatus+`"`)
	assert.Contains(t, err.Error(), "change")

	effectReads := contestSettings()
	effectReads.Game.Authored.Play.On = []game.Effect{failEffect(tableplay.KindSavingThrow, `{"ability":"wisdom"}`)}
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: effectReads, Host: host})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), `"`+tableplay.KindSavingThrow+`"`)
	assert.Contains(t, err.Error(), "read")
}

func TestTheDiceTablesOwnRulesNeedTheKindsTheyAsk(t *testing.T) {
	host := fullHost(t, newChecker(t))
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: palmTable(2, ""), Host: host})
	require.NoError(t, err, "positive first: the dice table with a host that answers every kind")
	for _, kind := range []string{tableplay.KindSkillCheck, tableplay.KindPassive, tableplay.KindRemake, tableplay.KindCoinHeld, tableplay.KindPay} {
		_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: palmTable(2, ""), Host: host.without(kind)})
		require.ErrorIs(t, err, tableplay.ErrBadSettings, kind)
		assert.Contains(t, err.Error(), `"`+kind+`"`, "the table's own rule names the kind it asks")
	}
}

func TestAWatchIsReadThroughTheHost(t *testing.T) {
	data := dealtPalm(t, palmTable(2, ""))
	c := newChecker(t)
	c.totals["ana|perception"] = []int{17}
	host := fullHost(t, c)

	out, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Data: data, Member: "ana", Host: host})
	require.NoError(t, err)
	assert.Equal(t, 17, out.Steps[0].Total, "the total the host read")
	var skill []tableplay.Request
	for _, r := range host.reads {
		if r.Kind == tableplay.KindSkillCheck {
			skill = append(skill, r)
		}
	}
	require.Len(t, skill, 1, "one roll, one read")
	assert.Equal(t, "ana", skill[0].Member)
	assert.JSONEq(t, `{"skill":"perception"}`, string(skill[0].Body), "the skill's id, the rulebook's own shape")
	assert.Equal(t, []string{"guard-a", "guard-b", "bo"}, skill[0].Others, "with the run's other sheets")
	assert.Len(t, c.asks, 1, "and the old seam behind it answered that one read")
}

// every request the table makes carries the run's other members, never the
// member itself, whatever its kind (the Bless of another member, rpg-toolkit#2897).
func TestEveryRequestCarriesTheOthers(t *testing.T) {
	// the stake and the coin a guard holds: a deal.
	table := newTable(t, palmTable(2, ""), "ana", "bo")
	dealHost := fullHost(t, newChecker(t))
	_, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: table, Member: "ana", Roller: threes{}, Host: dealHost,
	})
	require.NoError(t, err)

	// a watch, a palm (its roll, its use, the catch and the re-made watch).
	data := dealtPalm(t, palmTable(2, ""))
	c := newChecker(t)
	c.totals["ana|perception"] = []int{17}
	c.totals["ana|sleight-of-hand"] = []int{12}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		c.passive[m] = 5
	}
	host := fullHost(t, c)
	watched, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Data: data, Member: "ana", Host: host})
	require.NoError(t, err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: watched.Data, Member: "ana", At: rolledAt, Roller: newRoller(t, rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}), Host: host,
	})
	require.NoError(t, err)
	_, err = tableplay.Turn(ctx(), &tableplay.TurnInput{Data: rolled.Data, Member: "ana", Index: 0, Face: 3, Host: host})
	require.NoError(t, err)

	seen := map[string]bool{}
	for _, h := range []*recordingHost{dealHost, host} {
		for _, r := range h.every() {
			seen[r.Kind] = true
			var want []string
			for _, s := range []string{"guard-a", "guard-b", "ana", "bo"} {
				if s != r.Member {
					want = append(want, s)
				}
			}
			assert.Equal(t, want, r.Others, "a %s request for %s carries every other member and not the member", r.Kind, r.Member)
		}
	}
	for _, kind := range []string{
		tableplay.KindSkillCheck, tableplay.KindPassive, tableplay.KindRemake, tableplay.KindCoinHeld, tableplay.KindPay,
	} {
		assert.True(t, seen[kind], "the run asked a %s, so the check looked at something", kind)
	}
	assert.True(t, slices.ContainsFunc(host.woulds, func(r tableplay.Request) bool {
		return r.Kind == tableplay.KindPay && strings.Contains(string(r.Body), `"Palm"`)
	}),
		"the cheat's use is a pay request, from the game's own budget")
	assert.True(t, slices.ContainsFunc(host.woulds, func(r tableplay.Request) bool { return r.Budget != nil }), "which carries the game's budget")
}

func drinkVia(t *testing.T, data tableplay.SittingData, member string, host tableplay.Host) (*tableplay.PlayOutput, error) {
	t.Helper()
	return tableplay.Play(ctx(), &tableplay.PlayInput{Data: data, Member: member, Move: contestMove, Host: host})
}

func TestTheWorkingGoesToTheRollerAloneThroughTheHost(t *testing.T) {
	data := threePlayers(t)
	checker := newSaveChecker(t, map[string][]int{"alice": {14}})
	checker.working = true
	out, err := drinkVia(t, data, "alice", fullHost(t, checker))
	require.NoError(t, err)

	require.Contains(t, marshal(t, storyOf(out.Steps, "alice")), workingMarker, "positive first: the roller is told it")
	for _, other := range []string{"bram", "cara", "stranger"} {
		assert.NotContains(t, marshal(t, storyOf(out.Steps, other)), workingMarker, "%s is not told it", other)
	}
	for _, viewer := range []string{"alice", "bram", ""} {
		view, err := tableplay.ViewFor(out.Data, viewer, allKinds)
		require.NoError(t, err)
		assert.NotContains(t, marshal(t, view), workingMarker, "no view carries it")
	}
}

func TestTheTotalIsPublic(t *testing.T) {
	data := threePlayers(t)
	checker := newSaveChecker(t, map[string][]int{"alice": {14}})
	checker.working = true
	out, err := drinkVia(t, data, "alice", fullHost(t, checker))
	require.NoError(t, err)
	for _, member := range []string{"alice", "bram", "cara"} {
		saved, ok := savedOf(storyOf(out.Steps, member))
		require.True(t, ok, "%s is told the save, so a step told only to the roller fails this", member)
		assert.Equal(t, 14, saved.Total)
		assert.Empty(t, saved.Roll)
	}
}

// the move's changes are asked "would you?" BEFORE any roll of the move: a host
// that would not hands nobody a roll, so there is no second one to be had.
func TestARefusedGiveBeforeTheSaveRollsNothing(t *testing.T) {
	data := threePlayers(t)
	yes := fullHost(t, newSaveChecker(t, map[string][]int{"alice": {14}}))
	_, err := drinkVia(t, data, "alice", yes)
	require.NoError(t, err, "positive first: a host that would, rolls")
	require.Less(t, slices.Index(yes.log, "would:give_status:alice"), slices.Index(yes.log, "read:saving_throw:alice"),
		"and the change was asked about before the roll")

	checker := newSaveChecker(t, map[string][]int{"alice": {1, 1, 1}})
	no := fullHost(t, checker)
	no.wouldRefuse = map[string]string{tableplay.KindGiveStatus: "the site declares no such status (placeholder)"}
	before := marshal(t, data)
	for try := 0; try < 3; try++ { // a fresh request each time
		out, err := drinkVia(t, data, "alice", no)
		require.ErrorIs(t, err, tableplay.ErrRefused)
		assert.Contains(t, err.Error(), "no such status", "the host's reason")
		assert.Contains(t, err.Error(), tableplay.KindGiveStatus, "and the kind")
		assert.Nil(t, out)
	}
	assert.Zero(t, no.count("read", tableplay.KindSavingThrow), "no save was ever rolled")
	assert.Empty(t, checker.asks, "nor reached the Checker behind the host")
	assert.Zero(t, no.count("do", tableplay.KindGiveStatus), "and nothing was done")
	assert.Equal(t, before, marshal(t, data))
}

func TestAFailedSaveStandsWhenTheGiveIsRefused(t *testing.T) {
	data := threePlayers(t)
	checker := newSaveChecker(t, map[string][]int{"alice": {1, 20}})
	host := fullHost(t, checker)
	host.doRefuse = map[string]string{tableplay.KindGiveStatus: "the creature is immune (placeholder)"}
	out, err := drinkVia(t, data, "alice", host)
	require.NoError(t, err, "the host said it would, then refused: the failed save stands")
	assert.Contains(t, kinds(out.Steps), tableplay.StepFolded)
	assert.Contains(t, kinds(out.Steps), tableplay.StepStatusRefused)
	assert.Equal(t, 1, host.count("read", tableplay.KindSavingThrow), "one roll")

	retry, err := drinkVia(t, out.Data, "alice", host)
	require.ErrorIs(t, err, tableplay.ErrNotSeated)
	assert.Nil(t, retry)
	assert.Equal(t, 1, host.count("read", tableplay.KindSavingThrow), "and no second roll reached the host")
	assert.Len(t, checker.asks, 1, "nor the roller behind it: the 20 was never rolled")
}

// a guard has no one to refuse for: a guard whose change would be refused is
// folded before he rolls, with the reason in the record.
func TestAGuardWhoseGiveWouldBeRefusedIsFoldedBeforeHeRolls(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-b": {14}})
	host := newRecordingHost(tableplay.HostOf(d.checker, openDoor(), d.statuses))
	host.wouldRefuse = map[string]string{tableplay.KindGiveStatus: "immune (placeholder)"}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: d.data, Member: "alice", Roller: newRoller(t), Host: host, Teller: d.teller,
	})
	require.NoError(t, err)
	assert.Empty(t, d.checker.asks, "nobody rolled: every guard's change would be refused")
	var moved []tableplay.Step
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepMoved {
			moved = append(moved, st)
		}
	}
	require.NotEmpty(t, moved)
	assert.True(t, moved[0].RecordOnly)
	assert.Contains(t, moved[0].Detail[0], "immune", "with the host's reason")
}

func TestASavedAuthoredGameWritesItsAskAsAnObject(t *testing.T) {
	raw := marshal(t, contestSettings())
	var back map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &back))
	assert.Contains(t, raw, `"ask":{"kind":"saving_throw","body":{"ability":"constitution"}}`, "a request: a kind word and the rulebook's own body")
	assert.NotContains(t, raw, "save:", "no key spelled by a prefix")
}

// scribbler is a Host that writes over every request it is handed, after
// answering: a body the table handed it, and the list of the other members.
type scribbler struct{ *recordingHost }

func (s scribbler) scribble(r *tableplay.Request) {
	for i := range r.Body {
		r.Body[i] = 'X'
	}
	for i := range r.Others {
		r.Others[i] = "scribbled"
	}
}

func (s scribbler) Read(ctx context.Context, in *tableplay.Request) (*tableplay.Reading, error) {
	defer s.scribble(in)
	return s.recordingHost.Read(ctx, in)
}

func (s scribbler) Would(ctx context.Context, in *tableplay.Request) (*tableplay.Verdict, error) {
	defer s.scribble(in)
	return s.recordingHost.Would(ctx, in)
}

func (s scribbler) Do(ctx context.Context, in *tableplay.Request) (*tableplay.Done, error) {
	defer s.scribble(in)
	return s.recordingHost.Do(ctx, in)
}

// A HOST THAT CHANGES A REQUEST CHANGES NOTHING OF THE GAME: the body of a move's
// ask and of an effect are read from rules the table reads afresh, and the
// members of a request are a list of its own. Every request after the first
// still reads as the game wrote it.
func TestAHostThatScribblesOnARequestChangesNothingOfTheGame(t *testing.T) {
	data := threePlayers(t)
	before := marshal(t, data)
	rec := fullHost(t, newSaveChecker(t, map[string][]int{"alice": {14}, "bram": {1}, "cara": {20}}))
	host := scribbler{rec}

	for _, member := range []string{"alice", "bram"} {
		out, err := drinkVia(t, data, member, host)
		require.NoError(t, err)
		data = out.Data
	}
	assert.NotEqual(t, before, marshal(t, data), "positive: the game moved on")

	var saves []tableplay.Request
	for _, r := range rec.reads {
		if r.Kind == tableplay.KindSavingThrow {
			saves = append(saves, r)
		}
	}
	require.Len(t, saves, 2)
	for _, r := range saves {
		assert.JSONEq(t, `{"ability":"constitution"}`, string(r.Body), "each save reads as the game wrote it, after the host scribbled on the last")
	}
	for _, r := range rec.woulds {
		if r.Kind == tableplay.KindGiveStatus {
			assert.JSONEq(t, `{"id":"`+contestStatus+`"}`, string(r.Body))
		}
	}
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	assert.JSONEq(t, `{"ability":"constitution"}`, string(view.Game.Authored.Play.Moves[0].Ask.Body), "and so does the game the sitting holds")
}

// A DO THAT FAULTS (an error that is no refusal: a store down, a context
// cancelled) leaves the failed save standing, as a refusal does, for failing the
// verb would hand out a second roll. The record carries a FIXED sentence naming
// the kind and what the game wrote, never the host's error text; the fault itself
// goes back to the caller as data on the output, for the host to decide what it
// means. This table's ruling supersedes the issue's rule that a context error is a
// fault of the verb.
func TestAFaultingDoLeavesTheFailedSaveStandingAndHandsTheFaultBack(t *testing.T) {
	fault := errors.New("store: dial tcp 10.0.0.7:5432: context canceled (placeholder)")
	data := threePlayers(t)
	checker := newSaveChecker(t, map[string][]int{"alice": {1, 20}})
	host := fullHost(t, checker)
	host.doFault = map[string]error{tableplay.KindGiveStatus: fault}

	out, err := drinkVia(t, data, "alice", host)
	require.NoError(t, err, "the verb succeeds: the save stands")
	assert.Equal(t, 1, host.count("read", tableplay.KindSavingThrow), "one roll")
	assert.Contains(t, kinds(out.Steps), tableplay.StepFolded)
	var refused []tableplay.Step
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepStatusRefused {
			refused = append(refused, st)
		}
	}
	require.Len(t, refused, 1)
	assert.Equal(t, []string{`the host could not make "give_status" ({"id":"tipsy"}): the change was not made`}, refused[0].Detail,
		"a fixed sentence: the kind and what the game wrote")
	assert.NotContains(t, marshal(t, out.Steps), "10.0.0.7", "no word of the host's error reaches the record")
	require.Len(t, out.Faults, 1, "the fault is on the output")
	assert.Equal(t, "alice", out.Faults[0].Member)
	assert.Equal(t, contestMove, out.Faults[0].Move)
	assert.Equal(t, tableplay.KindGiveStatus, out.Faults[0].Kind)
	require.ErrorIs(t, out.Faults[0].Err, fault, "the caller gets the host's own error")

	retry, err := drinkVia(t, out.Data, "alice", host)
	require.ErrorIs(t, err, tableplay.ErrNotSeated)
	assert.Nil(t, retry)
	assert.Equal(t, 1, host.count("read", tableplay.KindSavingThrow), "and no second roll")
}

func TestARefusalIsNoFaultAndKeepsTheHostsOwnWords(t *testing.T) {
	data := threePlayers(t)
	host := fullHost(t, newSaveChecker(t, map[string][]int{"alice": {1}}))
	host.doRefuse = map[string]string{tableplay.KindGiveStatus: "the creature is immune (placeholder)"}
	out, err := drinkVia(t, data, "alice", host)
	require.NoError(t, err)
	assert.Empty(t, out.Faults, "a refusal is the host answering, not a fault")
	var detail string
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepStatusRefused {
			detail = st.Detail[0]
		}
	}
	assert.Contains(t, detail, "immune", "the host's own sentence")
}

func TestAGuardsFaultingDoIsOnTheOutputOfTheVerbThatPlayedHim(t *testing.T) {
	fault := errors.New("store down (placeholder)")
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-a": {1}, "guard-b": {20}})
	host := newRecordingHost(tableplay.HostOf(d.checker, openDoor(), d.statuses))
	host.doFault = map[string]error{tableplay.KindGiveStatus: fault}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: d.data, Member: "alice", Roller: newRoller(t), Host: host, Teller: d.teller,
	})
	require.NoError(t, err)
	require.Len(t, out.Faults, 1)
	assert.Equal(t, "guard-a", out.Faults[0].Member)
	require.ErrorIs(t, out.Faults[0].Err, fault)
	assert.NotContains(t, marshal(t, out.Steps), "store down")
}

// THE USE IS SPENT ONCE, AND THE COUNT IS READ BEFORE THE HOST IS EVEN ASKED:
// a host that spends the game's budget while it is only asked "would you?" and
// again at "do it" took two uses, and the count read after the first would have
// said one.
func TestAHostThatSpendsTheBudgetInWouldIsCaught(t *testing.T) {
	cast := func(t *testing.T, mut func(*recordingHost)) error {
		data := dealtPalm(t, palmTable(2, ""))
		c := newChecker(t)
		c.totals["ana|sleight-of-hand"] = []int{12}
		for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
			c.passive[m] = 5
		}
		host := fullHost(t, c)
		mut(host)
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
			Data: data, Member: "ana", At: rolledAt, Roller: newRoller(t, rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}), Host: host,
		})
		require.NoError(t, err)
		_, err = tableplay.Turn(ctx(), &tableplay.TurnInput{Data: rolled.Data, Member: "ana", Index: 0, Face: 3, Host: host})
		return err
	}
	require.NoError(t, cast(t, func(*recordingHost) {}), "positive first: a host that spends it once, in Do, is paid")

	err := cast(t, func(h *recordingHost) { h.spendOnWould = true })
	require.Error(t, err)
	assert.Contains(t, err.Error(), "took 2 uses", "the use was spent twice and the table says so")
}

// A Do that answers NOTHING (no Done, no error) is a fault too: the failed save
// stands, the record carries the fixed sentence, and the caller is handed a fault
// to decide on. (A test that could not be red: the mutant that does not record a nil
// Done as a fault fails it.)
func TestADoThatAnswersNothingIsAFault(t *testing.T) {
	data := threePlayers(t)
	host := fullHost(t, newSaveChecker(t, map[string][]int{"alice": {1}}))
	host.doNothing = map[string]bool{tableplay.KindGiveStatus: true}
	out, err := drinkVia(t, data, "alice", host)
	require.NoError(t, err, "the save stands")
	assert.Contains(t, kinds(out.Steps), tableplay.StepFolded)
	require.Len(t, out.Faults, 1, "an answer of nothing is a fault")
	assert.Equal(t, tableplay.KindGiveStatus, out.Faults[0].Kind)
	require.Error(t, out.Faults[0].Err)
	var detail string
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepStatusRefused {
			detail = st.Detail[0]
		}
	}
	assert.Equal(t, `the host could not make "give_status" ({"id":"tipsy"}): the change was not made`, detail)
}

// A DO CAN BE "MADE, AND NOTHING APPLIED": a creature immune to the status, or that
// already holds it, is not a refusal (the host would, and did) and not a fault. The
// save that failed stands, nobody is refused or locked out, and the record says so
// in a fixed sentence. An immune guard still drinks; he simply does not become what
// the game gave.
func TestADoThatAppliesNothingIsNeitherARefusalNorAFault(t *testing.T) {
	const sentence = `the host made "give_status" ({"id":"tipsy"}) and applied nothing`
	data := threePlayers(t)
	plain := fullHost(t, newSaveChecker(t, map[string][]int{"alice": {1}}))
	out, err := drinkVia(t, data, "alice", plain)
	require.NoError(t, err)
	assert.NotContains(t, kinds(out.Steps), tableplay.StepNothingApplied, "positive first: a change that applied says nothing")

	host := fullHost(t, newSaveChecker(t, map[string][]int{"alice": {1}}))
	host.doNothingApplied = map[string]bool{tableplay.KindGiveStatus: true}
	out, err = drinkVia(t, data, "alice", host)
	require.NoError(t, err)
	assert.Contains(t, kinds(out.Steps), tableplay.StepFolded, "the failed save stands")
	assert.NotContains(t, kinds(out.Steps), tableplay.StepStatusRefused, "it is no refusal")
	assert.Empty(t, out.Faults, "and no fault")
	var noted []tableplay.Step
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepNothingApplied {
			noted = append(noted, st)
		}
	}
	require.Len(t, noted, 1)
	assert.True(t, noted[0].RecordOnly, "the record's, told to no one")
	assert.Equal(t, "alice", noted[0].Seat)
	assert.Equal(t, []string{sentence}, noted[0].Detail, "in a fixed sentence")
}

func TestAnImmuneGuardStillDrinksAndIsNotFoldedForIt(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-a": {contestBarAt}, "guard-b": {contestBarAt}})
	host := newRecordingHost(tableplay.HostOf(d.checker, openDoor(), d.statuses))
	host.doNothingApplied = map[string]bool{tableplay.KindGiveStatus: true}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: d.data, Member: "alice", Roller: newRoller(t), Host: host, Teller: d.teller,
	})
	require.NoError(t, err)
	assert.Len(t, d.checker.asks, 2, "both guards drank: an immune creature is not refused a drink")
	assert.NotContains(t, kinds(out.Steps), tableplay.StepFolded, "and nobody was folded for it")
	assert.Zero(t, host.count("do", tableplay.KindGiveStatus), "a save that passed asks for nothing")
}
