// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// betweenHands is the waiting fixture's table after its first hand is called
// off: ana and bo seated, both guards, the game dealt once and no hand open.
func betweenHands(t *testing.T) (*waiting, tableplay.SittingData) {
	t.Helper()
	w := newWaiting(t, "")
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: w.data, Host: tableplay.HostOf(nil, w.door, nil)})
	require.NoError(t, err)
	_, err = tableplay.ViewOf(called.Data, allKinds)
	require.NoError(t, err, "positive first: the table between hands loads")

	return w, called.Data
}

func watchAs(data tableplay.SittingData, member string, c *fakeChecker) (*tableplay.WatchOutput, error) {
	return tableplay.Watch(ctx(), &tableplay.WatchInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: member})
}

// TestWatchBetweenHandsMarksTheNextHand: between hands a seat that has sat at
// the game may Watch, and it rolls nothing: it raises the game's `watch-next`
// score for him alone, which is kept in the sitting. A second press is
// ErrAlreadyWatching, and the refusals a watch always gave still stand.
func TestWatchBetweenHandsMarksTheNextHand(t *testing.T) {
	w, data := betweenHands(t)
	require.Zero(t, scoreOf(t, data, "watch-next", "ana"), "positive first: nobody is marked")
	calls := w.checker.calls()

	out, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	require.Equal(t, calls, w.checker.calls(), "marking rolls nothing")
	require.Len(t, out.Steps, 1, "and writes one step")
	require.Equal(t, tableplay.StepWatchNext, out.Steps[0].Kind)
	require.Equal(t, "ana", out.Steps[0].Seat)
	require.Equal(t, []string{"ana"}, out.Steps[0].Told, "told to the marker alone")
	require.False(t, out.Steps[0].RecordOnly)
	require.Equal(t, 1, scoreOf(t, out.Data, "watch-next", "ana"))
	require.Zero(t, scoreOf(t, out.Data, "watch-next", "bo"), "bo is not marked")
	require.Zero(t, watchOf(t, out.Data, "ana"), "no watch is rolled yet")

	again, err := watchAs(out.Data, "ana", w.checker)
	require.ErrorIs(t, err, tableplay.ErrAlreadyWatching, "once, for the next hand only")
	require.Nil(t, again)

	_, err = watchAs(data, "guard-a", w.checker)
	require.ErrorIs(t, err, tableplay.ErrGuardSeat)
	_, err = watchAs(data, "zed", w.checker)
	require.ErrorIs(t, err, tableplay.ErrNotSeated)
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	require.NoError(t, err)
	require.Equal(t, calls, w.checker.calls(), "every refusal comes before any roll")
	// A NEWCOMER MAY MARK TOO (rpg-project#1664; this was ErrNoHand): Sit seats him at
	// the game, so it holds his mark. It rolls nothing.
	newcomer, err := watchAs(late.Data, "cy", w.checker)
	require.NoError(t, err, "cy sat at the game when he sat at the table")
	require.Equal(t, 1, scoreOf(t, newcomer.Data, "watch-next", "cy"))
	require.Equal(t, calls, w.checker.calls(), "and marking rolls nothing")
}

func offersWatch(t *testing.T, data tableplay.SittingData, viewer string) bool {
	t.Helper()
	view, err := tableplay.ViewFor(data, viewer, allKinds)
	require.NoError(t, err)
	for _, move := range view.Offered {
		if move.Name == "watch" {
			require.Equal(t, "watch", move.Sends, "it is sent as the watch the table already takes")
			return true
		}
	}

	return false
}

// TestWatchBetweenHandsIsOffered: between hands Watch is offered to every
// seated player the game holds a mark for, until he has pressed it, and what is
// offered is what the verb accepts. During a hand it is the ordinary watch.
func TestWatchBetweenHandsIsOffered(t *testing.T) {
	w, data := betweenHands(t)
	require.True(t, offersWatch(t, w.data, "ana"), "positive first: during a hand it is the ordinary watch")

	require.True(t, offersWatch(t, data, "ana"))
	require.True(t, offersWatch(t, data, "bo"))
	require.False(t, offersWatch(t, data, "guard-a"), "a guard has no screen")
	require.False(t, offersWatch(t, data, "zed"), "nor does a stranger")
	require.False(t, offersWatch(t, data, ""))
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	require.NoError(t, err)
	require.True(t, offersWatch(t, late.Data, "cy"), "a newcomer is seated at the game too (rpg-project#1664; this was not offered), and the verb takes it")
	require.True(t, offersWatch(t, late.Data, "ana"))

	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo"})
	require.NoError(t, err)
	require.True(t, offersWatch(t, out.Data, "bo"), "a seat sitting out may mark the hand he sits back in for")

	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	require.False(t, offersWatch(t, marked.Data, "ana"), "once: the verb would refuse a second press")
	require.True(t, offersWatch(t, marked.Data, "bo"), "bo is not marked, and is still offered it")
}

