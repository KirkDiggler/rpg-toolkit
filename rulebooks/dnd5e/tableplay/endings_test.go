// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE KITCHEN'S ENDINGS (placeholders of ours: the statuses `fed` and `hungry`
// are made up). When the steps end, each seat in is given `fed` if `dishes`
// reached 2, and `hungry` if it is below 2.

func endingsJSON(base string) string {
	effects := `"on": [
    {"moment": "steps_ended", "to": "everyone_in", "when": [{"score": "dishes", "reaches": 2}], "give": {"status": "fed"}},
    {"moment": "steps_ended", "to": "everyone_in", "when": [{"score": "dishes", "below": 2}], "give": {"status": "hungry"}}],
  "moves": {`
	return strings.Replace(base, `"moves": {`, effects, 1)
}

// given is a Statuses that records each status asked for, in order, and refuses
// the seats named.
type given struct {
	calls  []tableplay.GiveStatus
	refuse map[string]bool
}

func (g *given) Give(_ context.Context, in *tableplay.GiveStatus) error {
	g.calls = append(g.calls, *in)
	if g.refuse[in.Member] {
		return errors.New("placeholder refusal")
	}
	return nil
}

func (g *given) pairs() []string {
	var out []string
	for _, c := range g.calls {
		out = append(out, c.Member+":"+c.Status)
	}
	return out
}

func endingHost(t *testing.T, rolls map[string][]kitchenRoll, statuses tableplay.Statuses) *kitchenHost {
	h := newKitchenHost(t, rolls)
	h.Host = tableplay.HostOf(&skillScript{t: t, totals: h.totals}, openDoor(), statuses)
	return h
}

// playTasks plays the tasks given, each seat in order, and returns every step.
func playTasks(t *testing.T, data tableplay.SittingData, host tableplay.Host, tasks ...string) ([]tableplay.Step, tableplay.SittingData) {
	t.Helper()
	var all []tableplay.Step
	for _, move := range tasks {
		var steps []tableplay.Step
		steps, data = task(t, data, host, move)
		all = append(all, steps...)
	}
	return all, data
}

// threeTasks are the rolls of ana, bo and cy for three tasks: the best of the
// first and third beat 11, the second does not; the last argument is the third
// task's best roll, so 15 makes 2 dishes and 5 makes 1.
func threeTasks(third int) map[string][]kitchenRoll {
	return map[string][]kitchenRoll{
		"ana": {{14, 0}, {8, 0}, {5, 0}}, "bo": {{9, 0}, {10, 0}, {9, 0}}, "cy": {{12, 0}, {7, 0}, {third, 0}},
	}
}

func TestTheKitchenGivesEachSeatItsEndingByTheDishes(t *testing.T) {
	for name, tc := range map[string]struct {
		third int
		want  []string
	}{
		"two dishes feed everyone":        {15, []string{"ana:fed", "bo:fed", "cy:fed"}},
		"one dish leaves everyone hungry": {5, []string{"ana:hungry", "bo:hungry", "cy:hungry"}},
	} {
		t.Run(name, func(t *testing.T) {
			data := kitchenSitting(t, endingsJSON(kitchenJSON(groupStep("best"))))
			statuses := &given{}
			steps, data := playTasks(t, data, endingHost(t, threeTasks(tc.third), statuses), "lift", "dodge", "spot")
			require.Equal(t, tc.want, statuses.pairs())
			require.Equal(t, 1, data.Hands)
			for _, st := range steps {
				require.NotEqual(t, tableplay.StepStatusRefused, st.Kind)
			}
		})
	}
}

func TestOneSeatsRefusedStatusDoesNotStopTheOthersOrUndoTheHand(t *testing.T) {
	data := kitchenSitting(t, endingsJSON(kitchenJSON(groupStep("best"))))
	statuses := &given{refuse: map[string]bool{"bo": true}}
	steps, data := playTasks(t, data, endingHost(t, threeTasks(15), statuses), "lift", "dodge", "spot")
	require.Equal(t, []string{"ana:fed", "bo:fed", "cy:fed"}, statuses.pairs(), "each was asked, in order")
	var refused []tableplay.Step
	for _, st := range steps {
		if st.Kind == tableplay.StepStatusRefused {
			refused = append(refused, st)
		}
	}
	require.Len(t, refused, 1)
	require.Equal(t, "bo", refused[0].Seat)
	require.True(t, refused[0].RecordOnly)
	require.Contains(t, refused[0].Detail[0], "placeholder refusal")
	require.Equal(t, 1, data.Hands, "the hand is closed")
	require.Equal(t, "bo", string(data.Button), "and the button passed")
}

func TestTheEndingIsCarriedOutWhenTheLastSeatLeaves(t *testing.T) {
	data := kitchenSitting(t, endingsJSON(kitchenJSON(groupStep("best"))))
	statuses := &given{}
	host := endingHost(t, threeTasks(15), statuses)
	_, data = playTasks(t, data, host, "lift", "dodge")
	_, data = roll(t, data, host, "ana", "spot")
	_, data = roll(t, data, host, "bo", "spot")
	require.Empty(t, statuses.calls, "positive first: the steps have not ended")
	_, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "cy", Roller: newRoller(t), Host: host})
	require.NoError(t, err)
	require.Equal(t, []string{"ana:hungry", "bo:hungry"}, statuses.pairs(), "cy left, so is not given one; one dish is made, below 2")
}

