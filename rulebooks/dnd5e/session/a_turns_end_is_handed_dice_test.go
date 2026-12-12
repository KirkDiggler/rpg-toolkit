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
	return newTurnsEndSceneSharing(t, driver, "", sheets...)
}

// newTurnsEndSceneSharing overrides only the compiled fixture's party setting
// when a test needs to separate direct delivery from sharing.
func newTurnsEndSceneSharing(t *testing.T, driver session.TurnDriver, sharing encounter.Sharing, sheets ...*character.Data) *statusScene {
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
	if sharing != "" {
		s.compiled.Field.Sharing = sharing
	}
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
	return frightenedInAFightSharing(t, "")
}

func frightenedInAFightSharing(t *testing.T, sharing encounter.Sharing) *statusScene {
	t.Helper()
	s := newTurnsEndSceneSharing(t, session.Pass{}, sharing, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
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

const asleepName = "Asleep"

// asleepInAFight is the scene the hit examples start from: alice is given
// Asleep by a spoken line, carol is given Frightened (so that her story holds a
// giving to compare with) and walked behind the corner wall, and
// alice's strike at the sparrer starts the fight, under the canonical creature
// driver so the sparrer plays its own turn. Bob stands beside alice and sees her.
func asleepInAFight(t *testing.T) *statusScene {
	t.Helper()
	s := newTurnsEndScene(t, session.Driver(), fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.say("carol", "guard-1", "frighten-me")
	s.hideBehindTheCornerWall("carol")
	s.swing("alice", "sparrer")
	s.say("alice", "guard-1", "sleep-me")
	require.Equal(t, 1, s.holds("alice", asleepName), "alice holds Asleep in the fight")
	return s
}

// passTurnsAround ends the turn of whoever holds it, member by member, until
// the member given holds it again, so every creature in between has played.
func (s *statusScene) passTurnsAround(until string) {
	s.t.Helper()
	for i := 0; i < 8; i++ {
		turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: until})
		require.NoError(s.t, err)
		if i > 0 && turn.Active == until {
			return
		}
		s.endTurn(turn.Active)
	}
	require.FailNow(s.t, "the turn never came back to "+until)
}

// Test 6. A creature's strike that hits and deals damage ends Asleep: alice and
// bob, who sees her, are each handed one ending named Asleep with the reason
// damaged. Carol, behind the wall, is handed none: her story returned her own
// Frightened giving before and returns the same list after.
func TestAHitThatDealsDamageEndsAsleepAndIsToldOnceToWhoSeesTheHolder(t *testing.T) {
	s := asleepInAFight(t)
	carolStory := []statusTell{{Holder: "carol", Name: frightenedName}}
	require.Equal(t, carolStory, s.storyTellsAfter("carol", 0), "carol's reader returns her own giving")
	s.d20.next(20)
	mark := map[string]uint64{"alice": s.storyMark("alice"), "bob": s.storyMark("bob")}

	s.passTurnsAround("alice")

	require.Zero(t, s.d20.left(), "the sparrer's strike drew the scripted hit")
	require.Zero(t, s.holds("alice", asleepName), "the hit ended Asleep")
	ended := []statusTell{{Holder: "alice", Name: asleepName, Ended: true, Reason: "damaged"}}
	require.Equal(t, ended, s.storyTellsAfter("alice", mark["alice"]), "alice is handed one ending, damaged")
	require.Equal(t, ended, s.storyTellsAfter("bob", mark["bob"]), "bob, who sees her, is handed the same")
	require.Equal(t, carolStory, s.storyTellsAfter("carol", 0), "carol is handed no ending")
}

// Test 7. A creature's strike that misses ends nothing: Asleep is still held
// (the reader that showed it held before the strike) and alice is handed no
// ending (her reader returned her givings before and returns the same after).
func TestAMissEndsNothingAndAsleepIsStillHeld(t *testing.T) {
	s := asleepInAFight(t)
	before := s.storyTellsAfter("alice", 0)
	require.Contains(t, before, statusTell{Holder: "alice", Name: asleepName}, "alice's reader returns her giving")
	s.d20.next(1)

	s.passTurnsAround("alice")

	require.Zero(t, s.d20.left(), "the sparrer's strike drew the scripted miss")
	require.Equal(t, 1, s.holds("alice", asleepName), "a miss leaves Asleep held")
	require.Equal(t, before, s.storyTellsAfter("alice", 0), "alice is handed no ending")
}

const dazedName = "Dazed"

// dazedInAFight is the asleepInAFight scene with alice given Dazed, a status
// that asks its holder for a constitution save when damaged, instead of Asleep.
func dazedInAFight(t *testing.T) *statusScene {
	t.Helper()
	s := newTurnsEndScene(t, session.Driver(), fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.say("carol", "guard-1", "frighten-me")
	s.hideBehindTheCornerWall("carol")
	s.swing("alice", "sparrer")
	s.say("alice", "guard-1", "daze-me")
	require.Equal(t, 1, s.holds("alice", dazedName), "alice holds Dazed in the fight")
	return s
}

// Test 8. A hit asks the holder for a save and a failed die ends Dazed: alice
// and bob, who sees her, are each handed one ending named Dazed with the reason
// save_failed; carol, behind the wall, is handed none (her reader returned her
// own giving before and returns the same list after).
func TestAHitThatAsksForASaveEndsDazedWhenTheDieFailsAndIsToldOnce(t *testing.T) {
	s := dazedInAFight(t)
	carolStory := []statusTell{{Holder: "carol", Name: frightenedName}}
	require.Equal(t, carolStory, s.storyTellsAfter("carol", 0), "carol's reader returns her own giving")
	s.d20.next(20, 1)
	mark := map[string]uint64{"alice": s.storyMark("alice"), "bob": s.storyMark("bob")}

	s.passTurnsAround("alice")

	require.Zero(t, s.d20.left(), "the sparrer's strike and alice's save drew the two scripted dice")
	require.Zero(t, s.holds("alice", dazedName), "the failed save ended Dazed")
	ended := []statusTell{{Holder: "alice", Name: dazedName, Ended: true, Reason: "save_failed"}}
	require.Equal(t, ended, s.storyTellsAfter("alice", mark["alice"]), "alice is handed one ending, save_failed")
	require.Equal(t, ended, s.storyTellsAfter("bob", mark["bob"]), "bob, who sees her, is handed the same")
	require.Equal(t, carolStory, s.storyTellsAfter("carol", 0), "carol is handed no ending")
}

// Test 9. A hit asks the holder for a save and a passed die leaves Dazed held:
// the same reader that showed it held shows it held after, and alice is handed
// no ending (her reader returned her givings before and returns the same after).
func TestAHitThatAsksForASaveLeavesDazedHeldWhenTheDiePasses(t *testing.T) {
	s := dazedInAFight(t)
	before := s.storyTellsAfter("alice", 0)
	require.Contains(t, before, statusTell{Holder: "alice", Name: dazedName}, "alice's reader returns her giving")
	s.d20.next(20, 20)

	s.passTurnsAround("alice")

	require.Zero(t, s.d20.left(), "the sparrer's strike and alice's save drew the two scripted dice")
	require.Equal(t, 1, s.holds("alice", dazedName), "a passed save leaves Dazed held")
	require.Equal(t, before, s.storyTellsAfter("alice", 0), "alice is handed no ending")
}
