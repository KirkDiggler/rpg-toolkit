// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// rollscene_internal_test.go is A ROLL WINDOW REMEMBERS ITS SCENE
// (rpg-project#989, #1402): a checked line is said, and its roll made, at one
// moment, and its verdict may land at a later one. What carries "the speaker
// stood in reach and the target saw them" between the two is a record the
// encounter wrote itself when the window opened.
//
// THE HALL is the posted hall: a guard with a checked claim beside alice,
// bob two cells off, carol far, along one row. The guard's sight is the one
// the tests move (spSight), a member is walked away with placeAt, and a
// member goes down through rsStanding.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// rsReach is the reach the line is said within, the session's three hexes.
const rsReach = 3

var rsInspiration = ReactionIdentity{Ref: "dnd5e:conditions:inspired", Name: "Bardic Inspiration"}

// rsStanding is the Participation the hall runs on: nobody is down until a
// test says so.
type rsStanding struct{ down map[MemberID]bool }

func (s *rsStanding) Standing([]MemberID) ([]MemberID, error) {
	var out []MemberID
	for id, d := range s.down {
		if d {
			out = append(out, id)
		}
	}

	return out, nil
}

func (s *rsStanding) Assess(members []MemberID) (*ParticipationAssessment, error) {
	down, err := s.Standing(members)
	if err != nil {
		return nil, err
	}

	return testAssessmentFromDown(members, down), nil
}

// rsRoom is the open hall and the two things the tests move.
type rsRoom struct {
	enc      *Encounter
	sight    *spSight
	standing *rsStanding
	caps     Capabilities
}

func rsOpen(t *testing.T, extra ...MemberInput) rsRoom {
	t.Helper()
	guard := soGuardIn(t, nil, nrNote("party-x", string(RecognitionPartyInSight), "x"))
	sight := &spSight{guard: spWide}
	standing := &rsStanding{down: map[MemberID]bool{}}
	in := postedSetup(sight, append([]MemberInput{guard, spPerson("bob", 4), spPerson("carol", 9)}, extra...)...)
	in.Participation = standing
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return rsRoom{enc: enc, sight: sight, standing: standing, caps: in.Capabilities}
}

// rsOpened is a roll window opened for alice's claim to the guard.
type rsOpened struct {
	seq      uint64
	revision uint64
}

// rsOpenWindow has the encounter ask its doors and write the window for
// alice's claim, as the session does when a roll pauses on a held benefit.
func rsOpenWindow(t *testing.T, enc *Encounter, who MemberID) rsOpened {
	t.Helper()
	revision := enc.noteRevision(soGuard, who)
	out, err := enc.RecordRollWindow(&RollWindowInput{
		Audience: who, Offer: rsInspiration, Roll: 8, Total: 8,
		For: &RollFor{Target: soGuard, OptionID: soLine, Revision: revision, Range: rsReach},
	})
	require.NoError(t, err)

	return rsOpened{seq: out.Seq, revision: revision}
}

// rsClaim is alice's claim as the verb takes it, missed and landing now
// when no window is named.
func rsClaim(who MemberID, window rsOpened, named bool) *SpeakInput {
	in := &SpeakInput{
		Range: rsReach, Actor: who, Target: soGuard, OptionID: soLine, Revision: window.revision,
		Skill: "persuasion", Beaten: false, DC: soCheckDC, Total: 8, Roller: wakeRollsOne{},
	}
	if named {
		in.RollWindow = window.seq
	}

	return in
}

func rsFar(enc *Encounter) spatial.Position { return enc.field.cellAt(spatial.Position{X: 6, Y: 1}) }

func rsSaved(t *testing.T, enc *Encounter) []RollWindowData {
	t.Helper()
	return enc.ToData().RollWindows
}

