// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A reach never crosses a run (the lead's ruling): a departure settles both
// directions, so a member arriving with a linked copy whose giver is outside
// the run is a broken invariant. Session hands in what the run holds and
// the courier refuses lazily, naming who is missing, when the call would end
// the copy without its giver; session tells that refusal as ErrInvalidSession.

// findingCopyEndedWithoutItsGiver: today the first-admission long rest ends a
// linked copy whose giver was not handed in, leaving the giver concentrating
// on a hold that reaches no one, and tells nobody. The courier's lazy
// refusal naming the giver is owed, and it must be an error session can
// tell apart from an unreadable sheet: ErrBadParticipant already means "this
// sheet will not load" (TestAJoinPastAnUnloadableStatusRefusesAndWritesNothing
// pins that as ErrBadCharacter), so a missing holder needs its own sentinel
// for session to answer ErrInvalidSession.
const findingCopyEndedWithoutItsGiver = "courier finding: a long rest ends a linked copy without its giver and refuses with no missing-holder error"

// blessedFromOutside gives holder zed's Bless copy under link bless-1, and
// gives zed the concentration that keeps it up: zed is outside the run.
func blessedFromOutside(holder, zed *character.Data) {
	blessed := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Blessed().ID,
		With: map[string]any{status.GiverHole: zed.ID}})[0]
	blessed.Link = "bless-1"
	holder.Statuses = append(holder.Statuses, blessed)
	zed.Statuses = append(zed.Statuses,
		status.Data{ID: status.ConcentratingID, Link: "bless-1", With: map[string]any{
			status.LinkHole: "bless-1", "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.Bless().String(), status.ConcentratingSpellName: "Bless",
		}},
		status.Data{ID: status.SpellLastingID, Link: "bless-1", With: map[string]any{status.LinkHole: "bless-1", "turn_ends": 10}},
	)
}

// statusesOf is the stored statuses of each id, for comparing before and after.
func statusesOf(t *testing.T, sheets func(string) *character.Data, ids ...string) string {
	t.Helper()
	out := map[string][]status.Data{}
	for _, id := range ids {
		out[id] = sheets(id).Statuses
	}
	raw, err := json.Marshal(out)
	require.NoError(t, err)
	return string(raw)
}

// TestALaunchedMemberCarryingACopyFromOutsideTheRunIsRefused: Launch places
// nothing, so it makes no reach of its own. Alice arrives blessed by zed,
// who is not in the party and still concentrating. The launch is refused
// (ErrInvalidSession, naming zed) and neither sheet is written.
func TestALaunchedMemberCarryingACopyFromOutsideTheRunIsRefused(t *testing.T) {
	alice, zed := fighter("alice", 40), fighter("zed", 40)
	blessedFromOutside(alice, zed)
	chars := newFakeCharacters(alice, zed)
	read := func(id string) *character.Data { return chars.byID[id] }
	before := statusesOf(t, read, "alice", "zed")
	mgr, err := session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(&actCapture{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: &queueDice{},
		TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(statusGivenSitePath)
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)

	_, err = mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "given-site", Dungeon: &compiled, Party: []string{"alice"},
	})

	require.ErrorIs(t, err, session.ErrInvalidSession, findingCopyEndedWithoutItsGiver)
	require.Contains(t, err.Error(), `"zed"`, "the giver outside the run is named")
	require.JSONEq(t, before, statusesOf(t, read, "alice", "zed"), "nothing is written")
}

// TestAJoinerCarryingACopyFromOutsideTheRunIsRefused: bob joins the running
// game blessed by zed, who is in no run and still concentrating. The join is
// refused (ErrInvalidSession, naming zed), and no character is saved.
func (s *JoinLongRestTestSuite) TestAJoinerCarryingACopyFromOutsideTheRunIsRefused() {
	bob, zed := s.characters.stored(s.T(), "bob"), fighter("zed", 40)
	blessedFromOutside(bob, zed)
	s.characters.seed(s.T(), bob)
	s.characters.seed(s.T(), zed)
	read := func(id string) *character.Data { return s.characters.stored(s.T(), id) }
	before := statusesOf(s.T(), read, "bob", "zed")

	_, err := s.mgr.Join(s.ctx, &session.JoinInput{Session: "sess", Member: "bob", Position: hexCell(2, 2)})

	s.Require().ErrorIs(err, session.ErrInvalidSession, findingCopyEndedWithoutItsGiver)
	s.Contains(err.Error(), `"zed"`, "the giver outside the run is named")
	s.Zero(s.characters.saves, "no character is saved")
	s.JSONEq(before, statusesOf(s.T(), read, "bob", "zed"), "nothing is written")
}
