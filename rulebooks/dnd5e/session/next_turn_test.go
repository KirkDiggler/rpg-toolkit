// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const chorusName = "Fleeting chorus"

type nextTurnScene struct{ *statusScene }

func newNextTurnScene(t *testing.T, otherMembers ...string) *nextTurnScene {
	t.Helper()
	return launchNextTurnScene(t, otherMembers...)
}

// launchNextTurnScene is [newNextTurnScene]: statuses live
// ([session.Config.StatusesLive]) and every sheet on its statuses.
func launchNextTurnScene(t *testing.T, otherMembers ...string) *nextTurnScene {
	t.Helper()
	return hostNextTurnScene(t, true, otherMembers...)
}

// newNextTurnSceneOnConditions is the scene with statuses not live, for a
// test not yet live: a legacy subject kept until the flip, or one whose live
// run is a finding awaiting its ruling.
func newNextTurnSceneOnConditions(t *testing.T, otherMembers ...string) *nextTurnScene {
	t.Helper()
	return hostNextTurnScene(t, false, otherMembers...)
}

// hostNextTurnScene launches the two-clocks site with statuses live or not.
func hostNextTurnScene(t *testing.T, live bool, otherMembers ...string) *nextTurnScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	party := append([]string{"alice", "bob"}, otherMembers...)
	sheets := make([]*character.Data, 0, len(party))
	for _, member := range party {
		sheets = append(sheets, fighter(member, 40))
	}
	s.chars = newFakeCharacters(sheets...)
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		StatusesLive: live, Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile("testdata/next-turn-on-two-clocks.yaml")
	require.NoError(t, err)
	s.compiled, err = dungeonspec.Load(raw)
	require.NoError(t, err, "the authored site loads")
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "next-turn-on-two-clocks", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	if live {
		lookAgainOnStatuses(t, s.mgr, s.chars, s.sess, s.run)
		require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")
	}
	return &nextTurnScene{s}
}

func (s *nextTurnScene) turn() *session.TurnOutput {
	s.t.Helper()
	return s.turnFor("alice")
}

func (s *nextTurnScene) turnFor(member string) *session.TurnOutput {
	s.t.Helper()
	turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: member})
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
		s.endingsFor(reader, want...)
	}
}

func (s *nextTurnScene) endingsFor(reader string, want ...nextTurnEnding) {
	s.t.Helper()
	require.ElementsMatch(s.t, want, s.endingRows(reader), "%s's own ending rows", reader)
}

