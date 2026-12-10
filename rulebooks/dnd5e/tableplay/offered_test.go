// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// palmTable is the mess hall with the game's one cheat, "Palm", allowed and
// written with a limit of three turns a hand (skill empty is the default one).
func palmTable(uses int, skill string) tableplay.Settings {
	s := messHall()
	s.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn", Skill: skill, UsesPerHand: uses}}
	s.Cheats = []string{"Palm"}

	return s
}

func offeredOf(t *testing.T, data tableplay.SittingData, viewer string) []tableplay.OfferedMove {
	t.Helper()
	view, err := tableplay.ViewFor(data, viewer, allKinds)
	require.NoError(t, err)

	return view.Offered
}

// handNames is the names of the moves of a hand (the table's own are left out,
// so this reads the same before and after the table's own moves are offered).
func handNames(moves []tableplay.OfferedMove) []string {
	var out []string
	for _, m := range moves {
		switch m.Name {
		case "deal", "sit_out", "sit_in", "leave":
		default:
			out = append(out, m.Name)
		}
	}

	return out
}

func handMoves(moves []tableplay.OfferedMove) []tableplay.OfferedMove {
	var out []tableplay.OfferedMove
	for _, m := range moves {
		switch m.Name {
		case "deal", "sit_out", "sit_in", "leave":
		default:
			out = append(out, m)
		}
	}

	return out
}

// dealtPalm is ana and bo at the mess hall with a Palm of three uses, dealt by
// ana: the guards have played on, and it is ana's go.
func dealtPalm(t *testing.T, settings tableplay.Settings) tableplay.SittingData {
	t.Helper()
	data := newTable(t, settings, "ana", "bo")
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: threes{},
	})
	require.NoError(t, err)

	return out.Data
}

// fiveDice and sixFaces are the targets of a cheat after a five-dice roll of a
// six-sided game: the dice under the cup and the faces of the die.
var (
	fiveDice = []int{0, 1, 2, 3, 4}
	sixFaces = []int{1, 2, 3, 4, 5, 6}
)

func TestTheViewOffersTheSeatItsMoves(t *testing.T) {
	three := 3
	two := 2
	data := dealtPalm(t, palmTable(3, "sleight-of-hand"))

	// Positive first: the active seat is offered something, and it is the game's.
	offered := handMoves(offeredOf(t, data, "ana"))
	require.NotEmpty(t, offered, "ana is on the go, so her view offers her moves")
	assert.ElementsMatch(t, []tableplay.OfferedMove{
		{Name: "roll", Sends: "roll"},
		{Name: "watch", Sends: "watch"},
	}, offered, "after a deal ana may roll, or watch")

	assert.ElementsMatch(t, []tableplay.OfferedMove{{Name: "watch", Sends: "watch"}}, handMoves(offeredOf(t, data, "bo")),
		"bo is not on the go: he may only watch")

	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", At: rolledAt,
		Roller: newRoller(t, rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	require.NoError(t, err)
	assert.ElementsMatch(t, []tableplay.OfferedMove{
		{Name: "show", Sends: "show"},
		{Name: "watch", Sends: "watch"},
		{Name: "Palm", Sends: "turn", Skill: "sleight-of-hand", UsesLeft: &three, Pieces: fiveDice, Faces: sixFaces},
	}, handMoves(offeredOf(t, rolled.Data, "ana")), "under the cup ana may show, watch, or palm with three uses left")

	c := newChecker(t)
	c.totals["ana|sleight-of-hand"] = []int{12, 12}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		c.passive[m] = 5
	}
	palmed, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: rolled.Data, Member: "ana", Index: 0, Face: 3})
	require.NoError(t, err)
	assert.ElementsMatch(t, []tableplay.OfferedMove{
		{Name: "show", Sends: "show"},
		{Name: "watch", Sends: "watch"},
		{Name: "Palm", Sends: "turn", Skill: "sleight-of-hand", UsesLeft: &two, Pieces: fiveDice, Faces: sixFaces},
	}, handMoves(offeredOf(t, palmed.Data, "ana")), "one palm later, two uses are left")

	shown := showIt(t, palmed.Data, "ana")
	assert.ElementsMatch(t, []tableplay.OfferedMove{
		{Name: "keep", Sends: "keep", AtLeast: 1},
		{Name: "watch", Sends: "watch"},
	}, handMoves(offeredOf(t, shown, "ana")), "once shown, ana keeps at least one")
}

