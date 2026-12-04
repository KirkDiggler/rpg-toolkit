// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// table_note_internal_test.go pins A TABLE STEP THAT LEAVES A NOTE
// (rpg-project#1527, story #1458): each holder named on the step comes to hold
// the topic about the subject, by sight, quietly. Internal, because the note
// store and the landed beats are the composition's own. Every fixture here is
// a test fixture; no authored site writes a table note.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

const (
	tnCheated = TopicID("cheated")
	tnGuard2  = MemberID("tn-guard-2")
	tnTable   = "mess-hall-table"
)

// tnHall is a hall with a gate guard who waits for `topic:cheated`, a second
// guard who waits for nothing, and alice and bob, the party.
func tnHall(t *testing.T) *Encounter {
	t.Helper()
	g := soGuardIn(t, nil, nvLine("warn", nvTopic, "warned"))
	g.Behaviors.Instances[0].Instance.Recipe = *recipe(t, "calm", map[string]machine.State{
		"calm":  {Transitions: []machine.Transition{{On: topicBeatOf(tnCheated), To: "alert", Reason: "caught a cheat"}}},
		"alert": {},
	})
	second := soListener(t, tnGuard2, postedPost.X+3, postedPost.Y, recipe(t, "calm", map[string]machine.State{"calm": {}}), nil)
	enc, err := NewEncounter(postedSetup(everyoneSeesTheWholeMap{}, g, tbBobIn(), second))
	require.NoError(t, err)

	return enc
}

// tnStep records a table step by alice that leaves note, told to no one.
func tnStep(enc *Encounter, note *TableNote) (*TrainLanded, error) {
	return recordOne(enc, &RecordInput{Kind: OutcomeTableStep, Actor: "alice", Table: &TableStepDetail{
		Table: tnTable, Step: "compared", Data: json.RawMessage(`{}`), RecordOnly: true, Note: note,
	}})
}

func tnNote(holders ...MemberID) *TableNote {
	return &TableNote{Topic: tnCheated, Subject: "alice", Holders: holders}
}

// tnHolds is whether holder holds tnCheated about alice.
func tnHolds(enc *Encounter, holder MemberID) bool {
	_, err := enc.intelLog.AboutOn(sightMember(holder), sightMember("alice"), perceptionTopic(tnCheated))

	return err == nil
}

// tnTableStepBeats is how many table-step beats are on the record.
func tnTableStepBeats(t *testing.T, enc *Encounter) int {
	t.Helper()
	n := 0
	for _, entry := range enc.ToData().Log.Entries {
		var b map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &b))
		if b["beat"] == BeatTableStep {
			n++
		}
	}

	return n
}

func TestATableNoteLeavesTheTopicWithEachHolderBySight(t *testing.T) {
	enc := tnHall(t)
	require.False(t, tnHolds(enc, soGuard), "precondition: nobody holds it yet")

	_, err := tnStep(enc, tnNote(soGuard, tnGuard2))
	require.NoError(t, err)

	for _, holder := range []MemberID{soGuard, tnGuard2} {
		held, err := enc.intelLog.AboutOn(sightMember(holder), sightMember("alice"), perceptionTopic(tnCheated))
		require.NoError(t, err, "%s holds it", holder)
		require.Equal(t, "sight", string(held.Channel), "by sight")
	}
}

func TestATableNoteAppendsNoBeat(t *testing.T) {
	enc := tnHall(t)

	// A normal recognition tells its holder, so the count below can move.
	require.NoError(t, enc.holdTopic(sightReach{}, soGuard, []MemberID{"alice"}, nvTopic, ChannelJudgement,
		recognitionLine{state: "x", holdersOnly: true, at: 1}))
	told := len(recognizedBeats(t, enc))
	require.Positive(t, told, "a normal recognition appends a recognized beat")

	_, err := tnStep(enc, tnNote(soGuard, tnGuard2))
	require.NoError(t, err)

	require.Equal(t, 1, tnTableStepBeats(t, enc), "the step's own beat is there")
	require.True(t, tnHolds(enc, soGuard), "the note is held")
	require.Len(t, recognizedBeats(t, enc), told, "and no recognized beat followed it")
}