// endingRows is every removal reader's own story tells, in order.
func (s *nextTurnScene) endingRows(reader string) []nextTurnEnding {
	s.t.Helper()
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
	return got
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

// NOT YET LIVE (a finding awaiting the keeper ruling): live, the keeper's
// own record (guard-1's) ending is not told, as its bookkeeping.
func TestNextTurnR6GiversClockEndsEveryKeptReceiver(t *testing.T) {
	s := newNextTurnSceneOnConditions(t)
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
	require.NotEqual(t, ownCountName(t, s.mgr, s.run, string(lapses[0].Member)), lapses[0].Count, "the rules' named wait, not the giving's own timer")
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
	// THE ONE SYSTEM ALICE IS READ THROUGH decides what the repeat does to the
	// count: on statuses it is ruled to start the count over and announce the
	// wait, as the first giving did (R6); legacy's quirk, clearing the count
	// and announcing none, stays pinned for legacy.
	if heldOf(t, s.mgr, s.run, "alice").Statuses {
		lapses, start := s.encs.byID[s.run].Lapses, s.highWater()
		require.Len(t, lapses, 1, "the repeat starts the count over: one application and one timer")
		require.Equal(t, encounter.MemberID("guard-1"), lapses[0].Member, "on the giver's clock, not the receivers'")
		require.EqualValues(t, start+1, lapses[0].At, "due at the next rise, counted from the repeat")
		s.wait("alice")
		require.Equal(t, start+1, s.highWater())
		for _, receiver := range []string{"alice", "bob"} {
			require.Zero(t, s.holds(receiver, chorusName), receiver+" is ended by the restarted count")
		}
		// Each receiver's ending is told to both readers. Whether the keeper's
		// own record is told after a restart is not pinned here (the first
		// count tells it, R6; after a restart it is not told today).
		for _, reader := range []string{"alice", "bob"} {
			got := s.endingRows(reader)
			for _, receiver := range []string{"alice", "bob"} {
				require.Contains(t, got, nextTurnEnding{receiver, chorusName, "next_turn"}, "%s reads %s's ending", reader, receiver)
			}
		}
		return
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

func TestNextTurnR8LateJoinerEndsAtRoundWrapAsBuilt(t *testing.T) {
	s := newNextTurnScene(t, "carol")
	ctx := context.Background()
	_, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{
		axial(-5, 11), axial(-5, 10), axial(-4, 9), axial(-4, 8), axial(-5, 8), axial(-6, 8), axial(-7, 9), axial(-8, 9),
	}})
	require.NoError(t, err, "Alice walks behind the yard screen")
	enc, err := s.mgr.LoadWorldForTest(ctx, s.run)
	require.NoError(t, err)
	seen, known := enc.SeesWithin("sparrer", "alice", 100)
	require.True(t, known)
	require.False(t, seen, "the sparrer cannot see Alice behind the screen")
	approach := s.highWater()
	s.wait("bob") // Catch up with Alice's approach pace before the fight starts.
	require.Equal(t, approach, s.highWater())
	s.d20.next(2, 19, 10) // Bob, Carol, sparrer.
	s.say("bob", "sparrer", "challenge")
	first := s.turnFor("bob")
	require.Equal(t, []string{"carol", "sparrer", "bob"}, first.Order)
	require.Equal(t, "carol", first.Active)
	s.endTurn("carol")
	s.endTurn("bob") // Round one only seats joiners after the active slot.
	s.endTurn("carol")
	fight := s.turnFor("bob")
	require.Equal(t, first.Round+1, fight.Round)
	require.Equal(t, "bob", fight.Active)
	require.Equal(t, session.ClockWorld, s.turn().Clock, "Alice is still screened off")
	start := s.highWater()
	s.givenBy("alice", "gust-me")
	require.Equal(t, 1, s.holds("alice", gustName))
	lapses := s.encs.byID[s.run].Lapses
	require.Len(t, lapses, 1)
	require.EqualValues(t, start+1, lapses[0].At)
	s.d20.next(15) // Alice's place has already passed in this round.
	moved, err := s.mgr.Move(ctx, &session.MoveInput{Session: s.run, Member: "alice", Path: []spatial.Position{axial(-7, 9), axial(-6, 9)}})
	require.NoError(t, err)
	require.True(t, moved.JoinedCombat)
	require.Nil(t, moved.Formed, "the fight was already running")
	joined := s.turn()
	require.Equal(t, []string{"carol", "alice", "sparrer", "bob"}, joined.Order)
	require.Equal(t, "bob", joined.Active)
	require.Equal(t, fight.Round, joined.Round)
	transfers := beatsNamed(storyBeats(t, s.mgr, s.run, "alice"), encounter.BeatTransferred)
	require.Len(t, transfers, 1)
	require.Equal(t, "alice", transfers[0].Fields["member"])
	require.EqualValues(t, fight.Round+1, transfers[0].Fields["first_round"], "Alice did not get a turn in the round she joined")
	require.Equal(t, start, s.highWater(), "no world rise between giving and joining")
	require.Equal(t, 1, s.holds("alice", gustName))
	s.endings()
	s.endingsFor("carol")

	s.endTurn("bob")
	wrapped := s.turn()
	require.Equal(t, fight.Round+1, wrapped.Round)
	require.Equal(t, start+1, s.highWater())
	require.Equal(t, "carol", wrapped.Active, "the round wraps before Alice's first turn")
	require.Zero(t, s.holds("alice", gustName), "the carried deadline expires at the wrap")
	want := nextTurnEnding{"alice", gustName, "next_turn"}
	s.endingsFor("alice", want)
	s.endingsFor("bob")
	s.endingsFor("carol")
	s.endTurn("carol")
	require.Equal(t, "alice", s.turn().Active)
	s.endingsFor("alice", want)
	s.endingsFor("bob")
	s.endingsFor("carol")
}

// NOT YET LIVE (a finding stopped at the lead): live, the restart arms the
// renewed holding's wait again rather than clearing it.
func TestNextTurnR9OrdinaryRestartClearsTheWaitAsBuilt(t *testing.T) {
	s := newNextTurnSceneOnConditions(t)
	const name = "Renewed gust"
	s.givenBy("alice", "renew-me")
	require.Equal(t, 1, s.holds("alice", name))
	require.Len(t, s.encs.byID[s.run].Lapses, 1, "the first giving did arm a wait")
	s.givenBy("alice", "renew-me")
	for _, reader := range []string{"alice", "bob"} {
		var restarted []string
		for _, beat := range beatsNamed(storyBeats(t, s.mgr, s.run, reader), encounter.BeatActivationResult) {
			r, _ := beat.Fields["result"].(map[string]any)
			if r["name"] == name && r["detail"] == "starts over" {
				holder, _ := beat.Fields["actor"].(string)
				restarted = append(restarted, holder)
			}
		}
		require.Equal(t, []string{"alice"}, restarted, "%s's own restart rows", reader)
	}
	require.Empty(t, s.encs.byID[s.run].Lapses, "the restart clears the count but announces no wait")
	start := s.highWater()
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	require.Equal(t, 1, s.holds("alice", name))
	s.endings()

	s.fight()
	require.Zero(t, s.holds("alice", name), "Alice's opening turn still ends the renewed gust")
	s.endings(nextTurnEnding{"alice", name, "next_turn"})
}

func TestNextTurnControlThreeRoundTimerUnchanged(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "three-me")
	lapses := s.encs.byID[s.run].Lapses
	require.Len(t, lapses, 1)
	require.Equal(t, ownCountName(t, s.mgr, s.run, string(lapses[0].Member)), lapses[0].Count, "only the giving's own timer")
	require.EqualValues(t, s.highWater()+3, lapses[0].At)
	for range 2 {
		s.wait("alice")
		require.Equal(t, 1, s.holds("alice", "Three-round mark"))
	}
	s.endings()
	s.wait("alice")
	require.Zero(t, s.holds("alice", "Three-round mark"))
	s.endings(nextTurnEnding{"alice", "Three-round mark", endsRoundsPassed.reason(t, s.mgr, s.run, "alice")})
	endsRoundsPassed.requireCount(t, s.mgr, s.encs, s.run, "alice", "three")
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
		want := nextTurnEnding{"sparrer", "Double deadline", endsRoundsPassed.reason(t, s.mgr, s.run, "sparrer")}
		endsRoundsPassed.requireCount(t, s.mgr, s.encs, s.run, "sparrer", "both")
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
	s.endings(nextTurnEnding{"alice", "Named deadline", endsAfterBell.reason(t, s.mgr, s.run, "alice")})
	endsAfterBell.requireCount(t, s.mgr, s.encs, s.run, "alice", "named")
}

