// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// waiting is a table at the moment a guard's roll has just gone under his cup:
// two players (ana deals, bo is the other), two guards, a beat of three
// seconds, the cheat Palm allowed, and guard-a's first roll [3 3 5 2 6] down at
// dealtAt. The roller is scripted for that roll and the one after it.
type waiting struct {
	t       *testing.T
	data    tableplay.SittingData
	door    *testDoor
	roller  *scriptRoller
	checker *fakeChecker
	teller  *scriptTeller
	steps   []tableplay.Step
}

func newWaiting(t *testing.T, answer string) *waiting {
	t.Helper()
	settings := messHall()
	settings.Game.RollBeatSeconds = 3
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn"}}
	settings.Cheats = []string{"Palm"}
	data := newTable(t, settings, "ana", "bo")
	w := &waiting{
		t: t, door: doorFor(data, map[string]int{"ana": 100, "bo": 100}),
		roller:  newRoller(t, rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{3, 6, []int{4, 6, 5}, nil}),
		checker: newChecker(t), teller: &scriptTeller{},
	}
	if answer != "" {
		// a turned 6 makes three 3s, so he keeps three and rolls two.
		w.roller.calls[1] = rollCall{2, 6, []int{4, 6}, nil}
		w.teller = &scriptTeller{answers: map[string]map[tableplay.Moment][]string{"guard-a": {tableplay.MomentRolled: {answer}}}}
	}
	w.checker.totals["guard-a|sleight-of-hand"] = []int{12}
	w.checker.totals["bo|perception"] = []int{15}
	w.checker.totals["ana|perception"] = []int{15}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		w.checker.passive[m] = 5
	}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", At: dealtAt, Host: tableplay.HostOf(w.checker, w.door, nil), Roller: w.roller, Teller: w.teller,
	})
	require.NoError(t, err)
	w.data = out.Data
	w.steps = out.Steps
	return w
}

// nudge sends PlayOn as member at `at`.
func (w *waiting) nudge(member string, at time.Time) (*tableplay.PlayOnOutput, error) {
	return tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{
		Data: w.data, Member: member, At: at, Host: tableplay.HostOf(w.checker, w.door, nil), Roller: w.roller, Teller: w.teller,
	})
}

const waitsAnswer = `{"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"best_scores":2}}`

// A nudge before the wait has ended changes nothing; after it, the table plays on.
func TestPlayOnBeforeTheWaitChangesNothing(t *testing.T) {
	w := newWaiting(t, "")
	end := dealtAt.Add(3 * time.Second)

	played, err := w.nudge("bo", end)
	require.NoError(t, err)
	require.Equal(t, []tableplay.StepKind{
		tableplay.StepShown, tableplay.StepKept, tableplay.StepRolled, tableplay.StepCupped,
	}, kinds(played.Steps), "positive first: at the end of the wait it plays on, and his next roll goes down")

	for _, early := range []time.Time{end.Add(-time.Nanosecond), dealtAt, end.Add(-time.Second)} {
		out, err := w.nudge("bo", early)
		require.NoError(t, err, "not a refusal")
		require.Empty(t, out.Steps)
		require.Empty(t, out.Wallets)
		require.Equal(t, marshal(t, w.data), marshal(t, out.Data), "the sitting is as it was, at %s", early)
	}
}

// Two clients nudging the same moment collapse to one.
func TestTwoNudgesPlayOnOnce(t *testing.T) {
	w := newWaiting(t, "")
	end := dealtAt.Add(3 * time.Second)

	first, err := w.nudge("ana", end)
	require.NoError(t, err)
	require.NotEmpty(t, first.Steps, "positive first: the first nudge plays on")
	w.data = first.Data

	drawsLeft := len(w.roller.calls)
	second, err := w.nudge("bo", end)
	require.NoError(t, err, "the second is not a refusal")
	require.Empty(t, second.Steps)
	require.Empty(t, second.Wallets)
	require.Len(t, w.roller.calls, drawsLeft, "and draws no die")
	require.Equal(t, marshal(t, first.Data), marshal(t, second.Data))
}

