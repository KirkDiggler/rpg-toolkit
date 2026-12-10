// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type WatchSuite struct {
	suite.Suite
	// door is the Door of the last hand dealt by dealt, which holds the guards' purses.
	door *testDoor
}

func TestWatchSuite(t *testing.T) { suite.Run(t, new(WatchSuite)) }

// fakeChecker answers from a script and remembers what it was asked, so a test
// can say the checker was never called.
type fakeChecker struct {
	t       *testing.T
	totals  map[string][]int // "member|skill" -> totals, in order
	passive map[string]int
	asks    []tableplay.SkillAsk
	worsens []tableplay.WorsenAsk
	passed  []string
}

func newChecker(t *testing.T) *fakeChecker {
	return &fakeChecker{t: t, totals: map[string][]int{}, passive: map[string]int{}}
}

func (c *fakeChecker) calls() int { return len(c.asks) + len(c.worsens) + len(c.passed) }

func (c *fakeChecker) RollSkill(_ context.Context, in *tableplay.SkillAsk) (*tableplay.Score, error) {
	c.asks = append(c.asks, *in)
	key := in.Member + "|" + in.Skill
	if len(c.totals[key]) == 0 {
		c.t.Fatalf("unscripted RollSkill %s", key)
	}
	total := c.totals[key][0]
	c.totals[key] = c.totals[key][1:]
	raw, _ := json.Marshal(map[string]any{"member": in.Member, "skill": in.Skill, "imposed": len(in.Imposed), "total": total})

	return &tableplay.Score{Total: total, Roll: raw}, nil
}

func (c *fakeChecker) Worsen(_ context.Context, in *tableplay.WorsenAsk) (*tableplay.Score, error) {
	c.worsens = append(c.worsens, *in)
	raw, _ := json.Marshal(map[string]any{"worsened": true, "from": in.Score.Total})

	return &tableplay.Score{Total: in.Score.Total - 5, Roll: raw}, nil
}

func (c *fakeChecker) Passive(_ context.Context, member string) (int, error) {
	c.passed = append(c.passed, member)
	v, ok := c.passive[member]
	if !ok {
		c.t.Fatalf("unscripted Passive %s", member)
	}

	return v, nil
}

// scene is a hand with ana's roll [6 2 2 2 2] under her cup. The table allows
// the game's one cheat, "Palm". Everyone but ana scores passive 5 unless a test
// says otherwise.
func (s *WatchSuite) scene(players []string, mut func(*tableplay.Settings)) (tableplay.SittingData, *fakeChecker) {
	settings := messHall()
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn"}}
	settings.Cheats = []string{"Palm"}
	if mut != nil {
		mut(&settings)
	}
	data := newTable(s.T(), settings, players...)
	wallets := map[string]int{}
	for _, p := range players {
		wallets[p] = 100
	}
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, wallets), nil), Roller: threes{}})
	s.Require().NoError(err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: dealt.Data, Member: "ana", At: rolledAt,
		Roller: newRoller(s.T(), rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	s.Require().NoError(err)
	c := newChecker(s.T())
	c.totals["ana|sleight-of-hand"] = []int{12, 12, 12}
	c.totals["ana|perception"] = []int{14}
	c.totals["bo|perception"] = []int{15}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		c.passive[m] = 5
	}

	return rolled.Data, c
}

func (s *WatchSuite) turn(data tableplay.SittingData, c *fakeChecker) (*tableplay.TurnOutput, error) {
	return tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Index: 0, Face: 3})
}

func (s *WatchSuite) watch(data tableplay.SittingData, member string, c *fakeChecker) (*tableplay.WatchOutput, error) {
	return tableplay.Watch(ctx(), &tableplay.WatchInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: member})
}

func stepOf(steps []tableplay.Step, kind tableplay.StepKind) *tableplay.Step {
	for i := range steps {
		if steps[i].Kind == kind {
			return &steps[i]
		}
	}

	return nil
}

