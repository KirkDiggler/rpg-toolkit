// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// TableSenderSuite is the table as a sender (rpg-project#1583, S6a): a guard
// is told what a player in his seat would be told, and the table carries out
// his answer by its own rules. Played on the mess hall (Lady's Favor, low
// wins, face 3 scores 0), two guards, scripted dice and a scripted checker.
type TableSenderSuite struct{ suite.Suite }

func TestTableSenderSuite(t *testing.T) { suite.Run(t, new(TableSenderSuite)) }

func (s *TableSenderSuite) settings(mut func(*tableplay.Settings)) tableplay.Settings {
	settings := messHall()
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn"}}
	settings.Cheats = []string{"Palm"}
	if mut != nil {
		mut(&settings)
	}

	return settings
}

func (s *TableSenderSuite) checker() *fakeChecker {
	c := newChecker(s.T())
	c.totals["guard-a|perception"] = []int{14}
	c.totals["guard-a|sleight-of-hand"] = []int{12, 12, 12}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		c.passive[m] = 5
	}

	return c
}

// deal deals ana in against two guards; guard-a rolls first in the script
// given, guard-b then rolls all threes and is done.
func (s *TableSenderSuite) deal(settings tableplay.Settings, t tableplay.Teller, c tableplay.Checker, aRolls []rollCall, roller tableplay.Roller) (*tableplay.DealOutput, error) {
	if roller == nil {
		calls := append(append([]rollCall{}, aRolls...), rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil})
		roller = newRoller(s.T(), calls...)
	}

	return playedDeal(ctx(), &tableplay.DealInput{
		Data: newTable(s.T(), settings, "ana"), Member: "ana", Host: tableplay.HostOf(c, doorFor(newTable(s.T(), settings, "ana"), map[string]int{"ana": 1000}), nil), Roller: roller, Teller: t,
	})
}

// bestTwoRoll is guard-a's first roll of [3 3 5 1 6] and the roll that finishes
// his hand when he keeps the best two (the 3s and the 1).
func bestTwoRoll() []rollCall {
	return []rollCall{{5, 6, []int{3, 3, 5, 1, 6}, nil}, {2, 6, []int{3, 3}, nil}}
}

// threesRoll is the same first roll for a guard who keeps only the 3s.
func threesRoll() []rollCall {
	return []rollCall{{5, 6, []int{3, 3, 5, 1, 6}, nil}, {3, 6, []int{3, 3, 3}, nil}}
}

func (s *TableSenderSuite) TestAGuardWatchesWhenHisAnswerToTheDealSaysSo() {
	c := s.checker()
	out, err := s.deal(s.settings(nil), answering("guard-a", tableplay.MomentDealt, `{"watch":true}`), c,
		bestTwoRoll(), nil)
	s.Require().NoError(err)
	watched := stepsOf(out.Steps, tableplay.StepWatched)
	s.Require().Len(watched, 1, "positive first: his answer says so")
	s.Equal("guard-a", watched[0].Seat)
	s.True(watched[0].RecordOnly, "the table is told nothing of which guards watch")
	s.Equal(14, watchOf(s.T(), out.Data, "guard-a"))

	c = s.checker()
	out, err = s.deal(s.settings(nil), &scriptTeller{}, c, bestTwoRoll(), nil)
	s.Require().NoError(err)
	s.Empty(stepsOf(out.Steps, tableplay.StepWatched), "no answer: he does not watch")
	s.Empty(c.asks, "and the checker was never asked")
}

