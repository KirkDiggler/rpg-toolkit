// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// rollscene_ending_test.go is AN ENDING CLOSES THE QUESTIONS STILL OPEN
// (rpg-project#989, #1431): a run that ends with a roll window open closes the
// window in the same step, withdrawn, so nothing is written to a closed
// encounter afterwards. The fixture is the posted hall of
// rollscene_internal_test.go with one external ending.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// rsRunEnded is the reason the encounter gives a window it closed when the run
// ended.
const rsRunEnded = "the run ended"

// rsPlead is a second checked line the ending hall's guard carries, so a
// second member's roll can wait beside the first while a claim is weighed.
const rsPlead = "plead"

// rsOpenPleaWindow opens a window for a member's plea to the guard: a line
// other than alice's claim, which is held while hers waits.
func rsOpenPleaWindow(t *testing.T, enc *Encounter, who MemberID) rsOpened {
	t.Helper()
	revision := enc.noteRevision(soGuard, who)
	out, err := enc.RecordRollWindow(&RollWindowInput{
		Audience: who, Offer: rsInspiration, Roll: 8, Total: 8,
		For: &RollFor{Target: soGuard, OptionID: rsPlead, Revision: revision, Range: rsReach},
	})
	require.NoError(t, err)

	return rsOpened{seq: out.Seq, revision: revision}
}

func rsOpenEnding(t *testing.T) rsRoom {
	t.Helper()
	guard := soGuardIn(t, nil, nrNote("party-x", string(RecognitionPartyInSight), "x"), Option{
		ID: rsPlead, Say: "Please.", Check: []CheckApproach{{Ability: "persuasion", DC: soCheckDC}},
		Success: []Answer{{Weight: 1, Say: "Hm."}}, Failure: []Answer{{Weight: 1, Say: "No."}},
	})
	sight := &spSight{guard: spWide}
	standing := &rsStanding{down: map[MemberID]bool{}}
	in := postedSetup(sight, guard, spPerson("bob", 4), spPerson("carol", 9))
	in.Participation = standing
	in.Endings = []EndingInput{{Key: "called", Trigger: TriggerExternal{}}}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return rsRoom{enc: enc, sight: sight, standing: standing, caps: in.Capabilities}
}

// rsClosedBeats is every roll-window-closed beat in the story, whoever sees it.
func rsClosedBeats(t *testing.T, enc *Encounter) []map[string]any {
	t.Helper()
	entries, err := enc.story.All(&record.AllInput{})
	require.NoError(t, err)
	var out []map[string]any
	for _, entry := range entries {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == BeatRollWindowClosed {
			out = append(out, beat)
		}
	}

	return out
}

func rsEnd(t *testing.T, enc *Encounter) {
	t.Helper()
	_, err := enc.End(&EndInput{Ending: "called"})
	require.NoError(t, err)
}

// TEST 1: the window's record is gone and the close is recorded, withdrawn.
func TestAnEndingClosesAnOpenRollWindowWithdrawn(t *testing.T) {
	room := rsOpenEnding(t)
	window := rsOpenWindow(t, room.enc, "alice")

	rsEnd(t, room.enc)

	require.Empty(t, rsSaved(t, room.enc), "the record is gone")
	closed := rsClosedBeats(t, room.enc)
	require.Len(t, closed, 1)
	require.EqualValues(t, window.seq, closed[0]["window"])
	require.Equal(t, string(RollWindowWithdrawn), closed[0]["answer"])
	require.Equal(t, rsRunEnded, closed[0]["reason"])
	out, err := room.enc.CheckRollWindow(&RollWindowCheckInput{Window: window.seq})
	require.ErrorIs(t, err, ErrNoRollWindow, "a window the encounter closed answers as a closed one")
	require.Nil(t, out)
}

// TEST 2: two windows for two members are both closed.
func TestAnEndingClosesEveryOpenRollWindow(t *testing.T) {
	room := rsOpenEnding(t)
	first := rsOpenWindow(t, room.enc, "alice")
	second := rsOpenPleaWindow(t, room.enc, "bob")

	rsEnd(t, room.enc)

	var seqs []uint64
	for _, beat := range rsClosedBeats(t, room.enc) {
		require.Equal(t, string(RollWindowWithdrawn), beat["answer"])
		seqs = append(seqs, uint64(beat["window"].(float64)))
	}
	require.ElementsMatch(t, []uint64{first.seq, second.seq}, seqs)
	require.Empty(t, rsSaved(t, room.enc))
}

// TEST 3: a continuing window is closed with the one it continues, once each.
func TestAnEndingClosesAContinuingRollWindowOnce(t *testing.T) {
	room := rsOpenEnding(t)
	first := rsOpenWindow(t, room.enc, "alice")
	second, err := rsContinue(room.enc, "alice", first, first.revision)
	require.NoError(t, err)

	rsEnd(t, room.enc)

	var seqs []uint64
	for _, beat := range rsClosedBeats(t, room.enc) {
		seqs = append(seqs, uint64(beat["window"].(float64)))
	}
	require.ElementsMatch(t, []uint64{first.seq, second.Seq}, seqs, "each closed, each once")
}

// A window that keeps no record (an attack's post-roll window) is closed too.
func TestAnEndingClosesAnOpenWindowThatKeepsNoRecord(t *testing.T) {
	room := rsOpenEnding(t)
	attack, err := room.enc.RecordRollWindow(&RollWindowInput{Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8})
	require.NoError(t, err)

	rsEnd(t, room.enc)

	closed := rsClosedBeats(t, room.enc)
	require.Len(t, closed, 1)
	require.EqualValues(t, attack.Seq, closed[0]["window"])
}

// TEST 4: an ending with no window open writes no window beat.
func TestAnEndingWithNoRollWindowOpenWritesNoWindowBeat(t *testing.T) {
	room := rsOpenEnding(t)

	rsEnd(t, room.enc)

	require.Empty(t, rsClosedBeats(t, room.enc))
}

// TEST 5: a window closed the ordinary way is not recorded again.
func TestAnEndingDoesNotRecordAWindowAlreadyClosed(t *testing.T) {
	room := rsOpenEnding(t)
	window := rsOpenWindow(t, room.enc, "alice")
	_, err := room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window.seq, End: RollWindowDeclined})
	require.NoError(t, err)

	rsEnd(t, room.enc)

	closed := rsClosedBeats(t, room.enc)
	require.Len(t, closed, 1, "closed once, the ordinary way")
	require.Equal(t, string(RollWindowDeclined), closed[0]["answer"])
}