func (s *WatchSuite) TestWatchRollsPerceptionOnceAndKeepsIt() {
	data, c := s.scene([]string{"ana", "bo"}, nil)

	out, err := s.watch(data, "bo", c)
	s.Require().NoError(err)

	s.Equal(15, watchOf(s.T(), out.Data, "bo"))
	s.NotEmpty(out.Data.WatchRolls["bo"])
	s.Require().Len(c.asks, 1)
	s.Equal("bo", c.asks[0].Member)
	s.Equal("perception", c.asks[0].Skill)
	s.Empty(c.asks[0].Imposed, "a straight watch")
	s.Require().Len(out.Steps, 1)
	st := out.Steps[0]
	s.Equal(tableplay.StepWatched, st.Kind)
	s.Equal("bo", st.Seat)
	s.Equal(15, st.Total)
	s.Equal([]string{"bo"}, st.Told)
	s.NotEmpty(st.Roll)
}

func (s *WatchSuite) TestASecondWatchIsRefusedAndRollsNothing() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	first, err := s.watch(data, "bo", c)
	s.Require().NoError(err, "the first watch is taken")
	calls := c.calls()
	before := marshal(s.T(), first.Data)

	out, err := s.watch(first.Data, "bo", c)
	s.Require().ErrorIs(err, tableplay.ErrAlreadyWatching)
	s.Nil(out)
	s.Equal(calls, c.calls())
	s.Equal(before, marshal(s.T(), first.Data))
}

func (s *WatchSuite) TestWatchRefusals() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	_, err := s.watch(data, "guard-a", c)
	s.Require().ErrorIs(err, tableplay.ErrGuardSeat)
	_, err = s.watch(data, "zed", c)
	s.Require().ErrorIs(err, tableplay.ErrNotSeated)
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	s.Require().NoError(err)
	_, err = s.watch(late.Data, "cy", c)
	s.Require().ErrorIs(err, tableplay.ErrNotSeated, "cy sat after the deal and is not in the hand")
	// Before the first deal a seated player marks his watch for the first hand
	// (rpg-project#1664; this was ErrNoHand): it rolls nothing.
	between := newTable(s.T(), messHall(), "ana")
	_, err = s.watch(between, "ana", c)
	s.Require().NoError(err)
	_, err = s.watch(between, "zed", c)
	s.Require().ErrorIs(err, tableplay.ErrNotSeated, "and a stranger is still refused by name")
	_, err = tableplay.Watch(ctx(), &tableplay.WatchInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo"})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Watch(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	s.Zero(c.calls(), "every refusal comes before any roll")
}

func (s *WatchSuite) TestTurnSetsTheFaceUnderTheCup() {
	data, c := s.scene([]string{"ana", "bo"}, nil)

	out, err := s.turn(data, c)
	s.Require().NoError(err)

	whole, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.Equal([]int{3, 2, 2, 2, 2}, whole.Hand.Seats[2].Rolled)
	s.Equal(1, madeOf(s.T(), out.Data, "ana"))
	s.NotNil(out.Data.Cup, "the roll is still under the cup")
}

func (s *WatchSuite) TestTurnIsToldOnlyToTheTurner() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	hers := story(out.Steps, "ana")
	turned := stepOf(hers, tableplay.StepTurned)
	s.Require().NotNil(turned)
	s.Equal(6, turned.From)
	s.Equal(3, turned.To)
	s.NotEmpty(turned.Roll)
	s.Equal([]int{3, 2, 2, 2, 2}, turned.View.Hand.Seats[2].Rolled, "the turner sees her own turned face")

	for _, other := range []string{"bo", "guard-a"} {
		mine := story(out.Steps, other)
		s.Nil(stepOf(mine, tableplay.StepTurned), other)
		for _, st := range mine {
			s.Nil(st.View.Hand.Seats[2].Rolled, "%s sees no face under the cup", other)
		}
	}
}

func (s *WatchSuite) TestTheShownRollCarriesTheTurnedFace() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "ana", At: rolledAt})
	s.Require().NoError(err)
	s.Equal([]int{3, 2, 2, 2, 2}, shown.Steps[0].Faces)
}

