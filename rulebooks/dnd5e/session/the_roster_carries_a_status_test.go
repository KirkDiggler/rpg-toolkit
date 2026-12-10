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
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// THE ROSTER CARRIES WHAT A HELD STATUS SHOWS (rpg-project#1715, slice 1722).
// One small site (testdata/the-roster-carries-a-status-walk.yaml): the status
// gatehouse with statuses that say what a body does and what is drawn on it,
// and a guard whose own authored default activity is thoughtful. Every reader
// here is the roster a viewer is handed, never the store.
const (
	rosterStatusSitePath = "testdata/the-roster-carries-a-status-walk.yaml"
	swayActivity         = "dnd5e:activities:drunken-sway"
	slumpActivity        = "dnd5e:activities:slumped"
	flamesVisual         = "dnd5e:visuals:flames"
	smokeVisual          = "dnd5e:visuals:smoke"
	glowVisual           = "dnd5e:visuals:glow"
)

// newRosterStatusScene launches the site in free roam for the sheets given.
func newRosterStatusScene(t *testing.T, sheets ...*character.Data) *statusScene {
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
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(rosterStatusSitePath)
	require.NoError(t, err)
	s.compiled, err = dungeonspec.Load(raw)
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "roster-status-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	return s
}

// rosterOf is the roster the member is handed: the one reader.
func (s *statusScene) rosterOf(member string) []session.PublicMember {
	s.t.Helper()
	out, err := s.mgr.Roster(context.Background(), &session.RosterInput{
		Session: s.run, Member: member, Player: "player-" + member,
	})
	require.NoError(s.t, err)
	return out.Members
}

// rowOf is the member's row of the roster the viewer is handed, and whether
// the viewer is handed one.
func (s *statusScene) rowOf(viewer, member string) (session.PublicMember, bool) {
	s.t.Helper()
	for _, row := range s.rosterOf(viewer) {
		if row.ID == member {
			return row, true
		}
	}
	return session.PublicMember{}, false
}

// mustRow is rowOf for a row the test needs there.
func (s *statusScene) mustRow(viewer, member string) session.PublicMember {
	s.t.Helper()
	row, found := s.rowOf(viewer, member)
	require.True(s.t, found, "%s is handed a row for %s", viewer, member)
	return row
}

// Test 1. A guard is given a status that says his body sways: the player who
// sees him reads it on his row, and his authored default activity is what the
// site wrote, unchanged.
func TestAGuardGivenAStatusThatMakesHisBodySwayIsReadSwayingByWhoSeesHim(t *testing.T) {
	s := newRosterStatusScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "sway-guard")

	row := s.mustRow("bob", "guard-1")

	require.Equal(t, swayActivity, row.StatusActivityRef, "bob sees the guard sway")
	require.Equal(t, "dnd5e:activities:thoughtful", row.DefaultActivityRef, "the authored default is unchanged beside it")
}

// hideBehindTheCornerWall walks the member to the cell behind the corner wall,
// where the party's start cannot see them.
func (s *statusScene) hideBehindTheCornerWall(member string) {
	s.t.Helper()
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: s.run, Member: member, Path: []spatial.Position{
		axial(-6, 11), axial(-6, 10), axial(-6, 9), axial(-6, 8), axial(-7, 8), axial(-7, 7), axial(-6, 7),
	}})
	require.NoError(s.t, err, "%s walks behind the corner wall", member)
}

// Test 2. The player who cannot see the guard reads nothing of what he shows,
// asserted after the seeing player's positive. She saw him before she walked
// out of sight, so her row is there, without it.
func TestAPlayerWhoCannotSeeTheGuardReadsNothingOfWhatHeShows(t *testing.T) {
	s := newRosterStatusScene(t, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", "sway-guard")
	require.Equal(t, swayActivity, s.mustRow("bob", "guard-1").StatusActivityRef, "the seeing player's positive")

	row := s.mustRow("carol", "guard-1")

	require.Equal(t, "dnd5e:activities:thoughtful", row.DefaultActivityRef, "she holds the guard as she last saw him")
	require.Empty(t, row.StatusActivityRef, "nothing of what he shows reaches her")
	require.Empty(t, row.StatusVisualRefs)
}

// Test 3. The status ends with the fight: the seeing player's row no longer
// carries it, after its positive in the same test.
func TestWhenTheGuardsStatusEndsTheSeeingPlayersRowNoLongerCarriesIt(t *testing.T) {
	s := newRosterStatusScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "sparrer", "slump-guard")
	require.Equal(t, slumpActivity, s.mustRow("bob", "sparrer").StatusActivityRef, "carried while held")
	s.swing("alice", "sparrer")
	s.dissolve("alice")

	row := s.mustRow("bob", "sparrer")

	require.Empty(t, row.StatusActivityRef, "gone when the status ended")
}

