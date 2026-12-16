// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const chorusName = "Fleeting chorus"

type nextTurnScene struct{ *statusScene }

func newNextTurnScene(t *testing.T) *nextTurnScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	s.chars = newFakeCharacters(fighter("alice", 40), fighter("bob", 40))
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: s.acts, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile("testdata/next-turn-on-two-clocks.yaml")
	require.NoError(t, err)
	s.compiled, err = dungeonspec.Load(raw)
	require.NoError(t, err, "the authored site loads")
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "next-turn-on-two-clocks", Dungeon: &s.compiled, Party: []string{"alice", "bob"},
	})
	require.NoError(t, err)
	return &nextTurnScene{s}
}

func (s *nextTurnScene) turn() *session.TurnOutput {
	s.t.Helper()
	turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: "alice"})
	require.NoError(s.t, err)
	return turn
}

func (s *nextTurnScene) fight() *session.TurnOutput {
	s.t.Helper()
	// The plain challenge starts the fight without spending a world round.
	// Initiative draws in sorted member order.
	s.d20.next(19, 2, 12)
	s.say("alice", "sparrer", "challenge")
	turn := s.turn()
	require.Equal(s.t, session.ClockTurn, turn.Clock)
	require.Equal(s.t, []string{"alice", "sparrer", "bob"}, turn.Order, "A, H, G")
	require.Equal(s.t, "alice", turn.Active)
	return turn
}

func (s *nextTurnScene) highWater() int { return s.encs.byID[s.run].Clock.HighWater }

func (s *nextTurnScene) sparrerHolds(id string) bool {
	s.t.Helper()
	facts, err := session.SheetFactsForTest(context.Background(), s.mgr, s.run, "sparrer")
	require.NoError(s.t, err)
	return slices.Contains(facts.Statuses, id)
}

type nextTurnEnding struct{ holder, name, reason string }

// endings reads each reader's own story, not acts folded with their party.
func (s *nextTurnScene) endings(want ...nextTurnEnding) {
	s.t.Helper()
	for _, reader := range []string{"alice", "bob"} {
		var got []nextTurnEnding
		for _, beat := range beatsNamed(storyBeats(s.t, s.mgr, s.run, reader), encounter.BeatActivationResult) {
			r, _ := beat.Fields["result"].(map[string]any)
			if r["kind"] != string(encounter.ResultConditionRemoved) {
				continue
			}
			holder, _ := beat.Fields["actor"].(string)
			name, _ := r["name"].(string)
			reason, _ := r["reason"].(string)
			got = append(got, nextTurnEnding{holder, name, reason})
		}
		require.ElementsMatch(s.t, want, got, "%s's own ending rows", reader)
	}
}

func TestNextTurnR1PlainLineEndsAtOneWait(t *testing.T) {
	s := newNextTurnScene(t)
	start := s.highWater()
	s.givenBy("alice", "gust-me")
	require.Equal(t, start, s.highWater(), "a plain line pays no world round")
	require.Equal(t, 1, s.holds("alice", gustName))
	s.endings()
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	require.Zero(t, s.holds("alice", gustName), "one Wait ends the gust")
	s.endings(nextTurnEnding{"alice", gustName, "next_turn"})
}

func TestNextTurnR2EndsOnSixthStep(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "gust-me")
	start := s.highWater()
	ctx := context.Background()
	a, err := s.mgr.Where(ctx, &session.WhereInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	b, err := s.mgr.Where(ctx, &session.WhereInput{Session: s.run, Member: "bob"})
	require.NoError(t, err)
	there := spatial.Position{X: a.Position.X - 1, Y: a.Position.Y}
	if there == b.Position {
		there.X += 2
	}
	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice",
		Path: []spatial.Position{there, a.Position, there, a.Position, there}})
	require.NoError(t, err)
	require.Equal(t, session.MovementCompleted, out.Status)
	require.Equal(t, start, s.highWater())
	require.Equal(t, 1, s.holds("alice", gustName), "five steps are not a pace")
	s.endings()
	out, err = s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{a.Position}})
	require.NoError(t, err)
	require.Equal(t, session.MovementCompleted, out.Status)
	require.Equal(t, start+1, s.highWater())
	require.Zero(t, s.holds("alice", gustName), "the sixth step ends the gust")
	s.endings(nextTurnEnding{"alice", gustName, "next_turn"})
}

