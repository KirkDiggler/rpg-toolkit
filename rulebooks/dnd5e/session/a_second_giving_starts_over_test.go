// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// A SECOND GIVING OF A STATUS THAT STARTS OVER (rpg-project#1572, story
// #1448). One small site (testdata/a-second-giving-starts-over-walk.yaml): a
// status that says `again: starts over` (Bull's strength), one that says
// `refused` (Stone skin) and one that heals when given and starts over
// (Mending); a tonic for the first two, three rounds apiece; a line that gives
// each with no count; two members. The scene is the thing-gives-a-status
// scene's readers and doors (a row, a use, what was shown, the saved sheet, a
// round, a rest) with the dice that hurt through the Attack door, the
// thing-is-used-up scene's.
const (
	overSitePath = "testdata/a-second-giving-starts-over-walk.yaml"

	overTonicRow = "Bull's strength · Bull's tonic"
	stoneName    = "Stone skin"
	stoneWords   = "Your skin turns to stone."
	mendingName  = "Mending"
	usedUpTonic  = "You use up: Bull's tonic."
)

// newOverScene launches the site in free roam for the sheets given, with the
// acts kept for each member.
func newOverScene(t *testing.T, sheets ...*character.Data) *statusScene {
	t.Helper()
	return launchOverScene(t, false, sheets...)
}

// launchOverScene is [newOverScene] with statuses live or not
// ([session.Config.StatusesLive]).
func launchOverScene(t *testing.T, live bool, sheets ...*character.Data) *statusScene {
	t.Helper()
	us := &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &secondWindDice{}, run: "sess"}
	us.chars = newFakeCharacters(sheets...)
	s := &statusScene{usedUpScene: us, acts: &actCapture{}, d20: &queueDice{}}
	var err error
	us.mgr, err = session.NewManager(&session.Config{
		StatusesLive: live, Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: us.dice,
		TurnDriver: session.Pass{}, Sessions: us.sess, Encounters: us.encs, Characters: us.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(overSitePath)
	require.NoError(t, err)
	us.compiled, err = dungeonspec.Load(raw)
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = us.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: us.run, DungeonKey: "starts-over-site", Dungeon: &us.compiled, Party: party,
	})
	require.NoError(t, err)
	return s
}