// TEST 1: the record carries the line and its scene.
func TestARollWindowRecordsItsLineAndItsScene(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")

	saved := rsSaved(t, room.enc)
	require.Len(t, saved, 1)
	got := saved[0]
	require.Equal(t, window.seq, got.Seq, "found again by the opened beat's seq")
	require.Equal(t, MemberID("alice"), got.Audience)
	require.Equal(t, soGuard, got.Target)
	require.Equal(t, soLine, got.Option)
	require.Equal(t, window.revision, got.Revision, "the revision it was offered at")
	require.Equal(t, rsReach, got.Reach)
	require.Equal(t, []MemberID{"alice", "bob", "carol", soGuard}, got.Witnesses, "who saw alice say it")
	byMember := map[MemberID]SceneFacetData{}
	for _, f := range got.Facets {
		byMember[f.Member] = f
	}
	require.True(t, byMember[soGuard].Sees && byMember[soGuard].Words, "the guard saw her and caught the words")
	require.True(t, byMember["alice"].Words, "and she said them")
}

// A record is written only where the line could be said now: the encounter
// asks its own doors, and a refusal writes nothing.
func TestARollWindowIsRefusedWhereTheLineCannotBeSaidNow(t *testing.T) {
	room := rsOpen(t)
	placeAt(t, room.enc, "alice", rsFar(room.enc))
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	_, err = room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8,
		For: &RollFor{Target: soGuard, OptionID: soLine, Revision: room.enc.noteRevision(soGuard, "alice"), Range: rsReach},
	})

	require.ErrorIs(t, err, ErrOutOfRange)
	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")
	require.Empty(t, rsSaved(t, room.enc))
}

// TEST 2: a line lands in its scene after the speaker walked out of reach.
func TestALineLandsInItsSceneAfterTheSpeakerWalkedOutOfReach(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")
	placeAt(t, room.enc, "alice", rsFar(room.enc))
	require.Greater(t, room.enc.Distance(rsFar(room.enc), room.enc.cellOfMember(t, soGuard)), float64(rsReach), "precondition: out of reach")

	_, err := room.enc.Speak(context.Background(), rsClaim("alice", window, false))
	require.ErrorIs(t, err, ErrOutOfRange, "said now, from there, it is refused")

	out, err := room.enc.Speak(context.Background(), rsClaim("alice", window, true))
	require.NoError(t, err, "landed in the scene it was said in")
	require.False(t, out.Beaten, "the roll lands as rolled")
	require.Contains(t, out.Witnesses, MemberID("alice"))
}

// TEST 3: ... and after the target lost sight of the speaker.
func TestALineLandsInItsSceneAfterTheTargetLostSightOfTheSpeaker(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")
	spRange(t, room.enc, room.sight, 0)

	_, err := room.enc.Speak(context.Background(), rsClaim("alice", window, false))
	require.ErrorIs(t, err, ErrUnwitnessed, "said now, he does not see her")

	out, err := room.enc.Speak(context.Background(), rsClaim("alice", window, true))
	require.NoError(t, err)
	require.Contains(t, out.Witnesses, soGuard, "he saw it said, and the scene says so")
}

// TEST 4: the hearers and witnesses are the recorded scene's, not whoever
// walked up since.
func TestHearersAndWitnessesComeFromTheRecordedScene(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")
	require.NotEmpty(t, rsSaved(t, room.enc), "precondition: a record stands")
	recorded := rsSaved(t, room.enc)[0]
	_, err := room.enc.Join(&JoinInput{Member: "dave", Kind: KindPlayer, Cell: room.enc.field.cellAt(spatial.Position{X: 1, Y: 2})})
	require.NoError(t, err)
	_, seers, err := room.enc.audienceOf("alice")
	require.NoError(t, err)
	require.Contains(t, seers, MemberID("dave"), "precondition: dave sees alice now")

	out, err := room.enc.Speak(context.Background(), rsClaim("alice", window, true))
	require.NoError(t, err)

	require.Equal(t, recorded.Witnesses, out.Witnesses, "the witnesses are the ones who saw it said")
	require.NotContains(t, out.Hearers, MemberID("dave"), "dave caught no words")
	story, err := room.enc.Story(&StoryInput{Audience: "dave"})
	require.NoError(t, err)
	for _, entry := range story {
		require.NotContains(t, string(entry.Payload), `"persuasion"`, "dave is told nothing of the line")
	}
}

