// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// engineOf loads the game a sitting is saved with, to read what it waits on.
func engineOf(t *testing.T, d tableplay.SittingData) *handplay.Table {
	t.Helper()
	rules, err := tableplay.RulesOf(d.Settings)
	require.NoError(t, err)
	engine, err := handplay.Load(d.Play, rules)
	require.NoError(t, err)
	return engine
}

// TestTheTableDrivesTheGamesSteps: a hand dealt is the game waiting on moves
// with the stakes in its pot, and a hand's last keep leaves it waiting on the
// next hand with the result recorded.
func TestTheTableDrivesTheGamesSteps(t *testing.T) {
	data, _ := dealtAna(t)

	// positive first: a roll is offered to the active seat, and to nobody else.
	engine := engineOf(t, data)
	wait, err := engine.Next()
	require.NoError(t, err)
	require.Equal(t, game.WaitMoves, wait.Kind)
	offered, err := engine.Offered(&handplay.OfferedInput{Player: "ana"})
	require.NoError(t, err)
	require.Contains(t, offered, "roll")
	other, err := engine.Offered(&handplay.OfferedInput{Player: "guard-a"})
	require.NoError(t, err)
	require.NotContains(t, other, "roll", "it is not guard-a's go")
	require.Equal(t, 60, mustView(data).Hand.Pot, "every stake is in the pot")
	pot, err := engine.Score("pot", "")
	require.NoError(t, err)
	require.Equal(t, 60, pot, "the pot the view reads is the game's own")

	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Door: openDoor(),
		Data: data, Member: "ana", Roller: newRoller(t, rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil}),
	})
	require.NoError(t, err)
	rolled.Data = showIt(t, rolled.Data, "ana")
	kept, err := tableplay.Keep(ctx(), &tableplay.KeepInput{
		Door: openDoor(),
		Data: rolled.Data, Member: "ana", Picks: keepAll(), Roller: newRoller(t),
	})
	require.NoError(t, err)

	wait, err = engineOf(t, kept.Data).Next()
	require.NoError(t, err)
	require.Equal(t, game.WaitHand, wait.Kind, "the hand is over: the game waits on the next one")
	require.Nil(t, kept.Data.Play.Board, "no hand is open")
	require.Len(t, kept.Data.Results, 1)
	require.Equal(t, 1, kept.Data.Hands)
}

// TestACheatIsTheGamesMove: a turn is the cheat's own move, which changes the
// die under the cup and counts one use of the cheat down, in agreement with the
// table's own count.
func (s *WatchSuite) TestACheatIsTheGamesMove() {
	data, c := s.scene([]string{"ana", "bo"}, limit(2))
	before := engineOf(s.T(), data)
	left, err := before.Score("Palm-uses", "ana")
	s.Require().NoError(err)
	s.Equal(2, left, "the game starts a seat with the cheat's uses")
	s.Equal(6, mustView(data).Hand.Seats[2].Rolled[0], "positive first: the die shows a six")

	out, err := s.turn(data, c)
	s.Require().NoError(err)

	after := engineOf(s.T(), out.Data)
	left, err = after.Score("Palm-uses", "ana")
	s.Require().NoError(err)
	s.Equal(1, left, "one use is gone from the game")
	s.Equal(1, out.Data.Turns["ana"], "and the table's count agrees")
	var ana []int
	for _, hs := range mustView(out.Data).Hand.Seats {
		if hs.Member == "ana" {
			ana = hs.Rolled
		}
	}
	s.Equal(3, ana[0], "the die under the cup is the face turned to")
}

// TestASittingInTheOldShapeIsRefusedByName: a sitting that holds its table
// under the old key is refused, by name and with both sentinels, and is never
// migrated.
func TestASittingInTheOldShapeIsRefusedByName(t *testing.T) {
	// positive first: the shape written now loads.
	data, _ := dealtAna(t)
	_, err := tableplay.ViewOf(data)
	require.NoError(t, err)

	raw, err := os.ReadFile("testdata/old-shape-sitting.json")
	require.NoError(t, err)
	var old tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &old))

	_, err = tableplay.ViewOf(old)
	require.ErrorIs(t, err, handplay.ErrInvalidData)
	require.ErrorIs(t, err, tablegame.ErrInvalidData)
	require.ErrorContains(t, err, `"table"`)
	require.ErrorContains(t, err, "old shape")
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Door: openDoor(), Data: old, Member: "zed"})
	require.ErrorContains(t, err, "old shape", "a verb refuses it too, and changes nothing")
	back, err := json.Marshal(old)
	require.NoError(t, err)
	require.JSONEq(t, string(raw), string(back), "it is kept as it was")
}

// TestTheWatchRecordAndTheGamesScoreMustAgree: a sitting whose record of the
// watch roll or of the turns differs from the game's own scores is refused on
// load.
func (s *WatchSuite) TestTheWatchRecordAndTheGamesScoreMustAgree() {
	data, c := s.scene([]string{"ana", "bo"}, limit(2))
	watched, err := s.watch(data, "bo", c)
	s.Require().NoError(err)
	_, err = tableplay.ViewOf(watched.Data)
	s.Require().NoError(err, "positive first: a record the game agrees with loads")
	s.Equal(15, watched.Data.Watch["bo"].Total)

	wrong := cloneSitting(s.T(), watched.Data)
	wrong.Watch["bo"] = tableplay.Score{Total: 99, Roll: wrong.Watch["bo"].Roll}
	_, err = tableplay.ViewOf(wrong)
	s.Require().ErrorIs(err, tablegame.ErrInvalidData)
	s.Require().ErrorContains(err, "bo's watch roll is 99, and the game scores 15")

	unrecorded := cloneSitting(s.T(), watched.Data)
	delete(unrecorded.Watch, "bo")
	_, err = tableplay.ViewOf(unrecorded)
	s.Require().ErrorContains(err, "bo's watch roll is 0, and the game scores 15")

	turns := cloneSitting(s.T(), data)
	turns.Turns = map[string]int{"ana": 1}
	_, err = tableplay.ViewOf(turns)
	s.Require().ErrorContains(err, "ana has turned 1 times, and the game has 2 of 2 uses left")
}

