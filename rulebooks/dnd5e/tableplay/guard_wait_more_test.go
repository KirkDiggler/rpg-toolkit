// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

var guardAFaces = []int{3, 3, 5, 2, 6}

// A call-off while a guard's roll waits clears the cup unseen: no face is shown,
// nothing of the held go is left in the saved sitting.
func TestACallOffClearsAGuardsWaitingCupUnseen(t *testing.T) {
	w := newWaiting(t, "")
	require.NotNil(t, w.data.Cup, "positive first: a guard's cup is down")
	require.Equal(t, "guard-a", w.data.Cup.Seat)

	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: w.data, Host: tableplay.HostOf(nil, w.door, nil)})
	require.NoError(t, err)
	require.Nil(t, called.Data.Cup)
	require.Nil(t, called.Data.Play.Board, "no hand, so nothing of his go is held")
	require.Nil(t, mustView(called.Data).Hand)
	require.Empty(t, stepsOf(called.Steps, tableplay.StepShown), "no face is shown")
	for _, st := range called.Steps {
		require.Empty(t, st.Faces, "step %s names no face", st.Kind)
	}
	require.NotContains(t, marshal(t, called.Data), "3,3,5,2,6", "the faces are not saved")
	require.Contains(t, kinds(called.Steps), tableplay.StepCalledOff)
	require.Equal(t, 0, scoreOf(t, called.Data, "rolls", "guard-a"), "and his count of rolls is back at its start")
}

// A nudge that fails changes nothing: not when the Teller breaks at his moment,
// not when his answer is illegal, not when the roller breaks AFTER his keep, at
// his next roll. The same nudge made again is the nudge that never failed.
func TestAFailedPlayOnChangesNothing(t *testing.T) {
	clean := newWaiting(t, "")
	want, err := clean.nudge("ana", dealtAt.Add(3*time.Second))
	require.NoError(t, err, "positive first: the nudge works on this table")

	before := func(w *waiting) string { return marshal(t, w.data) }
	t.Run("the teller breaks at his moment", func(t *testing.T) {
		w := newWaiting(t, "")
		held := before(w)
		w.teller = &scriptTeller{err: errors.New("the machine is down"), failAt: tableplay.MomentRolled}
		out, err := w.nudge("ana", dealtAt.Add(3*time.Second))
		require.ErrorContains(t, err, "the machine is down")
		require.Nil(t, out)
		require.Equal(t, held, before(w), "the caller's sitting is as it was")
		w.teller = &scriptTeller{}
		retry, err := w.nudge("ana", dealtAt.Add(3*time.Second))
		require.NoError(t, err)
		require.Equal(t, marshal(t, want.Data), marshal(t, retry.Data), "and the nudge made again is the clean one")
	})
	t.Run("his answer is illegal for the game", func(t *testing.T) {
		w := newWaiting(t, `{"keep":{"faces":[9]}}`)
		held := before(w)
		out, err := w.nudge("ana", dealtAt.Add(3*time.Second))
		require.ErrorIs(t, err, tableplay.ErrBadAnswer)
		require.Nil(t, out)
		require.Equal(t, held, before(w))
	})
	t.Run("the roller breaks at his next roll, after his keep", func(t *testing.T) {
		w := newWaiting(t, "")
		held := before(w)
		w.roller.calls = []rollCall{{3, 6, nil, errors.New("the dice are lost")}}
		out, err := w.nudge("ana", dealtAt.Add(3*time.Second))
		require.ErrorContains(t, err, "the dice are lost")
		require.Nil(t, out)
		require.Equal(t, held, before(w))
		w.roller.calls = []rollCall{{3, 6, []int{4, 6, 5}, nil}}
		retry, err := w.nudge("ana", dealtAt.Add(3*time.Second))
		require.NoError(t, err)
		require.Equal(t, marshal(t, want.Data), marshal(t, retry.Data))
	})
}