func TestNextTurnControlNoEndingArmsNothing(t *testing.T) {
	s := newNextTurnScene(t)
	s.givenBy("alice", "plain-me")
	require.Empty(t, s.encs.byID[s.run].Lapses)
	s.wait("alice")
	require.Zero(t, s.holds("alice", "Plain dose"), "the dose does its act but holds nothing")
	s.endings()
}

// TestAKeptGivingThatStartsOverShowsItsWordsAgainOnStatuses verifies the
// open case of the act audit: a kept giving (kept by its giver) whose status
// starts over and does something when given, given a second time by a line
// with statuses live. The second giving does its when-given act again, and
// session lands it by the line's route (the giving's own outcome), shown to
// each receiver once per giving; nothing is refused or dropped.
func TestAKeptGivingThatStartsOverShowsItsWordsAgainOnStatuses(t *testing.T) {
	s := launchNextTurnScene(t)
	s.givenBy("alice", "chant-us")
	for _, receiver := range []string{"alice", "bob"} {
		require.Equal(t, 1, timesShown(s.shown(receiver), chantWords), receiver+" is shown the words at the first giving")
	}
	s.givenBy("alice", "chant-us")
	for _, receiver := range []string{"alice", "bob"} {
		require.Equal(t, 1, s.holds(receiver, "Kept chant"), receiver+" holds the one chant")
		require.Equal(t, 2, timesShown(s.shown(receiver), chantWords), receiver+" is shown the words again as it starts over")
	}
}

// chantWords is what the kept chant says when given.
const chantWords = "The chant takes up again."