// TestMyOwnViewSaysMyWatchIsSetForTheNextHand: the marker's own view says he is
// watching the next hand, so the screen can show the button pressed.
func TestMyOwnViewSaysMyWatchIsSetForTheNextHand(t *testing.T) {
	w, data := betweenHands(t)
	before, err := tableplay.ViewFor(data, "ana", allKinds)
	require.NoError(t, err)
	require.False(t, before.WatchingNext, "positive first: not set until he presses it")

	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	mine, err := tableplay.ViewFor(marked.Data, "ana", allKinds)
	require.NoError(t, err)
	require.True(t, mine.WatchingNext, "my own view says it is set")
}

// TestNoOtherSeatLearnsThatAPlayerMarkedHisWatch: the mark is the marker's
// alone. First (positive) his own view and his own step carry it; then no other
// seat's view, no ViewOf, no step view and no wire form of any of them says it.
// The saved sitting holds the score for the game, as it holds every seat's
// scores, but the table's history a reader sees (Past, Last, steps) never does.
func TestNoOtherSeatLearnsThatAPlayerMarkedHisWatch(t *testing.T) {
	w, data := betweenHands(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)

	mine, err := tableplay.ViewFor(marked.Data, "ana", allKinds)
	require.NoError(t, err)
	require.True(t, mine.WatchingNext, "positive first: my own view carries it")
	require.Equal(t, []string{"ana"}, marked.Steps[0].Told, "and my own step is told to me")

	for _, viewer := range []string{"bo", "guard-a", "zed", ""} {
		theirs, err := tableplay.ViewFor(marked.Data, viewer, allKinds)
		require.NoError(t, err)
		require.False(t, theirs.WatchingNext, "viewer %q", viewer)
		before, err := tableplay.ViewFor(data, viewer, allKinds)
		require.NoError(t, err)
		require.Equal(t, marshal(t, before), marshal(t, theirs), "viewer %q sees the table exactly as before ana pressed it", viewer)
	}
	whole, err := tableplay.ViewOf(marked.Data, allKinds)
	require.NoError(t, err)
	require.False(t, whole.WatchingNext, "the whole truth sets no flag")
	before, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.Equal(t, marshal(t, before), marshal(t, whole), "and reads as it did before the press (history included)")

	for _, st := range marked.Steps {
		require.False(t, st.View.WatchingNext, "no step view carries the flag")
		require.NotContains(t, marshal(t, st.View), "watching_next")
	}
}

// dealNext deals the next hand of a between-hands table as ana: guard-a's
// first roll is [3 3 5 2 6], and he waits under his cup.
func dealNext(w *waiting, data tableplay.SittingData, teller tableplay.Teller, extra ...rollCall) (*tableplay.DealOutput, error) {
	w.roller = newRoller(w.t, append([]rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}}, extra...)...)
	return tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(w.checker, w.door, nil), Roller: w.roller, Teller: teller,
	})
}

func perceptionAsks(c *fakeChecker, member string) int {
	n := 0
	for _, ask := range c.asks {
		if ask.Member == member && ask.Skill == "perception" {
			n++
		}
	}

	return n
}

func stepIndex(steps []tableplay.Step, kind tableplay.StepKind) int {
	for i, st := range steps {
		if st.Kind == kind {
			return i
		}
	}

	return -1
}