func (s *TableSenderSuite) TestAGuardKeepsByHisAnswerToHisRoll() {
	t := answering("guard-a", tableplay.MomentRolled, `{"keep":{"faces":[3]}}`)
	out, err := s.deal(s.settings(nil), t, s.checker(), threesRoll(), nil)
	s.Require().NoError(err)
	kept := stepsOf(out.Steps, tableplay.StepKept)
	s.Require().NotEmpty(kept)
	s.Equal([]int{3, 3}, kept[0].Faces, "every die showing 3, and no other")

	told := t.tellingsOf("guard-a", tableplay.MomentRolled)
	s.Require().NotEmpty(told)
	first := told[0]
	s.True(first.Asks)
	s.Equal(2, first.Numbers["cup.3"], "S24b: `cup.<face>` counts his dice in the cup, no other place")
	s.Equal(1, first.Numbers["cup.1"])
	s.Equal(0, first.Numbers["cup.2"])
	s.Zero(first.Numbers["showing.3"], "none of them is showing yet")
	s.Equal(5, first.Numbers["dice_left"])
	s.Equal(0, first.Numbers["kept"])
	s.Equal(1, first.Numbers["roll"])
	s.Equal(0, first.Numbers["best_showing"], "face 3 scores 0, the best score in a game that is won low")
	s.Equal("mess-hall-table", first.Table)
	s.Empty(first.About)
	s.Equal(2, told[1].Numbers["roll"], "the second roll of his hand")
	s.Equal(2, told[1].Numbers["kept"])
	s.Equal(3, told[1].Numbers["dice_left"])
}

// The rolled step is told to him alone, and no view of anyone else holds his
// unshown faces until he shows them.
func (s *TableSenderSuite) TestHisRollIsToldToHimAlone() {
	out, err := s.deal(s.settings(nil), &scriptTeller{}, s.checker(), bestTwoRoll(), nil)
	s.Require().NoError(err)
	rolled := stepsOf(out.Steps, tableplay.StepRolled)[0]
	s.Equal([]string{"guard-a"}, rolled.Told)
	shownAt := indexOfKind(kindsOf(out.Steps), tableplay.StepShown)
	for i, st := range out.Steps[:shownAt] {
		if st.View.Hand == nil || (len(st.Told) == 1 && st.Told[0] == "guard-a") {
			continue
		}
		for _, seat := range st.View.Hand.Seats {
			if seat.Member == "guard-a" && st.Kind != tableplay.StepRolled {
				s.Nil(seat.Rolled, "step %d (%s) of everyone else holds none of his unshown faces", i, st.Kind)
			}
		}
	}
}

func (s *TableSenderSuite) TestATurnIsClosedWithNoUsesLeft() {
	limit := func(n int) func(*tableplay.Settings) {
		return func(x *tableplay.Settings) { x.Game.Cheats[0].UsesPerHand = n }
	}
	turn := answering("guard-a", tableplay.MomentRolled, `{"make":{"Palm":{"pick":"highest","to":[3]}}}`).reading(honestAnswer)
	_, err := s.deal(s.settings(limit(1)), turn, s.checker(), turnedRoll(), nil)
	s.Require().NoError(err)
	told := turn.tellingsOf("guard-a", tableplay.MomentRolled)
	s.Require().NotEmpty(told)
	s.True(open(told[0], json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`)), "positive first: with a use left a turn is open")
	s.True(open(told[0], json.RawMessage(`{"keep":{"best":1}}`)), "a keep is open")
	s.True(open(told[0], json.RawMessage(`{"watch":true}`)), "a watch is open")
	s.Equal(1, told[0].Numbers["Palm-uses"])
	s.Equal(0, told[1].Numbers["Palm-uses"], "after the one turn none is left")
	s.True(told[1].Asks)
	s.False(open(told[1], json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`)), "spent: a turn is closed")
	s.True(open(told[1], json.RawMessage(`{"keep":{"best":1}}`)))
	s.False(open(told[1], json.RawMessage(`{`)), "bytes it cannot read are closed")

}