// cloneSitting copies a sitting through its own JSON.
func cloneSitting(t *testing.T, d tableplay.SittingData) tableplay.SittingData {
	t.Helper()
	var out tableplay.SittingData
	require.NoError(t, json.Unmarshal([]byte(marshal(t, d)), &out))
	return out
}

// TestNoStepCarriesAnotherSeatsCupFaces is the widening check: for seeded
// hands, every step of every verb and every viewer it is told to, no view and no
// faces hold a face of a cup that is not that viewer's.
func TestNoStepCarriesAnotherSeatsCupFaces(t *testing.T) {
	cupped, hidden := 0, 0
	check := func(label string, steps []tableplay.Step, members []string) {
		for i, st := range steps {
			for _, viewer := range members {
				if len(st.Told) > 0 && !slices.Contains(st.Told, viewer) {
					continue
				}
				if (st.Kind == tableplay.StepRolled || st.Kind == tableplay.StepTurned) && st.Seat != viewer {
					t.Fatalf("%s: step %d (%s of %s) is told to %s", label, i, st.Kind, st.Seat, viewer)
				}
				if st.View.Hand == nil {
					continue
				}
				for _, hs := range st.View.Hand.Seats {
					if hs.UnderCup && hs.Member != viewer {
						cupped++
						if hs.Rolled != nil {
							t.Fatalf("%s: step %d (%s) shows %s the faces under %s's cup", label, i, st.Kind, viewer, hs.Member)
						}
						hidden++
					}
				}
			}
		}
	}
	for seed := uint32(1); seed <= 40; seed++ {
		settings := messHall()
		settings.Game.RollBeatSeconds = 1
		data := newTable(t, settings, "ana", "bo")
		members := []string{"guard-a", "guard-b", "ana", "bo", "stranger"}
		roller := &seeded{state: seed}
		label := fmt.Sprintf("seed %d", seed)

		dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: data, Member: "ana", Door: doorFor(data, map[string]int{"ana": 100, "bo": 100}), Roller: roller,
		})
		require.NoError(t, err)
		check(label+" deal", dealt.Steps, members)
		data = dealt.Data
		now := rolledAt
		for range 60 {
			hand := mustView(data).Hand
			if hand == nil {
				break
			}
			active := hand.Active
			rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Door: openDoor(), Data: data, Member: active, At: now, Roller: roller})
			require.NoError(t, err)
			check(label+" roll", rolled.Steps, members)
			for _, member := range members {
				view, err := tableplay.ViewFor(rolled.Data, member)
				require.NoError(t, err)
				for _, hs := range view.Hand.Seats {
					if hs.Member != member && hs.UnderCup {
						require.Nil(t, hs.Rolled, "%s: %s reads %s's cup", label, member, hs.Member)
					}
				}
			}
			now = now.Add(2 * time.Second)
			shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Door: openDoor(), Data: rolled.Data, Member: active, At: now})
			require.NoError(t, err)
			check(label+" show", shown.Steps, members)
			faces := mustView(shown.Data).Hand.Seats
			var showing int
			for _, hs := range faces {
				if hs.Member == active {
					showing = len(hs.Rolled)
				}
			}
			picks := []int{int(roller.state>>8) % showing}
			kept, err := tableplay.Keep(ctx(), &tableplay.KeepInput{Door: openDoor(), Data: shown.Data, Member: active, Picks: picks, Roller: roller})
			require.NoError(t, err)
			check(label+" keep", kept.Steps, members)
			data = kept.Data
		}
	}
	require.Positive(t, cupped, "positive first: the check saw cups that were not the viewer's")
	require.Equal(t, cupped, hidden)
}

// TestAWatchRemadeByATurnIsTheGamesScoreToo: a seat watches (14), then turns,
// which makes the watch again at disadvantage (9). The game's own score is 9,
// the saved sitting loads, and a record that differs is refused by name.
func (s *WatchSuite) TestAWatchRemadeByATurnIsTheGamesScoreToo() {
	data, c := s.scene([]string{"ana", "bo"}, limit(2))
	watched, err := s.watch(data, "ana", c)
	s.Require().NoError(err)
	turned, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	s.Equal(9, turned.Data.Watch["ana"].Total)

	score, err := engineOf(s.T(), turned.Data).Score("watch", "ana")
	s.Require().NoError(err)
	s.Equal(9, score, "the game holds the re-made total")

	saved := cloneSitting(s.T(), turned.Data)
	_, err = tableplay.ViewOf(saved)
	s.Require().NoError(err, "saved and loaded, it is accepted")

	saved.Watch["ana"] = tableplay.Score{Total: 14, Roll: saved.Watch["ana"].Roll}
	_, err = tableplay.ViewOf(saved)
	s.Require().ErrorIs(err, tablegame.ErrInvalidData)
	s.Require().ErrorContains(err, "ana's watch roll is 14, and the game scores 9")
}