// TestAWatchChosenBetweenHandsIsRolledAtTheDeal: at the next deal, after the
// stakes and before anyone rolls, the marked seat's Perception is rolled once
// through the Checker and set as his watch, as a mid-hand watch is; the mark is
// spent. A seat that did not press it rolls nothing.
func TestAWatchChosenBetweenHandsIsRolledAtTheDeal(t *testing.T) {
	w, data := betweenHands(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	w.checker.totals["ana|perception"] = []int{17}
	asked := len(w.checker.asks)

	out, err := dealNext(w, marked.Data, w.teller)
	require.NoError(t, err)

	require.Equal(t, 1, perceptionAsks(w.checker, "ana"), "his Perception is rolled once")
	require.Zero(t, perceptionAsks(w.checker, "bo"), "bo pressed nothing, and rolls nothing")
	require.Equal(t, asked+1, len(w.checker.asks))
	require.Empty(t, w.checker.asks[asked].Imposed, "nothing is imposed on a first watch")
	require.Equal(t, 17, watchOf(t, out.Data, "ana"), "the roll is his watch for the hand")
	require.Zero(t, scoreOf(t, out.Data, "watch-next", "ana"), "the mark is spent")
	watched := stepIndex(out.Steps, tableplay.StepWatched)
	require.GreaterOrEqual(t, watched, 0, "it is told as any watch is")
	require.Equal(t, []string{"ana"}, out.Steps[watched].Told)
	require.Equal(t, 17, out.Steps[watched].Total)
	require.Less(t, watched, stepIndex(out.Steps, tableplay.StepRolled), "before anyone's roll")
	mine, err := tableplay.ViewFor(out.Data, "ana", allKinds)
	require.NoError(t, err)
	require.True(t, mine.Hand.Seats[indexOfSeat(mine.Hand.Seats, "ana")].Watching, "and he is watching this hand")
}

func indexOfSeat(seats []tableplay.HandSeatView, member string) int {
	for i, s := range seats {
		if s.Member == member {
			return i
		}
	}

	return -1
}

// TestItCatchesTheFirstGuardsPalm (guard-b goes first in the second hand, the
// button having passed): the watch is rolled before the first guard's
// go, so a guard who palms in his first roll is caught by the seat that marked
// it. Positive first: the same palm with no mark goes unspotted, on a passive
// score of 5.
func TestItCatchesTheFirstGuardsPalm(t *testing.T) {
	palm := func(t *testing.T, mark bool) []tableplay.Step {
		w, data := betweenHands(t)
		if mark {
			marked, err := watchAs(data, "ana", w.checker)
			require.NoError(t, err)
			data = marked.Data
		}
		w.checker.totals["ana|perception"] = []int{15}
		w.checker.totals["guard-b|sleight-of-hand"] = []int{12}
		teller := &scriptTeller{answers: map[string]map[tableplay.Moment][]string{"guard-b": {tableplay.MomentRolled: {waitsAnswer}}}}
		w.teller = teller
		dealt, err := dealNext(w, data, teller, rollCall{2, 6, []int{4, 6}, nil})
		require.NoError(t, err)
		w.data = dealt.Data
		out, err := w.nudge("bo", dealtAt.Add(3*time.Second))
		require.NoError(t, err)

		return out.Steps
	}

	require.Equal(t, -1, stepIndex(palm(t, false), tableplay.StepSpotted), "positive first: unmarked, nobody spots it")
	spotted := palm(t, true)
	at := stepIndex(spotted, tableplay.StepSpotted)
	require.GreaterOrEqual(t, at, 0, "marked, ana's 15 beats his 12")
	require.Equal(t, []string{"ana"}, spotted[at].Told)
	require.Equal(t, "guard-b", spotted[at].Seat)
}

// playTiedHand deals the next hand as ana and plays it to its settle: every die a
// three, so the hand ties and ends in the ordinary way (not called off).
func playTiedHand(t *testing.T, data tableplay.SittingData, c *fakeChecker) tableplay.SittingData {
	t.Helper()
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(c, openDoor(), nil), Roller: threes{}})
	require.NoError(t, err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: dealt.Data, Member: "ana", Roller: threes{}})
	require.NoError(t, err)
	rolled.Data = showIt(t, rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: keepAll(), Roller: threes{}})
	require.NoError(t, err)
	require.Nil(t, mustView(kept.Data).Hand, "the hand settled")

	return kept.Data
}

