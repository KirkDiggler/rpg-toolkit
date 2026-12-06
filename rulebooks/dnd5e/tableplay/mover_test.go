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

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// MoverSuite is a guard played from his own machine (rpg-project#1562, ruling
// 21): a Decider that is also a Mover is asked what the guard does, and the
// table turns the answer into dice. Played on Lady's Favor (low wins; the face
// 3 scores 0), guards of the mess hall, the scripted checker of the turn tests.
type MoverSuite struct{ suite.Suite }

func TestMoverSuite(t *testing.T) { suite.Run(t, new(MoverSuite)) }

// scriptMover is a Decider that is also a Mover: it keeps best-two as the
// default does and answers each ask for guard-a from a queue, nil (no answer)
// once the queue is empty or for any other seat.
type scriptMover struct {
	way     tableplay.Way // the way Way answers; best-two when empty
	answers map[tableplay.Moment][]*tableplay.Move
	asks    []tableplay.MoveAsk
	err     error
}

func (m *scriptMover) Way(context.Context, *tableplay.WayAsk) (tableplay.Way, error) {
	if m.way != "" {
		return m.way, nil
	}

	return tableplay.WayBestTwo, nil
}

func (m *scriptMover) Move(_ context.Context, in *tableplay.MoveAsk) (*tableplay.Move, error) {
	m.asks = append(m.asks, *in)
	if m.err != nil {
		return nil, m.err
	}
	if in.Member != "guard-a" || len(m.answers[in.Moment]) == 0 {
		return nil, nil
	}
	next := m.answers[in.Moment][0]
	m.answers[in.Moment] = m.answers[in.Moment][1:]

	return next, nil
}

func (m *scriptMover) asksAt(moment tableplay.Moment) []tableplay.MoveAsk {
	var out []tableplay.MoveAsk
	for _, a := range m.asks {
		if a.Member == "guard-a" && a.Moment == moment {
			out = append(out, a)
		}
	}

	return out
}

func yes() *bool { b := true; return &b }
func no() *bool  { b := false; return &b }

func moves(rolled ...*tableplay.Move) map[tableplay.Moment][]*tableplay.Move {
	return map[tableplay.Moment][]*tableplay.Move{tableplay.MomentRolled: rolled}
}

func keep(k tableplay.KeepRule) *tableplay.Move { return &tableplay.Move{Keep: &k} }

func (s *MoverSuite) settings(uses int) tableplay.Settings {
	g := &GuardWatchSuite{}
	g.SetT(s.T())

	return g.settings(nil, func(x *tableplay.Settings) {
		x.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn", UsesPerHand: uses}}
	})
}

func (s *MoverSuite) checker() *fakeChecker {
	c := newChecker(s.T())
	c.totals["guard-a|sleight-of-hand"] = []int{12, 12, 12}
	c.totals["guard-a|perception"] = []int{9}
	c.totals["guard-b|perception"] = []int{9}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		c.passive[m] = 5
	}

	return c
}

// deal deals ana and bo in with guard-a's rolls as given and guard-b rolling
// all threes.
func (s *MoverSuite) deal(settings tableplay.Settings, decider tableplay.Decider, c tableplay.Checker, aRolls ...rollCall) (*tableplay.DealOutput, error) {
	calls := append(append([]rollCall{}, aRolls...), rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil})
	data := newTable(s.T(), settings, "ana", "bo")

	return tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000, "bo": 1000},
		Roller: newRoller(s.T(), calls...), Decider: decider, Checker: c,
	})
}

// stream is a Roller that deals the same faces in the same order whatever is
// asked, so two hands that keep differently see the same dice.
type stream struct{ at int }

var streamFaces = []int{3, 3, 5, 2, 6, 1, 4, 6, 2, 3, 5, 5, 1, 4, 6, 2, 4, 1, 6, 6}

func (r *stream) RollN(_ context.Context, count, _ int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		out[i] = streamFaces[r.at%len(streamFaces)]
		r.at++
	}

	return out, nil
}

// dealStream is deal with the stream for every roll.
func (s *MoverSuite) dealStream(settings tableplay.Settings, decider tableplay.Decider, c tableplay.Checker) (*tableplay.DealOutput, error) {
	data := newTable(s.T(), settings, "ana", "bo")

	return tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000, "bo": 1000},
		Roller: &stream{}, Decider: decider, Checker: c,
	})
}