func TestNextTurnR3RoundWrapDoesNotEndBeforeHoldersTurn(t *testing.T) {
	s := newNextTurnScene(t)
	first := s.fight()
	s.endTurn("alice") // H (sparrer) plays and passes before G (Bob).
	require.Equal(t, "bob", s.turn().Active)
	s.say("bob", "sparrer", "gust-you")
	require.True(t, s.sparrerHolds("gust"), "G's line gave H the gust on G's turn")
	start := s.highWater()
	s.endTurn("bob")
	turn := s.turn()
	require.Equal(t, first.Round+1, turn.Round)
	require.Equal(t, start+1, s.highWater(), "the wrap would have fired a one-round timer")
	require.Equal(t, "alice", turn.Active)
	require.True(t, s.sparrerHolds("gust"), "H still holds the gust after the round wraps to A")
	s.endings()
	s.endTurn("alice") // H starts its turn, then passes to G.
	require.Equal(t, "bob", s.turn().Active)
	require.False(t, s.sparrerHolds("gust"), "H's turn ended the gust")
	s.endings(nextTurnEnding{"sparrer", gustName, "next_turn"})
}

func TestNextTurnR4FightEndsBeforeHoldersTurn(t *testing.T) {
	s := newNextTurnScene(t)
	s.fight()
	s.endTurn("alice")
	require.Equal(t, "bob", s.turn().Active)
	s.say("bob", "sparrer", "gust-you")
	require.True(t, s.sparrerHolds("gust"))
	start := s.highWater()
	s.dissolve("bob")
	require.Equal(t, session.ClockWorld, s.turn().Clock)
	require.Equal(t, start, s.highWater(), "dissolving spends no round")
	require.True(t, s.sparrerHolds("gust"), "the fight's end itself did not end the gust")
	s.endings()
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	require.False(t, s.sparrerHolds("gust"), "the first world round after the fight ends the gust")
	s.endings(nextTurnEnding{"sparrer", gustName, "next_turn"})
}

func TestNextTurnR5FightBeforeWorldRiseAsBuilt(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "gust-me")
	require.Equal(t, 1, s.holds("alice", gustName))
	s.endings()
	start := s.highWater()
	s.fight()
	require.Equal(t, start, s.highWater(), "the fight starts before the world clock rises")
	require.Zero(t, s.holds("alice", gustName), "Alice opens the fight and her first turn ends the gust")
	s.endings(nextTurnEnding{"alice", gustName, "next_turn"})
	s.endTurn("alice")
	s.endTurn("bob")
	s.endings(nextTurnEnding{"alice", gustName, "next_turn"})
}

func TestNextTurnR6GiversClockEndsEveryKeptReceiver(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "chorus-us")
	for _, receiver := range []string{"alice", "bob"} {
		require.Equal(t, 1, s.holds(receiver, chorusName), receiver)
	}
	s.endings()
	lapses, start := s.encs.byID[s.run].Lapses, s.highWater()
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	for _, receiver := range []string{"alice", "bob"} {
		require.Zero(t, s.holds(receiver, chorusName), receiver)
	}
	// The unchanged linked-ending projection tells the keeper's removal too.
	s.endings(nextTurnEnding{"alice", chorusName, "next_turn"}, nextTurnEnding{"bob", chorusName, "next_turn"},
		nextTurnEnding{"guard-1", chorusName, "next_turn"})
	require.Len(t, lapses, 1, "one application and one timer, not one per receiver")
	require.Equal(t, encounter.MemberID("guard-1"), lapses[0].Member, "the giver's clock, not the receivers'")
	require.EqualValues(t, start+1, lapses[0].At)
	require.NotEmpty(t, lapses[0].Count, "the rules' named wait, not the giving's own timer")
}