func (s *WatchSuite) TestTheCompareIsRecordOnly() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Require().NotNil(compared)
	s.True(compared.RecordOnly)
	s.Empty(compared.Told)
	s.Equal(12, compared.Total)
	s.Equal("ana", compared.Seat)
	s.Len(compared.Scores, 3, "every other seat, guards included")
	for _, m := range []string{"ana", "bo", "guard-a", "guard-b"} {
		s.Nil(stepOf(story(out.Steps, m), tableplay.StepCompared), m)
	}
}

func (s *WatchSuite) TestAWatcherIsScoredByTheirRoll() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "bo", c)
	s.Require().NoError(err)

	out, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Contains(compared.Scores, tableplay.SeatScore{Member: "bo", Score: 15, Source: "watch"})
	s.Contains(compared.Beaten, "bo", "15 beats 12")
	s.NotContains(c.passed, "bo", "a watcher's passive is never asked")
}

func (s *WatchSuite) TestANonWatcherIsScoredByPassivePerception() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13

	out, err := s.turn(data, c)
	s.Require().NoError(err)
	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Contains(compared.Scores, tableplay.SeatScore{Member: "bo", Score: 13, Source: "passive"})
	s.Contains(c.passed, "bo")
	s.Contains(compared.Beaten, "bo")
}

func (s *WatchSuite) TestATieGoesToTheCheater() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)
	s.Contains(stepOf(out.Steps, tableplay.StepCompared).Beaten, "bo", "13 beats a cheat of 12")

	data, c = s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 12
	out, err = s.turn(data, c)
	s.Require().NoError(err)
	s.NotContains(stepOf(out.Steps, tableplay.StepCompared).Beaten, "bo", "12 only meets a cheat of 12")
}

func (s *WatchSuite) TestTheCheatRollIsAtDisadvantageWhenWatching() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	_, err := s.turn(data, c)
	s.Require().NoError(err)
	s.Require().Len(c.asks, 1)
	s.Empty(c.asks[0].Imposed, "a turn alone is straight")

	data, c = s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "ana", c)
	s.Require().NoError(err)
	_, err = s.turn(watched.Data, c)
	s.Require().NoError(err)
	cheat := c.asks[1]
	s.Equal("sleight-of-hand", cheat.Skill)
	s.Require().Len(cheat.Imposed, 1)
	s.Equal("Watching and cheating at once", cheat.Imposed[0].Name)
	s.Equal("ana", cheat.Imposed[0].Entity)
}

func (s *WatchSuite) TestTurnThenWatchMakesTheWatchAtDisadvantage() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	turned, err := s.turn(data, c)
	s.Require().NoError(err)
	s.Empty(c.asks[0].Imposed)

	_, err = s.watch(turned.Data, "ana", c)
	s.Require().NoError(err)
	watch := c.asks[1]
	s.Equal("perception", watch.Skill)
	s.Require().Len(watch.Imposed, 1)
	s.Equal("Watching and cheating at once", watch.Imposed[0].Name)
	s.Empty(c.worsens, "the watch is made worse in the roll, not re-made")
}

func (s *WatchSuite) TestWatchThenTurnRemakesTheWatchScore() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "ana", c)
	s.Require().NoError(err)
	s.Equal(14, watchOf(s.T(), watched.Data, "ana"))
	s.Empty(c.worsens)

	out, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	s.Require().Len(c.worsens, 1)
	s.Equal(14, c.worsens[0].Score.Total)
	s.Equal("Watching and cheating at once", c.worsens[0].Situation.Name)
	s.Equal(9, watchOf(s.T(), out.Data, "ana"), "the standing score is replaced by the worse one")
	s.Contains(string(out.Data.WatchRolls["ana"]), "worsened")
}

func (s *WatchSuite) TestTurnWithoutTheCheatAllowedIsRefused() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	ok, err := s.turn(data, c)
	s.Require().NoError(err, "an allowed table accepts the turn")
	s.NotNil(ok)

	data, c = s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { x.Cheats = nil })
	before := marshal(s.T(), data)
	out, err := s.turn(data, c)
	s.Require().ErrorIs(err, tableplay.ErrCheatNotAllowed)
	s.Nil(out)
	s.Zero(c.calls())
	s.Equal(before, marshal(s.T(), data))
}