func keptOf(steps []tableplay.Step) [][]int {
	var out [][]int
	for _, st := range stepsOf(steps, tableplay.StepKept) {
		if st.Seat == "guard-a" {
			out = append(out, st.Faces)
		}
	}

	return out
}

func movedOf(steps []tableplay.Step) []tableplay.Step { return stepsOf(steps, tableplay.StepMoved) }

// A keep by words is the keep a built-in way makes: best_scores 2 is best-two,
// best_scores 3 is careful, best of the least the game requires is reckless.
func (s *MoverSuite) TestAKeepByWordsIsTheKeepOfTheBuiltInWay() {
	for name, c := range map[string]struct {
		way  tableplay.Way
		rule tableplay.KeepRule
	}{
		"best-two": {tableplay.WayBestTwo, tableplay.KeepRule{BestScores: 2}},
		"careful":  {tableplay.WayCareful, tableplay.KeepRule{BestScores: 3}},
		"reckless": {tableplay.WayReckless, tableplay.KeepRule{Best: 1}},
	} {
		plain := &recordingDecider{log: &log{}, answer: c.way}
		want, err := s.dealStream(s.settings(0), plain, s.checker())
		s.Require().NoError(err, name)

		k := c.rule
		mover := &scriptMover{answers: moves(keep(k), keep(k), keep(k), keep(k), keep(k), keep(k))}
		got, err := s.dealStream(s.settings(0), mover, s.checker())
		s.Require().NoError(err, name)
		s.Require().NotEmpty(keptOf(got.Steps), "positive first: he kept something")
		s.Equal(keptOf(want.Steps), keptOf(got.Steps), name)
		s.Len(movedOf(got.Steps), len(mover.asksAt(tableplay.MomentRolled)), "one moved step for each answered ask")
	}
}

// The faces a keep names are faces of the die: keep every die showing them, then
// top up to what the game requires.
func (s *MoverSuite) TestAKeepOfFacesKeepsTheDiceShowingThem() {
	mover := &scriptMover{answers: moves(keep(tableplay.KeepRule{Faces: []int{5, 6}}))}
	out, err := s.deal(s.settings(0), mover, s.checker(),
		rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{3, 6, []int{1, 4, 6}, nil}, rollCall{2, 6, []int{2, 3}, nil}, rollCall{1, 6, []int{1}, nil})
	s.Require().NoError(err)
	s.Equal([]int{5, 6}, keptOf(out.Steps)[0], "the fives and sixes, not the best dice")
}

// A guard whose Mover gives no answer plays exactly as he always has: the
// saved sitting and every step are byte-identical, and no moved step is written.
func (s *MoverSuite) TestNoAnswerPlaysExactlyAsBefore() {
	plain := &recordingDecider{log: &log{}, answer: tableplay.WayBestTwo}
	want, err := s.dealStream(s.settings(0), plain, s.checker())
	s.Require().NoError(err)

	silent := &scriptMover{}
	got, err := s.dealStream(s.settings(0), silent, s.checker())
	s.Require().NoError(err)
	s.NotEmpty(silent.asks, "positive first: he was asked")
	s.Empty(movedOf(got.Steps))
	s.JSONEq(marshal(s.T(), want.Steps), marshal(s.T(), got.Steps))
	s.JSONEq(marshal(s.T(), want.Data), marshal(s.T(), got.Data))
}

// ASKING TELLS NOBODY: every moved step is record only and told to no one.
// The told steps of a hand he moved are the told steps of the same hand played
// the old way, so a table cannot tell which guard has a machine.
func (s *MoverSuite) TestAMovedStepIsRecordOnlyAndTheTableCannotTellWhoMoved() {
	k := tableplay.KeepRule{BestScores: 2}
	mover := &scriptMover{answers: moves(keep(k), keep(k), keep(k), keep(k))}
	got, err := s.deal(s.settings(0), mover, s.checker(), guardAFour()...)
	s.Require().NoError(err)
	moved := movedOf(got.Steps)
	s.Require().NotEmpty(moved, "positive first: the table wrote what it did")
	for _, st := range moved {
		s.True(st.RecordOnly)
		s.Empty(st.Told)
	}

	plain := &recordingDecider{log: &log{}, answer: tableplay.WayBestTwo}
	want, err := s.deal(s.settings(0), plain, s.checker(), guardAFour()...)
	s.Require().NoError(err)
	told := func(steps []tableplay.Step) []tableplay.Step {
		var out []tableplay.Step
		for _, st := range steps {
			if !st.RecordOnly {
				out = append(out, st)
			}
		}

		return out
	}
	s.JSONEq(marshal(s.T(), told(want.Steps)), marshal(s.T(), told(got.Steps)), "the told steps are the same")
}