func TestNextTurnR7SameKeptGivingStartsOverAsBuilt(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "chorus-us", "chorus-us")
	for _, reader := range []string{"alice", "bob"} {
		var restarted []string
		for _, beat := range beatsNamed(storyBeats(t, s.mgr, s.run, reader), encounter.BeatActivationResult) {
			r, _ := beat.Fields["result"].(map[string]any)
			if r["name"] == chorusName && r["detail"] == "starts over" {
				holder, _ := beat.Fields["actor"].(string)
				restarted = append(restarted, holder)
			}
		}
		require.ElementsMatch(t, []string{"alice", "bob"}, restarted, "%s's own restart rows", reader)
	}
	require.Empty(t, s.encs.byID[s.run].Lapses, "the repeat clears the count and announces no new wait")
	start := s.highWater()
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	for _, receiver := range []string{"alice", "bob"} {
		require.Equal(t, 1, s.holds(receiver, chorusName), receiver+" remains held across the rise")
	}
	s.endings()
}

func TestNextTurnControlThreeRoundTimerUnchanged(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "three-me")
	lapses := s.encs.byID[s.run].Lapses
	require.Len(t, lapses, 1)
	require.Empty(t, lapses[0].Count, "only the giving's own timer")
	require.EqualValues(t, s.highWater()+3, lapses[0].At)
	for range 2 {
		s.wait("alice")
		require.Equal(t, 1, s.holds("alice", "Three-round mark"))
	}
	s.endings()
	s.wait("alice")
	require.Zero(t, s.holds("alice", "Three-round mark"))
	s.endings(nextTurnEnding{"alice", "Three-round mark", "rounds_passed"})
}

func TestNextTurnControlEarlierOfBothEndingsWins(t *testing.T) {
	t.Run("next turn first", func(t *testing.T) {
		s := newNextTurnScene(t)
		s.givenBy("alice", "both-me")
		require.Equal(t, 1, s.holds("alice", "Double deadline"))
		s.wait("alice")
		require.Zero(t, s.holds("alice", "Double deadline"))
		want := nextTurnEnding{"alice", "Double deadline", "next_turn"}
		s.endings(want)
		s.wait("alice")
		s.wait("alice")
		s.endings(want)
	})
	t.Run("rounds first", func(t *testing.T) {
		s := newNextTurnScene(t)
		s.fight()
		s.endTurn("alice")
		s.say("bob", "sparrer", "both-you")
		require.True(t, s.sparrerHolds("both"))
		s.endTurn("bob")
		require.Equal(t, "alice", s.turn().Active)
		require.False(t, s.sparrerHolds("both"), "the round wraps before the sparrer's turn")
		want := nextTurnEnding{"sparrer", "Double deadline", "rounds_passed"}
		s.endings(want)
		s.endTurn("alice")
		s.endings(want)
	})
}

func TestNextTurnControlNamedCountUnchanged(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "named-me")
	s.wait("alice")
	require.Empty(t, s.encs.byID[s.run].Lapses)
	s.givenBy("alice", "bell-me")
	require.Len(t, s.encs.byID[s.run].Lapses, 1)
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", "Named deadline"))
	s.endings()
	s.wait("alice")
	require.Zero(t, s.holds("alice", "Named deadline"))
	s.endings(nextTurnEnding{"alice", "Named deadline", "rounds_after_given_bell"})
}

func TestNextTurnControlNoEndingArmsNothing(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "plain-me")
	require.Empty(t, s.encs.byID[s.run].Lapses)
	s.wait("alice")
	require.Zero(t, s.holds("alice", "Plain dose"), "the dose does its act but holds nothing")
	s.endings()
}