// TEST 5: the target down refuses the landing.
func TestALineIsRefusedWhenItsTargetWentDown(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")
	require.NotEmpty(t, rsSaved(t, room.enc), "precondition: the window's record stands")
	room.standing.down[soGuard] = true
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	_, err = room.enc.Speak(context.Background(), rsClaim("alice", window, true))

	require.ErrorIs(t, err, ErrMemberDown)
	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")
}

// TEST 6: the revision moved (ErrStaleOption) refuses the landing.
func TestALineIsRefusedWhenWhatTheTargetNotedMoved(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")
	require.NotEmpty(t, rsSaved(t, room.enc), "precondition: the window's record stands")
	nrNoted(t, room.enc, "party-x")
	require.NotEqual(t, window.revision, room.enc.noteRevision(soGuard, "alice"), "precondition: his note of her moved")

	_, err := room.enc.Speak(context.Background(), rsClaim("alice", window, true))

	require.ErrorIs(t, err, ErrStaleOption)
}

// TEST 7: landing with no roll window record behind it is refused.
func TestALineNamingNoRollWindowIsRefused(t *testing.T) {
	room := rsOpen(t)
	other := rsOpenWindow(t, room.enc, "alice")
	attack, err := room.enc.RecordRollWindow(&RollWindowInput{Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8})
	require.NoError(t, err)
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	_, err = room.enc.Speak(context.Background(), rsClaim("alice", rsOpened{seq: 999, revision: other.revision}, true))
	require.ErrorIs(t, err, ErrNoRollWindow, "no such window")

	_, err = room.enc.Speak(context.Background(), rsClaim("bob", other, true))
	require.ErrorIs(t, err, ErrNoRollWindow, "a window is its own actor's")

	_, err = room.enc.Speak(context.Background(), rsClaim("alice", rsOpened{seq: attack.Seq, revision: other.revision}, true))
	require.ErrorIs(t, err, ErrNoRollWindow, "a window with no line behind it lands no line")

	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")
}

// TEST 8: the read-only door tells reach or sight lost from every other
// refusal.
func TestTheReadOnlyDoorTellsReachOrSightLostFromAnyOtherRefusal(t *testing.T) {
	check := func(room rsRoom, window rsOpened) *RollWindowCheckOutput {
		t.Helper()
		before, err := room.enc.NextStorySeq()
		require.NoError(t, err)
		out, err := room.enc.CheckRollWindow(&RollWindowCheckInput{Window: window.seq})
		require.NoError(t, err)
		after, err := room.enc.NextStorySeq()
		require.NoError(t, err)
		require.Equal(t, before, after, "it is a read")

		return out
	}

	t.Run("in the scene it was said in, it stands", func(t *testing.T) {
		room := rsOpen(t)
		out := check(room, rsOpenWindow(t, room.enc, "alice"))
		require.Equal(t, RollWindowStands, out.Fate)
		require.True(t, out.Lands)
		require.True(t, out.InScene)
		require.NoError(t, out.Refusal)
	})
	t.Run("the speaker walked out of reach: kept", func(t *testing.T) {
		room := rsOpen(t)
		window := rsOpenWindow(t, room.enc, "alice")
		placeAt(t, room.enc, "alice", rsFar(room.enc))
		out := check(room, window)
		require.Equal(t, RollWindowKept, out.Fate)
		require.True(t, out.Lands, "it can still land in its scene")
		require.False(t, out.InScene)
		require.ErrorIs(t, out.Lost, ErrOutOfRange)
	})
	t.Run("the target lost sight: kept", func(t *testing.T) {
		room := rsOpen(t)
		window := rsOpenWindow(t, room.enc, "alice")
		spRange(t, room.enc, room.sight, 0)
		out := check(room, window)
		require.Equal(t, RollWindowKept, out.Fate)
		require.ErrorIs(t, out.Lost, ErrUnwitnessed)
	})
	t.Run("the target went down: unlandable", func(t *testing.T) {
		room := rsOpen(t)
		window := rsOpenWindow(t, room.enc, "alice")
		room.standing.down[soGuard] = true
		out := check(room, window)
		require.Equal(t, RollWindowUnlandable, out.Fate)
		require.False(t, out.Lands)
		require.ErrorIs(t, out.Refusal, ErrMemberDown)
	})
	t.Run("what he noted moved: unlandable", func(t *testing.T) {
		room := rsOpen(t)
		window := rsOpenWindow(t, room.enc, "alice")
		nrNoted(t, room.enc, "party-x")
		out := check(room, window)
		require.Equal(t, RollWindowUnlandable, out.Fate)
		require.ErrorIs(t, out.Refusal, ErrStaleOption)
	})
	t.Run("a window nobody opened is refused", func(t *testing.T) {
		room := rsOpen(t)
		_, err := room.enc.CheckRollWindow(&RollWindowCheckInput{Window: 999})
		require.ErrorIs(t, err, ErrNoRollWindow)
	})
}