// WATCHING IS DECIDED ONCE A HAND, when it is dealt: true rolls his Perception
// through the Checker, false rolls nothing, and a keep or a turn on that ask is
// skipped with its reason in the record.
func (s *MoverSuite) TestADealtMoveDecidesTheWatch() {
	watch := func(mv *tableplay.Move) (*scriptMover, *fakeChecker, *tableplay.DealOutput) {
		c := s.checker()
		m := &scriptMover{answers: map[tableplay.Moment][]*tableplay.Move{tableplay.MomentDealt: {mv}}}
		out, err := s.dealStream(s.settings(0), m, c)
		s.Require().NoError(err)

		return m, c, out
	}
	_, c, out := watch(&tableplay.Move{Watch: yes()})
	s.Equal(1, countSkill(c, "guard-a", "perception"), "watching rolled his Perception")
	watched := stepsOf(out.Steps, tableplay.StepWatched)
	s.Require().Len(watched, 1)
	s.True(watched[0].RecordOnly)
	s.Equal("watches", movedOf(out.Steps)[0].Detail[0])

	_, c, out = watch(&tableplay.Move{Watch: no()})
	s.Equal(0, countSkill(c, "guard-a", "perception"), "not watching rolled nothing")
	s.Empty(stepsOf(out.Steps, tableplay.StepWatched))
	s.Equal([]string{"does not watch"}, movedOf(out.Steps)[0].Detail)

	_, c, out = watch(&tableplay.Move{Watch: yes(), Turn: tableplay.TurnWorst, Keep: &tableplay.KeepRule{Best: 1}})
	s.Equal(1, countSkill(c, "guard-a", "perception"))
	s.Equal([]string{"watches", "skipped the turn and the keep: nothing is rolled yet"}, movedOf(out.Steps)[0].Detail)
}

// The asks are put with the numbers in the open: what is showing, what is left,
// the pot and the stake, and nothing of another seat.
func (s *MoverSuite) TestTheAskIsHandedTheNumbersInTheOpenAndNothingMore() {
	mover := &scriptMover{answers: moves(keep(tableplay.KeepRule{Best: 5}))}
	_, err := s.deal(s.settings(2), mover, s.checker(), rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil})
	s.Require().NoError(err)

	dealt := mover.asksAt(tableplay.MomentDealt)
	s.Require().Len(dealt, 1)
	s.Equal(map[string]int{
		"pot": 80, "stake": 20, "kept": 0, "dice_left": 5, "roll": 0, "turns_left": 2, "best_showing": 0,
		"showing.1": 0, "showing.2": 0, "showing.3": 0, "showing.4": 0, "showing.5": 0, "showing.6": 0,
	}, dealt[0].Numbers, "nothing is showing before the first roll")

	rolled := mover.asksAt(tableplay.MomentRolled)
	s.Require().Len(rolled, 1)
	s.Equal(map[string]int{
		"pot": 80, "stake": 20, "kept": 0, "dice_left": 5, "roll": 1, "turns_left": 2, "best_showing": 0,
		"showing.1": 0, "showing.2": 1, "showing.3": 2, "showing.4": 0, "showing.5": 1, "showing.6": 1,
	}, rolled[0].Numbers, "the dice he sees under his cup, counted by face")
	names := make([]string, 0, len(rolled[0].Numbers))
	for name := range rolled[0].Numbers {
		names = append(names, name)
	}
	for _, fixed := range tableplay.MoveNumberNames() {
		s.Contains(names, fixed)
	}
	s.Len(names, len(tableplay.MoveNumberNames())+6, "the fixed names and one count a face: no other seat's number")
	s.Equal("guard-a", rolled[0].Member)
	s.Equal("mess-hall-table", rolled[0].Table)
}

