// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// A STATUS THAT RUNS OUT IS TOLD TO ITS HOLDER (rpg-project#1574, story
// #1448). One small site (testdata/a-status-that-runs-out-walk.yaml): the
// thing-gives-a-status gatehouse with a status a fight's end ends (Battle
// fury) and one the holder's next turn ends (Fleeting gust) beside the
// tonic's. The scene is the thing-gives-a-status scene's doors and readers
// with the site swapped.
const (
	runsOutSitePath = "testdata/a-status-that-runs-out-walk.yaml"
	furyName        = "Battle fury"
	gustName        = "Fleeting gust"
)

// newRunsOutScene launches the site for the sheets given, in free roam.
func newRunsOutScene(t *testing.T, driver session.TurnDriver, sheets ...*character.Data) *statusScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	s.chars = newFakeCharacters(sheets...)
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: driver, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(runsOutSitePath)
	require.NoError(t, err)
	s.compiled, err = dungeonspec.Load(raw)
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "runs-out-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.chars, s.sess, s.run)
	return s
}

// lifted is every condition-removed entry the member was told, by the status's
// name, naming who held it: the one reader of what ended.
func (s *statusScene) lifted(member, holder, name string) []session.ConditionLifted {
	s.t.Helper()
	var out []session.ConditionLifted
	for _, f := range where[session.StateChange](s.acts.of(member), func(c session.StateChange) bool {
		return c.Change == session.StateConditionRemoved && c.Condition != nil &&
			c.Condition.Name == name && c.Party.ID == holder
	}) {
		out = append(out, *f.body.Condition)
	}
	return out
}

// dissolve ends the fight the member is in through the Dissolve door.
func (s *statusScene) dissolve(member string) {
	s.t.Helper()
	_, err := s.mgr.Dissolve(context.Background(), &session.DissolveInput{
		Session: s.run, Member: member, Cause: session.ByDecision(),
	})
	require.NoError(s.t, err)
}

// Test 1. A quick tonic's two rounds pass through the Wait door: the holder
// is told, once, that Bull's strength ended, with the reason the rules give.
func TestAStatusThatRunsOutAfterItsRoundsIsToldOnceByNameWithItsReason(t *testing.T) {
	s := newRunsOutScene(t, session.Pass{}, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-quick-tonic")
	s.activate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName), "held after the use")
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", bullsName), "held after one round")

	s.wait("alice")

	require.Zero(t, s.holds("alice", bullsName), "gone after two rounds (the reader that showed it held)")
	told := s.lifted("alice", "alice", bullsName)
	require.Len(t, told, 1, "told exactly once")
	require.Equal(t, bullsName, told[0].Name, "by its own name")
	require.Equal(t, endsRoundsPassed.reason(t, s.mgr, s.run, "alice"), told[0].Reason, "with the reason the rules give")
	endsRoundsPassed.requireCount(t, s.mgr, s.encs, s.run, "alice", "bulls-strength")
}

// Test 2. A status a fight's end ends: given by a line, a fight started and
// ended through doors; told once, by its name, with the reason.
func TestAStatusThatEndsWithTheFightIsToldOnceWhenTheFightEnds(t *testing.T) {
	s := newRunsOutScene(t, session.Pass{}, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "fury-me")
	require.Equal(t, 1, s.holds("alice", furyName), "held after the line gave it")
	s.swing("alice", "sparrer")
	require.Equal(t, 1, s.holds("alice", furyName), "still held while the fight runs")

	s.dissolve("alice")

	require.Zero(t, s.holds("alice", furyName), "gone with the fight (the reader that showed it held)")
	told := s.lifted("alice", "alice", furyName)
	require.Len(t, told, 1, "told exactly once")
	require.Equal(t, furyName, told[0].Name)
	require.Equal(t, "fight_ended", told[0].Reason, "with the reason the rules give")
}

// endTurn is the member's end of turn through the EndTurn door.
func (s *statusScene) endTurn(member string) {
	s.t.Helper()
	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{
		Session: s.run, Member: member,
		DeclarationID: currentEndTurnID(s.t, s.mgr, s.run, member),
	})
	require.NoError(s.t, err)
}

// Test 3. A status that ends at its holder's next turn, given in a fight: told
// once when the turn comes round to the holder.
func TestAStatusThatEndsAtTheHoldersNextTurnIsToldOnceAtThatTurn(t *testing.T) {
	s := newRunsOutScene(t, session.Pass{}, fighter("alice", 40), fighter("bob", 40))
	s.swing("alice", "sparrer")
	s.say("alice", "guard-1", "gust-me")
	require.Equal(t, 1, s.holds("alice", gustName), "given in the fight, held")
	turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, session.ClockTurn, turn.Clock, "the fight is on")

	s.endTurn("alice")
	// Bob is on the clock too: his turn passes the round back to alice.
	s.endTurn("bob")

	require.Zero(t, s.holds("alice", gustName), "gone at her next turn (the reader that showed it held)")
	told := s.lifted("alice", "alice", gustName)
	require.Len(t, told, 1, "told exactly once")
	require.Equal(t, gustName, told[0].Name)
	require.Equal(t, "next_turn", told[0].Reason)
}

// everLifted is every condition-removed entry the member was told, whoever
// held it and whatever it was: the one reader of "was anything told as ended".
func (s *statusScene) everLifted(member string) []session.ConditionLifted {
	s.t.Helper()
	var out []session.ConditionLifted
	for _, f := range where[session.StateChange](s.acts.of(member), func(c session.StateChange) bool {
		return c.Change == session.StateConditionRemoved && c.Condition != nil
	}) {
		out = append(out, *f.body.Condition)
	}
	return out
}

