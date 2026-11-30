// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// note_revision_internal_test.go pins A LINE IS OFFERED AT WHAT HE HAS NOTED
// ABOUT YOU, AND A STALE REPLY IS REFUSED (rpg-project#1365, slice 8a of
// rpg-project#989): a line that touches no conversation, said to a creature,
// is offered with a revision made from the notes that creature holds about
// the asker, and the one door ([Encounter.lineDoor]) refuses a reply that
// carries an older one ([ErrStaleOption]) before anything is charged, rolled
// or reserved. Internal, because the intel store and a loaded encounter are
// the composition's own. It builds on the posted hall of
// note_value_internal_test.go: a guard whose plain lines give notes.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const nrSign = PropID("nr-sign")

// nrNote is a plain line (no check, no conversation) that gives the guard
// nvTopic as value about the word.
func nrNote(id, about, value string) Option {
	return Option{
		ID: id, Say: "Mark this.", Success: []Answer{{Weight: 1, Say: "Hm."}},
		Grants: []RowGrant{{Row: 0, Consequence: Consequence{Recognize: &Recognition{
			Topic: nvTopic, Holder: RecognitionSpokenTo, About: RecognitionSubjects(about), As: value,
		}}}},
	}
}

// nrSetup is the posted hall: the guard with a plain greeting and the lines
// that give notes, alice (one cell off), bob (two), and a sign with a line.
func nrSetup(t *testing.T) *SetupInput {
	t.Helper()
	guard := soGuardIn(t, nil,
		Option{ID: "hello", Say: "Evening.", Success: []Answer{{Weight: 1, Say: "Evening."}}},
		nrNote("party-x", string(RecognitionPartyInSight), "x"),
		nrNote("party-y", string(RecognitionPartyInSight), "y"),
		nrNote("me-x", string(RecognitionSpeaker), "x"),
	)
	in := postedSetup(everyoneSeesTheWholeMap{}, guard, spPerson("bob", 4))
	no := false
	in.Field.Props = []PropInput{{
		ID: nrSign, Ref: "dnd5e:props:test:nr-sign", At: spatial.Position{X: 3, Y: 2},
		BlocksMovement: &no, BlocksLineOfSight: &no,
		Options: []Option{{ID: "read", Say: "What does this say?", Success: []Answer{{Weight: 1, Say: "Keep out."}}}},
	}}

	return in
}

func nrHall(t *testing.T) *Encounter {
	t.Helper()
	enc, err := NewEncounter(nrSetup(t))
	require.NoError(t, err)

	return enc
}

// nrOffer is the offer the guard makes one speaker, by line id.
func nrOffer(t *testing.T, enc *Encounter, who MemberID) map[string]OfferedOption {
	t.Helper()
	got, err := enc.OptionsFor(who, soGuard)
	require.NoError(t, err)
	out := map[string]OfferedOption{}
	for _, o := range got {
		out[o.ID] = o
	}

	return out
}

// nrRev is the revision the guard's greeting is offered to who at now.
func nrRev(t *testing.T, enc *Encounter, who MemberID) uint64 {
	t.Helper()

	return nrOffer(t, enc, who)["hello"].Revision
}

// nrSpeak has who say a line to the guard at the revision given.
func nrSpeak(enc *Encounter, who MemberID, option string, revision uint64) error {
	_, err := enc.Speak(context.Background(), &SpeakInput{
		Range: 10, Actor: who, Target: soGuard, OptionID: option, Roller: wakeRollsOne{}, Revision: revision,
	})

	return err
}

// nrNoted has bob say a note-giving line at the revision it is offered at.
func nrNoted(t *testing.T, enc *Encounter, option string) {
	t.Helper()
	require.NoError(t, nrSpeak(enc, "bob", option, nrOffer(t, enc, "bob")[option].Revision))
}

// Test 1: an offer carries one.
func TestNoteRevisionAnOfferCarriesOne(t *testing.T) {
	enc := nrHall(t)
	require.NotZero(t, nrOffer(t, enc, "alice")["hello"].Revision,
		"a line with no conversation, said to a creature, carries a revision")
	require.NotZero(t, nrOffer(t, enc, "bob")["hello"].Revision,
		"the same line offered to a member he has noted nothing about carries one too")
	require.Empty(t, nrOffer(t, enc, "alice")["hello"].Interaction, "and still touches no interaction")

	prop, err := enc.PropOptionsFor("alice", nrSign)
	require.NoError(t, err)
	require.Len(t, prop, 1)
	require.Zero(t, prop[0].Revision, "a line said to a prop has none")
}

// Test 1 (the conversation's, unchanged): a line that touches a conversation
// carries the conversation's revision.
func TestNoteRevisionAConversationsLineKeepsItsRevision(t *testing.T) {
	enc := soHall(t, everyoneSeesTheWholeMap{}, soGuardIn(t, nil))
	enc.interactions[hailGate] = &interactionRecord{revision: 7}
	line := Option{ID: "x", Requires: []Trigger{TriggerInteraction{Interaction: hailGate, In: []string{"a"}}}}
	require.Equal(t, uint64(7), enc.offerOf(line, "alice", soGuard, false, "").Revision,
		"a line that reads a conversation is offered at the conversation's revision, not the notes'")
}

// Test 2: a reply at the offered revision is admitted.
func TestNoteRevisionAReplyAtTheOfferedRevisionIsAdmitted(t *testing.T) {
	enc := nrHall(t)
	require.NoError(t, nrSpeak(enc, "alice", "hello", nrRev(t, enc, "alice")))
}

// nrChanged is a hall where alice holds the revision she was offered, and
// then bob's line has the guard note something about the party he sees.
func nrChanged(t *testing.T) (enc *Encounter, old uint64) {
	t.Helper()
	enc = nrHall(t)
	old = nrRev(t, enc, "alice")
	nrNoted(t, enc, "party-x")

	return enc, old
}

