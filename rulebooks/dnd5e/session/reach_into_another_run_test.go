// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"os"
	"slices"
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

// blessedFromOutside gives holder zed's Bless copy under link bless-1, and
// gives zed the concentration that keeps it up: zed is outside the run.
func blessedFromOutside(holder, zed *character.Data) {
	blessed := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Statuses.Blessed().ID,
		With: map[string]any{status.GiverHole: zed.ID}})[0]
	blessed.Link = "bless-1"
	holder.Statuses = append(holder.Statuses, blessed)
	zed.Statuses = append(zed.Statuses,
		status.Data{ID: status.ConcentratingID, Link: "bless-1", With: map[string]any{
			status.LinkHole: "bless-1", "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.Bless().String(), status.ConcentratingSpellName: "Bless",
		}},
		status.Data{ID: status.SpellLastingID, Link: "bless-1", With: map[string]any{status.LinkHole: "bless-1", status.NumberRounds: 10}},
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
	mgr, err := newTestManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(&actCapture{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: &queueDice{},
		TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(statusGivenSitePath)
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)

	_, err = hostLaunch(mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "given-site", Dungeon: withWorld(&compiled, worldFile(statusGivenSitePath)), Party: []string{"alice"},
	})

	require.ErrorIs(t, err, session.ErrInvalidSession, "a reach out of the run is the run's broken invariant")
	require.NotErrorIs(t, err, session.ErrBadCharacter, "not an unreadable sheet")
	require.Contains(t, err.Error(), "holders not handed in: zed", "the giver outside the run is named")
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

	s.Require().ErrorIs(err, session.ErrInvalidSession, "a reach out of the run is the run's broken invariant")
	s.NotErrorIs(err, session.ErrBadCharacter, "not an unreadable sheet")
	s.Contains(err.Error(), "holders not handed in: zed", "the giver outside the run is named")
	s.Zero(s.characters.saves, "no character is saved")
	s.JSONEq(before, statusesOf(s.T(), read, "bob", "zed"), "nothing is written")
}

// reachDropLines is every "reach dropped" warning logged, decoded.
func reachDropLines(t *testing.T, logged *bytes.Buffer) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for _, raw := range bytes.Split(bytes.TrimSpace(logged.Bytes()), []byte("\n")) {
		if len(raw) == 0 {
			continue
		}
		var line map[string]any
		require.NoError(t, json.Unmarshal(raw, &line))
		if line["msg"] == "reach dropped" {
			lines = append(lines, line)
		}
	}
	return lines
}

// TestAnEndPastASheetlessReachedMonsterDropsTheReachAndLogsIt: alice is
// concentrating on a Bless whose reach names the ogre, seated in the run
// but with no stat block the session holds (the roster row stays). End
// departs every member; the departure passes the ogre over (no_sheet) and
// names it to the courier, ends alice's concentration, and the courier lets
// the reach to the ogre go. The host's log is told which reach dropped, and
// the run closes.
//
// Only End reaches a door with a holder passed over today. A seated player
// whose sheet is gone is refused when any write verb opens (every one
// stages each seated player: TestReadsStillWorkWhenAMemberHasNoSheet), and
// Exit refreshes sight, which asks the sheetless monster how far it sees
// and refuses (ErrNoSheet) before the departure runs.
func TestAnEndPastASheetlessReachedMonsterDropsTheReachAndLogsIt(t *testing.T) {
	var logged bytes.Buffer
	chars := newFakeCharacters(fighter("alice", 40))
	sessions := newFakeSessions()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: newFakeEncounters(), Characters: chars,
		Logger: slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	require.NoError(t, err)
	sc := hexWorld()
	sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("ogre", refs.Monsters.Goblin().String(), 3, 2)}
	launchScene(t, mgr, sc)

	alice := chars.byID["alice"]
	marks, err := status.AddReach(nil, status.OriginOfMember("ogre"))
	require.NoError(t, err)
	alice.Statuses = append(alice.Statuses,
		status.Data{ID: status.ConcentratingID, Link: "bless-1", Marks: slices.Sorted(maps.Keys(marks)), With: map[string]any{
			status.LinkHole: "bless-1", "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.Bless().String(), status.ConcentratingSpellName: "Bless",
		}},
		status.Data{ID: status.SpellLastingID, Link: "bless-1", With: map[string]any{status.LinkHole: "bless-1", status.NumberRounds: 10}},
	)
	sessions.byID["sess"].NPCs = nil // the stat block goes; the roster row stays
	logged.Reset()

	_, err = mgr.End(context.Background(), &session.EndInput{Session: "sess", Ending: "withdrawn"})
	require.NoError(t, err, "a reach through a passed-over holder is let go of, not a refusal of the close")

	for _, held := range chars.byID["alice"].Statuses {
		require.NotEqual(t, status.ConcentratingID, held.ID, "the run's close ended alice's concentration")
	}
	drops := reachDropLines(t, &logged)
	require.Len(t, drops, 1, "the dropped reach is told to the host's log: %s", logged.String())
	require.Equal(t, "depart", drops[0]["seam"])
	require.Equal(t, "ogre", drops[0]["holder"])
	require.Equal(t, "alice", drops[0]["giver"])
	require.Equal(t, "bless-1", drops[0]["link"])
	require.Equal(t, "no_sheet", drops[0]["reason"])
}
