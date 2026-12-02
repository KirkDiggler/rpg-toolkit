// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// rollscene_continue_test.go is A SECOND QUESTION ON ONE ROLL KEEPS THE FIRST
// SCENE (rpg-project#989, #1407): a roll window may continue an earlier open
// one, and then carries its scene and its line instead of reading them again.
// The fixtures are the posted hall and the held hall of rollscene_internal_test.go.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// rsContinue records a second window for alice's claim, continuing first.
func rsContinue(enc *Encounter, who MemberID, first rsOpened, revision uint64) (*RollWindowOutput, error) {
	return enc.RecordRollWindow(&RollWindowInput{
		Audience: who, Offer: rsInspiration, Roll: 8, Total: 8, Continues: first.seq,
		For: &RollFor{Target: soGuard, OptionID: soLine, Revision: revision, Range: rsReach},
	})
}

func rsRecordOf(t *testing.T, enc *Encounter, seq uint64) RollWindowData {
	t.Helper()
	for _, d := range rsSaved(t, enc) {
		if d.Seq == seq {
			return d
		}
	}
	require.Failf(t, "no such record", "window %d", seq)

	return RollWindowData{}
}

// TEST 1: somebody walked up, and the second record still has the first's scene.
func TestAContinuingRecordKeepsTheFirstScenesWitnessesAndHearers(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")
	_, err := room.enc.Join(&JoinInput{Member: "dave", Kind: KindPlayer, Cell: room.enc.field.cellAt(spatial.Position{X: 1, Y: 2})})
	require.NoError(t, err)
	_, seers, err := room.enc.audienceOf("alice")
	require.NoError(t, err)
	require.Contains(t, seers, MemberID("dave"), "precondition: dave sees alice now")

	second, err := rsContinue(room.enc, "alice", first, first.revision)

	require.NoError(t, err)
	got, was := rsRecordOf(t, room.enc, second.Seq), rsRecordOf(t, room.enc, first.seq)
	require.NotContains(t, got.Witnesses, MemberID("dave"), "dave is not a witness of the first saying")
	require.Equal(t, was.Witnesses, got.Witnesses)
	require.Equal(t, was.Facets, got.Facets, "the hearers are the first scene's")
	require.Equal(t, was.Where, got.Where)
	require.Equal(t, was.Reach, got.Reach)
}

// TEST 1b: the speaker walked out of reach, and no reach is read again.
func TestAContinuingRecordReadsNoReachAgain(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")
	placeAt(t, room.enc, "alice", rsFar(room.enc))
	_, err := rsContinue(room.enc, "alice", rsOpened{seq: 0, revision: first.revision}, first.revision)
	require.ErrorIs(t, err, ErrOutOfRange, "precondition: naming no earlier window reads the scene now, from there")

	second, err := rsContinue(room.enc, "alice", first, first.revision)

	require.NoError(t, err, "a fresh record from there would be out of range")
	require.Equal(t, rsRecordOf(t, room.enc, first.seq).Where, rsRecordOf(t, room.enc, second.Seq).Where)
}

// TEST 2: there is no earlier window.
func TestAContinuingRecordIsRefusedWhenTheEarlierWindowDoesNotExist(t *testing.T) {
	room := rsOpen(t)
	revision := room.enc.noteRevision(soGuard, "alice")
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	_, err = rsContinue(room.enc, "alice", rsOpened{seq: 999}, revision)

	require.ErrorIs(t, err, ErrNoRollWindow)
	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")
}

func TestAContinuingRecordIsRefusedWhenTheEarlierWindowIsClosed(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")
	_, err := room.enc.CloseRollWindow(&RollWindowClosedInput{Window: first.seq, End: RollWindowDeclined})
	require.NoError(t, err)

	_, err = rsContinue(room.enc, "alice", first, first.revision)

	require.ErrorIs(t, err, ErrNoRollWindow, "a closed record's scene is gone")
}