// Having no turn left is an ordinary state of a hand, not an illegal answer: a
// row that asks for a turn he cannot make is carried out without it.
func (s *TableSenderSuite) TestATurnWithNoneLeftIsSkippedAtTheRollAndTheVerbSucceeds() {
	noTurnAllowed := func(x *tableplay.Settings) { x.Cheats = nil }

	// turn and keep: the keep is applied, the skip recorded.
	out, err := s.deal(s.settings(noTurnAllowed), answering("guard-a", tableplay.MomentRolled, slyAnswer), s.checker(),
		[]rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}, {2, 6, []int{3, 3}, nil}}, nil)
	s.Require().NoError(err)
	moves := recordedMoves(out.Steps)
	s.Equal([]string{"skipped Palm: the table allows no Palm", "kept"}, moves[0])
	s.Empty(stepsOf(out.Steps, tableplay.StepTurned))
	s.Equal([]int{3, 3, 2}, stepsOf(out.Steps, tableplay.StepKept)[0].Faces, "the careful keep of the faces as rolled")

	// a turn used up in the hand: the second ask's turn is skipped, then the default keep.
	limit := func(x *tableplay.Settings) { x.Game.Cheats[0].UsesPerHand = 1 }
	out, err = s.deal(s.settings(limit), answering("guard-a", tableplay.MomentRolled, `{"make":{"Palm":{"pick":"highest","to":[3]}}}`), s.checker(),
		[]rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}, {2, 6, []int{3, 3}, nil}}, nil)
	s.Require().NoError(err, "a guard's row never fails the player's verb for what happens in ordinary play")
	moves = recordedMoves(out.Steps)
	s.Equal([]string{"made Palm on his highest die"}, moves[0])
	s.Equal([]string{"skipped Palm: no turn is left this hand"}, moves[1])
	s.Equal([]string{"fell back to keeping the best two: he kept nothing and made no turn"}, moves[2])
	s.Len(stepsOf(out.Steps, tableplay.StepTurned), 1)
}

// An answer illegal for the game itself still fails the verb, loudly, with the
// caller's data untouched: it can only arrive if the site check was bypassed.
func (s *TableSenderSuite) TestAnAnswerIllegalForTheGameFailsTheVerbAtTheRoll() {
	data := newTable(s.T(), s.settings(nil), "ana")
	before := marshal(s.T(), data)
	for name, answer := range map[string]string{
		"a face the die lacks": `{"keep":{"faces":[7]}}`,
		"a count out of range": `{"keep":{"best":9}}`,
		"bytes it cannot read": `{"keep"`,
	} {
		s.Run(name, func() {
			out, err := playedDeal(ctx(), &tableplay.DealInput{
				Data: data, Member: "ana", Host: tableplay.HostOf(s.checker(), doorFor(data, map[string]int{"ana": 1000}), nil), Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}),
				Teller: answering("guard-a", tableplay.MomentRolled, answer),
			})
			s.Require().ErrorIs(err, tableplay.ErrBadAnswer)
			s.Nil(out)
			s.Equal(before, marshal(s.T(), data))
		})
	}
}

func (s *TableSenderSuite) TestAnAnswerTheTableCannotReadEndsTheVerbBeforeAnyRoll() {
	for name, answer := range map[string]string{
		"not JSON":        `{`,
		"says nothing":    `{}`,
		"an unknown key":  `{"hold":true}`,
		"a bad turn word": `{"turn":"best"}`,
		"two keep rules":  `{"keep":{"best":1,"faces":[3]}}`,
		"a face off die":  `{"keep":{"faces":[9]}}`,
	} {
		s.Run(name, func() {
			r := &countingRoller{}
			data := newTable(s.T(), s.settings(nil), "ana")
			before := marshal(s.T(), data)
			out, err := playedDeal(ctx(), &tableplay.DealInput{
				Data: data, Member: "ana", Host: tableplay.HostOf(s.checker(), doorFor(data, map[string]int{"ana": 1000}), nil), Roller: r,
				Teller: answering("guard-a", tableplay.MomentDealt, answer),
			})
			s.Require().ErrorIs(err, tableplay.ErrBadAnswer)
			s.Nil(out)
			s.Zero(r.calls, "his answer to the deal is judged before any die is rolled")
			s.Equal(before, marshal(s.T(), data))
		})
	}

	// a good answer to the same telling is carried out: the refusal above is
	// the answer's reason, not the table's.
	r := &countingRoller{}
	_, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: newTable(s.T(), s.settings(nil), "ana"), Member: "ana", Host: tableplay.HostOf(s.checker(), doorFor(newTable(s.T(), s.settings(nil), "ana"), map[string]int{"ana": 1000}), nil), Roller: r,
		Teller: answering("guard-a", tableplay.MomentDealt, `{"watch":true}`),
	})
	s.Require().NoError(err)
	s.Positive(r.calls)
}