func TestACheatWithNoSkillOrNoLimitIsOfferedAsTheTableRunsIt(t *testing.T) {
	data := dealtPalm(t, palmTable(0, ""))
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", At: rolledAt,
		Roller: newRoller(t, rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	require.NoError(t, err)

	assert.Contains(t, handMoves(offeredOf(t, rolled.Data, "ana")),
		tableplay.OfferedMove{Name: "Palm", Sends: "turn", Skill: "sleight-of-hand", Pieces: fiveDice, Faces: sixFaces},
		"no limit is no count, and no skill is the one the table rolls")
}

func TestAViewOutsideAHandOffersNoHandMoves(t *testing.T) {
	data := newTable(t, palmTable(3, ""), "ana", "bo")
	// The mark to watch the next hand is a seated player's to make before the
	// first deal too (rpg-project#1664); every other hand move stays absent.
	assert.Equal(t, []string{"watch"}, handNames(offeredOf(t, data, "ana")), "ana, before the first deal: only the mark to watch")
	assert.Equal(t, []string{"watch"}, handNames(offeredOf(t, data, "bo")), "bo, before the first deal: only the mark to watch")
	assert.Empty(t, handNames(offeredOf(t, data, "")), `viewer "", before the first deal`)
}

// seededChecker answers every check from a seeded die, so a walk is the same
// every run.
type seededChecker struct{ roll *seeded }

func (c *seededChecker) total() int {
	v, _ := c.roll.RollN(ctx(), 1, 20)

	return v[0]
}

func (c *seededChecker) RollSkill(_ context.Context, _ *tableplay.SkillAsk) (*tableplay.Score, error) {
	return &tableplay.Score{Total: c.total(), Roll: json.RawMessage(`{}`)}, nil
}

func (c *seededChecker) Worsen(_ context.Context, in *tableplay.WorsenAsk) (*tableplay.Score, error) {
	return &tableplay.Score{Total: min(in.Score.Total, c.total()), Roll: json.RawMessage(`{}`)}, nil
}

func (c *seededChecker) Passive(_ context.Context, _ string) (int, error) {
	return 8 + c.total()%5, nil
}

// walker plays seeded hands at the mess hall with ana and bo, as the active
// player would, and hands each point's data to a check.
type walker struct {
	t      *testing.T
	data   tableplay.SittingData
	roller *seeded
	chk    *seededChecker
}

func newWalker(t *testing.T, seed uint32, settings tableplay.Settings) *walker {
	t.Helper()

	return &walker{
		t: t, data: newTable(t, settings, "ana", "bo"),
		roller: &seeded{state: seed}, chk: &seededChecker{roll: &seeded{state: seed + 7}},
	}
}

func (w *walker) pick(n int) int {
	v, _ := w.roller.RollN(ctx(), 1, n)

	return v[0] - 1
}

// advance makes one verb and returns the steps it told.
func (w *walker) advance() []tableplay.Step {
	w.t.Helper()
	view, err := tableplay.ViewOf(w.data, allKinds)
	require.NoError(w.t, err)
	if view.Hand == nil {
		out, err := playedDeal(ctx(), &tableplay.DealInput{
			Data: w.data, Member: "ana", Host: tableplay.HostOf(w.chk, openDoor(), nil), Roller: w.roller,
		})
		require.NoError(w.t, err)
		w.data = out.Data

		return out.Steps
	}
	active := view.Hand.Active
	mine, err := tableplay.ViewFor(w.data, active, allKinds)
	require.NoError(w.t, err)
	var me tableplay.HandSeatView
	for _, s := range mine.Hand.Seats {
		if s.Member == active {
			me = s
		}
	}
	switch {
	case me.UnderCup && w.pick(4) == 0:
		out, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(w.chk, openDoor(), nil), Data: w.data, Member: active, Index: w.pick(len(me.Rolled)), Face: 1 + w.pick(6)})
		if err != nil {
			return nil
		}
		w.data = out.Data

		return out.Steps
	case me.UnderCup:
		out, err := tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: active})
		require.NoError(w.t, err)
		w.data = out.Data

		return out.Steps
	case len(me.Rolled) > 0:
		picks := []int{w.pick(len(me.Rolled))}
		for i := range me.Rolled {
			if i != picks[0] && w.pick(3) == 0 {
				picks = append(picks, i)
			}
		}
		out, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(w.chk, openDoor(), nil), Data: w.data, Member: active, Picks: picks, Roller: w.roller})
		require.NoError(w.t, err)
		w.data = out.Data

		return out.Steps
	case !me.Watching && w.pick(5) == 0:
		out, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Host: tableplay.HostOf(w.chk, openDoor(), nil), Data: w.data, Member: active})
		require.NoError(w.t, err)
		w.data = out.Data

		return out.Steps
	default:
		out, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: active, Roller: w.roller, At: rolledAt})
		require.NoError(w.t, err)
		w.data = out.Data

		return out.Steps
	}
}