// TestItIsOnceNotStanding: the mark is for the next hand only. A hand that ends
// in the ordinary way spends it, and the hand after rolls no watch unless he
// presses Watch again. (A hand CALLED OFF gives it back: see
// TestACalledOffHandGivesTheMarkedWatchBack.)
func TestItIsOnceNotStanding(t *testing.T) {
	c := newChecker(t)
	c.totals["ana|perception"] = []int{17}
	data := playTiedHand(t, newTable(t, messHall(), "ana"), c)
	marked, err := watchAs(data, "ana", c)
	require.NoError(t, err)
	require.Equal(t, 1, scoreOf(t, marked.Data, "watch-next", "ana"), "positive first: marked for the second hand")

	second := playTiedHand(t, marked.Data, c)
	require.Equal(t, 1, perceptionAsks(c, "ana"), "the second deal rolled it")
	require.Zero(t, scoreOf(t, second, "watch-next", "ana"), "and spent it")
	playTiedHand(t, second, c)
	require.Equal(t, 1, perceptionAsks(c, "ana"), "the third deal rolls nothing")
	require.True(t, offersWatch(t, second, "ana"), "and Watch is offered to press again")
}

// TestTheMarkWaitsForTheHandHePlays: a mark is spent only by a hand he is dealt
// into. A seat sitting out, a deal that opens no hand, and a closed table all
// keep it.
func TestTheMarkWaitsForTheHandHePlays(t *testing.T) {
	w, data := betweenHands(t)
	w.checker.totals["bo|perception"] = []int{16}
	marked, err := watchAs(data, "bo", w.checker)
	require.NoError(t, err)

	t.Run("a seat sitting out", func(t *testing.T) {
		out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, w.door, nil), Data: marked.Data, Member: "bo", Out: true})
		require.NoError(t, err)
		dealt, err := dealNext(w, out.Data, w.teller)
		require.NoError(t, err)
		require.NotNil(t, mustView(dealt.Data).Hand, "positive first: a hand was dealt")
		require.Equal(t, 1, scoreOf(t, dealt.Data, "watch-next", "bo"), "bo was not dealt in, and keeps the mark")
		require.Zero(t, perceptionAsks(w.checker, "bo"))

		// back in, for the hand he plays.
		called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: dealt.Data, Host: tableplay.HostOf(nil, w.door, nil)})
		require.NoError(t, err)
		in, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, w.door, nil), Data: called.Data, Member: "bo"})
		require.NoError(t, err)
		next, err := dealNext(w, in.Data, w.teller)
		require.NoError(t, err)
		require.Equal(t, 1, perceptionAsks(w.checker, "bo"), "the hand he plays rolls it")
		require.Equal(t, 16, watchOf(t, next.Data, "bo"))
		require.Zero(t, scoreOf(t, next.Data, "watch-next", "bo"))
	})

	t.Run("a deal that opens no hand", func(t *testing.T) {
		// bo sits out, so ana is the one player left when both guards say they cannot act.
		w.checker.totals["ana|perception"] = []int{12}
		am, err := watchAs(data, "ana", w.checker)
		require.NoError(t, err)
		out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, w.door, nil), Data: am.Data, Member: "bo", Out: true})
		require.NoError(t, err)
		none, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: out.Data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(w.checker, w.door, nil), Roller: newRoller(t), Teller: bothCannot{},
		})
		require.NoError(t, err)
		require.GreaterOrEqual(t, stepIndex(none.Steps, tableplay.StepNoHand), 0, "positive first: no hand opened")
		require.Equal(t, 1, scoreOf(t, none.Data, "watch-next", "ana"), "the mark is kept")
		require.Zero(t, perceptionAsks(w.checker, "ana"))
	})

	t.Run("a closed table", func(t *testing.T) {
		closed, err := tableplay.Close(ctx(), &tableplay.CloseInput{Data: marked.Data, Host: tableplay.HostOf(nil, w.door, nil)})
		require.NoError(t, err)
		_, err = dealNext(w, closed.Data, w.teller)
		require.ErrorIs(t, err, tableplay.ErrTableClosed, "positive first: no hand is dealt while it lasts")
		require.Equal(t, 1, scoreOf(t, closed.Data, "watch-next", "bo"), "the mark is kept")
		reopened, err := tableplay.Reopen(ctx(), &tableplay.CloseInput{Data: closed.Data, Host: tableplay.HostOf(nil, w.door, nil)})
		require.NoError(t, err)
		require.Equal(t, 1, scoreOf(t, reopened.Data, "watch-next", "bo"))
	})
}