// A guard's go held across moves survives a save and a load wherever the table
// can stand: at every verb and nudge of a whole hand, an active guard's roll is
// under his cup (no sitting holds a roll shown or half kept), the sitting loads
// from its JSON, and the nudge on the loaded sitting is the nudge on the live one.
func TestAGuardsWaitSurvivesASaveAndLoad(t *testing.T) {
	w := newWaiting(t, waitsAnswer)
	saved := func(d tableplay.SittingData) tableplay.SittingData {
		var back tableplay.SittingData
		require.NoError(t, json.Unmarshal(mustJSON(t, d), &back))
		return back
	}
	loaded := saved(w.data)
	require.Equal(t, marshal(t, w.data), marshal(t, loaded))
	offer, ok := playOnOf(offeredOf(t, loaded, "bo"))
	require.True(t, ok, "positive first: the loaded sitting still offers the nudge")
	require.Equal(t, dealtAt.Add(3*time.Second), offer.NotBefore, "and its cup keeps the stamp")

	// the live and the loaded sitting play on to the same table.
	w.checker.totals["guard-a|sleight-of-hand"] = []int{12, 12, 12}
	live, err := w.nudge("ana", offer.NotBefore)
	require.NoError(t, err)
	w.data = loaded
	again := newWaiting(t, waitsAnswer)
	again.data = loaded
	viaLoad, err := again.nudge("ana", offer.NotBefore)
	require.NoError(t, err)
	require.Equal(t, marshal(t, live.Data), marshal(t, viaLoad.Data))
	require.Equal(t, marshal(t, live.Steps), marshal(t, viaLoad.Steps))

	// at every point of a whole hand.
	hand := newWaiting(t, "")
	hand.roller = &scriptRoller{t: t}
	rolling := &seeded{state: 7}
	data := hand.data
	for i := 0; i < 40; i++ {
		view := mustView(data)
		active := view.Hand.Active
		isGuard := strings.HasPrefix(active, "guard-")
		if isGuard {
			require.NotNil(t, data.Cup, "a guard on the go has his roll under his cup")
			require.Equal(t, active, data.Cup.Seat)
		}
		data = saved(data)
		member, at, ok := nextNudge(data)
		if !ok {
			break
		}
		out, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{
			Data: data, Member: member, At: at, Host: tableplay.HostOf(hand.checker, hand.door, nil), Roller: rolling,
		})
		require.NoError(t, err)
		data = out.Data
	}
	require.False(t, strings.HasPrefix(mustView(data).Hand.Active, "guard-"), "the guards played on to a player")
}

// Who sees what: while a guard's roll waits nobody but the record sees his dice
// (a guard has no screen), the table sees that his cup is down and for how long,
// and nothing in the story tells which guards will cheat.
func TestAGuardsWaitingRollIsSeenByNobody(t *testing.T) {
	w := newWaiting(t, waitsAnswer)
	offer, _ := playOnOf(offeredOf(t, w.data, "ana"))
	require.Equal(t, dealtAt.Add(3*time.Second), offer.NotBefore, "positive first: the table is told for how long")

	for _, viewer := range []string{"ana", "bo", "stranger", ""} {
		view, err := tableplay.ViewFor(w.data, viewer, allKinds)
		require.NoError(t, err)
		var seen bool
		for _, seat := range view.Hand.Seats {
			if seat.Member == "guard-a" {
				seen = true
				require.True(t, seat.UnderCup, "%q sees his cup is down", viewer)
				require.Empty(t, seat.Rolled, "%q sees no face", viewer)
				require.Empty(t, seat.Kept)
			}
		}
		require.True(t, seen)
		for _, st := range story(w.steps, viewer) {
			require.Empty(t, st.Faces, "%q is told no face in step %s", viewer, st.Kind)
			for _, seat := range st.View.Hand.Seats {
				if seat.Member == "guard-a" {
					require.Empty(t, seat.Rolled, "%q: step %s's view", viewer, st.Kind)
				}
			}
		}
	}
	rolled := stepsOf(w.steps, tableplay.StepRolled)
	require.Len(t, rolled, 1)
	require.Equal(t, []string{"guard-a"}, rolled[0].Told, "his dice are told to his seat alone, which is the record")

	// the waiting story is the same whether or not he will cheat.
	plain := newWaiting(t, "")
	shape := func(steps []tableplay.Step) string {
		var out []string
		for _, st := range steps {
			out = append(out, fmt.Sprintf("%s/%s/%v/%v", st.Kind, st.Seat, st.Told, st.RecordOnly))
		}
		return strings.Join(out, " ")
	}
	require.Equal(t, shape(plain.steps), shape(w.steps))
	// and after the nudge what a seat that does not beat the cheat is told is too.
	cheated, err := w.nudge("ana", offer.NotBefore)
	require.NoError(t, err)
	quiet, err := plain.nudge("ana", offer.NotBefore)
	require.NoError(t, err)
	for _, viewer := range []string{"ana", "bo"} {
		require.Equal(t, kinds(story(quiet.Steps, viewer)), kinds(story(cheated.Steps, viewer)), "%s reads the same story", viewer)
	}
}

