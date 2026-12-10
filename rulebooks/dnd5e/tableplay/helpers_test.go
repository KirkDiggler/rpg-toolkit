// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

var ladysFavor = tableplay.DiceNumbers{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}

// ladysSlots are the words that name the dice Lady's Favor keeps.
var ladysSlots = []string{"Wish", "Wager", "Leap", "Favor", "Fortune"}

// messHall returns a fresh copy of the authored mess hall table: stake 20 cp,
// two guards with 300 cp purses.
func messHall() tableplay.Settings {
	return tableplay.Settings{
		ID:    "mess-hall-table",
		Name:  "The mess hall table",
		Game:  tableplay.WrittenDice(ladysFavor, ladysSlots, 0),
		Stake: currency.FromSilver(2),
		Seats: []tableplay.GuardSeat{
			{Member: "guard-a", Purse: currency.FromGold(3)},
			{Member: "guard-b", Purse: currency.FromGold(3)},
		},
	}
}

// rollCall is one scripted RollN: the arguments it must be called with and
// what it answers.
type rollCall struct {
	count, size int
	faces       []int
	err         error
}

// scriptRoller answers RollN from a queue and fails the test when a call
// differs from the script or when none is left.
type scriptRoller struct {
	t     *testing.T
	calls []rollCall
}

func newRoller(t *testing.T, calls ...rollCall) *scriptRoller {
	return &scriptRoller{t: t, calls: calls}
}

func (r *scriptRoller) RollN(_ context.Context, count, size int) ([]int, error) {
	r.t.Helper()
	if len(r.calls) == 0 {
		r.t.Fatalf("unscripted RollN(%d, %d)", count, size)
	}
	c := r.calls[0]
	r.calls = r.calls[1:]
	if c.count != count || c.size != size {
		r.t.Fatalf("RollN(%d, %d), scripted RollN(%d, %d)", count, size, c.count, c.size)
	}
	if c.err != nil {
		return nil, c.err
	}
	return append([]int(nil), c.faces...), nil
}

func (r *scriptRoller) assertDone() {
	r.t.Helper()
	if len(r.calls) != 0 {
		r.t.Fatalf("%d scripted RollN calls left over", len(r.calls))
	}
}

func guardAFour() []rollCall {
	return []rollCall{
		{5, 6, []int{3, 3, 5, 2, 6}, nil},
		{3, 6, []int{1, 4, 6}, nil},
		{2, 6, []int{3, 2}, nil},
		{1, 6, []int{2}, nil},
	}
}

func guardBFour() []rollCall {
	return []rollCall{
		{5, 6, []int{2, 2, 2, 2, 2}, nil},
		{4, 6, []int{3, 1, 6, 6}, nil},
		{2, 6, []int{6, 5}, nil},
		{1, 6, []int{4}, nil},
	}
}

func join(calls ...[]rollCall) []rollCall {
	var out []rollCall
	for _, c := range calls {
		out = append(out, c...)
	}
	return out
}

// want is what a test says about one step; the view is checked separately.
type want struct {
	kind   tableplay.StepKind
	seat   string
	faces  []int
	kept   []int
	done   bool
	total  int
	amount int
}

func assertSteps(r *require.Assertions, got []tableplay.Step, wants []want) {
	r.Len(got, len(wants), "steps: %v", kinds(got))
	for i, w := range wants {
		g := got[i]
		r.Equal(w.kind, g.Kind, "step %d kind", i)
		r.Equal(w.seat, g.Seat, "step %d (%s) seat", i, g.Kind)
		r.Equal(w.faces, g.Faces, "step %d (%s) faces", i, g.Kind)
		r.Equal(w.kept, g.Kept, "step %d (%s) kept", i, g.Kind)
		r.Equal(w.done, g.Done, "step %d (%s) done", i, g.Kind)
		r.Equal(w.total, g.Total, "step %d (%s) total", i, g.Kind)
		r.Equal(w.amount, g.Amount, "step %d (%s) amount", i, g.Kind)
	}
}

func kinds(steps []tableplay.Step) []tableplay.StepKind {
	out := make([]tableplay.StepKind, len(steps))
	for i, s := range steps {
		out[i] = s.Kind
	}
	return out
}

// guardAWants is guard-a's steps, the hand after the deal's first turn: each
// roll is rolled, cupped, shown (a guard's roll goes under the cup, as a
// player's does), then kept.
func guardAWants() []want {
	return []want{
		{kind: tableplay.StepRolled, seat: "guard-a", faces: []int{3, 3, 5, 2, 6}},
		{kind: tableplay.StepCupped, seat: "guard-a"},
		{kind: tableplay.StepShown, seat: "guard-a", faces: []int{3, 3, 5, 2, 6}},
		{kind: tableplay.StepKept, seat: "guard-a", faces: []int{3, 3}, kept: []int{3, 3}},
		{kind: tableplay.StepRolled, seat: "guard-a", faces: []int{1, 4, 6}},
		{kind: tableplay.StepCupped, seat: "guard-a"},
		{kind: tableplay.StepShown, seat: "guard-a", faces: []int{1, 4, 6}},
		{kind: tableplay.StepKept, seat: "guard-a", faces: []int{1}, kept: []int{3, 3, 1}, total: 1},
		{kind: tableplay.StepRolled, seat: "guard-a", faces: []int{3, 2}},
		{kind: tableplay.StepCupped, seat: "guard-a"},
		{kind: tableplay.StepShown, seat: "guard-a", faces: []int{3, 2}},
		{kind: tableplay.StepKept, seat: "guard-a", faces: []int{3}, kept: []int{3, 3, 1, 3}, total: 1},
		{kind: tableplay.StepRolled, seat: "guard-a", faces: []int{2}},
		{kind: tableplay.StepCupped, seat: "guard-a"},
		{kind: tableplay.StepShown, seat: "guard-a", faces: []int{2}},
		{kind: tableplay.StepKept, seat: "guard-a", faces: []int{2}, kept: []int{3, 3, 1, 3, 2}, done: true, total: 3},
	}
}