func (s *TableSenderSuite) scene(passive map[string]int) (tableplay.SittingData, *fakeChecker) {
	w := &WatchSuite{}
	w.SetT(s.T())
	data, c := w.scene([]string{"ana", "bo"}, nil)
	for m, v := range passive {
		c.passive[m] = v
	}

	return data, c
}

func (s *TableSenderSuite) TestACatchIsToldToTheGuardWhoCaughtNamingTheTurner() {
	data, c := s.scene(map[string]int{"guard-a": 13})
	t := &scriptTeller{}
	_, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Index: 0, Face: 3, Teller: t})
	s.Require().NoError(err)
	caught := t.tellingsOf("guard-a", tableplay.MomentCaught)
	s.Require().Len(caught, 1, "positive first: a guard in Holders is told")
	s.Equal("ana", caught[0].About, "naming the turner")
	s.False(caught[0].Asks)
	s.Empty(t.tellingsOf("guard-b", tableplay.MomentCaught), "a guard whose score did not beat it is told nothing")
	s.Len(t.tellings, 1)
}

func (s *TableSenderSuite) TestACatchTellsAGuardNothingAboutAnotherSeatsCup() {
	data, c := s.scene(map[string]int{"guard-a": 13})
	t := &scriptTeller{}
	_, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Index: 0, Face: 3, Teller: t})
	s.Require().NoError(err)
	caught := t.tellingsOf("guard-a", tableplay.MomentCaught)
	s.Require().Len(caught, 1)
	for name, value := range caught[0].Numbers {
		if strings.HasPrefix(name, "showing.") || strings.HasPrefix(name, "cup.") {
			s.Zero(value, "%s: ana's cupped dice are not his to count", name)
		}
	}
	s.Zero(caught[0].Numbers["best_showing"])
	s.Equal(5, caught[0].Numbers["kept"], "what he counts is his own: he kept all five")
	s.Equal(20, caught[0].Numbers["stake"])
	s.Positive(caught[0].Numbers["pot"])
	s.Equal(tableplay.NoticesFor(data.Settings.Game),
		sortedKeys(caught[0].Numbers), "exactly the exported names, nothing of another seat")
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)

	return out
}

func (s *TableSenderSuite) TestSomeoneSatDownIsToldToEveryGuardSeated() {
	data := newTable(s.T(), s.settings(nil), "ana")
	t := &scriptTeller{}
	out, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Teller: t})
	s.Require().NoError(err)
	s.Require().Len(out.Steps, 1)
	for _, guard := range []string{"guard-a", "guard-b"} {
		told := t.tellingsOf(guard, tableplay.MomentSat)
		s.Require().Len(told, 1, guard)
		s.Equal("bo", told[0].About)
		s.False(told[0].Asks)
	}
	s.Empty(t.tellingsOf("ana", tableplay.MomentSat), "a player is told by the step, not by a telling")
	s.Len(t.tellings, 2)

	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Teller: t})
	s.Require().ErrorIs(err, tableplay.ErrAlreadySeated)
	s.Len(t.tellings, 2, "a refused sit tells nobody")

	failing := &scriptTeller{err: fmt.Errorf("the machine is gone")}
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Teller: failing})
	s.Require().ErrorContains(err, "the machine is gone")
}

// ---- the turn loop -----------------------------------------------------------

// perAsk is a teller whose guard-a answers the rolled telling from a list, one
// per ask, and nothing after it.
// open is whether an answer is open at a telling, from the numbers it handed.
func open(in tableplay.Telling, answer json.RawMessage) bool {
	return tableplay.AnswerOpen(answer, in.Numbers)
}

func perAsk(answers ...string) *scriptTeller {
	return &scriptTeller{answers: map[string]map[tableplay.Moment][]string{"guard-a": {tableplay.MomentRolled: answers}}}
}

func recordedMoves(steps []tableplay.Step) [][]string {
	var out [][]string
	for _, st := range stepsOf(steps, tableplay.StepMoved) {
		out = append(out, st.Detail)
	}

	return out
}

