// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_status_test.go is rpg-project#1647's second seam: a table gives the
// status the site declares, through the road a line's status takes, and it
// lasts outside the game (ruling 34).

// drink is a seat's drink through the session's real commit path, the dice
// handing the faces scripted.
func (s *tableScene) drink(member string, faces ...int) (*session.TableMoveOutput, error) {
	s.script(faces...)

	return s.mgr.PlayForTest(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: member, Table: messHall, At: s.now,
	}, contestMove)
}

// holdsStatus is how many times a member's stored sheet holds the status by its
// name: the one reader of a held status the status tests use.
func (s *tableScene) holdsStatus(member, name string) int {
	s.t.Helper()
	view, err := loadedStatusView(s.t, s.chars, member)
	require.NoError(s.t, err)
	n := 0
	for _, c := range view {
		if c == name {
			n++
		}
	}

	return n
}

// stepsOfKind is the table steps of one kind a member was told, in order.
func stepsOfKind(acts []session.TableStepAct, kind tableplay.StepKind) []tableplay.Step {
	var out []tableplay.Step
	for _, act := range acts {
		if act.Step.Kind == kind {
			out = append(out, act.Step)
		}
	}

	return out
}

// recordedStatus is the audience of every condition-applied entry in the run's
// whole record, by holder: the one reader of who is told a status was given.
func recordedStatus(t *testing.T, mgr *session.Manager, holder string) [][]string {
	t.Helper()
	read, err := mgr.Record(context.Background(), &session.RecordReadInput{Session: "sess"})
	require.NoError(t, err)
	var out [][]string
	for _, e := range read.Events {
		if e.Beat != encounter.BeatActivationResult {
			continue
		}
		var body struct {
			Actor  string `json:"actor"`
			Result struct {
				Kind string `json:"kind"`
			} `json:"result"`
		}
		require.NoError(t, json.Unmarshal(e.Fields, &body))
		if body.Result.Kind == string(encounter.ResultConditionApplied) && body.Actor == holder {
			told := slices.Clone(e.Audience)
			slices.Sort(told)
			out = append(out, told)
		}
	}

	return out
}

func TestATableGivesTheSitesDrunkStatus(t *testing.T) {
	s := newContestScene(t)
	require.Equal(t, 0, s.holdsStatus("alice", "Drunk"), "positive first: alice holds nothing before she drinks")

	_, err := s.drink("alice", 3)
	require.NoError(t, err)

	require.Len(t, stepsOfKind(tableActs(t, s.mgr, "alice"), tableplay.StepFolded), 1, "the failed save put alice out")
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "the sheet holds the site's status after the verb")
	require.Equal(t, 0, s.holdsStatus("bob", "Drunk"), "and only alice's")

	// IT LASTS OUTSIDE THE GAME: bob drinks, is the last one in and takes the
	// pot, and the status is the sheet's, never a copy the game holds.
	view, err := tableplay.ViewFor(s.sitting(), "alice", session.ReadHostForTest())
	require.NoError(t, err)
	require.NotNil(t, view.Hand, "positive first: the hand is open while bob has not drunk")
	_, err = s.drink("bob", 20)
	require.NoError(t, err)
	view, err = tableplay.ViewFor(s.sitting(), "alice", session.ReadHostForTest())
	require.NoError(t, err)
	require.Nil(t, view.Hand, "the hand is over")
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "and the status outlasts it")
	raw, err := json.Marshal(s.sitting())
	require.NoError(t, err)
	require.NotContains(t, string(raw), "disadvantage", "the sitting holds a name (the settings') and no copy of the status")
}

func TestAStatusTheSiteDoesNotDeclareIsRefused(t *testing.T) {
	s := newContestScene(t)
	s.sess.byID["sess"].Tables[0].Settings.Game.Authored.Play.On = []game.Effect{failEffect("nonesuch")}

	_, err := s.drink("alice", 3)
	require.NoError(t, err, "a refusal of the status is no failure of the verb: the failed save stands")

	require.Len(t, stepsOfKind(tableActs(t, s.mgr, "alice"), tableplay.StepFolded), 1, "alice is still out: the save stands")
	refused := recordStepsOf(t, s, tableplay.StepStatusRefused)
	require.Len(t, refused, 1, "the refusal is a step of its own, in the record")
	require.Equal(t, []string{`the host did not give the status "nonesuch": it is not a status this place gives`}, refused[0].Detail,
		"the giver's own fixed words, naming the status and a plain reason")
	require.Equal(t, 0, s.holdsStatus("alice", "Drunk"), "nothing was given")
}