func guardBWants() []want {
	return []want{
		{kind: tableplay.StepRolled, seat: "guard-b", faces: []int{2, 2, 2, 2, 2}},
		{kind: tableplay.StepCupped, seat: "guard-b"},
		{kind: tableplay.StepShown, seat: "guard-b", faces: []int{2, 2, 2, 2, 2}},
		{kind: tableplay.StepKept, seat: "guard-b", faces: []int{2}, kept: []int{2}, total: 2},
		{kind: tableplay.StepRolled, seat: "guard-b", faces: []int{3, 1, 6, 6}},
		{kind: tableplay.StepCupped, seat: "guard-b"},
		{kind: tableplay.StepShown, seat: "guard-b", faces: []int{3, 1, 6, 6}},
		{kind: tableplay.StepKept, seat: "guard-b", faces: []int{3, 1}, kept: []int{2, 3, 1}, total: 3},
		{kind: tableplay.StepRolled, seat: "guard-b", faces: []int{6, 5}},
		{kind: tableplay.StepCupped, seat: "guard-b"},
		{kind: tableplay.StepShown, seat: "guard-b", faces: []int{6, 5}},
		{kind: tableplay.StepKept, seat: "guard-b", faces: []int{5}, kept: []int{2, 3, 1, 5}, total: 8},
		{kind: tableplay.StepRolled, seat: "guard-b", faces: []int{4}},
		{kind: tableplay.StepCupped, seat: "guard-b"},
		{kind: tableplay.StepShown, seat: "guard-b", faces: []int{4}},
		{kind: tableplay.StepKept, seat: "guard-b", faces: []int{4}, kept: []int{2, 3, 1, 5, 4}, done: true, total: 12},
	}
}

// fullDealWants is the steps of the deal in TestDealGuardsPlayOn.
func fullDealWants() []want {
	w := []want{
		{kind: tableplay.StepDealt, seat: "ana", amount: 60},
		{kind: tableplay.StepTurn, seat: "guard-a"},
	}
	w = append(w, guardAWants()...)
	w = append(w, want{kind: tableplay.StepTurn, seat: "guard-b"})
	w = append(w, guardBWants()...)
	w = append(w, want{kind: tableplay.StepTurn, seat: "ana"})
	return w
}

func ctx() context.Context { return context.Background() }

// newTable starts a sitting from settings and seats the given players.
func newTable(t *testing.T, settings tableplay.Settings, players ...string) tableplay.SittingData {
	t.Helper()
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err)
	data := out.Data
	for _, p := range players {
		sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: p})
		require.NoError(t, err)
		data = sat.Data
	}
	return data
}

// dealtAna is the sitting after TestDealGuardsPlayOn's deal, with its output.
func dealtAna(t *testing.T) (tableplay.SittingData, *tableplay.DealOutput) {
	t.Helper()
	data, out, _ := dealtAnaDoor(t)
	return data, out
}

// dealtAnaDoor is dealtAna and the Door that paid its stakes, which holds the
// guards' purses as they are after the deal.
func dealtAnaDoor(t *testing.T) (tableplay.SittingData, *tableplay.DealOutput, *testDoor) {
	t.Helper()
	data := newTable(t, messHall(), "ana")
	door := doorFor(data, map[string]int{"ana": 100})
	roller := newRoller(t, join(guardAFour(), guardBFour())...)
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller,
	})
	require.NoError(t, err)
	roller.assertDone()
	return out.Data, out, door
}

func marshal(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

// showIt brings member's roll up from under the cup. The fixtures' game has no
// beat, so a Show at the roll's own time is accepted.
func showIt(t *testing.T, data tableplay.SittingData, member string) tableplay.SittingData {
	t.Helper()
	out, err := tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: member})
	require.NoError(t, err)
	return out.Data
}

// mustView is the whole truth of a sitting, read through ViewOf, for a test
// that used to read the saved table: the hand, the pot and the carry.
func mustView(d tableplay.SittingData) tableplay.View {
	v, err := tableplay.ViewOf(d, allKinds)
	if err != nil {
		panic(err)
	}
	return v
}

// scoreOf reads a score of the game in a sitting. The game's scores are the one
// record of who watched and who cheated this hand.
func scoreOf(t *testing.T, d tableplay.SittingData, name, member string) int {
	t.Helper()
	n, err := engineOf(t, d).Score(name, core.EntityID(member))
	require.NoError(t, err)

	return n
}

// watchOf is the seat's watch roll this hand: the game's `watch` score.
func watchOf(t *testing.T, d tableplay.SittingData, member string) int {
	t.Helper()

	return scoreOf(t, d, "watch", member)
}

// madeOf is how many times the seat has cheated this hand with the fixtures'
// cheat, Palm: the game's `Palm-made` score.
func madeOf(t *testing.T, d tableplay.SittingData, member string) int {
	t.Helper()

	return scoreOf(t, d, "Palm-made", member)
}

// writePalms makes the table's game Lady's Favor written with the face-turning moves
// given (none: a game written without one), keeping the beat the table had. A table
// plays its game as written: there is no list of the cheats it allows.
func writePalms(s *tableplay.Settings, palms ...tableplay.PalmSpec) {
	s.Game = tableplay.WrittenDice(ladysFavor, ladysSlots, s.Game.RollBeatSeconds, palms...)
}