// Nothing is due between hands, and a guard seat does not nudge.
func TestPlayOnWithNoHandOrFromAGuardSeat(t *testing.T) {
	w := newWaiting(t, "")
	_, err := w.nudge("guard-b", dealtAt.Add(time.Minute))
	require.ErrorIs(t, err, tableplay.ErrGuardSeat)
	_, err = w.nudge("stranger", dealtAt.Add(time.Minute))
	require.ErrorIs(t, err, tableplay.ErrNotSeated)
	_, err = tableplay.PlayOn(ctx(), nil)
	require.ErrorIs(t, err, tableplay.ErrNilInput)

	empty := newTable(t, messHall(), "ana")
	out, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Data: empty, Member: "ana", At: dealtAt, Host: tableplay.HostOf(nil, openDoor(), nil), Roller: threes{}})
	require.NoError(t, err)
	require.Empty(t, out.Steps, "no hand: nothing is due, and that is not a refusal")
}

// THE CHEAT IS DECIDED AT THE NUDGE AND NEVER EARLIER: while his roll waits, his
// machine has been told nothing of it, the checker was never asked, and the
// compare has not been made.
func TestAGuardsCheatIsDecidedAtTheNudgeNeverAtTheRoll(t *testing.T) {
	w := newWaiting(t, waitsAnswer)
	require.Empty(t, w.teller.tellingsOf("guard-a", tableplay.MomentRolled), "not told what is under his cup yet")
	require.Empty(t, w.checker.asks, "no skill was rolled for him at the roll")
	require.Empty(t, stepsOf(w.steps, tableplay.StepTurned))
	require.Empty(t, stepsOf(w.steps, tableplay.StepCompared))
	require.Equal(t, 0, madeOf(t, w.data, "guard-a"))

	out, err := w.nudge("ana", dealtAt.Add(3*time.Second))
	require.NoError(t, err)
	require.Len(t, w.teller.tellingsOf("guard-a", tableplay.MomentRolled), 1, "positive first: told at the nudge")
	require.Len(t, stepsOf(out.Steps, tableplay.StepTurned), 1)
	require.Len(t, stepsOf(out.Steps, tableplay.StepCompared), 1)
}

// A WATCH MADE DURING A GUARD'S WAIT COUNTS against his cheat, by its total.
func TestAWatchDuringAGuardsWaitCountsAgainstHisCheat(t *testing.T) {
	w := newWaiting(t, waitsAnswer)
	watched, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Data: w.data, Member: "bo", Host: tableplay.HostOf(w.checker, w.door, nil)})
	require.NoError(t, err, "a watch is not on-turn: bo watches while the guard's roll waits")
	w.data = watched.Data

	out, err := w.nudge("ana", dealtAt.Add(3*time.Second))
	require.NoError(t, err)
	compared := stepsOf(out.Steps, tableplay.StepCompared)
	require.Len(t, compared, 1)
	require.Equal(t, 12, compared[0].Total)
	require.Contains(t, compared[0].Scores, tableplay.SeatScore{Member: "bo", Score: 15, Source: "watch"})
	require.Contains(t, compared[0].Scores, tableplay.SeatScore{Member: "ana", Score: 5, Source: "passive"})
	require.Equal(t, []string{"bo"}, compared[0].Beaten)
	spotted := stepsOf(out.Steps, tableplay.StepSpotted)
	require.Len(t, spotted, 1)
	require.Equal(t, []string{"bo"}, spotted[0].Told)
}

// A watch made after the nudge does not count: his cheat was compared by passive.
func TestAWatchAfterHisShowDoesNotCount(t *testing.T) {
	w := newWaiting(t, waitsAnswer)
	out, err := w.nudge("ana", dealtAt.Add(3*time.Second))
	require.NoError(t, err)
	compared := stepsOf(out.Steps, tableplay.StepCompared)
	require.Len(t, compared, 1, "positive first: the cheat was made and compared")
	require.Contains(t, compared[0].Scores, tableplay.SeatScore{Member: "bo", Score: 5, Source: "passive"})
	require.Empty(t, compared[0].Beaten)
	require.Empty(t, stepsOf(out.Steps, tableplay.StepSpotted))

	w.data = out.Data
	later, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Data: w.data, Member: "bo", Host: tableplay.HostOf(w.checker, w.door, nil)})
	require.NoError(t, err, "he may still watch, once a hand")
	require.Empty(t, stepsOf(later.Steps, tableplay.StepSpotted), "and nothing already compared is compared again")
	require.Empty(t, stepsOf(later.Steps, tableplay.StepCompared))
}