// A player who left mid-wait is told nothing more and is not scored.
func TestAPlayerWhoLeftDuringTheWaitIsToldNothingAndNotScored(t *testing.T) {
	w := newWaiting(t, waitsAnswer)
	left, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{
		Data: w.data, Member: "bo", Host: tableplay.HostOf(nil, w.door, nil), Roller: w.roller, At: dealtAt.Add(time.Second),
	})
	require.NoError(t, err)
	require.NotNil(t, left.Data.Cup, "the guard's cup is still down")
	_, ok := playOnOf(offeredOf(t, left.Data, "bo"))
	require.False(t, ok, "positive first: he is a stranger now and offered nothing")
	w.data = left.Data

	out, err := w.nudge("ana", dealtAt.Add(3*time.Second))
	require.NoError(t, err)
	compared := stepsOf(out.Steps, tableplay.StepCompared)
	require.Len(t, compared, 1)
	for _, s := range compared[0].Scores {
		require.NotEqual(t, "bo", s.Member, "not scored")
	}
	for _, st := range out.Steps {
		require.NotContains(t, st.Told, "bo", "step %s", st.Kind)
		require.NotContains(t, st.Beaten, "bo")
	}
}

// A guard the Door refuses a use makes no turn, and the nudge still succeeds.
func TestAGuardTheDoorRefusesMakesNoTurnAndTheNudgeSucceeds(t *testing.T) {
	for _, refused := range []bool{false, true} {
		w := newWaiting(t, waitsAnswer)
		w.door.cannotKey = map[string]bool{}
		if refused {
			w.door.cannotKey["Palm"] = true
		}
		// a limit makes the cheat cost a use, which is the Door's to pay.
		writePalms(&w.data.Settings, tableplay.PalmSpec{Name: "Palm", Uses: 1})
		fresh := newTable(t, w.data.Settings, "ana", "bo")
		second := rollCall{2, 6, []int{4, 6}, nil} // a turned 6 makes three 3s: two dice are left to roll
		if refused {
			second = rollCall{3, 6, []int{4, 6, 5}, nil}
		}
		w.roller = newRoller(t, rollCall{5, 6, guardAFaces, nil}, second)
		dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: fresh, Member: "ana", At: dealtAt, Host: tableplay.HostOf(w.checker, w.door, nil), Roller: w.roller, Teller: w.teller,
		})
		require.NoError(t, err)
		w.data = dealt.Data
		out, err := w.nudge("ana", dealtAt.Add(3*time.Second))
		require.NoError(t, err, "the nudge succeeds, refused or not")
		if refused {
			require.Empty(t, stepsOf(out.Steps, tableplay.StepTurned), "no turn is made")
			require.Contains(t, marshal(t, out.Steps), "the Door will not pay for a turn")
		} else {
			require.Len(t, stepsOf(out.Steps, tableplay.StepTurned), 1, "positive first: with the Door willing he turns")
		}
	}
}

// cannotSecondTurn tells guard-a that his creature cannot act at his second turn.
type cannotSecondTurn struct{ turns int }

func (c *cannotSecondTurn) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	if in.Member == "guard-a" && in.Moment == tableplay.MomentTurn {
		c.turns++
		return &tableplay.Told{CannotAct: c.turns == 2}, nil
	}
	return &tableplay.Told{}, nil
}