func (s *TableSenderSuite) TestATurnOnlyAnswerIsMadeAndHeIsAskedAgainWithFreshNumbers() {
	limit := func(x *tableplay.Settings) { x.Game.Cheats[0].UsesPerHand = 2 }
	t := perAsk(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`, `{"keep":{"best":1}}`)
	out, err := s.deal(s.settings(limit), t, s.checker(),
		[]rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}, {4, 6, []int{3, 3, 3, 3}, nil}}, nil)
	s.Require().NoError(err)
	told := t.tellingsOf("guard-a", tableplay.MomentRolled)
	s.Require().GreaterOrEqual(len(told), 2)
	s.Equal(1, told[0].Numbers["cup.6"], "the first ask sees the 6")
	s.Equal(0, told[1].Numbers["cup.6"], "the second sees it turned: fresh numbers")
	s.Equal(3, told[1].Numbers["cup.3"])
	s.Equal(2, told[0].Numbers["Palm-uses"])
	s.Equal(1, told[1].Numbers["Palm-uses"])
	s.Equal(1, told[0].Numbers["roll"])
	s.Equal(1, told[1].Numbers["roll"], "still the first roll of his hand")
	s.Len(stepsOf(out.Steps, tableplay.StepTurned), 1)
	kept := stepsOf(out.Steps, tableplay.StepKept)
	s.Equal([]int{3}, kept[0].Faces, "best 1: the one best die, after the turn")
	s.Equal([][]string{{"made Palm on his highest die"}, {"kept"}}, recordedMoves(out.Steps)[:2])
}

func (s *TableSenderSuite) TestAnUnmakeableTurnIsSkippedAndRecordedAndTheKeepIsStillMade() {
	t := answering("guard-a", tableplay.MomentRolled, `{"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"faces":[3]}}`)
	c := s.checker()
	out, err := s.deal(s.settings(nil), t, c, []rollCall{{5, 6, []int{3, 3, 3, 3, 3}, nil}}, nil)
	s.Require().NoError(err)
	s.Empty(stepsOf(out.Steps, tableplay.StepTurned))
	s.Zero(countSkill(c, "guard-a", "sleight-of-hand"))
	s.Equal([]string{"skipped Palm: no die is worth turning", "kept"}, recordedMoves(out.Steps)[0],
		"the reason is recorded, the keep still made")
	s.Equal([]int{3, 3, 3, 3, 3}, stepsOf(out.Steps, tableplay.StepKept)[0].Faces)
}

func (s *TableSenderSuite) TestATurnThatCannotBeMadeAndNoKeepFallsBackAndSaysSo() {
	t := perAsk(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`)
	out, err := s.deal(s.settings(nil), t, s.checker(), []rollCall{{5, 6, []int{3, 3, 3, 3, 3}, nil}}, nil)
	s.Require().NoError(err)
	moves := recordedMoves(out.Steps)
	s.Require().Len(moves, 2)
	s.Equal([]string{"skipped Palm: no die is worth turning"}, moves[0])
	s.Equal([]string{"fell back to keeping the best two: he kept nothing and made no turn"}, moves[1])
	s.Equal([]int{3, 3, 3, 3, 3}, stepsOf(out.Steps, tableplay.StepKept)[0].Faces, "best-two keeps what it always has")
	s.Len(t.tellingsOf("guard-a", tableplay.MomentRolled), 1, "no ask is wasted on an answer that cannot change anything")
}

func (s *TableSenderSuite) TestNoAnswerAfterATurnFallsBackAndSaysSo() {
	limit := func(x *tableplay.Settings) { x.Game.Cheats[0].UsesPerHand = 2 }
	t := perAsk(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`)
	out, err := s.deal(s.settings(limit), t, s.checker(),
		[]rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}, {2, 6, []int{3, 3}, nil}}, nil)
	s.Require().NoError(err)
	moves := recordedMoves(out.Steps)
	s.Require().GreaterOrEqual(len(moves), 2)
	s.Equal([]string{"made Palm on his highest die"}, moves[0])
	s.Equal([]string{"fell back to keeping the best two: no answer after a turn"}, moves[1])
	s.Equal([]int{3, 3, 3}, stepsOf(out.Steps, tableplay.StepKept)[0].Faces, "best two of the turned faces")
}

