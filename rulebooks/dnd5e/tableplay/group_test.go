// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE KITCHEN FIXTURE (a placeholder game of ours: every name and number here is
// ours, not the operator's). Three tasks, each a round in which every seat rolls
// a skill, then a group step that keeps the best roll and reads it against the
// target; a beaten target is one more dish. It is written as a game's author
// writes it: the JSON the site compiles. The author writes onYourTurn on each
// move because the game's rule is that a go ends only after an OnTurn move.

func kitchenJSON(group string) string {
	return `{
  "scores": {"target": {"shared": true, "start": 11}, "dishes": {"shared": true}, "roll": {"perPlayer": true, "perHand": true}},
  "steps": [
    {"round": {"moves": ["lift"]}}, ` + group + `,
    {"round": {"moves": ["dodge"]}}, ` + group + `,
    {"round": {"moves": ["spot"]}}, ` + group + `],
  "moves": {
    "lift": {"onYourTurn": true, "asks": {"skill": "athletics"}, "sets": "roll"},
    "dodge": {"onYourTurn": true, "asks": {"skill": "acrobatics"}, "sets": "roll"},
    "spot": {"onYourTurn": true, "asks": {"skill": "perception"}, "sets": "roll"}}
}`
}

func groupStep(method string) string {
	return `{"group": {"of": "roll", "method": "` + method + `", "beats": "target", "into": "dishes"}}`
}

func kitchenGame(t *testing.T, written string) tableplay.Game {
	t.Helper()
	g, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "kitchen", Name: "The kitchen (placeholder)", Written: json.RawMessage(written)})
	require.NoError(t, err)
	return g
}

// kitchenSitting seats ana, bo and cy, in that order, with a guard whose empty
// purse keeps it out of the hand, and deals.
func kitchenSitting(t *testing.T, written string) tableplay.SittingData {
	t.Helper()
	settings := tableplay.Settings{
		ID: "kitchen-table", Name: "The kitchen (placeholder)", Game: kitchenGame(t, written),
		Stake: currency.FromCopper(1), // the table wants one; the game writes no open step, so none is charged
		Seats: []tableplay.GuardSeat{{Member: "guard-a", Purse: currency.Money{}}},
	}
	data := newTable(t, settings, "ana", "bo", "cy")
	data.Button = "ana"
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100, "cy": 100}), nil)})
	require.NoError(t, err)
	return dealt.Data
}

// kitchenHost answers a skill read from a script: each seat's totals in order,
// and the edge (the roll's modifier) of each.
type kitchenHost struct {
	tableplay.Host
	totals map[string][]int
	edges  map[string][]int
}

type kitchenRoll struct{ total, edge int }

func newKitchenHost(t *testing.T, rolls map[string][]kitchenRoll) *kitchenHost {
	h := &kitchenHost{totals: map[string][]int{}, edges: map[string][]int{}}
	for member, list := range rolls {
		for _, r := range list {
			h.totals[member] = append(h.totals[member], r.total)
			h.edges[member] = append(h.edges[member], r.edge)
		}
	}
	h.Host = tableplay.HostOf(&skillScript{t: t, totals: h.totals}, openDoor(), nil)
	return h
}

func (h *kitchenHost) Read(ctx context.Context, in *tableplay.Request) (*tableplay.Reading, error) {
	r, err := h.Host.Read(ctx, in)
	if err != nil {
		return nil, err
	}
	if in.Kind == tableplay.KindSkillCheck {
		r.Edge, h.edges[in.Member] = h.edges[in.Member][0], h.edges[in.Member][1:]
	}
	return r, nil
}

// skillScript is a Checker that answers a seat's skill from its script.
type skillScript struct {
	t      *testing.T
	totals map[string][]int
}

func (c *skillScript) RollSkill(_ context.Context, in *tableplay.SkillAsk) (*tableplay.Score, error) {
	if len(c.totals[in.Member]) == 0 {
		c.t.Fatalf("unscripted RollSkill for %s", in.Member)
	}
	total := c.totals[in.Member][0]
	c.totals[in.Member] = c.totals[in.Member][1:]
	return &tableplay.Score{Total: total}, nil
}

func (c *skillScript) RollSave(context.Context, *tableplay.SaveAsk) (*tableplay.Score, error) {
	c.t.Fatalf("a kitchen rolls no save")
	return nil, nil
}

func (c *skillScript) Worsen(context.Context, *tableplay.WorsenAsk) (*tableplay.Score, error) {
	c.t.Fatalf("a kitchen worsens no roll")
	return nil, nil
}