// A window is closed after its verdict, and says how.
func rsCloseBeat(t *testing.T, enc *Encounter, seq uint64) map[string]any {
	t.Helper()
	story, err := enc.Story(&StoryInput{Audience: "alice", AfterSeq: seq})
	require.NoError(t, err)
	for _, entry := range story {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == BeatRollWindowClosed {
			return beat
		}
	}
	require.Fail(t, "no roll-window-closed beat in the story")

	return nil
}

// TEST 10: a closed window is recorded, answered ...
func TestAnAnsweredRollWindowIsRecordedClosed(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")
	require.NotEmpty(t, rsSaved(t, room.enc))

	out, err := room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window.seq, End: RollWindowDeclined})
	require.NoError(t, err)

	beat := rsCloseBeat(t, room.enc, window.seq)
	require.Equal(t, float64(window.seq), beat["window"])
	require.Equal(t, "alice", beat["audience"])
	require.Equal(t, "declined", beat["answer"])
	require.NotContains(t, beat, "reason")
	require.NotZero(t, out.Seq)
	require.Empty(t, rsSaved(t, room.enc), "the record leaves when its window closes")
	_, err = room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window.seq, End: RollWindowTaken})
	require.ErrorIs(t, err, ErrNoRollWindow, "a window closes once")
}

// ... and withdrawn, with the reason.
func TestAWithdrawnRollWindowIsRecordedClosedWithItsReason(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")

	_, err := room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window.seq, End: RollWindowWithdrawn})
	require.ErrorIs(t, err, ErrInvalidData, "a withdrawal says why")

	_, err = room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window.seq, End: RollWindowWithdrawn, Reason: "the target went down"})
	require.NoError(t, err)

	beat := rsCloseBeat(t, room.enc, window.seq)
	require.Equal(t, "withdrawn", beat["answer"])
	require.Equal(t, "the target went down", beat["reason"])
}

// A window that is not a check (an attack's post-roll window) closes too.
func TestARollWindowThatIsNotACheckCloses(t *testing.T) {
	room := rsOpen(t)
	opened, err := room.enc.RecordRollWindow(&RollWindowInput{Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8})
	require.NoError(t, err)
	require.Empty(t, rsSaved(t, room.enc), "it keeps no record: unchanged")

	_, err = room.enc.CloseRollWindow(&RollWindowClosedInput{Window: opened.Seq, End: RollWindowTaken})
	require.NoError(t, err)
	require.Equal(t, "taken", rsCloseBeat(t, room.enc, opened.Seq)["answer"])
}

// TEST 11: nothing holds the line against anyone else.
func TestASecondMemberSaysTheSameLineWhileTheFirstRollWaits(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")

	second := rsOpened{revision: room.enc.noteRevision(soGuard, "bob")}
	_, err := room.enc.Speak(context.Background(), rsClaim("bob", second, false))
	require.NoError(t, err, "bob says it to the same creature")
	_, err = room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "bob", Offer: rsInspiration, Roll: 8, Total: 8,
		For: &RollFor{Target: soGuard, OptionID: soLine, Revision: room.enc.noteRevision(soGuard, "bob"), Range: rsReach},
	})
	require.NoError(t, err, "and his own roll waits beside hers")

	first.revision = room.enc.noteRevision(soGuard, "alice")
	require.Len(t, rsSaved(t, room.enc), 2)
}