// Test 4. Memory: the seeing player loses sight, the status ends, and the row
// still carries what was last seen; on seeing the guard again it is gone.
func TestAPlayerWhoLostSightKeepsWhatWasLastSeenUntilSheSeesTheGuardAgain(t *testing.T) {
	s := newRosterStatusScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "sparrer", "slump-guard")
	require.Equal(t, slumpActivity, s.mustRow("bob", "sparrer").StatusActivityRef, "seen while held")
	s.hideBehindTheCornerWall("bob")
	s.swing("alice", "sparrer")
	s.dissolve("alice")
	require.Equal(t, slumpActivity, s.mustRow("bob", "sparrer").StatusActivityRef, "remembered as last seen")

	_, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: s.run, Member: "bob", Path: []spatial.Position{
		axial(-7, 7), axial(-7, 8), axial(-6, 8), axial(-6, 9), axial(-6, 10), axial(-6, 11),
	}})
	require.NoError(t, err, "bob walks back into sight")

	require.Empty(t, s.mustRow("bob", "sparrer").StatusActivityRef, "seen again, it is gone")
}

// Test 5. A player is given the status: another player who sees them reads it
// on their row, they read it on their OWN row, and a third who cannot see them
// reads nothing of it.
func TestATipsyPlayerIsReadSwayingByWhoSeesThemAndOnTheirOwnRow(t *testing.T) {
	s := newRosterStatusScene(t, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", "sway-me")

	require.Equal(t, swayActivity, s.mustRow("bob", "alice").StatusActivityRef, "bob sees alice sway")
	require.Equal(t, swayActivity, s.mustRow("alice", "alice").StatusActivityRef, "alice reads her own")
	require.Empty(t, s.mustRow("carol", "alice").StatusActivityRef, "carol, who cannot see her, reads nothing of it")
}

// Test 5b. The tipsy player's status ends (a rest): the player who saw it
// reads it gone, and their own row too, each after its positive.
func TestATipsyPlayersStatusEndingIsReadByWhoSeesThemAndOnTheirOwnRow(t *testing.T) {
	s := newRosterStatusScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "sway-me")
	require.Equal(t, swayActivity, s.mustRow("bob", "alice").StatusActivityRef, "bob's positive")
	require.Equal(t, swayActivity, s.mustRow("alice", "alice").StatusActivityRef, "alice's positive")
	s.shortRest("alice")

	require.Empty(t, s.mustRow("bob", "alice").StatusActivityRef, "gone for bob")
	require.Empty(t, s.mustRow("alice", "alice").StatusActivityRef, "gone on her own row")
}

// Test 6. Drawn: a status that draws two things carries both, in order; a
// body-moving status and a drawing one carry both fields.
func TestWhatIsDrawnOnTheGuardIsCarriedBesideWhatHisBodyDoes(t *testing.T) {
	s := newRosterStatusScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "aflame-guard")
	require.Equal(t, []string{flamesVisual, smokeVisual}, s.mustRow("bob", "guard-1").StatusVisualRefs, "both drawn, in order")

	s.say("alice", "guard-1", "slump-guard")

	row := s.mustRow("bob", "guard-1")
	require.Equal(t, slumpActivity, row.StatusActivityRef, "the body does")
	require.Equal(t, []string{flamesVisual, smokeVisual}, row.StatusVisualRefs, "and what is drawn stays")
}

// Test 7. Two statuses that move the body: the row carries the one given
// last; when it ends, the earlier one.
func TestOfTwoStatusesMovingTheBodyTheOneGivenLastShowsAndThenTheEarlier(t *testing.T) {
	s := newRosterStatusScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "sparrer", "sway-guard")
	require.Equal(t, swayActivity, s.mustRow("bob", "sparrer").StatusActivityRef, "the first, alone")
	s.say("alice", "sparrer", "slump-guard")
	require.Equal(t, slumpActivity, s.mustRow("bob", "sparrer").StatusActivityRef, "the one given last")
	s.swing("alice", "sparrer")
	s.dissolve("alice")

	require.Equal(t, swayActivity, s.mustRow("bob", "sparrer").StatusActivityRef, "the earlier one when the later ends")
}