func (c *skillScript) Passive(context.Context, string) (int, error) {
	c.t.Fatalf("a kitchen reads no passive")
	return 0, nil
}

// roll has member make move; it returns the verb's steps and the data after.
func roll(t *testing.T, data tableplay.SittingData, host tableplay.Host, member, move string) ([]tableplay.Step, tableplay.SittingData) {
	t.Helper()
	out, err := tableplay.Play(ctx(), &tableplay.PlayInput{Data: data, Member: member, Move: move, Host: host})
	require.NoError(t, err)
	return out.Steps, out.Data
}

// task has ana, bo and cy, in that order, make move, and returns every step.
func task(t *testing.T, data tableplay.SittingData, host tableplay.Host, move string) ([]tableplay.Step, tableplay.SittingData) {
	t.Helper()
	var all []tableplay.Step
	for _, member := range []string{"ana", "bo", "cy"} {
		var steps []tableplay.Step
		steps, data = roll(t, data, host, member, move)
		all = append(all, steps...)
	}
	return all, data
}

func groupSteps(steps []tableplay.Step) []tableplay.Step {
	var out []tableplay.Step
	for _, st := range steps {
		if st.Kind == tableplay.StepGroupResolved {
			out = append(out, st)
		}
	}
	return out
}

func scoreIn(t *testing.T, data tableplay.SittingData, name string) int {
	t.Helper()
	v, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	for _, s := range v.Scores {
		if s.Name == name {
			return s.Value
		}
	}
	t.Fatalf("no score %q in the view", name)
	return 0
}

func TestTheKitchenTellsTheTableWhoWonEachRoll(t *testing.T) {
	data := kitchenSitting(t, kitchenJSON(groupStep("best")))
	host := newKitchenHost(t, map[string][]kitchenRoll{
		"ana": {{14, 0}, {8, 0}, {5, 0}},
		"bo":  {{9, 0}, {10, 0}, {9, 0}},
		"cy":  {{12, 0}, {7, 0}, {15, 0}},
	})
	var told []tableplay.Step
	for _, move := range []string{"lift", "dodge", "spot"} {
		var steps []tableplay.Step
		steps, data = task(t, data, host, move)
		told = append(told, steps...)
	}

	got := groupSteps(told)
	require.Len(t, got, 3)
	for i, want := range []struct {
		seat   string
		total  int
		beaten bool
	}{{"ana", 14, true}, {"bo", 10, false}, {"cy", 15, true}} {
		require.Equal(t, want.seat, got[i].Seat, "task %d", i+1)
		require.Equal(t, want.total, got[i].Total)
		require.Equal(t, "best", got[i].Method)
		require.Equal(t, want.beaten, got[i].Met)
	}
	require.Equal(t, 11, got[0].Target)
	require.Equal(t, 2, scoreIn(t, data, "dishes"))

	// the group is told after the last roll's saved step, and before anything else.
	steps, _ := task(t, kitchenSitting(t, kitchenJSON(groupStep("best"))), newKitchenHost(t, map[string][]kitchenRoll{
		"ana": {{14, 0}}, "bo": {{9, 0}}, "cy": {{12, 0}},
	}), "lift")
	at := -1
	for i, st := range steps {
		if st.Kind == tableplay.StepGroupResolved {
			at = i
		}
	}
	require.Greater(t, at, 0)
	require.Equal(t, tableplay.StepSaved, steps[at-1].Kind, "after the last roll")
	require.Equal(t, "cy", steps[at-1].Seat)
}

func TestATieOnTheRollGoesToTheHigherEdgeThenTheEarlierRoll(t *testing.T) {
	for name, tc := range map[string]struct {
		edges  [3]int
		winner string
	}{
		"the higher edge wins though it rolled later": {[3]int{1, 4, 0}, "bo"},
		"equal edges go to the earlier roll":          {[3]int{3, 3, 0}, "ana"},
	} {
		t.Run(name, func(t *testing.T) {
			data := kitchenSitting(t, kitchenJSON(groupStep("best")))
			host := newKitchenHost(t, map[string][]kitchenRoll{
				"ana": {{13, tc.edges[0]}}, "bo": {{13, tc.edges[1]}}, "cy": {{6, tc.edges[2]}},
			})
			steps, _ := task(t, data, host, "lift")
			var totals []int
			for _, st := range steps {
				if st.Kind == tableplay.StepSaved {
					totals = append(totals, st.Total)
				}
			}
			require.Equal(t, []int{13, 13, 6}, totals, "the tie is real: equal totals")
			got := groupSteps(steps)
			require.Len(t, got, 1)
			require.Equal(t, tc.winner, got[0].Seat)
			require.Equal(t, 13, got[0].Total)
		})
	}
}