func (s *WatchSuite) TestAGameCheatTheTableDoesNotListIsRefused() {
	// the game defines a second cheat; the table lists only the first.
	data, c := s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) {
		x.Game.Cheats = append(x.Game.Cheats, tableplay.Cheat{Name: "Switch", Kind: "turn"})
		x.Cheats = []string{"Switch"}
	})
	_, err := s.turn(data, c)
	s.Require().NoError(err, "the listed cheat is allowed")

	// a table that lists none of the game's cheats allows none.
	data, c = s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { x.Cheats = nil })
	_, err = s.turn(data, c)
	s.Require().ErrorIs(err, tableplay.ErrCheatNotAllowed)

	// and a name the game does not define cannot be listed at all.
	settings := messHall()
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn"}}
	settings.Cheats = []string{"Ghost"}
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings)
	s.Contains(err.Error(), "Ghost")
}

func (s *WatchSuite) TestATurnPastTheWrittenLimitIsRefused() {
	data, c := s.scene([]string{"ana", "bo"}, limit(1))
	first, err := s.turn(data, c)
	s.Require().NoError(err)
	calls := c.calls()
	before := marshal(s.T(), first.Data)

	out, err := s.turn(first.Data, c)
	s.Require().ErrorIs(err, tableplay.ErrAlreadyTurned)
	s.Nil(out)
	s.Equal(calls, c.calls())
	s.Equal(before, marshal(s.T(), first.Data))
}

func (s *WatchSuite) TestTurnRefusalsComeBeforeAnyRoll() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	for name, in := range map[string]tableplay.TurnInput{
		"bad index": {Data: data, Member: "ana", Index: 9, Face: 3},
		"bad face":  {Data: data, Member: "ana", Index: 0, Face: 9},
		"no cup":    {Data: data, Member: "bo", Index: 0, Face: 3},
		"guard":     {Data: data, Member: "guard-a", Index: 0, Face: 3},
		"stranger":  {Data: data, Member: "zed", Index: 0, Face: 3},
	} {
		in.Host = tableplay.HostOf(c, openDoor(), nil)
		out, err := tableplay.Turn(ctx(), &in)
		s.Require().Error(err, name)
		s.Nil(out, name)
	}
	_, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "bo", Index: 0, Face: 3})
	s.Require().ErrorIs(err, tableplay.ErrNoCup)
	_, err = tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Index: 9, Face: 3})
	s.Require().Error(err)
	s.Contains(err.Error(), "index")
	_, err = tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Index: 0, Face: 3})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	s.Zero(c.calls(), "every refusal comes before any roll")
}

func (s *WatchSuite) TestATurnAfterTheBeatIsAllowedAndTheShowIsSlow() {
	data, c := s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { x.Game.RollBeatSeconds = 3 })
	turned, err := s.turn(data, c)
	s.Require().NoError(err, "a turn takes no clock and is never refused for being late")

	shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: turned.Data, Member: "ana", At: rolledAt.Add(7 * time.Second)})
	s.Require().NoError(err)
	s.True(shown.Steps[0].Slow)
	s.Equal([]int{3, 2, 2, 2, 2}, shown.Steps[0].Faces)
}

func (s *WatchSuite) TestWatchAndTurnClearWhenTheHandCloses() {
	data, c := s.scene([]string{"ana"}, nil)
	watched, err := s.watch(data, "ana", c)
	s.Require().NoError(err)
	turned, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	s.Require().NotEmpty(turned.Data.WatchRolls)
	s.Require().Equal(1, madeOf(s.T(), turned.Data, "ana"))

	shown := showIt(s.T(), turned.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: shown, Member: "ana", Picks: keepAll(), Roller: threes{}})
	s.Require().NoError(err)
	s.Nil(mustView(kept.Data).Hand, "the hand settled")
	s.Empty(kept.Data.WatchRolls)
	s.Zero(madeOf(s.T(), kept.Data, "ana"), "the count is gone with the hand")
}