// ownOnly is the widening check: at this point of a hand, every viewer's offers
// are only moves that viewer may make now. The moves only the active seat can
// make are never in another seat's view, and a viewer who is not at the table
// (or is a guard's seat) is offered nothing.
func ownOnly(t *testing.T, data tableplay.SittingData, label string) (offeredSomething bool) {
	t.Helper()
	whole, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	assert.Empty(t, whole.Offered, "%s: ViewOf is the whole truth of the table, not any seat's offers", label)
	active := ""
	inHand := map[string]bool{}
	if whole.Hand != nil {
		active = whole.Hand.Active
		for _, s := range whole.Hand.Seats {
			inHand[s.Member] = true
		}
	}
	for _, viewer := range []string{"ana", "bo", "guard-a", "guard-b", "stranger", ""} {
		moves := offeredOf(t, data, viewer)
		for _, m := range moves {
			offeredSomething = true
			switch m.Name {
			case "roll", "show", "keep", "Palm":
				assert.Equal(t, viewer, active, "%s: %q is offered %q, a move only the seat on the go has", label, viewer, m.Name)
			case "watch":
				// In the hand it is the ordinary watch; with no hand open it marks the
				// next hand, and is offered to a seated player (rpg-project#1640).
				assert.True(t, inHand[viewer] || (whole.Hand == nil && (viewer == "ana" || viewer == "bo")),
					"%s: %q is offered watch and is neither in the hand nor a seated player between hands", label, viewer)
			case "deal", "sit_out", "sit_in", "leave":
				assert.Contains(t, []string{"ana", "bo"}, viewer, "%s: %q is offered the table's move %q and is no seated player", label, viewer, m.Name)
			case "sit":
				assert.Equal(t, "stranger", viewer, "%s: %q is offered sit and is not a member who is not seated", label, viewer)
			default:
				t.Errorf("%s: %q is offered %q, a move the table does not have", label, viewer, m.Name)
			}
		}
		if viewer != "ana" && viewer != "bo" && viewer != "stranger" {
			assert.Empty(t, moves, "%s: %q is not a seated player", label, viewer)
		}
	}

	return offeredSomething
}

func TestNoViewOffersAnotherSeatsMoves(t *testing.T) {
	someoneWasOffered := false
	for seed := uint32(1); seed <= 9; seed++ {
		w := newWalker(t, seed, palmTable(2, ""))
		for op := 0; op < 40; op++ {
			label := fmt.Sprintf("seed %d op %d", seed, op)
			steps := w.advance()
			for i, st := range steps {
				assert.Empty(t, st.View.Offered, "%s: step %d (%s) carries no offers", label, i, st.Kind)
			}
			if ownOnly(t, w.data, label) {
				someoneWasOffered = true
			}
		}
	}
	require.True(t, someoneWasOffered, "the walks reached points where a seat is offered moves, so the checks above looked at something")
}