func TestATotalGroupHasNoWinnerAndCarriesTheSum(t *testing.T) {
	data := kitchenSitting(t, kitchenJSON(groupStep("total")))
	host := newKitchenHost(t, map[string][]kitchenRoll{"ana": {{4, 0}}, "bo": {{5, 0}}, "cy": {{6, 0}}})
	steps, _ := task(t, data, host, "lift")
	got := groupSteps(steps)
	require.Len(t, got, 1)
	require.Empty(t, got[0].Seat)
	require.Equal(t, 15, got[0].Total)
	require.Equal(t, "total", got[0].Method)
	require.True(t, got[0].Met, "15 reaches 11")
}

func TestEverySeatHoldsTheGroupResolvedStep(t *testing.T) {
	data := kitchenSitting(t, kitchenJSON(groupStep("best")))
	host := newKitchenHost(t, map[string][]kitchenRoll{"ana": {{14, 0}}, "bo": {{9, 0}}, "cy": {{12, 0}}})
	steps, _ := task(t, data, host, "lift")
	got := groupSteps(steps)
	require.Len(t, got, 1)
	require.Empty(t, got[0].Told, "told to the whole table")
	require.False(t, got[0].RecordOnly)
	for _, member := range []string{"ana", "bo", "cy"} {
		told := false
		for _, st := range steps {
			if st.Kind == tableplay.StepGroupResolved && (len(st.Told) == 0 || containsString(st.Told, member)) {
				told = true
			}
		}
		require.True(t, told, "%s is told the group's result", member)
	}
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestASavedKitchenGivesTheSameWinnerAsAnUnsavedOne(t *testing.T) {
	rolls := func() *kitchenHost {
		return newKitchenHost(t, map[string][]kitchenRoll{"ana": {{13, 2}}, "bo": {{13, 2}}, "cy": {{6, 0}}})
	}
	play := func(save bool) tableplay.Step {
		data := kitchenSitting(t, kitchenJSON(groupStep("best")))
		host := rolls()
		var steps []tableplay.Step
		for _, member := range []string{"ana", "bo"} {
			_, data = roll(t, data, host, member, "lift")
		}
		if save {
			raw, err := json.Marshal(data)
			require.NoError(t, err)
			data = tableplay.SittingData{}
			require.NoError(t, json.Unmarshal(raw, &data))
		}
		steps, _ = roll(t, data, host, "cy", "lift")
		got := groupSteps(steps)
		require.Len(t, got, 1)
		return got[0]
	}
	whole, loaded := play(false), play(true)
	require.Equal(t, "ana", whole.Seat, "the earlier roll wins the tie")
	require.Equal(t, whole.Seat, loaded.Seat)
	require.Equal(t, whole.Total, loaded.Total)
}

func TestBelowIsAWrittenTest(t *testing.T) {
	// the dishes are below 1 until one is made: the second task is offered only then.
	written := strings.Replace(kitchenJSON(groupStep("best")), `"lift": {"onYourTurn": true,`, `"lift": {"onYourTurn": true, "when": [{"score": "dishes", "below": 1}],`, 1)
	g, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "kitchen", Name: "k", Written: json.RawMessage(written)})
	require.NoError(t, err)
	require.Equal(t, "below", string(g.Authored.Play.Moves[0].When[0].Kind))
	require.Equal(t, 1, g.Authored.Play.Moves[0].When[0].N)

	data := kitchenSitting(t, written)
	require.Equal(t, []tableplay.OfferedMove{{Name: "lift", Sends: "play"}}, handMoves(offeredOf(t, data, "ana")), "positive first: dishes is 0, below 1")

	closed := strings.Replace(written, `"below": 1`, `"below": 0`, 1)
	require.Empty(t, handMoves(offeredOf(t, kitchenSitting(t, closed), "ana")), "dishes is not below 0")
}

func TestAnUnknownGroupMethodIsRefusedNamingTheMethods(t *testing.T) {
	_, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "kitchen", Name: "k", Written: json.RawMessage(kitchenJSON(groupStep("median")))})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	require.Contains(t, err.Error(), `"median"`)
	require.Contains(t, err.Error(), "best, total")

	unmoved := strings.ReplaceAll(kitchenJSON(groupStep("best")), `"onYourTurn": true, `, "")
	_, err = tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "kitchen", Name: "k", Written: json.RawMessage(unmoved)})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	require.Contains(t, err.Error(), "offers no OnTurn move", "a round's moves need onYourTurn")
}