// toldEnded is whose ending each condition-removed beat in the member's own
// STORY is about, in the order told: the one reader of whose endings the
// encounter handed a member. It reads the story and not the acts, because the
// acts a member is folded at shared view carry their party friends' stories
// as well, so they say nothing of who the encounter told.
func (s *statusScene) toldEnded(member string) []string {
	s.t.Helper()
	var out []string
	for _, b := range beatsNamed(storyBeats(s.t, s.mgr, s.run, member), encounter.BeatActivationResult) {
		result, _ := b.Fields["result"].(map[string]any)
		if kind, _ := result["kind"].(string); kind != string(encounter.ResultConditionRemoved) {
			continue
		}
		actor, _ := b.Fields["actor"].(string)
		out = append(out, actor)
	}
	return out
}

// axial is the cell at axial (q, r), the way the site is written, as the
// offset cell the Move door takes (odd rows shifted).
func axial(q, r int) spatial.Position { return hexCell(q+(r-(r&1))/2, r) }

// useAndRunOut has the member use a quick tonic from the pack and lets rounds
// pass through the Wait door until it runs out (at most six: with three
// members in the scene a later tonic's two rounds took four waits, which this
// test does not pin).
func (s *statusScene) useAndRunOut(member string) {
	s.t.Helper()
	s.activate(member, s.rowsNamed(member, quickTonicRow)[0].ID)
	require.Equal(s.t, 1, s.holds(member, bullsName), "%s holds the status after the use", member)
	for i := 0; i < 6 && s.holds(member, bullsName) > 0; i++ {
		s.wait(member)
	}
	require.Zero(s.t, s.holds(member, bullsName), "%s's status ran out (the reader that showed it held)", member)
}

// Test 4. Who is told: the holder and the member who can see them, as a rest's
// ending tells them, and NOT a member out of their sight. Carol is walked
// behind the gate's corner wall, where alice cannot see her; each ending is
// read for every member by the one reader (toldEnded), and carol's own ending
// is told to her before alice's, alice's before carol's second, so each
// member's list has returned an entry before it is asked to stay unchanged.
func TestAnEndedStatusIsToldToTheAudienceARestsEndingReaches(t *testing.T) {
	s := newRunsOutScene(t, session.Pass{}, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.givenBy("carol", "give-quick-tonic", "give-quick-tonic-again")
	s.givenBy("alice", "give-quick-tonic")
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: s.run, Member: "carol", Path: []spatial.Position{
		axial(-6, 11), axial(-6, 10), axial(-6, 9), axial(-6, 8), axial(-7, 8), axial(-7, 7), axial(-6, 7),
	}})
	require.NoError(t, err, "carol walks behind the corner wall")

	s.useAndRunOut("carol")
	require.Equal(t, []string{"carol"}, s.toldEnded("carol"), "carol is told her own ending")

	s.useAndRunOut("alice")
	require.Equal(t, []string{"alice"}, s.toldEnded("alice"), "the holder is told it ran out")
	require.Equal(t, []string{"alice"}, s.toldEnded("bob"), "bob, who sees alice, is told it ran out")
	require.Equal(t, []string{"carol"}, s.toldEnded("carol"), "carol, out of alice's sight, is told nothing of it (the reader that showed her own)")

	s.useAndRunOut("carol")
	require.Equal(t, []string{"carol", "carol"}, s.toldEnded("carol"), "carol is told her second ending")
	require.Equal(t, []string{"alice"}, s.toldEnded("alice"), "alice, who cannot see carol, is told nothing of it (the reader that showed her own)")
	require.Equal(t, []string{"alice"}, s.toldEnded("bob"), "nor is bob")
}

// Test 5. A status that ended at a boundary is not told again at the next
// rest, and a rest still tells its own ending once: the two are told once each.
func TestAStatusEndedAtABoundaryIsNotToldAgainAtTheNextRest(t *testing.T) {
	s := newRunsOutScene(t, session.Pass{}, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-quick-tonic")
	s.activate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)
	s.wait("alice")
	s.wait("alice")
	before := s.lifted("alice", "alice", bullsName)
	require.Len(t, before, 1, "the boundary told it once")
	require.Equal(t, endsRoundsPassed.reason(t, s.mgr, s.run, "alice"), before[0].Reason)
	endsRoundsPassed.requireCount(t, s.mgr, s.encs, s.run, "alice", "bulls-strength")

	s.shortRest("alice")

	after := s.lifted("alice", "alice", bullsName)
	require.Len(t, after, 1, "the rest holding nothing told it no second time (the same reader)")

	s.say("alice", "guard-1", "bull-me")
	s.shortRest("alice")

	again := s.lifted("alice", "alice", bullsName)
	require.Len(t, again, 2, "a rest that ends a held status tells that one, once")
	require.Equal(t, []string{endsRoundsPassed.reason(t, s.mgr, s.run, "alice"), "rested"}, []string{again[0].Reason, again[1].Reason})
}

// Test 6. A turn passing in a fight that ends nothing authored tells no
// condition-removed entry: the count of everything told as ended stays what
// the one earlier ending made it.
func TestATurnPassingThatEndsNothingAuthoredTellsNothingEnded(t *testing.T) {
	s := newRunsOutScene(t, session.Pass{}, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-quick-tonic")
	s.activate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)
	s.wait("alice")
	s.wait("alice")
	require.Len(t, s.everLifted("alice"), 1, "the tonic's ending was told (the reader that will be asked again)")
	s.swing("alice", "sparrer")

	s.endTurn("alice")
	s.endTurn("bob")

	require.Len(t, s.everLifted("alice"), 1, "two turns passed and nothing more was told as ended")
}