// No answer to the first ask is today's play and leaves no record of a fall
// back: the story is the story every guard has always told.
func (s *TableSenderSuite) TestNoAnswerAtAllRecordsNothing() {
	out, err := s.deal(s.settings(nil), &scriptTeller{}, s.checker(), bestTwoRoll(), nil)
	s.Require().NoError(err)
	s.Empty(stepsOf(out.Steps, tableplay.StepMoved))
}

// ---- the order of draws ------------------------------------------------------

type orderLog struct{ events []string }

type loggedTeller struct {
	log   *orderLog
	inner tableplay.Teller
}

func (l loggedTeller) Tell(ctx context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	l.log.events = append(l.log.events, "tell:"+in.Member+":"+string(in.Moment))

	return l.inner.Tell(ctx, in)
}

type loggedDice struct {
	log   *orderLog
	inner tableplay.Roller
}

func (l loggedDice) RollN(ctx context.Context, count, size int) ([]int, error) {
	l.log.events = append(l.log.events, fmt.Sprintf("roll:%d", count))

	return l.inner.RollN(ctx, count, size)
}

type loggedChecker struct {
	log   *orderLog
	inner tableplay.Checker
}

func (l loggedChecker) RollSkill(ctx context.Context, in *tableplay.SkillAsk) (*tableplay.Score, error) {
	l.log.events = append(l.log.events, "skill:"+in.Member+":"+in.Skill)

	return l.inner.RollSkill(ctx, in)
}

func (l loggedChecker) Worsen(ctx context.Context, in *tableplay.WorsenAsk) (*tableplay.Score, error) {
	return l.inner.Worsen(ctx, in)
}

func (l loggedChecker) Passive(ctx context.Context, member string) (int, error) {
	l.log.events = append(l.log.events, "passive:"+member)

	return l.inner.Passive(ctx, member)
}