// Test 1. A second tonic whose status starts over is used while the status is
// held: it is not refused, its charge is spent and it is used up, the holder
// alone is shown the words a second time, and the status is still held once.
func TestASecondTonicWhoseStatusStartsOverIsUsedAndShowsItsWordsAgain(t *testing.T) {
	s := newOverScene(t, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-bulls-tonic", "give-bulls-tonic-again")
	s.say("bob", "guard-1", "stone-me")
	require.Equal(t, []string{stoneWords}, s.shown("bob"), "bob was shown the words of the status a line gave him")
	require.Len(t, held(s.stored("alice"), "bulls-tonic"), 2, "two tonics are carried")
	first := s.rowsNamed("alice", overTonicRow)
	require.Len(t, first, 2, "and two rows are offered")
	s.activate("alice", first[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName), "the first tonic gave it")
	require.Equal(t, 1, timesShown(s.shown("alice"), bullsWords), "and showed its words once")
	require.Len(t, held(s.stored("alice"), "bulls-tonic"), 1, "one tonic is left")

	fresh := s.rowsNamed("alice", overTonicRow)
	require.Len(t, fresh, 1, "a fresh Afford offers the second tonic")
	out, err := s.tryActivate("alice", fresh[0].ID)

	require.NoError(t, err, "the second tonic is used, not refused")
	require.NotNil(t, out)
	require.Equal(t, 2, timesShown(s.shown("alice"), bullsWords), "alice is shown the words a second time")
	require.Equal(t, 2, timesShown(s.shown("alice"), usedUpTonic), "and told she used up each tonic")
	require.Empty(t, held(s.stored("alice"), "bulls-tonic"), "both tonics are off the sheet")
	require.Equal(t, 1, s.holds("alice", bullsName), "she holds exactly one Bull's strength")
	require.Equal(t, []string{stoneWords}, s.shown("bob"), "bob's stream is what it was")
	require.Zero(t, timesShown(s.shown("bob"), bullsWords), "none of alice's words reached bob")
}

// Test 2. The count starts over: a three-round tonic, a round, a second tonic
// (one round in, so the first count has not run out when it is used), two
// rounds: still held; two more: gone.
func TestASecondTonicStartsTheCountOfRoundsOver(t *testing.T) {
	s := newOverScene(t, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-bulls-tonic", "give-bulls-tonic-again")
	s.activate("alice", s.rowsNamed("alice", overTonicRow)[0].ID)
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", bullsName), "one round into three, held")
	s.activate("alice", s.rowsNamed("alice", overTonicRow)[0].ID)

	s.wait("alice")
	s.wait("alice")

	require.Equal(t, 1, s.holds("alice", bullsName), "two rounds after the second tonic, still held: the first would have ended at three")
	s.wait("alice")
	s.wait("alice")
	require.Zero(t, s.holds("alice", bullsName), "four rounds after the second tonic it is gone (the reader that showed it held)")
}

// Test 4. A line that gives a status that starts over, said twice to the same
// member, shows its words twice and leaves one status held; the line of the
// status that is ignored, said twice, shows its words once.
func TestALineSaidTwiceShowsTheWordsTwiceOnlyWhereTheStatusStartsOver(t *testing.T) {
	s := newOverScene(t, fighter("alice", 40), fighter("bob", 40))

	s.say("alice", "guard-1", "bull-me")
	s.say("alice", "guard-1", "bull-me")

	require.Equal(t, 2, timesShown(s.shown("alice"), bullsWords), "the words of the status that starts over, shown twice")
	require.Equal(t, 1, s.holds("alice", bullsName), "one status held")
	s.say("alice", "guard-1", "stone-me")
	s.say("alice", "guard-1", "stone-me")
	require.Equal(t, 1, timesShown(s.shown("alice"), stoneWords), "the words of the ignored status, shown once")
	require.Equal(t, 1, s.holds("alice", stoneName), "one status held")
	require.Equal(t, 2, timesShown(s.shown("alice"), bullsWords), "and the first status's words are still two")
}

// Test 5. The second giving's terms replace the first's: a three-round tonic
// alone is gone after three rounds; a three-round tonic and then the line (no
// count) is still held after four.
func TestASecondGivingWithNoCountClearsTheCountOfTheFirst(t *testing.T) {
	alone := newOverScene(t, fighter("alice", 40), fighter("bob", 40))
	alone.givenBy("alice", "give-bulls-tonic")
	alone.activate("alice", alone.rowsNamed("alice", overTonicRow)[0].ID)
	alone.wait("alice")
	alone.wait("alice")
	require.Equal(t, 1, alone.holds("alice", bullsName), "alone, held after two rounds")
	alone.wait("alice")
	require.Zero(t, alone.holds("alice", bullsName), "alone, gone after three (the reader that showed it held)")

	s := newOverScene(t, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-bulls-tonic")
	s.activate("alice", s.rowsNamed("alice", overTonicRow)[0].ID)
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", bullsName), "the tonic's three rounds, one gone, held")

	s.say("alice", "guard-1", "bull-me")
	for i := 0; i < 4; i++ {
		s.wait("alice")
	}

	require.Equal(t, 1, s.holds("alice", bullsName), "four rounds after the line (no count), still held: the tonic's count is cleared")
}

// Test 6. A status that heals when given and starts over heals again at a
// second giving.
func TestAHealingStatusThatStartsOverHealsAgainAtASecondGiving(t *testing.T) {
	s := newOverScene(t, fighter("alice", 40), fighter("bob", 40))
	s.hurt("alice", "bob")
	require.Equal(t, 21, s.stored("alice").HitPoints, "40 less the blow's 19")
	s.say("alice", "guard-1", "mend-me")
	require.Equal(t, 26, s.stored("alice").HitPoints, "the first giving healed 5")
	require.Equal(t, 1, s.holds("alice", mendingName))
	s.hurt("alice", "bob")
	require.Equal(t, 7, s.stored("alice").HitPoints, "26 less the second blow's 19")

	s.say("alice", "guard-1", "mend-me")

	require.Equal(t, 12, s.stored("alice").HitPoints, "the second giving healed 5 again")
	require.Equal(t, 1, s.holds("alice", mendingName), "still held once")
}

// Test 7. A status that ends at a rest is told once, by its own name, with the
// reason the rest gives.
func TestAStatusThatEndsAtARestIsToldOnceByItsOwnName(t *testing.T) {
	s := newOverScene(t, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-bulls-tonic")
	s.activate("alice", s.rowsNamed("alice", overTonicRow)[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName), "held before the rest")

	s.shortRest("alice")

	require.Zero(t, s.holds("alice", bullsName), "ended at the rest (the reader that showed it held)")
	lifted := where[session.StateChange](s.acts.of("alice"), func(c session.StateChange) bool {
		return c.Change == session.StateConditionRemoved
	})
	require.Len(t, lifted, 1, "one condition lifted, told once")
	require.NotNil(t, lifted[0].body.Condition)
	require.Equal(t, bullsName, lifted[0].body.Condition.Name, "by its own name")
	require.Equal(t, "alice", lifted[0].body.Party.ID, "to the one who held it")
	require.Equal(t, "rested", lifted[0].body.Condition.Reason, "with the reason the rest gives")
}