// Test 3: a note about the speaker changes: the old reply is refused, and
// nothing is charged or written.
func TestNoteRevisionANoteAboutTheSpeakerRefusesTheOldReply(t *testing.T) {
	enc, old := nrChanged(t)
	entries := len(enc.ToData().Log.Entries)
	highWater := enc.clock.ToData().HighWater

	err := nrSpeak(enc, "alice", "hello", old)

	require.ErrorIs(t, err, ErrStaleOption)
	require.Equal(t, entries, len(enc.ToData().Log.Entries), "nothing was written")
	require.Equal(t, highWater, enc.clock.ToData().HighWater, "nothing was charged")
}

// Test 4: asked again, it is offered at the new revision and admitted.
func TestNoteRevisionAskedAgainItIsOfferedAtTheNewRevisionAndAdmitted(t *testing.T) {
	enc, old := nrChanged(t)
	now := nrRev(t, enc, "alice")
	require.NotEqual(t, old, now, "the note moved her revision")
	require.NoError(t, nrSpeak(enc, "alice", "hello", now))
}

// Test 5: a note about someone else changes nothing for her.
func TestNoteRevisionANoteAboutSomeoneElseChangesNothingForHer(t *testing.T) {
	enc := nrHall(t)
	old := nrRev(t, enc, "alice")
	nrNoted(t, enc, "me-x")
	require.True(t, enc.recognizes(soGuard, "bob", nvTopic), "precondition: he noted something about bob")
	require.False(t, enc.recognizes(soGuard, "alice", nvTopic), "and nothing about her")
	require.Equal(t, old, nrRev(t, enc, "alice"))
	require.NoError(t, nrSpeak(enc, "alice", "hello", old))
}

// Test 6: the same value given again changes nothing.
func TestNoteRevisionTheSameValueGivenAgainChangesNothing(t *testing.T) {
	enc, _ := nrChanged(t)
	was := nrRev(t, enc, "alice")
	nrNoted(t, enc, "party-x")
	require.Equal(t, was, nrRev(t, enc, "alice"))
}

// Test 7: changed and changed back.
func TestNoteRevisionChangedAndChangedBack(t *testing.T) {
	enc, _ := nrChanged(t)
	atX := nrRev(t, enc, "alice")
	nrNoted(t, enc, "party-y")
	require.NotEqual(t, atX, nrRev(t, enc, "alice"), "another value moves it")
	nrNoted(t, enc, "party-x")
	require.Equal(t, atX, nrRev(t, enc, "alice"), "and back, it is what it was")
	require.NoError(t, nrSpeak(enc, "alice", "hello", atX))
}

// Test 8: where she stands is not a note.
func TestNoteRevisionWhereSheStandsIsNotANote(t *testing.T) {
	enc := nrHall(t)
	old := nrRev(t, enc, "alice")
	before, err := enc.intelLog.On(sightMember(soGuard), sightMember("alice"))
	require.NoError(t, err)

	steps(t, enc, spatial.Position{X: 1, Y: 2}, "she walks a step in his sight")

	after, err := enc.intelLog.On(sightMember(soGuard), sightMember("alice"))
	require.NoError(t, err)
	require.NotEqual(t, before.Payload, after.Payload, "precondition: his sighting of her changed")
	require.Equal(t, old, nrRev(t, enc, "alice"))
}

// Test 9: a reply that carries NO revision is judged as things are now.
// Why (rpg-project#1365, Design 4): a checked line that pauses on its
// speaker's roll decision comes back to Speak with no revision when it
// touches no conversation (session/social.go: such a line "reserves nothing,
// and the story carries neither"), and a roll already made is never refused
// as stale (ruled 2026-11-30); and about ninety existing tests say a line
// with no revision. The cost: a host that does not send the offer's revision
// back is not protected.
func TestNoteRevisionAReplyWithNoRevisionIsJudgedAsThingsAreNow(t *testing.T) {
	enc, _ := nrChanged(t)
	require.NoError(t, nrSpeak(enc, "alice", "hello", 0))
}

// Test 10: one door.
func TestNoteRevisionOneDoorRefusesChooseOptionAndReserveAlike(t *testing.T) {
	enc, old := nrChanged(t)

	_, err := enc.ChooseOption(&ChooseOptionInput{
		Actor: "alice", Target: soGuard, OptionID: "hello", Revision: old, Range: 10,
	})
	require.ErrorIs(t, err, ErrStaleOption, "ChooseOption")

	_, err = enc.Reserve(&ReserveInput{
		Actor: "alice", Target: soGuard, OptionID: "hello", Revision: old, Range: 10,
	})
	require.ErrorIs(t, err, ErrStaleOption, "Reserve")

	_, err = enc.ChooseOption(&ChooseOptionInput{
		Actor: "alice", Target: soGuard, OptionID: "hello", Revision: nrRev(t, enc, "alice"), Range: 10,
	})
	require.NoError(t, err, "and the current revision is admitted")
}

// Test 11: it is read from what is saved.
func TestNoteRevisionIsReadFromWhatIsSaved(t *testing.T) {
	setup := nrSetup(t)
	enc, err := NewEncounter(setup)
	require.NoError(t, err)
	nrNoted(t, enc, "party-x")
	want := nrRev(t, enc, "alice")

	loaded, err := LoadEncounter(&LoadEncounterInput{Data: enc.ToData(), Capabilities: setup.Capabilities})
	require.NoError(t, err)

	require.Equal(t, want, nrRev(t, loaded, "alice"))
	require.NoError(t, nrSpeak(loaded, "alice", "hello", want))
}