func TestAKeepOffersTheFewestTheTableWillTakeNow(t *testing.T) {
	settings := messHall()
	settings.Game.Rules = tablegame.Rules{Dice: 3, Sides: 6, KeepAtLeast: 2, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}
	data := newTable(t, settings, "ana")
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: &seeded{state: 5},
	})
	require.NoError(t, err)
	roll := func(d tableplay.SittingData, faces ...int) tableplay.SittingData {
		out, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: "ana", At: rolledAt, Roller: newRoller(t, rollCall{len(faces), 6, faces, nil})})
		require.NoError(t, err)

		return showIt(t, out.Data, "ana")
	}
	keepOf := func(d tableplay.SittingData) tableplay.OfferedMove {
		for _, m := range offeredOf(t, d, "ana") {
			if m.Name == "keep" {
				return m
			}
		}
		require.FailNow(t, "ana is not offered keep")

		return tableplay.OfferedMove{}
	}

	three := roll(dealt.Data, 6, 2, 2)
	assert.Equal(t, 2, keepOf(three).AtLeast, "positive first: three dice showing, the minimum of 2 stands")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: three, Member: "ana", Picks: []int{0, 1}, Roller: &seeded{state: 9}})
	require.NoError(t, err)

	one := roll(kept.Data, 4)
	assert.Equal(t, 1, keepOf(one).AtLeast, "one die showing with a minimum of 2: the table takes 1")
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: one, Member: "ana", Picks: []int{0}, Roller: &seeded{state: 9}})
	require.NoError(t, err, "keeping the one die is accepted")
}

func TestShowIsOfferedFromTheRollAndCarriesWhenTheBeatPasses(t *testing.T) {
	settings := palmTable(3, "")
	settings.Game.RollBeatSeconds = 3
	data := dealtPalm(t, settings)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", At: rolledAt,
		Roller: newRoller(t, rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	require.NoError(t, err)

	var show tableplay.OfferedMove
	for _, m := range offeredOf(t, rolled.Data, "ana") {
		if m.Name == "show" {
			show = m
		}
	}
	require.Equal(t, "show", show.Name, "positive first: show is offered from the roll")
	assert.Equal(t, rolledAt.Add(3*time.Second), show.NotBefore, "and says when the table takes it")

	early, err := tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", At: show.NotBefore.Add(-time.Nanosecond)})
	require.ErrorIs(t, err, tableplay.ErrBeatNotPassed, "before NotBefore the table refuses")
	assert.Nil(t, early)
	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", At: show.NotBefore})
	require.NoError(t, err, "at NotBefore it accepts")

	other := offeredOf(t, rolled.Data, "bo")
	for _, m := range other {
		assert.True(t, m.NotBefore.IsZero(), "no one else's offer carries the instant: %s", m.Name)
	}
}

func TestShowWithNoBeatCarriesNoInstantAndSurvivesASave(t *testing.T) {
	data := dealtPalm(t, palmTable(3, ""))
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", At: rolledAt,
		Roller: newRoller(t, rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	require.NoError(t, err)
	var show tableplay.OfferedMove
	for _, m := range offeredOf(t, rolled.Data, "ana") {
		if m.Name == "show" {
			show = m
		}
	}
	require.Equal(t, "show", show.Name)
	assert.True(t, show.NotBefore.IsZero(), "a zero NotBefore means now")
	assert.NotContains(t, marshal(t, show), "not_before", "and is not written")

	settings := palmTable(3, "")
	settings.Game.RollBeatSeconds = 3
	beat := dealtPalm(t, settings)
	down, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: beat, Member: "ana", At: rolledAt,
		Roller: newRoller(t, rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	require.NoError(t, err)
	var back tableplay.SittingData
	require.NoError(t, json.Unmarshal([]byte(marshal(t, down.Data)), &back))
	assert.Equal(t, offeredOf(t, down.Data, "ana"), offeredOf(t, back, "ana"), "offers are the same after a save and load")
}