func TestATableNoteIsHeldOnlyByItsHolders(t *testing.T) {
	enc := tnHall(t)
	_, err := tnStep(enc, tnNote(soGuard))
	require.NoError(t, err)

	require.True(t, tnHolds(enc, soGuard), "a holder holds it")
	require.False(t, tnHolds(enc, tnGuard2), "a guard who is not a holder does not")
	require.False(t, tnHolds(enc, "bob"), "nor does a player who is not")
	require.False(t, tnHolds(enc, "alice"), "nor does the subject")
}

func TestATableNoteDoesNotMoveTheAskersRevision(t *testing.T) {
	enc := tnHall(t)
	start := enc.noteRevision(soGuard, "alice")

	require.NoError(t, enc.holdTopic(sightReach{}, soGuard, []MemberID{"alice"}, nvTopic, ChannelJudgement,
		recognitionLine{speaker: "alice", spokenTo: soGuard, as: "warned"}))
	noted := enc.noteRevision(soGuard, "alice")
	require.NotEqual(t, start, noted, "a note a line gives moves the revision")

	_, err := tnStep(enc, tnNote(soGuard))
	require.NoError(t, err)
	require.True(t, tnHolds(enc, soGuard), "the table note is held")
	require.Equal(t, noted, enc.noteRevision(soGuard, "alice"), "and the revision is as it was")
}

func TestATableNoteWakesTopicByName(t *testing.T) {
	enc := tnHall(t)
	require.Equal(t, "calm", stateOf(enc, soGuard), "precondition: calm")

	_, err := tnStep(enc, tnNote(soGuard))
	require.NoError(t, err)
	require.NoError(t, enc.spendWorldAction("alice"))

	require.Equal(t, "alert", stateOf(enc, soGuard), "the note woke the guard waiting for topic:cheated")
	require.Equal(t, "calm", stateOf(enc, tnGuard2), "and the one waiting for nothing stayed")
}

func TestATableNoteIsRefusedOnAnyOtherKind(t *testing.T) {
	enc := tnHall(t)
	detail := func() *TableStepDetail {
		return &TableStepDetail{Table: tnTable, Step: "compared", Data: json.RawMessage(`{}`), RecordOnly: true, Note: tnNote(soGuard)}
	}
	_, err := recordOne(enc, &RecordInput{Kind: OutcomeTableStep, Actor: "alice", Table: detail()})
	require.NoError(t, err, "a table step carries it")

	before := len(enc.ToData().Log.Entries)
	_, err = recordOne(enc, &RecordInput{Kind: OutcomeStruck, Actor: "alice", Targets: []MemberID{soGuard}, Table: detail()})
	require.ErrorIs(t, err, ErrInvalidData)
	require.Len(t, enc.ToData().Log.Entries, before, "nothing was appended")
}

func TestATableNoteRefusesTheSubjectAsHolder(t *testing.T) {
	enc := tnHall(t)
	_, err := tnStep(enc, tnNote(soGuard))
	require.NoError(t, err, "a holder who is not the subject is allowed")

	before := len(enc.ToData().Log.Entries)
	_, err = tnStep(enc, tnNote(soGuard, "alice"))
	require.ErrorIs(t, err, ErrInvalidData)
	require.Len(t, enc.ToData().Log.Entries, before, "nothing was appended")
}

func TestATableNoteRefusesAStranger(t *testing.T) {
	enc := tnHall(t)
	_, err := tnStep(enc, tnNote(soGuard))
	require.NoError(t, err, "a member holder is allowed")

	before := len(enc.ToData().Log.Entries)
	_, err = tnStep(enc, tnNote(soGuard, "nobody"))
	require.ErrorIs(t, err, ErrInvalidData)
	require.ErrorIs(t, err, ErrNotMember)

	_, err = tnStep(enc, &TableNote{Topic: tnCheated, Subject: "nobody", Holders: []MemberID{soGuard}})
	require.ErrorIs(t, err, ErrInvalidData)
	require.Len(t, enc.ToData().Log.Entries, before, "nothing was appended")
}