func TestWhoIsToldOfATablesStatusIsWhoIsToldOfALines(t *testing.T) {
	line := cheatSite(t, cheatStake, drunkStatus...)
	_, err := speakAsOffered(context.Background(), line.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "drink-me",
	})
	require.NoError(t, err)
	want := recordedStatus(t, line.mgr, "alice")
	require.Len(t, want, 1, "positive first: a line's status is told once, and to someone")
	require.NotEmpty(t, want[0])

	table := newContestScene(t)
	_, err = table.drink("alice", 3)
	require.NoError(t, err)
	got := recordedStatus(t, table.mgr, "alice")
	require.Equal(t, want, got, "the same audience as a line's for the same status")
}

// recordStepsOf is every table step of one kind the run's record holds, whoever
// was told: the GM's read.
func recordStepsOf(t *testing.T, s *tableScene, kind tableplay.StepKind) []tableplay.Step {
	t.Helper()
	var out []tableplay.Step
	for _, step := range recordSteps(t, s) {
		if step.Kind == kind {
			out = append(out, step)
		}
	}

	return out
}

// guardHolds is whether a guard's stat block, in the run's record, holds a
// status by the id the site declares it under.
func (s *tableScene) guardHolds(member, status string) bool {
	s.t.Helper()
	for _, sheet := range s.sess.byID["sess"].NPCs {
		if sheet.ID != member {
			continue
		}
		for _, condition := range sheet.Conditions {
			if strings.Contains(string(condition), status) {
				return true
			}
		}
	}

	return false
}

func TestAGuardWhoFailsHisDrinkIsGivenTheStatusToo(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{guards: true})
	require.False(t, s.guardHolds("guard-1", contestStatus), "positive first: no guard holds it before the drink")

	_, err := s.drink("alice", 3, 3, 20)
	require.NoError(t, err)

	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "alice's save failed, and she holds the status")
	require.True(t, s.guardHolds("guard-1", contestStatus), "guard-1 played on inside the verb, failed, and is given it on his stat block")
	require.False(t, s.guardHolds("guard-2", contestStatus), "guard-2 stayed in and won")
}

func TestAVerbThatFailsAfterTheDrinkGivesNoStatus(t *testing.T) {
	whole := newContestSceneWith(t, contestSeats{guards: true})
	_, err := whole.drink("alice", 3, 3, 20)
	require.NoError(t, err)
	require.Equal(t, 1, whole.holdsStatus("alice", "Drunk"), "positive first: with every die handed out, alice is given it")

	s := newContestSceneWith(t, contestSeats{guards: true})
	before := s.frozen()
	s.dice.failAt = 2
	_, err = s.drink("alice", 3, 3, 20)
	require.ErrorIs(t, err, session.ErrInvalidSession, "guard-1's die failed after alice's save: the verb fails")
	require.Equal(t, 0, s.holdsStatus("alice", "Drunk"), "and a give is provisional until the verb returns: she holds nothing")
	s.requireHeld(before, "a failed verb gives no status")
}

func TestAStoreFailureInsideTheGivePutsNothingInternalInTheRecord(t *testing.T) {
	s := newContestScene(t)
	// carol's sheet is read for the save (the cast beside the roller) BEFORE the
	// die is rolled, and by the giving's own ask of the rules AFTER it: the store
	// blips at the die, so the next thing to read it is the give.
	s.dice.onRoll = func() { s.chars.failOn = map[string]int{"carol": s.chars.asked["carol"] + 1} }

	_, err := s.drink("alice", 3)
	require.NoError(t, err, "a give the host could not carry out is no failure of the verb: the failed save stands")

	refused := recordStepsOf(t, s, tableplay.StepStatusRefused)
	require.Len(t, refused, 1, "positive first: the refusal was recorded")
	require.Equal(t, []string{`the host did not give the status "drunk": it could not be given just now`}, refused[0].Detail,
		"fixed words: the status and a plain reason")
	raw, err := json.Marshal(recordSteps(t, s))
	require.NoError(t, err)
	for _, internal := range []string{"store", "down", "carol", "repository"} {
		require.NotContains(t, string(raw), internal, "nothing of the store's own words is in the record")
	}
	require.Equal(t, 0, s.holdsStatus("alice", "Drunk"))
}

func TestAStatusIsGivenExactlyOnce(t *testing.T) {
	s := newContestSceneOn(t, contestSeats{bob: true}, drunkStartsOver())
	require.Empty(t, recordedStatus(t, s.mgr, "alice"), "positive first: nothing is told before she drinks")

	_, err := s.drink("alice", 3)
	require.NoError(t, err)

	told := recordedStatus(t, s.mgr, "alice")
	require.Len(t, told, 1, "one giving, told once: a second would start over and be told again")
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"))
}