// A turn alone is made and he is asked again with fresh numbers: a turn left
// fewer, the turned die counted. A keep ends the roll, evaluated on the dice
// after the turn.
func (s *MoverSuite) TestATurnAloneAsksAgainAndTheKeepIsOfTheTurnedDice() {
	c := s.checker()
	mover := &scriptMover{answers: moves(
		&tableplay.Move{Turn: tableplay.TurnWorst},
		keep(tableplay.KeepRule{Best: 5}),
	)}
	out, err := s.deal(s.settings(2), mover, c, rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil})
	s.Require().NoError(err)

	asks := mover.asksAt(tableplay.MomentRolled)
	s.Require().Len(asks, 2)
	s.Equal(2, asks[0].Numbers["turns_left"])
	s.Equal(1, asks[1].Numbers["turns_left"], "a turn was made: one fewer")
	s.Equal(1, asks[0].Numbers["showing.6"])
	s.Equal(0, asks[1].Numbers["showing.6"], "the worst die was turned to the best face")
	s.Equal(3, asks[1].Numbers["showing.3"])
	s.Equal(1, countSkill(c, "guard-a", "sleight-of-hand"), "the turn went through the Checker, once")
	s.Equal([]int{3, 3, 5, 2, 3}, keptOf(out.Steps)[0], "he kept the dice as they were after the turn")
	turned := stepsOf(out.Steps, tableplay.StepTurned)
	s.Require().Len(turned, 1)
	s.Equal([]string{"guard-a"}, turned[0].Told, "told to him alone, as a way's turn is")
}

// A row that turns and keeps does both, in that order.
func (s *MoverSuite) TestATurnThenAKeepOnOneRow() {
	mover := &scriptMover{answers: moves(&tableplay.Move{Turn: tableplay.TurnWorst, Keep: &tableplay.KeepRule{BestScores: 2}})}
	out, err := s.deal(s.settings(1), mover, s.checker(),
		rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{2, 6, []int{5, 6}, nil}, rollCall{1, 6, []int{6}, nil})
	s.Require().NoError(err)
	s.Equal([]int{3, 3, 3}, keptOf(out.Steps)[0], "the best two scores of the turned dice: the three threes")
	s.Len(stepsOf(out.Steps, tableplay.StepTurned), 1)
}

// A turn he cannot make is skipped, the reason recorded, and a keep on the same
// row is still made.
func (s *MoverSuite) TestATurnHeCannotMakeIsSkippedAndTheKeepStillMade() {
	c := s.checker()
	both := &tableplay.Move{Turn: tableplay.TurnWorst, Keep: &tableplay.KeepRule{Best: 2}}
	mover := &scriptMover{answers: moves(both, both)}
	out, err := s.deal(s.settings(1), mover, c,
		rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{3, 6, []int{5, 6, 4}, nil}, rollCall{1, 6, []int{6}, nil})
	s.Require().NoError(err)
	s.Equal(1, countSkill(c, "guard-a", "sleight-of-hand"), "positive first: the first turn was made, the second was not")
	var all []string
	for _, st := range movedOf(out.Steps) {
		all = append(all, st.Detail...)
	}
	s.Contains(strings.Join(all, "|"), "turned his worst die")
	s.Contains(strings.Join(all, "|"), "skipped the turn: no turn is left this hand")
	kept := keptOf(out.Steps)
	s.Equal([]int{3, 3}, kept[0])
	s.Equal([]int{5, 4}, kept[1], "the keep of the second row was still made: the two best of 5, 6, 4")
}

// A row that only turns, asked again and again, is bounded: after the asks run
// out he keeps the default and the record says so.
func (s *MoverSuite) TestOnlyTurningIsBoundedAndFallsBackToTheDefaultKeep() {
	c := s.checker()
	turn := &tableplay.Move{Turn: tableplay.TurnWorst}
	mover := &scriptMover{answers: moves(turn, turn, turn, turn)}
	out, err := s.deal(s.settings(1), mover, c,
		rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{2, 6, []int{5, 6}, nil}, rollCall{1, 6, []int{6}, nil})
	s.Require().NoError(err)
	asks := mover.asksAt(tableplay.MomentRolled)
	s.GreaterOrEqual(len(asks), 2)
	s.Equal(1, countSkill(c, "guard-a", "sleight-of-hand"), "one turn only was ever left")
	var all []string
	for _, st := range movedOf(out.Steps) {
		all = append(all, st.Detail...)
	}
	s.Contains(strings.Join(all, "|"), "fell back to keeping the best two: he only turned, and the asks ran out")
	s.Equal([]int{3, 3, 3}, keptOf(out.Steps)[0], "the default keep of the dice after the turn")
}