// A guard who cannot act at the nudge folds, as before, and the next seat's go
// begins under its cup.
func TestAGuardWhoCannotActWhenPlayedOnFolds(t *testing.T) {
	w := newWaiting(t, "")
	teller := &cannotSecondTurn{}
	w.teller = nil
	roller := newRoller(t, rollCall{5, 6, guardAFaces, nil}, rollCall{5, 6, []int{2, 2, 2, 2, 2}, nil})
	data := newTable(t, w.data.Settings, "ana", "bo")
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(w.checker, w.door, nil), Roller: roller, Teller: teller,
	})
	require.NoError(t, err)
	require.Equal(t, "guard-a", dealt.Data.Cup.Seat, "positive first: he acted, and rolled")
	out, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{
		Data: dealt.Data, Member: "ana", At: dealtAt.Add(3 * time.Second), Host: tableplay.HostOf(w.checker, w.door, nil), Roller: roller, Teller: teller,
	})
	require.NoError(t, err)
	require.Equal(t, []tableplay.StepKind{
		tableplay.StepShown, tableplay.StepKept, tableplay.StepFolded, tableplay.StepTurn, tableplay.StepRolled, tableplay.StepCupped,
	}, kinds(out.Steps))
	require.Equal(t, "guard-b", out.Data.Cup.Seat)
	require.True(t, slices.Contains(out.Data.Seats, "guard-a"), "he keeps his seat")
}

// downDuringTheWait tells guard-a that his creature cannot act when he is told
// what is under his cup, and answers a turn there all the same.
type downDuringTheWait struct{ down bool }

func (d downDuringTheWait) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	if in.Member == "guard-a" && in.Moment == tableplay.MomentRolled {
		return &tableplay.Told{CannotAct: d.down, Answer: json.RawMessage(waitsAnswer)}, nil
	}
	return &tableplay.Told{}, nil
}

// A guard whose creature goes down during his wait folds at the nudge: no use is
// spent, no skill roll is drawn, his cup is cleared unseen, and the next seat's
// roll goes down. Positive first: a guard who can act plays on and turns.
func TestAGuardWhoGoesDownDuringHisWaitFoldsAtTheNudge(t *testing.T) {
	run := func(down bool) (*waiting, *tableplay.PlayOnOutput) {
		w := newWaiting(t, "")
		writePalms(&w.data.Settings, tableplay.PalmSpec{Name: "Palm", Uses: 1})
		fresh := newTable(t, w.data.Settings, "ana", "bo")
		next := rollCall{2, 6, []int{4, 6}, nil} // able: a turned 6 leaves two dice to roll
		if down {
			next = rollCall{5, 6, []int{2, 2, 2, 2, 2}, nil} // down: guard-b's first roll
		}
		w.roller = newRoller(t, rollCall{5, 6, guardAFaces, nil}, next)
		w.teller = nil
		teller := downDuringTheWait{down: down}
		dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: fresh, Member: "ana", At: dealtAt, Host: tableplay.HostOf(w.checker, w.door, nil), Roller: w.roller, Teller: teller,
		})
		require.NoError(t, err)
		out, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{
			Data: dealt.Data, Member: "ana", At: dealtAt.Add(3 * time.Second), Host: tableplay.HostOf(w.checker, w.door, nil), Roller: w.roller, Teller: teller,
		})
		require.NoError(t, err)
		return w, out
	}

	_, able := run(false)
	require.Len(t, stepsOf(able.Steps, tableplay.StepTurned), 1, "positive first: able, he turns, shows and keeps")
	require.Len(t, stepsOf(able.Steps, tableplay.StepShown), 1)

	w, down := run(true)
	require.Len(t, stepsOf(down.Steps, tableplay.StepFolded), 1)
	require.Equal(t, "guard-a", stepsOf(down.Steps, tableplay.StepFolded)[0].Seat)
	require.Empty(t, stepsOf(down.Steps, tableplay.StepTurned), "no turn")
	require.Empty(t, stepsOf(down.Steps, tableplay.StepShown), "his cup is cleared unseen")
	require.Empty(t, stepsOf(down.Steps, tableplay.StepKept))
	require.Empty(t, w.checker.asks, "no skill roll is drawn")
	for _, call := range w.door.log {
		require.NotEqual(t, "Palm", call.Key, "and no use is spent: the Door was never asked")
	}
	require.NotNil(t, down.Data.Cup)
	require.Equal(t, "guard-b", down.Data.Cup.Seat, "the next guard's roll is down")
}