func TestATableNoteRefusesNoTopicAndADoubledHolder(t *testing.T) {
	enc := tnHall(t)
	before := len(enc.ToData().Log.Entries)

	_, err := tnStep(enc, &TableNote{Subject: "alice", Holders: []MemberID{soGuard}})
	require.ErrorIs(t, err, ErrInvalidData)
	_, err = tnStep(enc, tnNote(soGuard, soGuard))
	require.ErrorIs(t, err, ErrInvalidData)
	require.Len(t, enc.ToData().Log.Entries, before, "nothing was appended")

	_, err = tnStep(enc, tnNote(soGuard))
	require.NoError(t, err, "the same note, well formed, lands")
}

// tnLine has the guard hold tnCheated about alice the way a line gives it,
// with value as ("" for none).
func tnLine(t *testing.T, enc *Encounter, as string) {
	t.Helper()
	require.NoError(t, enc.holdTopic(sightReach{}, soGuard, []MemberID{"alice"}, tnCheated, ChannelJudgement,
		recognitionLine{speaker: "alice", spokenTo: soGuard, as: as}))
}

func TestATableNoteNeverReplacesANoteALineGave(t *testing.T) {
	enc := tnHall(t)
	start := enc.noteRevision(soGuard, "alice")
	tnLine(t, enc, "seen-it")
	given := enc.noteRevision(soGuard, "alice")
	require.NotEqual(t, start, given, "the line's note moved the revision")
	require.Equal(t, "seen-it", enc.notedValue(soGuard, "alice", tnCheated))
	wakes := len(enc.landed)
	require.Equal(t, 1, wakes, "and woke the guard")

	_, err := tnStep(enc, tnNote(soGuard))
	require.NoError(t, err)

	require.Equal(t, "seen-it", enc.notedValue(soGuard, "alice", tnCheated), "the value is as the line gave it")
	require.Equal(t, given, enc.noteRevision(soGuard, "alice"), "and so is the revision")
	require.Equal(t, wakes+1, len(enc.landed), "the holder saw it happen again: its machine is woken again")
}

func TestALineLandingOnATableNoteReplacesItAndCounts(t *testing.T) {
	control := tnHall(t)
	controlStart := control.noteRevision(soGuard, "alice")
	tnLine(t, control, "")
	require.NotEqual(t, controlStart, control.noteRevision(soGuard, "alice"), "with no table note the line moves the revision")

	enc := tnHall(t)
	start := enc.noteRevision(soGuard, "alice")
	_, err := tnStep(enc, tnNote(soGuard))
	require.NoError(t, err)
	require.Equal(t, start, enc.noteRevision(soGuard, "alice"), "the table note moved nothing")

	tnLine(t, enc, "")
	held, err := enc.intelLog.AboutOn(sightMember(soGuard), sightMember("alice"), perceptionTopic(tnCheated))
	require.NoError(t, err)
	require.False(t, writtenByATable(held.Payload), "the line cleared the table's mark")
	require.NotEqual(t, start, enc.noteRevision(soGuard, "alice"), "and the note counts now")
	require.Equal(t, control.noteRevision(soGuard, "alice"), enc.noteRevision(soGuard, "alice"),
		"exactly as if the table note had never been there")
}

func TestALineWithAValueLandingOnATableNoteSetsTheValue(t *testing.T) {
	control := tnHall(t)
	tnLine(t, control, "v")

	enc := tnHall(t)
	start := enc.noteRevision(soGuard, "alice")
	_, err := tnStep(enc, tnNote(soGuard))
	require.NoError(t, err)
	require.Equal(t, "", enc.notedValue(soGuard, "alice", tnCheated), "the table note carries no value")

	tnLine(t, enc, "v")
	require.Equal(t, "v", enc.notedValue(soGuard, "alice", tnCheated), "the line's value is set")
	require.NotEqual(t, start, enc.noteRevision(soGuard, "alice"), "the revision moved")
	require.Equal(t, control.noteRevision(soGuard, "alice"), enc.noteRevision(soGuard, "alice"),
		"exactly as if the table note had never been there")
}