// Each refused move is refused by its reason before anything of it is made: no
// roll goes through the Checker and no step is written.
func (s *MoverSuite) TestARefusedMoveIsRefusedByItsReasonAndMakesNothing() {
	good := keep(tableplay.KeepRule{Best: 1})
	c := s.checker()
	_, err := s.dealStream(s.settings(0), &scriptMover{answers: moves(good)}, c)
	s.Require().NoError(err, "positive first: a good move is made")

	for name, c2 := range map[string]struct {
		move *tableplay.Move
		want string
	}{
		"empty":        {&tableplay.Move{}, "it says nothing"},
		"turn word":    {&tableplay.Move{Turn: "best"}, `"best" is not a way to turn a die`},
		"two rules":    {keep(tableplay.KeepRule{Best: 1, BestScores: 2}), "names exactly one rule, and this names 2"},
		"no rule":      {keep(tableplay.KeepRule{}), "names exactly one rule, and this names 0"},
		"negative":     {keep(tableplay.KeepRule{Best: -1}), "counts from 1"},
		"face too big": {keep(tableplay.KeepRule{Faces: []int{7}}), "7 is not a face of a die with 6 sides"},
		"face zero":    {keep(tableplay.KeepRule{Faces: []int{0}}), "0 is not a face"},
		"no faces":     {keep(tableplay.KeepRule{Faces: []int{}}), "names no face"},
	} {
		checker := s.checker()
		_, err := s.deal(s.settings(0), &scriptMover{answers: moves(c2.move)}, checker,
			rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil})
		s.Require().ErrorIs(err, tableplay.ErrBadMove, name)
		s.Contains(err.Error(), c2.want, name)
		s.Equal(0, checker.calls(), "%s: nothing rolled through the Checker", name)
	}
}

// A Mover's own error ends the verb, wrapped, and a nil Checker with a move
// that needs one is ErrNilInput.
func (s *MoverSuite) TestAMoverErrorEndsTheVerbAndANeededCheckerIsRequired() {
	boom := errors.New("boom")
	_, err := s.deal(s.settings(0), &scriptMover{err: boom}, s.checker(), rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil})
	s.Require().ErrorIs(err, boom)
	s.Contains(err.Error(), "guard guard-a is asked what he does")

	m := &scriptMover{answers: map[tableplay.Moment][]*tableplay.Move{tableplay.MomentDealt: {{Watch: yes()}}}}
	_, err = s.deal(s.settings(0), m, nil, rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	s.Contains(err.Error(), "guard-a watches, and no Checker was given")
}

// What is asked is deterministic: the same script of dice gives the same hand
// and the same asks, in the same order.
func (s *MoverSuite) TestTheAsksComeInAFixedOrder() {
	run := func() ([]string, string) {
		mover := &scriptMover{answers: moves(&tableplay.Move{Turn: tableplay.TurnWorst}, keep(tableplay.KeepRule{Best: 5}))}
		out, err := s.deal(s.settings(2), mover, s.checker(), rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil})
		s.Require().NoError(err)
		var order []string
		for _, a := range mover.asks {
			order = append(order, a.Member+":"+string(a.Moment))
		}

		return order, marshal(s.T(), out.Steps)
	}
	first, steps := run()
	second, again := run()
	s.Equal(first, second)
	s.JSONEq(steps, again)
	s.True(slices.Index(first, "guard-a:dealt") < slices.Index(first, "guard-a:rolled"), "dealt before rolled")
}

func (s *MoverSuite) TestAMovedStepSavesAsRecordOnlyDataWithItsDetail() {
	m := &scriptMover{answers: map[tableplay.Moment][]*tableplay.Move{tableplay.MomentDealt: {{Watch: no()}}}}
	out, err := s.dealStream(s.settings(0), m, s.checker())
	s.Require().NoError(err)
	raw, err := json.Marshal(movedOf(out.Steps)[0])
	s.Require().NoError(err)
	s.JSONEq(`{"kind":"moved","seat":"guard-a","moment":"dealt","detail":["does not watch"],"view":`+viewOf(s.T(), movedOf(out.Steps)[0])+`}`, string(raw))
}