// TEST 12: a saved and reloaded encounter keeps an open window's record.
func TestASavedEncounterKeepsAnOpenRollWindowsRecord(t *testing.T) {
	room := rsOpen(t)
	window := rsOpenWindow(t, room.enc, "alice")
	placeAt(t, room.enc, "alice", rsFar(room.enc))
	before := rsSaved(t, room.enc)

	loaded := reload(t, room.enc, room.caps)

	require.Equal(t, before, rsSaved(t, loaded), "the record is saved as it stood")
	out, err := loaded.CheckRollWindow(&RollWindowCheckInput{Window: window.seq})
	require.NoError(t, err)
	require.Equal(t, RollWindowKept, out.Fate)
	_, err = loaded.Speak(context.Background(), rsClaim("alice", window, true))
	require.NoError(t, err, "and the verdict lands in the scene it was said in")
}

// A checkpoint's pieces carry an open window's record: split, then joined, it
// is the one the encounter saved.
func TestACheckpointsPiecesKeepAnOpenRollWindowsRecord(t *testing.T) {
	room := rsOpen(t)
	rsOpenWindow(t, room.enc, "alice")
	rest := room.enc.ToData()
	rest.Log = record.LogData{NextSeq: rest.Log.NextSeq, LastID: rest.Log.LastID}

	split, err := SplitPieces(&SplitPiecesInput{Data: &rest})
	require.NoError(t, err)
	held := map[PieceKey][]byte{}
	for key, piece := range split.Pieces {
		held[key] = piece.Bytes
	}
	joined, err := JoinPieces(&JoinPiecesInput{Pieces: held})
	require.NoError(t, err)

	require.Equal(t, rest.RollWindows, joined.RollWindows)
}

// A save with no open window carries no key, so every save from before this
// field is byte-identical.
func TestASaveWithNoOpenRollWindowWritesNoKey(t *testing.T) {
	room := rsOpen(t)
	raw, err := json.Marshal(room.enc.ToData())
	require.NoError(t, err)
	require.NotContains(t, string(raw), "roll_windows")
}

// TEST 9: an Unlock's window follows the same rules for its door.
func TestAnUnlockLandsInItsSceneAfterTheLockpickerWalkedOutOfReach(t *testing.T) {
	enc := holdHall(t, holdLeafDoor(DoorIsLocked(heldLock)), holdSouthEast)
	revision := uint64(0)
	opened, err := enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, For: &RollFor{Door: holdLeaf, Revision: revision},
	})
	require.NoError(t, err)
	placeAt(t, enc, "alice", holdOffPost)
	unlock := func(window uint64) (*UnlockOutput, error) {
		return enc.Unlock(&UnlockInput{
			Door: holdLeaf, Actor: "alice", Beaten: true, Total: 15, Applied: heldLock.Approaches[0], RollWindow: window,
		})
	}

	_, err = unlock(0)
	require.ErrorIs(t, err, ErrOutOfRange, "attempted now, from there, it is refused")

	out, err := unlock(opened.Seq)
	require.NoError(t, err, "landed in the scene it was tried in")
	require.Equal(t, DoorOpen, out.State)
}

func TestAnUnlockIsRefusedWhenItsDoorChangedMeanwhile(t *testing.T) {
	enc := holdHall(t, holdLeafDoor(DoorIsLocked(heldLock)), holdSouthEast,
		MemberInput{ID: "bob", Kind: KindPlayer, Position: holdSouthWest})
	opened, err := enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, For: &RollFor{Door: holdLeaf},
	})
	require.NoError(t, err)
	_, err = enc.Unlock(&UnlockInput{Door: holdLeaf, Actor: "bob", Beaten: true, Total: 15, Applied: heldLock.Approaches[0]})
	require.NoError(t, err, "somebody else picked it first")

	_, err = enc.Unlock(&UnlockInput{
		Door: holdLeaf, Actor: "alice", Beaten: true, Total: 15, Applied: heldLock.Approaches[0], RollWindow: opened.Seq,
	})

	require.ErrorIs(t, err, ErrBadDoor)
}

// cellOfMember is a member's cell, for a test that measures a reach.
func (e *Encounter) cellOfMember(t *testing.T, id MemberID) spatial.Position {
	t.Helper()
	cell, placed := e.canvas.GetEntityPosition(string(id))
	require.True(t, placed)

	return cell
}