// TEST 3: the earlier window is for another line.
func TestAContinuingRecordIsRefusedWhenTheEarlierWindowIsAnotherMembers(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")

	_, err := rsContinue(room.enc, "bob", first, room.enc.noteRevision(soGuard, "bob"))

	require.ErrorIs(t, err, ErrNoRollWindow)
}

func TestAContinuingRecordIsRefusedWhenTheEarlierWindowIsAnotherRevision(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")

	_, err := rsContinue(room.enc, "alice", first, first.revision+1)

	require.ErrorIs(t, err, ErrNoRollWindow)
}

// TEST 4: a fallen target still refuses.
func TestAContinuingRecordIsRefusedWhenItsTargetWentDown(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")
	room.standing.down[soGuard] = true
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	_, err = rsContinue(room.enc, "alice", first, first.revision)

	require.ErrorIs(t, err, ErrMemberDown)
	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")
}

// TEST 5: landing on the continuing record writes the first scene's hearers.
func TestALineLandsOnAContinuingRecordWithTheFirstScenesHearers(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")
	recorded := rsRecordOf(t, room.enc, first.seq)
	_, err := room.enc.Join(&JoinInput{Member: "dave", Kind: KindPlayer, Cell: room.enc.field.cellAt(spatial.Position{X: 1, Y: 2})})
	require.NoError(t, err)
	second, err := rsContinue(room.enc, "alice", first, first.revision)
	require.NoError(t, err)
	placeAt(t, room.enc, "alice", rsFar(room.enc))

	out, err := room.enc.Speak(context.Background(), rsClaim("alice", rsOpened{seq: second.Seq, revision: first.revision}, true))

	require.NoError(t, err, "it lands in the scene the first window recorded")
	require.Equal(t, recorded.Witnesses, out.Witnesses)
	require.NotContains(t, out.Hearers, MemberID("dave"))
}

// TEST 6: a save and reload keeps it.
func TestAContinuingRecordSurvivesASaveAndReload(t *testing.T) {
	room := rsOpen(t)
	first := rsOpenWindow(t, room.enc, "alice")
	_, err := room.enc.Join(&JoinInput{Member: "dave", Kind: KindPlayer, Cell: room.enc.field.cellAt(spatial.Position{X: 1, Y: 2})})
	require.NoError(t, err)
	second, err := rsContinue(room.enc, "alice", first, first.revision)
	require.NoError(t, err)
	require.Equal(t, rsRecordOf(t, room.enc, first.seq).Witnesses, rsRecordOf(t, room.enc, second.Seq).Witnesses)
	before := rsSaved(t, room.enc)

	loaded := reload(t, room.enc, room.caps)

	require.Equal(t, before, rsSaved(t, loaded))
	_, err = loaded.Speak(context.Background(), rsClaim("alice", rsOpened{seq: second.Seq, revision: first.revision}, true))
	require.NoError(t, err)
}

// TEST 7: a door's record continues the same way.
func TestAnUnlockRecordContinuesTheFirstScene(t *testing.T) {
	enc := holdHall(t, holdLeafDoor(DoorIsLocked(heldLock)), holdSouthEast)
	first, err := enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, For: &RollFor{Door: holdLeaf},
	})
	require.NoError(t, err)
	placeAt(t, enc, "alice", holdOffPost)
	_, err = enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, For: &RollFor{Door: holdLeaf},
	})
	require.ErrorIs(t, err, ErrOutOfRange, "precondition: a fresh record from there is out of reach")

	second, err := enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, Continues: first.Seq, For: &RollFor{Door: holdLeaf},
	})

	require.NoError(t, err)
	require.Equal(t, rsRecordOf(t, enc, first.Seq).Where, rsRecordOf(t, enc, second.Seq).Where)
	out, err := enc.Unlock(&UnlockInput{
		Door: holdLeaf, Actor: "alice", Beaten: true, Total: 15, Applied: heldLock.Approaches[0], RollWindow: second.Seq,
	})
	require.NoError(t, err)
	require.Equal(t, DoorOpen, out.State)
}