func viewOf(t *testing.T, st tableplay.Step) string {
	t.Helper()
	raw, err := json.Marshal(st.View)
	if err != nil {
		t.Fatal(err)
	}

	return string(raw)
}

// A move that decides the watch replaces the way's own: a way that always
// watches does not watch when his machine says no, and does not watch twice
// when it says yes.
func (s *MoverSuite) TestADealtMoveReplacesTheWaysOwnWatch() {
	settings := func() tableplay.Settings {
		x := s.settings(0)
		x.Game.Ways = map[tableplay.Way]tableplay.WayDef{"eyes": {Keep: tableplay.WayBestTwo, Watch: &tableplay.WatchDef{Always: true}}}

		return x
	}
	c := s.checker()
	_, err := s.dealStream(settings(), &scriptMover{way: "eyes"}, c)
	s.Require().NoError(err)
	s.Equal(1, countSkill(c, "guard-a", "perception"), "positive first: with no answer, the way watches as ever")

	c = s.checker()
	m := &scriptMover{way: "eyes", answers: map[tableplay.Moment][]*tableplay.Move{tableplay.MomentDealt: {{Watch: no()}}}}
	_, err = s.dealStream(settings(), m, c)
	s.Require().NoError(err)
	s.Equal(0, countSkill(c, "guard-a", "perception"), "his machine said no")

	c = s.checker()
	m = &scriptMover{way: "eyes", answers: map[tableplay.Moment][]*tableplay.Move{tableplay.MomentDealt: {{Watch: yes()}}}}
	_, err = s.dealStream(settings(), m, c)
	s.Require().NoError(err)
	s.Equal(1, countSkill(c, "guard-a", "perception"), "his machine said yes: he watches once")
}

// turns_left says what he can still do: the cheat's own count less those made,
// the dice when the table puts no limit, and none where the table allows none.
func (s *MoverSuite) TestTurnsLeftIsWhatHeCanStillDo() {
	left := func(settings tableplay.Settings) int {
		m := &scriptMover{answers: moves(keep(tableplay.KeepRule{Best: 5}))}
		_, err := s.dealStream(settings, m, s.checker())
		s.Require().NoError(err)

		return m.asksAt(tableplay.MomentRolled)[0].Numbers[tableplay.NumberTurnsLeft]
	}
	s.Equal(3, left(s.settings(3)), "positive first: three uses a hand")
	s.Equal(5, left(s.settings(0)), "no limit: as many as there are dice")
	none := s.settings(3)
	none.Cheats = nil
	s.Equal(0, left(none), "the table allows no turn")
}

// A move that answers a roll replaces the way's own turn: a way that turns
// does not turn when his machine only keeps.
func (s *MoverSuite) TestAMoveOnARollReplacesTheWaysOwnTurn() {
	settings := func() tableplay.Settings {
		x := s.settings(0)
		x.Game.Ways = map[tableplay.Way]tableplay.WayDef{"sly": {Keep: tableplay.WayBestTwo, Turn: tableplay.TurnWorst}}

		return x
	}
	c := s.checker()
	c.totals["guard-b|sleight-of-hand"] = []int{12, 12, 12}
	_, err := s.dealStream(settings(), &scriptMover{way: "sly"}, c)
	s.Require().NoError(err)
	s.Positive(countSkill(c, "guard-a", "sleight-of-hand"), "positive first: with no answer, the way turns as ever")

	c = s.checker()
	c.totals["guard-b|sleight-of-hand"] = []int{12, 12, 12}
	m := &scriptMover{way: "sly", answers: moves(keep(tableplay.KeepRule{BestScores: 2}), keep(tableplay.KeepRule{BestScores: 2}),
		keep(tableplay.KeepRule{BestScores: 2}), keep(tableplay.KeepRule{BestScores: 2}))}
	_, err = s.dealStream(settings(), m, c)
	s.Require().NoError(err)
	s.Equal(0, countSkill(c, "guard-a", "sleight-of-hand"), "his machine only kept: the way's turn did not also run")
}