func (s *WatchSuite) TestTheCheatRollUsesTheCheatsSkill() {
	data, c := s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { x.Game.Cheats[0].Skill = "stealth" })
	c.totals["ana|stealth"] = []int{12}
	_, err := s.turn(data, c)
	s.Require().NoError(err)
	s.Equal("stealth", c.asks[0].Skill)

	data, c = s.scene([]string{"ana", "bo"}, nil)
	_, err = s.turn(data, c)
	s.Require().NoError(err)
	s.Equal("sleight-of-hand", c.asks[0].Skill, "a cheat that names no skill is rolled as sleight of hand")
}

func (s *WatchSuite) TestAGuardIsScoredByItsStatBlockPassive() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["guard-a"] = 13

	out, err := s.turn(data, c)
	s.Require().NoError(err)
	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Contains(compared.Scores, tableplay.SeatScore{Member: "guard-a", Score: 13, Source: "passive"})
	s.Contains(c.passed, "guard-a")
}

func (s *WatchSuite) TestASeatThatBeatTheCheatIsToldWhoTurned() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	spotted := stepOf(story(out.Steps, "bo"), tableplay.StepSpotted)
	s.Require().NotNil(spotted)
	s.Equal("ana", spotted.Seat, "who turned")
	s.Equal("bo", spotted.Spotter)
	s.Equal([]string{"bo"}, spotted.Told)
}

func (s *WatchSuite) TestASeatThatDidNotBeatItIsNotTold() {
	data, c := s.scene([]string{"ana", "bo", "cy"}, nil)
	c.passive["bo"] = 13
	c.passive["cy"] = 12
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	s.NotNil(stepOf(story(out.Steps, "bo"), tableplay.StepSpotted), "the seat that beat it is told")
	s.Nil(stepOf(story(out.Steps, "cy"), tableplay.StepSpotted), "cy only met it")
	s.Nil(stepOf(story(out.Steps, "guard-a"), tableplay.StepSpotted))
}

func (s *WatchSuite) TestTheTurnerIsNotToldWhoCaughtThem() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	s.NotNil(stepOf(story(out.Steps, "bo"), tableplay.StepSpotted), "the spotter holds it")
	hers := story(out.Steps, "ana")
	s.Nil(stepOf(hers, tableplay.StepSpotted))
	for _, st := range hers {
		s.Empty(st.Spotter, st.Kind)
		s.Empty(st.Beaten, st.Kind)
	}
}

func (s *WatchSuite) TestAGuardThatBeatItIsRecordedNotTold() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["guard-a"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	s.Contains(stepOf(out.Steps, tableplay.StepCompared).Beaten, "guard-a", "recorded")
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepSpotted {
			s.NotEqual("guard-a", st.Spotter)
		}
	}
	s.Nil(stepOf(out.Steps, tableplay.StepSpotted), "no player beat it, so no one is told")
}

func (s *WatchSuite) TestOnlyASpottedStepIsEverShareable() {
	for _, sharing := range []string{"", "own"} {
		data, c := s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { x.Sharing = sharing })
		c.passive["bo"] = 13
		var all []tableplay.Step
		watched, err := s.watch(data, "bo", c)
		s.Require().NoError(err)
		all = append(all, watched.Steps...)
		turned, err := s.turn(watched.Data, c)
		s.Require().NoError(err)
		all = append(all, turned.Steps...)

		// the cup's own steps from the roll.
		down, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: mustDeal(s, sharing), Member: "ana", At: rolledAt, Roller: threes{}})
		s.Require().NoError(err)
		all = append(all, down.Steps...)

		kinds := map[tableplay.StepKind]bool{}
		for _, st := range all {
			kinds[st.Kind] = true
			if st.Kind != tableplay.StepSpotted {
				s.False(st.Shareable, "%s under sharing %q", st.Kind, sharing)
			}
		}
		for _, k := range []tableplay.StepKind{
			tableplay.StepRolled, tableplay.StepCupped, tableplay.StepTurned, tableplay.StepWatched, tableplay.StepSpotted,
		} {
			s.True(kinds[k], "the check saw a %s step, so its absence of the flag means something", k)
		}
	}
}

func mustDeal(s *WatchSuite, sharing string) tableplay.SittingData {
	settings := messHall()
	settings.Sharing = sharing
	data := newTable(s.T(), settings, "ana")
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)

	return dealt.Data
}

