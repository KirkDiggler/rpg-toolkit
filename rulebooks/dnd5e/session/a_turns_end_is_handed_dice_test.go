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

// A TURN'S END IS HANDED DICE (rpg-project#1741, rpg-project#1670). One small
// site (testdata/a-turns-end-is-handed-dice-walk.yaml): the landing-ended
// gatehouse with one guard, a corner wall, and Frightened, which asks its
// holder for a wisdom save (DC 13) at the end of each of the holder's turns and
// ends on a success. Every example is a played run through the session's doors;
// the dice are the d20s the scene scripts.
const (
	turnsEndSitePath = "testdata/a-turns-end-is-handed-dice-walk.yaml"
	frightenedName   = "Frightened"
)

// newTurnsEndScene launches the site in free roam, under the turn driver
// given, for the sheets given.
func newTurnsEndScene(t *testing.T, driver session.TurnDriver, sheets ...*character.Data) *statusScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	s.chars = newFakeCharacters(sheets...)
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: s.acts, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: driver, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(turnsEndSitePath)
	require.NoError(t, err)
	s.compiled, err = dungeonspec.Load(raw)
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "turns-end-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	return s
}

// frightenedInAFight is the scene every turn-end example starts from: alice
// and carol are each given Frightened by a spoken line, carol walks behind the
// corner wall, and alice's strike at the guard starts the fight. Bob stands
// beside alice and sees her.
func frightenedInAFight(t *testing.T) *statusScene {
	t.Helper()
	s := newTurnsEndScene(t, session.Pass{}, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.say("carol", "guard-1", "frighten-me")
	s.hideBehindTheCornerWall("carol")
	s.swing("alice", "sparrer")
	s.say("alice", "guard-1", "frighten-me")
	require.Equal(t, 1, s.holds("alice", frightenedName), "alice holds Frightened in the fight")
	turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, session.ClockTurn, turn.Clock, "the fight is on")
	return s
}

// Test 1. A status that asks its holder for a save at each turn's end: the
// holder's turn ends and the verb succeeds, with the dice the session holds.
func TestATurnEndThatAsksForASaveDoesNotRefuseTheVerb(t *testing.T) {
	s := frightenedInAFight(t)
	s.d20.next(1)

	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{
		Session: s.run, Member: "alice", DeclarationID: currentEndTurnID(t, s.mgr, s.run, "alice"),
	})

	require.NoError(t, err, "the turn's end is not refused for want of a roller")
}

// Test 2. A failed save leaves the status: it is still held, the one die is
// spent, and nobody is handed an ending (the reader that showed carol's own
// giving and alice's before the turn ends shows the same after).
func TestAFailedSaveAtATurnsEndLeavesTheStatusAndTellsNoEnding(t *testing.T) {
	s := frightenedInAFight(t)
	aliceBefore, bobBefore, carolBefore := s.storyTellsAfter("alice", 0), s.storyTellsAfter("bob", 0), s.storyTellsAfter("carol", 0)
	seenGivings := []statusTell{{Holder: "carol", Name: frightenedName}, {Holder: "alice", Name: frightenedName}}
	require.Equal(t, seenGivings, aliceBefore, "alice was handed carol's giving (she saw it) and her own")
	require.Equal(t, seenGivings, bobBefore, "bob was handed the same")
	require.Equal(t, []statusTell{{Holder: "carol", Name: frightenedName}}, carolBefore, "carol was handed her own giving only")
	s.d20.next(1, 20)

	s.endTurn("alice")

	require.Equal(t, 1, s.d20.left(), "the one save was rolled: one scripted die is left")
	require.Equal(t, 1, s.holds("alice", frightenedName), "a failed save leaves Frightened held")
	require.Equal(t, aliceBefore, s.storyTellsAfter("alice", 0), "alice is handed no ending")
	require.Equal(t, bobBefore, s.storyTellsAfter("bob", 0), "bob is handed none")
	require.Equal(t, carolBefore, s.storyTellsAfter("carol", 0), "carol is handed none")
}

// Test 3. A passing save ends the status: alice and bob, who sees her, are each
// handed one ending named Frightened with the reason saved; carol, behind the
// wall, is handed none (the same reader returned only her own giving before and after).
func TestAPassedSaveAtATurnsEndEndsTheStatusAndIsToldToWhoSeesTheHolder(t *testing.T) {
	s := frightenedInAFight(t)
	carolGiving := []statusTell{{Holder: "carol", Name: frightenedName}}
	require.Equal(t, carolGiving, s.storyTellsAfter("carol", 0), "carol's reader returns her own giving")
	mark := map[string]uint64{"alice": s.storyMark("alice"), "bob": s.storyMark("bob"), "carol": s.storyMark("carol")}
	s.d20.next(20)

	s.endTurn("alice")

	require.Zero(t, s.holds("alice", frightenedName), "a passed save ends Frightened")
	ended := []statusTell{{Holder: "alice", Name: frightenedName, Ended: true, Reason: "saved"}}
	require.Equal(t, ended, s.storyTellsAfter("alice", mark["alice"]), "alice is handed one ending, saved")
	require.Equal(t, ended, s.storyTellsAfter("bob", mark["bob"]), "bob, who sees her, is handed the same")
	require.Equal(t, carolGiving, s.storyTellsAfter("carol", 0), "carol is handed no ending of alice's")
	require.Empty(t, s.storyTellsAfter("carol", mark["carol"]), "nothing new reached carol")
}

// Test 4. Another member's turn end rolls nothing for alice: after alice's turn
// the die left is the same after bob's turn ends.
func TestAnotherMembersTurnEndRollsNothingForAlice(t *testing.T) {
	s := frightenedInAFight(t)
	s.d20.next(1, 20)
	s.endTurn("alice")
	require.Equal(t, 1, s.d20.left(), "alice's own turn end rolled her one save")

	s.endTurn("bob")

	require.Equal(t, 1, s.d20.left(), "bob's turn end rolled nothing for alice (the die left is unspent)")
	require.Equal(t, 1, s.holds("alice", frightenedName), "and Frightened is still held")
}

// Test 5. Outside a fight no turn ends: alice holds Frightened through a round
// of free roam, is asked for no save and no die is drawn.
func TestOutsideAFightNothingAsksForTheSave(t *testing.T) {
	s := newTurnsEndScene(t, session.Pass{}, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "frighten-me")
	require.Equal(t, 1, s.holds("alice", frightenedName), "alice holds Frightened")
	s.d20.next(20)

	s.wait("alice")

	require.Equal(t, 1, s.d20.left(), "no save was rolled")
	require.Equal(t, 1, s.holds("alice", frightenedName), "Frightened is still held")
}