func TestTheEndingIsCarriedOutWhenAnAnswerPutsTheLastSeatOut(t *testing.T) {
	written := strings.Replace(endingsJSON(kitchenJSON(groupStep("best"))), `"spot": {"onYourTurn": true,`, `"spot": {"onYourTurn": true, "outBelow": "target",`, 1)
	data := kitchenSitting(t, written)
	statuses := &given{}
	rolls := threeTasks(6) // cy's 6 is under the target of 11; ana and bo clear it
	rolls["ana"][2], rolls["bo"][2] = kitchenRoll{12, 0}, kitchenRoll{13, 0}
	host := endingHost(t, rolls, statuses)
	_, data = playTasks(t, data, host, "lift", "dodge", "spot")
	require.Equal(t, []string{"ana:fed", "bo:fed"}, statuses.pairs(), "cy is out, so is given none; the third task is beaten, so two dishes")
	require.Equal(t, 1, data.Hands)
}

func TestTheEndingIsNotCarriedOutAgainAfterASaveAndTheNextHand(t *testing.T) {
	data := kitchenSitting(t, endingsJSON(kitchenJSON(groupStep("best"))))
	statuses := &given{}
	rolls := threeTasks(15)
	rolls["bo"] = append(rolls["bo"], kitchenRoll{9, 0})
	host := endingHost(t, rolls, statuses)
	_, data = playTasks(t, data, host, "lift", "dodge", "spot")
	require.Len(t, statuses.calls, 3)

	raw, err := json.Marshal(data)
	require.NoError(t, err)
	data = tableplay.SittingData{}
	require.NoError(t, json.Unmarshal(raw, &data))
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100, "cy": 100}), nil)})
	require.NoError(t, err)
	_, _ = roll(t, dealt.Data, host, "bo", "lift") // the next hand's first go is bo's
	require.Len(t, statuses.calls, 3, "the first hand's ending was carried out once")
}

func TestAWrittenWhenThatIsNotAScoreTestIsRefusedNamingTheEffect(t *testing.T) {
	bad := strings.Replace(endingsJSON(kitchenJSON(groupStep("best"))), `"when": [{"score": "dishes", "below": 2}]`, `"when": [{"place": "kept", "holds": 5}]`, 1)
	_, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "kitchen", Name: "k", Written: json.RawMessage(bad)})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	require.Contains(t, err.Error(), "effect 1")
	require.Contains(t, err.Error(), "reads only scores")

	garbled := strings.Replace(endingsJSON(kitchenJSON(groupStep("best"))), `"when": [{"score": "dishes", "below": 2}]`, `"when": [{"score": "dishes"}]`, 1)
	_, err = tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "kitchen", Name: "k", Written: json.RawMessage(garbled)})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	require.Contains(t, err.Error(), "on[1]")
}

func TestACalledOffHandGivesNoEndingWhereAnEndingByPlayWouldBeGiven(t *testing.T) {
	data := kitchenSitting(t, endingsJSON(kitchenJSON(groupStep("best"))))
	statuses := &given{}
	host := endingHost(t, threeTasks(5), statuses)
	_, data = playTasks(t, data, host, "lift", "dodge")
	_, data = roll(t, data, host, "ana", "spot")
	_, data = roll(t, data, host, "bo", "spot")

	// positive first: from this position, cy's roll ends the steps and gives the ending.
	_, _ = roll(t, data, host, "cy", "spot")
	require.Equal(t, []string{"ana:hungry", "bo:hungry", "cy:hungry"}, statuses.pairs())

	// the same position, the hand called off instead: no ending.
	statuses.calls = nil
	out, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: data, Host: host})
	require.NoError(t, err)
	require.Contains(t, kinds(out.Steps), tableplay.StepCalledOff)
	require.Empty(t, statuses.calls)
}

func TestAGuardsMoveThatEndsTheStepsCarriesTheEndingOut(t *testing.T) {
	settings := tableplay.Settings{
		ID: "kitchen-table", Name: "The kitchen (placeholder)", Game: kitchenGame(t, endingsJSON(kitchenJSON(groupStep("best")))),
		Stake: currency.FromCopper(1),
		Seats: []tableplay.GuardSeat{{Member: "guard-a", Purse: currency.FromCopper(10)}}, // a purse that deals him in
	}
	data := newTable(t, settings, "ana", "bo", "cy")
	data.Button = "ana"
	wallets := map[string]int{"ana": 100, "bo": 100, "cy": 100, "guard-a": 10}
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, doorFor(data, wallets), nil)})
	require.NoError(t, err)
	data = dealt.Data

	rolls := threeTasks(15)
	rolls["guard-a"] = []kitchenRoll{{3, 0}, {3, 0}, {3, 0}} // the guard goes last and never wins
	statuses := &given{}
	host := endingHost(t, rolls, statuses)
	for _, move := range []string{"lift", "dodge", "spot"} {
		_, data = task(t, data, host, move)
	}
	require.Equal(t, []string{"ana:fed", "bo:fed", "cy:fed", "guard-a:fed"}, statuses.pairs(), "the guard's roll ended the steps")
	require.Equal(t, 1, data.Hands, "the hand is counted once")
}