// The order is fixed: each guard is told the deal, he is told he is dealt in, he
// is told the turn is his, the table rolls, he is told his roll, his answer's
// skill rolls follow, he is told again after a turn, and told the turn is his
// before his next roll.
func (s *TableSenderSuite) TestTheOrderOfDrawsIsFixed() {
	log := &orderLog{}
	teller := loggedTeller{log, perAsk(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`, `{"keep":{"best":1}}`).and("guard-a", tableplay.MomentDealt, `{"watch":true}`)}
	calls := []rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}, {4, 6, []int{3, 3, 3, 3}, nil}, {5, 6, []int{3, 3, 3, 3, 3}, nil}}
	_, err := s.deal(s.settings(nil), teller, loggedChecker{log, s.checker()}, nil,
		loggedDice{log, newRoller(s.T(), calls...)})
	s.Require().NoError(err)
	s.Equal([]string{
		"tell:guard-a:dealing", "tell:guard-b:dealing",
		"tell:guard-a:dealt", "skill:guard-a:perception",
		"tell:guard-a:turn", "roll:5", "tell:guard-a:rolled",
		"skill:guard-a:sleight-of-hand", "passive:guard-b", "passive:ana",
		"tell:guard-a:rolled",
		"tell:guard-a:turn", "roll:4",
	}, log.events[:13])
}

// An answer to a telling that does not ask is ignored: nothing is carried out
// and nothing is refused, even bytes the table could not read.
func (s *TableSenderSuite) TestAnAnswerToATellingThatDoesNotAskIsIgnored() {
	data, c := s.scene(map[string]int{"guard-a": 13})
	t := answering("guard-a", tableplay.MomentCaught, `{`).and("guard-a", tableplay.MomentSat, `{"watch":true}`)
	out, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Index: 0, Face: 3, Teller: t})
	s.Require().NoError(err)
	s.Require().Len(t.tellingsOf("guard-a", tableplay.MomentCaught), 1, "positive first: he was told, and answered")
	s.Empty(stepsOf(out.Steps, tableplay.StepWatched))
	s.Empty(stepsOf(out.Steps, tableplay.StepMoved))

	sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "cy", Teller: t})
	s.Require().NoError(err)
	s.Require().Len(t.tellingsOf("guard-a", tableplay.MomentSat), 1)
	s.Len(sat.Steps, 1, "a sat step and nothing the answer made")
	s.Empty(sat.Data.WatchRolls)
}

// With no limit on turns, an answer that only ever turns still ends: each turn
// improves a die, and when none can be improved he falls back.
func (s *TableSenderSuite) TestAnAnswerThatOnlyTurnsEndsWhenNothingIsLeftToTurn() {
	c := s.checker()
	c.totals["guard-a|sleight-of-hand"] = []int{12, 12, 12, 12, 12}
	t := answering("guard-a", tableplay.MomentRolled, `{"make":{"Palm":{"pick":"highest","to":[3]}}}`)
	out, err := s.deal(s.settings(nil), t, c, []rollCall{{5, 6, []int{6, 6, 6, 6, 6}, nil}}, nil)
	s.Require().NoError(err)
	s.Len(stepsOf(out.Steps, tableplay.StepTurned), 5, "every die was turned, once")
	s.Len(t.tellingsOf("guard-a", tableplay.MomentRolled), 6, "and asked once more, which ended it")
	moves := recordedMoves(out.Steps)
	s.Equal([]string{"fell back to keeping the best two: he kept nothing and made no turn"}, moves[len(moves)-1])
	s.Equal([]int{3, 3, 3, 3, 3}, stepsOf(out.Steps, tableplay.StepKept)[0].Faces)
}

// scene2 is scene with ana's cheat beaten by guard-a, for a test outside this suite.
func (s *TableSenderSuite) scene2(t *testing.T) (tableplay.SittingData, *fakeChecker) {
	s.SetT(t)

	return s.scene(map[string]int{"guard-a": 13})
}

// A turn, a keep or a watch in an answer to a moment that takes none is skipped
// and written in the `moved` detail, whether or not a turn is left: a guard's
// row never fails the verb of the player whose move it is.
func (s *TableSenderSuite) TestAPartThatDoesNotBelongToTheMomentIsSkippedAndRecorded() {
	const atTheDeal = "skipped the turn and the keep: nothing is rolled yet"
	noTurn := func(x *tableplay.Settings) { x.Cheats = nil }
	for name, tc := range map[string]struct {
		settings func(*tableplay.Settings)
		moment   tableplay.Moment
		answer   string
		detail   string
	}{
		"a turn at the deal, one left":  {nil, tableplay.MomentDealt, `{"make":{"Palm":{"pick":"highest","to":[3]}}}`, atTheDeal},
		"a turn at the deal, none left": {noTurn, tableplay.MomentDealt, `{"make":{"Palm":{"pick":"highest","to":[3]}}}`, atTheDeal},
		"a keep at the deal":            {nil, tableplay.MomentDealt, `{"keep":{"best":1}}`, atTheDeal},
		"a watch at the roll":           {nil, tableplay.MomentRolled, `{"watch":true,"keep":{"best_scores":2}}`, "skipped the watch: it is decided before the first roll"},
	} {
		s.Run(name, func() {
			c := s.checker()
			out, err := s.deal(s.settings(tc.settings), answering("guard-a", tc.moment, tc.answer), c, bestTwoRoll(), nil)
			s.Require().NoError(err)
			s.Empty(stepsOf(out.Steps, tableplay.StepTurned))
			s.Empty(stepsOf(out.Steps, tableplay.StepWatched))
			s.Empty(c.asks, "nothing was rolled through the checker")
			var all []string
			for _, d := range recordedMoves(out.Steps) {
				all = append(all, d...)
			}
			s.Contains(all, tc.detail)
			s.Equal([]int{3, 3, 1}, stepsOf(out.Steps, tableplay.StepKept)[0].Faces, "and he keeps the best two, as before")
		})
	}
}

// A Teller that fails ends the verb with its error, whichever moment asked,
// and the caller's data is as it was.
func (s *TableSenderSuite) TestATellerErrorEndsTheVerbAtEveryMomentThatAsks() {
	boom := fmt.Errorf("the machine is gone")
	for _, moment := range []tableplay.Moment{tableplay.MomentDealt, tableplay.MomentRolled} {
		s.Run(string(moment), func() {
			data := newTable(s.T(), s.settings(nil), "ana")
			before := marshal(s.T(), data)
			_, err := s.deal(s.settings(nil), &scriptTeller{}, s.checker(), bestTwoRoll(), nil)
			s.Require().NoError(err, "positive first: the same deal with a Teller that does not fail")

			out, err := playedDeal(ctx(), &tableplay.DealInput{
				Data: data, Member: "ana", Host: tableplay.HostOf(s.checker(), doorFor(data, map[string]int{"ana": 1000}), nil), Roller: newRoller(s.T(), bestTwoRoll()...), Teller: &scriptTeller{failAt: moment, err: boom},
			})
			s.Require().ErrorIs(err, boom)
			s.Contains(err.Error(), "guard guard-a is told "+string(moment))
			s.Nil(out)
			s.Equal(before, marshal(s.T(), data), "the caller's data is untouched")
		})
	}
}

// A verb given a Teller and no Checker is refused before anything is rolled or
// anyone is told, whichever verb.
func (s *TableSenderSuite) TestAVerbGivenATellerAndNoCheckerRollsNothing() {
	data, _ := dealtAna(s.T())
	fresh := newTable(s.T(), messHall(), "ana")
	for name, run := range map[string]func(t tableplay.Teller, c tableplay.Checker, r tableplay.Roller) error{
		"Deal": func(t tableplay.Teller, c tableplay.Checker, r tableplay.Roller) error {
			_, err := playedDeal(ctx(), &tableplay.DealInput{Data: fresh, Member: "ana", Host: hostCD(c, doorFor(fresh, map[string]int{"ana": 1000})), Roller: r, Teller: t})
			return err
		},
		"Keep": func(t tableplay.Teller, c tableplay.Checker, r tableplay.Roller) error {
			_, err := playedKeep(ctx(), &tableplay.KeepInput{Host: hostCD(c, openDoor()), Data: data, Member: "ana", Picks: keepAll(), Roller: r, Teller: t})
			return err
		},
		"Leave": func(t tableplay.Teller, c tableplay.Checker, r tableplay.Roller) error {
			_, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: hostCD(c, openDoor()), Data: data, Member: "ana", Roller: r, Teller: t})
			return err
		},
		"FoldSeat": func(t tableplay.Teller, c tableplay.Checker, r tableplay.Roller) error {
			_, err := playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Host: hostCD(c, openDoor()), Data: data, Member: "ana", Roller: r, Teller: t})
			return err
		},
		"Unseat": func(t tableplay.Teller, c tableplay.Checker, r tableplay.Roller) error {
			_, err := playedUnseat(ctx(), &tableplay.UnseatInput{Host: hostCD(c, openDoor()), Data: data, Member: "ana", Roller: r, Teller: t})
			return err
		},
	} {
		s.Run(name, func() {
			before, beforeFresh := marshal(s.T(), data), marshal(s.T(), fresh)
			teller := &scriptTeller{}
			r := &countingRoller{}
			err := run(teller, nil, r)
			s.Require().ErrorIs(err, tableplay.ErrNilInput)
			s.Contains(err.Error(), "a Teller may answer with a watch or a turn, and no Checker was given")
			s.Zero(r.calls, "no die was rolled")
			s.Empty(teller.tellings, "nobody was told")
			s.Equal(before, marshal(s.T(), data))
			s.Equal(beforeFresh, marshal(s.T(), fresh))

			s.NotErrorIs(run(&scriptTeller{}, newChecker(s.T()), &countingRoller{}), tableplay.ErrNilInput,
				"positive first: with a Checker the verb is not refused for want of one")
			s.NotErrorIs(run(nil, nil, &countingRoller{}), tableplay.ErrNilInput, "and with no Teller no Checker is needed")
		})
	}
}

// hostCD is a Host over a Door and a Checker; with no Checker it does not list a
// roll, so a verb that needs one is refused for want of it.
func hostCD(c tableplay.Checker, d tableplay.Door) tableplay.Host {
	h := newRecordingHost(tableplay.HostOf(c, d, nil))
	if c == nil {
		return h.without(tableplay.KindSkillCheck)
	}

	return h
}
