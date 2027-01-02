// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// THE SONG'S COUNT LANDS (rpg-toolkit#3314, call 23a, ruled: each holder's
// status counts its own rounds on the one clock, none added). A short rest
// joins every rester's StatusRoundCountChanges in rest order, nets them
// (resolution.NetRoundCounts) and lands the result once, after the sheets
// are saved and before RecordRest.

// songLapses is every armed timer of rest_song on the run's stored encounter.
func songLapses(s *surgeScene) []encounter.StatusLapseData {
	var out []encounter.StatusLapseData
	for _, lapse := range s.encounters.byID[testSession].Lapses {
		if lapse.Status == "rest_song" {
			out = append(out, lapse)
		}
	}
	return out
}

func (s *surgeScene) restShort(resters ...session.Rester) {
	s.t.Helper()
	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: testSession, Kind: session.RestShort, Resters: resters,
	})
	require.NoError(s.t, err)
}

// npcHolds is whether the run's NPC id holds the status id on its stored sheet.
func (s *surgeScene) npcHolds(id, statusID string) bool {
	for _, npc := range s.sessions.byID[testSession].NPCs {
		if npc.ID == id {
			return holdsStatus(npc.Statuses, statusID)
		}
	}
	return false
}

// TestAFighterAndABardRestingLeaveNoSongCounting: [fighter, bard] rest. The
// fighter is paid the song, both songs are paid and ended, and no count of
// theirs is left armed: the bard's list begins the fighter's hour, the
// fighter's own list clears it, and netted they begin nothing.
func TestAFighterAndABardRestingLeaveNoSongCounting(t *testing.T) {
	s := songScene(t)

	s.restShort(session.Rester{Member: "alice", HitDice: 1}, session.Rester{Member: "bob"})

	require.Equal(t, 28, s.characters.byID["alice"].HitPoints, "alice is paid the song")
	for _, lapse := range songLapses(s) {
		require.NotContains(t, []encounter.MemberID{"alice", "bob"}, lapse.Member, "no rester's song is left counting: %+v", lapse)
	}
	require.False(t, holdsStatus(s.characters.byID["alice"].Statuses, "rest_song"))
	require.False(t, holdsStatus(s.characters.byID["bob"].Statuses, "rest_song"))
}

// TestAHearerWhoDidNotRestCountsHerOwnSong: alice and bob rest; carol and
// the guard hear bob and do not rest. The resters' counts clear. Carol's song
// counts on its own hour, armed for her alone, and the guard's for the guard
// alone: two timers, one per holder, where a shared key kept one. The hour
// is the rest's: the record moves the one clock an hour on, so each
// unrested hearer's song ends on its own count inside this rest, and neither
// ending touches the other's.
func TestAHearerWhoDidNotRestCountsHerOwnSong(t *testing.T) {
	s := songHall(t)
	before := s.encounters.byID[testSession].Clock.HighWater

	s.restShort(session.Rester{Member: "alice", HitDice: 1}, session.Rester{Member: "bob"})

	require.Equal(t, 28, s.characters.byID["alice"].HitPoints, "alice is paid the song")
	require.Equal(t, before+600, s.encounters.byID[testSession].Clock.HighWater, "the rest is an hour on the one clock")
	require.Empty(t, songLapses(s), "every song's count is spent: the resters' cleared, the hearers' lapsed")
	require.False(t, holdsStatus(s.characters.byID["carol"].Statuses, "rest_song"), "carol's song ended on its own count")
	require.False(t, s.npcHolds("guard", "rest_song"), "the guard's song ended on its own count")
	expired := map[string]bool{}
	for _, beat := range storyBeats(t, s.mgr, testSession, "carol") {
		result, _ := beat.Fields["result"].(map[string]any)
		if result["kind"] == "status-ended" && result["ref"] == "dnd5e:statuses:rest_song" && result["reason"] == "expired" {
			target, _ := result["target"].(string)
			expired[target] = true
		}
	}
	require.True(t, expired["carol"], "carol is told her song's time ran out: %v", expired)
	require.False(t, expired["alice"] || expired["bob"], "a rester's song was paid, never expired: %v", expired)
}

// TestTwoRestsBackToBackPayOnceEachAndLeaveNothingCounting: the same three
// hearers, two short rests in a row. Each rest pays alice one song, never
// two, and after each no song is left counting.
func TestTwoRestsBackToBackPayOnceEachAndLeaveNothingCounting(t *testing.T) {
	s := songHall(t)

	s.restShort(session.Rester{Member: "alice", HitDice: 1}, session.Rester{Member: "bob"})
	require.Equal(t, 28, s.characters.byID["alice"].HitPoints)
	require.Empty(t, songLapses(s))

	s.characters.byID["alice"].HitPoints = 1
	s.restShort(session.Rester{Member: "alice", HitDice: 1}, session.Rester{Member: "bob"})
	require.Equal(t, 19, s.characters.byID["alice"].HitPoints, "1 + 10 + 2 + one song's 6: one song, not two")
	require.Empty(t, songLapses(s), "nothing is left counting after the second rest")
	require.False(t, holdsStatus(s.characters.byID["carol"].Statuses, "rest_song"))
}