// A deal that must roll a marked seat's watch with no Checker is refused before
// anything changes. Positive first: with the Checker it goes on. The mutant that
// kills it is dropping the early check in Deal.
func TestADealWithAMarkedSeatAndNoCheckerIsRefusedAndChangesNothing(t *testing.T) {
	w, data := betweenHands(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	before := marshal(t, marked.Data)

	_, err = tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: marked.Data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(nil, w.door, nil), Roller: newRoller(t),
	})
	require.ErrorIs(t, err, tableplay.ErrNilInput)
	require.Equal(t, before, marshal(t, marked.Data))

	w.checker.totals["ana|perception"] = []int{9}
	_, err = dealNext(w, marked.Data, nil)
	require.NoError(t, err, "positive first: with a Checker it deals")
}

// TestACalledOffHandGivesTheMarkedWatchBack: a hand called off refunds the
// stakes, and the watch a seat was marked for is refunded with them: he is
// marked again for the next hand. Only a watch that came from a mark: a watch
// pressed mid-hand is not given back. Positive first: the mark was spent at the
// deal.
func TestACalledOffHandGivesTheMarkedWatchBack(t *testing.T) {
	w, data := betweenHands(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	w.checker.totals["ana|perception"] = []int{17}
	w.checker.totals["bo|perception"] = []int{12}
	dealt, err := dealNext(w, marked.Data, w.teller)
	require.NoError(t, err)
	require.Zero(t, scoreOf(t, dealt.Data, "watch-next", "ana"), "positive first: the deal spent it")
	pressed, err := watchAs(dealt.Data, "bo", w.checker)
	require.NoError(t, err, "bo presses Watch mid-hand")

	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: pressed.Data, Host: tableplay.HostOf(nil, w.door, nil)})
	require.NoError(t, err)

	require.Equal(t, 1, scoreOf(t, called.Data, "watch-next", "ana"), "ana's watch is given back with her stake")
	require.Zero(t, scoreOf(t, called.Data, "watch-next", "bo"), "a watch pressed mid-hand is not")
	mine, err := tableplay.ViewFor(called.Data, "ana", allKinds)
	require.NoError(t, err)
	require.True(t, mine.WatchingNext)
}

// TestAPlayerWhoLeavesLosesHisMark: leaving the table takes the mark with him;
// sitting again, he is not marked. Positive first: he was marked before he left,
// and a seat that stays keeps his. (The lead's call, for the operator to overturn.)
func TestAPlayerWhoLeavesLosesHisMark(t *testing.T) {
	w, data := betweenHands(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	marked, err = watchAs(marked.Data, "bo", w.checker)
	require.NoError(t, err)
	require.Equal(t, 1, scoreOf(t, marked.Data, "watch-next", "ana"), "positive first: marked before leaving")

	left, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: marked.Data, Member: "ana", Host: tableplay.HostOf(nil, w.door, nil), Roller: threes{}})
	require.NoError(t, err)
	back, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: left.Data, Member: "ana"})
	require.NoError(t, err)

	require.Zero(t, scoreOf(t, back.Data, "watch-next", "ana"), "sitting again, he is not marked")
	require.Equal(t, 1, scoreOf(t, back.Data, "watch-next", "bo"), "the seat that stayed keeps his")
	mine, err := tableplay.ViewFor(back.Data, "ana", allKinds)
	require.NoError(t, err)
	require.False(t, mine.WatchingNext)
}

// TestANewcomerSeatedBetweenHandsMayMarkHisWatch: "offered to every seated
// player" (rpg-project#1640). A member who sat after the last deal has not been
// in a hand, so the game must still hold a `watch-next` for him; he is offered
// Watch, may press it, and has it rolled when he is dealt into a hand.
func TestANewcomerSeatedBetweenHandsMayMarkHisWatch(t *testing.T) {
	w, data := betweenHands(t)
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	require.NoError(t, err)
	require.True(t, offersWatch(t, late.Data, "ana"), "positive first: a seat that has played is offered it")

	require.True(t, offersWatch(t, late.Data, "cy"), "the newcomer is offered it too")
	marked, err := watchAs(late.Data, "cy", w.checker)
	require.NoError(t, err, "and what is offered is accepted")
	require.Equal(t, 1, scoreOf(t, marked.Data, "watch-next", "cy"))
}