func (s *WatchSuite) TestSharingOwnLeavesASpottedStepUnshareable() {
	data, c := s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { x.Sharing = "own" })
	c.passive["bo"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	spotted := stepOf(out.Steps, tableplay.StepSpotted)
	s.Require().NotNil(spotted, "the spotter is told")
	s.False(spotted.Shareable)
	s.NotContains(marshal(s.T(), spotted), "shareable")
}

func (s *WatchSuite) TestUnwrittenSharingMarksASpottedStepShareable() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	spotted := stepOf(out.Steps, tableplay.StepSpotted)
	s.Require().NotNil(spotted)
	s.True(spotted.Shareable)
	s.Contains(marshal(s.T(), spotted), `"shareable":true`)
}

func (s *WatchSuite) TestAnUnknownSharingWordIsRefused() {
	settings := messHall()
	settings.Sharing = "own"
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	s.Require().NoError(err, "own is written")

	for _, word := range []string{"everyone", "Own", "party"} {
		settings.Sharing = word
		out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
		s.Require().ErrorIs(err, tableplay.ErrBadSettings, word)
		s.Nil(out)
		s.Contains(err.Error(), fmt.Sprintf("%q", word))
	}
}

func (s *WatchSuite) TestACheatTheGameCannotDefineIsRefused() {
	for name, cheats := range map[string][]tableplay.Cheat{
		"no name":      {{Kind: "turn"}},
		"unknown kind": {{Name: "Palm", Kind: "swap"}},
		"duplicate":    {{Name: "Palm", Kind: "turn"}, {Name: "Palm", Kind: "turn"}},
	} {
		settings := messHall()
		settings.Game.Cheats = cheats
		_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
		s.Require().ErrorIs(err, tableplay.ErrBadSettings, name)
	}
}

func (s *WatchSuite) TestAWatchAndATurnSurviveARoundTrip() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "ana", c)
	s.Require().NoError(err)
	turned, err := s.turn(watched.Data, c)
	s.Require().NoError(err)

	raw, err := json.Marshal(turned.Data)
	s.Require().NoError(err)
	var back tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Equal(turned.Data, back)
}

func (s *WatchSuite) TestTheCallersDataIsUntouchedByWatchAndTurn() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "ana", c)
	s.Require().NoError(err)
	before := marshal(s.T(), watched.Data)

	turned, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	s.Equal(before, marshal(s.T(), watched.Data))
	turned.Data.WatchRolls["ana"] = json.RawMessage(`{"changed":true}`)
	s.Equal(before, marshal(s.T(), watched.Data))
}

func (s *WatchSuite) TestATurnersViewShowsHerFacesAndTheSpottersViewDoesNot() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	turned := stepOf(out.Steps, tableplay.StepTurned)
	s.Require().NotNil(turned)
	hers := turned.View.Hand.Seats[2]
	s.Equal("ana", hers.Member)
	s.True(hers.UnderCup)
	s.Equal([]int{3, 2, 2, 2, 2}, hers.Rolled, "the turner's own step shows her faces")

	spotted := stepOf(out.Steps, tableplay.StepSpotted)
	s.Require().NotNil(spotted)
	theirs := spotted.View.Hand.Seats[2]
	s.Equal("ana", theirs.Member)
	s.True(theirs.UnderCup, "the spotter sees the cup down")
	s.Nil(theirs.Rolled, "and no face under it")
}

func (s *WatchSuite) TestAWatchersViewHidesAnotherSeatsFaces() {
	data, c := s.scene([]string{"ana", "bo"}, nil)

	hers, err := tableplay.ViewFor(data, "ana", allKinds)
	s.Require().NoError(err)
	s.Equal([]int{6, 2, 2, 2, 2}, hers.Hand.Seats[2].Rolled, "the roller sees her own faces")

	out, err := s.watch(data, "bo", c)
	s.Require().NoError(err)
	watched := out.Steps[0].View.Hand.Seats[2]
	s.Equal("ana", watched.Member)
	s.True(watched.UnderCup, "her cup is down for the watcher")
	s.Nil(watched.Rolled, "and her faces are not shown to bo")
}
