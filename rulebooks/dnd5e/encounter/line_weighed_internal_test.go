// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// line_weighed_internal_test.go is A LINE BEING WEIGHED IS NOT OFFERED AGAIN
// (rpg-project#989, #1438): the words are heard when they are said. While a
// roll on a checked line waits, the line is being weighed by those who caught
// it: it is offered to no other member at them, and saying it to them is
// refused. The knowledge is read from the roll window's record.
//
// THE HALL is the posted hall with a wall between its two rooms: alice and bob
// stand in the west room with two guards (g1, g2) who carry the same checked
// claim, and a third guard (g3) stands alone in the east room, where the
// words do not reach. A bell hangs in the west room with a checked line of
// its own.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	lwG1    = MemberID("g1")
	lwG2    = MemberID("g2")
	lwG3    = MemberID("g3")
	lwClaim = "claim"
	lwBell  = PropID("bell")
	lwRing  = "ring"
)

// lwLines is what each guard carries: a claim that is checked and leaves a
// `tried` note about the party when it is missed, another checked line with
// no note, and a plain greeting.
func lwLines() []Option {
	tried := Consequence{Recognize: &Recognition{
		Topic: nvTopic, Holder: RecognitionSpokenTo, About: RecognitionPartyInSight, As: "tried",
	}}
	check := []CheckApproach{{Ability: "persuasion", DC: soCheckDC}}

	return []Option{
		{
			ID: lwClaim, Say: "We're expected.", Check: check,
			Requires: []Trigger{TriggerNot{Inner: TriggerRecognized{Topic: nvTopic, As: "tried"}}},
			Success:  []Answer{{Weight: 1, Say: "Go on."}}, Failure: []Answer{{Weight: 1, Say: "Liar."}},
			Grants: []RowGrant{{Row: 0, Failure: true, Consequence: tried}},
		},
		{ID: "plead", Say: "Please.", Check: check, Success: []Answer{{Weight: 1, Say: "Hm."}}, Failure: []Answer{{Weight: 1, Say: "No."}}},
		{ID: "hello", Say: "Evening.", Success: []Answer{{Weight: 1, Say: "Evening."}}},
	}
}

func lwGuard(t *testing.T, id MemberID, col, row float64) MemberInput {
	t.Helper()
	g := soListener(t, id, col, row, soRecipe(t), nil)
	g.Name = "Guard " + string(id)
	g.Options = lwLines()

	return g
}

// lwRoom is the hall.
type lwRoom struct {
	enc  *Encounter
	caps Capabilities
}

func lwOpen(t *testing.T) lwRoom {
	t.Helper()
	no := false
	bell := PropInput{
		ID: lwBell, Ref: "dnd5e:props:test:bell", At: spatial.Position{X: 2, Y: 3},
		BlocksMovement: &no, BlocksLineOfSight: &no,
		Options: []Option{{
			ID: lwRing, Say: "Ring the bell.", Check: []CheckApproach{{Ability: "athletics", DC: soCheckDC}},
			Success: []Answer{{Weight: 1, Say: "Clang."}}, Failure: []Answer{{Weight: 1, Say: "Clunk."}},
		}},
	}
	in := postedSetup(everyoneSeesTheWholeMap{},
		lwGuard(t, lwG1, 2, 1), lwGuard(t, lwG2, 3, 2), lwGuard(t, lwG3, 8, 1), spPerson("bob", 4))
	in.Field.Props = []PropInput{bell}
	for row := 0; row < 5; row++ {
		// Every crossing between the two columns, the diagonals of a hex
		// grid included, so the wall closes the room.
		for _, drow := range []int{-1, 0, 1} {
			if r := row + drow; r < 0 || r > 4 || (drow != 0 && row%2 == 0) {
				continue // an even row's east cell is its own row's only
			}
			in.Field.Walls = append(in.Field.Walls, WallInput{Boundary: spatial.Boundary{
				From: spatial.Position{X: 7, Y: float64(row)}, To: spatial.Position{X: 8, Y: float64(row + drow)},
				BlocksMovement: true, BlocksLineOfSight: true,
			}})
		}
	}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return lwRoom{enc: enc, caps: in.Capabilities}
}

// lwOpened is a window opened for alice's line.
type lwOpened struct {
	seq      uint64
	revision uint64
}

// lwWindow has alice's claim to the first guard wait on its roll.
func lwWindow(t *testing.T, enc *Encounter) lwOpened {
	t.Helper()
	revision := enc.noteRevision(lwG1, "alice")
	out, err := enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8,
		For: &RollFor{Target: lwG1, OptionID: lwClaim, Revision: revision, Range: rsReach},
	})
	require.NoError(t, err)

	return lwOpened{seq: out.Seq, revision: revision}
}

// lwOffered is the ids of the lines a member is offered at a creature.
func lwOffered(t *testing.T, enc *Encounter, who, at MemberID) []string {
	t.Helper()
	offered, err := enc.OptionsFor(who, at)
	require.NoError(t, err)
	ids := make([]string, 0, len(offered))
	for _, o := range offered {
		ids = append(ids, o.ID)
	}

	return ids
}

// lwSay has a member say a checked line to a creature, missed.
func lwSay(enc *Encounter, who, to MemberID, line string) error {
	in := &SpeakInput{
		Range: rsReach, Actor: who, Target: to, OptionID: line, Roller: wakeRollsOne{},
		Revision: enc.noteRevision(to, who),
	}
	if line != "hello" {
		in.Skill, in.DC, in.Total = "persuasion", soCheckDC, 8
	}
	_, err := enc.Speak(context.Background(), in)

	return err
}

// lwLand has alice's waiting roll land, and its window close.
func lwLand(t *testing.T, enc *Encounter, window lwOpened, beaten bool) {
	t.Helper()
	_, err := enc.Speak(context.Background(), &SpeakInput{
		Range: rsReach, Actor: "alice", Target: lwG1, OptionID: lwClaim, Revision: window.revision,
		Skill: "persuasion", Beaten: beaten, DC: soCheckDC, Total: 8, Roller: wakeRollsOne{}, RollWindow: window.seq,
	})
	require.NoError(t, err, "the asked member lands her own roll")
	_, err = enc.CloseRollWindow(&RollWindowClosedInput{Window: window.seq, End: RollWindowDeclined})
	require.NoError(t, err)
}

// TEST 1: another member is not offered the line at the one it was said to,
// and is still offered that guard's other lines.
func TestALineBeingWeighedIsNotOfferedToAnotherMember(t *testing.T) {
	room := lwOpen(t)
	require.Equal(t, []string{"claim", "plead", "hello"}, lwOffered(t, room.enc, "bob", lwG1), "precondition: bob is offered all three")
	lwWindow(t, room.enc)

	require.Equal(t, []string{"plead", "hello"}, lwOffered(t, room.enc, "bob", lwG1))
	require.Contains(t, lwOffered(t, room.enc, "alice", lwG1), lwClaim, "the asked member's own list is the session's to hold")
}

// TEST 2: nor at a guard who heard it said; but at one who did not catch the
// words it is offered.
func TestAHearerOfTheWordsIsNotOfferedTheLineEitherAndOneWhoDidNotIs(t *testing.T) {
	room := lwOpen(t)
	lwWindow(t, room.enc)
	words := map[MemberID]bool{}
	for _, f := range rsSaved(t, room.enc)[0].Facets {
		words[f.Member] = f.Words
	}
	require.True(t, words[lwG2], "precondition: g2 caught the words")
	require.False(t, words[lwG3], "precondition: g3, past the wall, did not")

	require.NotContains(t, lwOffered(t, room.enc, "bob", lwG2), lwClaim)
	require.Contains(t, lwOffered(t, room.enc, "bob", lwG3), lwClaim)
}

// TEST 3: saying it anyway is refused with the new error and a sentence, by
// every door a said line goes through; nothing is written.
func TestSayingALineBeingWeighedIsRefused(t *testing.T) {
	room := lwOpen(t)
	lwWindow(t, room.enc)
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	reply := &ChooseOptionInput{
		Actor: "bob", Target: lwG1, OptionID: lwClaim, Revision: room.enc.noteRevision(lwG1, "bob"), Range: rsReach,
	}

	err = lwSay(room.enc, "bob", lwG1, lwClaim)
	require.ErrorIs(t, err, ErrLineWeighed, "Speak")
	require.Contains(t, err.Error(), "alice has just said it", "the sentence names who said it")
	require.ErrorIs(t, lwSay(room.enc, "bob", lwG2, lwClaim), ErrLineWeighed, "at a guard who heard it")
	_, err = room.enc.ChooseOption(reply)
	require.ErrorIs(t, err, ErrLineWeighed, "ChooseOption")
	_, err = room.enc.Reserve(reply)
	require.ErrorIs(t, err, ErrLineWeighed, "Reserve")
	_, err = room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "bob", Offer: rsInspiration, Roll: 8, Total: 8,
		For: &RollFor{Target: lwG1, OptionID: lwClaim, Revision: reply.Revision, Range: rsReach},
	})
	require.ErrorIs(t, err, ErrLineWeighed, "a second window on it")

	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written: no beat, no second window")
	require.Len(t, rsSaved(t, room.enc), 1)
}

// TEST 4: the roll lands as a miss: the claim is hidden by its ordinary note
// for those who heard, and no window holds it ...
func TestAMissedLineIsHiddenByItsTriedNoteWhenItsRollLands(t *testing.T) {
	room := lwOpen(t)
	window := lwWindow(t, room.enc)
	require.NotContains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim, "precondition: held while it waits")
	lwLand(t, room.enc, window, false)

	require.Empty(t, rsSaved(t, room.enc), "precondition: no window holds the line now")
	require.Equal(t, []string{"plead", "hello"}, lwOffered(t, room.enc, "bob", lwG1), "the tried note hides it, as it did before")
}

// ... as a hit on a line with no note, it is offered again.
func TestAHitLineIsOfferedAgainWhenItsRollLands(t *testing.T) {
	room := lwOpen(t)
	window := lwWindow(t, room.enc)
	require.NotContains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim, "precondition: held while it waits")
	lwLand(t, room.enc, window, true)

	require.Empty(t, rsSaved(t, room.enc))
	require.Equal(t, []string{"claim", "plead", "hello"}, lwOffered(t, room.enc, "bob", lwG1))
}

// TEST 5: withdrawn, and separately the asked member leaves: offered again.
func TestAWithdrawnWindowOffersTheLineAgain(t *testing.T) {
	room := lwOpen(t)
	window := lwWindow(t, room.enc)
	require.NotContains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim, "precondition: held")

	_, err := room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window.seq, End: RollWindowWithdrawn, Reason: "the target went down"})
	require.NoError(t, err)

	require.Contains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim)
	require.NoError(t, lwSay(room.enc, "bob", lwG1, lwClaim))
}

func TestTheAskedMemberLeavingOffersTheLineAgain(t *testing.T) {
	room := lwOpen(t)
	lwWindow(t, room.enc)
	require.NotContains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim, "precondition: held")

	rsExit(t, room.enc, "alice")

	require.Contains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim)
}

// TEST 6: a second question on the same roll keeps the line held until the
// last one closes.
func TestAContinuingWindowKeepsTheLineHeldUntilTheLastCloses(t *testing.T) {
	room := lwOpen(t)
	first := lwWindow(t, room.enc)
	second, err := room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, Continues: first.seq,
		For: &RollFor{Target: lwG1, OptionID: lwClaim, Revision: first.revision, Range: rsReach},
	})
	require.NoError(t, err)

	_, err = room.enc.CloseRollWindow(&RollWindowClosedInput{Window: first.seq, End: RollWindowDeclined})
	require.NoError(t, err)
	require.NotContains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim, "one question still stands")

	_, err = room.enc.CloseRollWindow(&RollWindowClosedInput{Window: second.Seq, End: RollWindowDeclined})
	require.NoError(t, err)
	require.Contains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim, "the last one closed")
}

// TEST 7: a line with no check, and a different checked line at the same
// guard, are untouched while the claim waits.
func TestAPlainLineAndAnotherCheckedLineAreUntouchedWhileTheClaimWaits(t *testing.T) {
	room := lwOpen(t)
	lwWindow(t, room.enc)
	require.ErrorIs(t, lwSay(room.enc, "bob", lwG1, lwClaim), ErrLineWeighed, "precondition: the claim is held")

	require.NoError(t, lwSay(room.enc, "bob", lwG1, "hello"), "a plain line")
	require.NoError(t, lwSay(room.enc, "bob", lwG1, "plead"), "a different checked line")
}

// TEST 9: a save and a load while the roll waits: the line is still held,
// because it reads the saved record.
func TestAWeighedLineIsStillHeldAfterASaveAndLoad(t *testing.T) {
	room := lwOpen(t)
	lwWindow(t, room.enc)

	loaded := reload(t, room.enc, room.caps)

	require.NotContains(t, lwOffered(t, loaded, "bob", lwG1), lwClaim)
	require.ErrorIs(t, lwSay(loaded, "bob", lwG1, lwClaim), ErrLineWeighed)
}

// A checked line said to a prop is held at that prop, for any other member.
func TestACheckedLineOnAPropIsHeldWhileItsRollWaits(t *testing.T) {
	room := lwOpen(t)
	propOffered := func(who MemberID) []string {
		offered, err := room.enc.PropOptionsFor(who, lwBell)
		require.NoError(t, err)
		ids := []string{}
		for _, o := range offered {
			ids = append(ids, o.ID)
		}
		return ids
	}
	require.Equal(t, []string{lwRing}, propOffered("bob"), "precondition: bob is offered the bell's line")
	_, err := room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8,
		For: &RollFor{Prop: lwBell, OptionID: lwRing, Range: rsReach},
	})
	require.NoError(t, err)

	require.Empty(t, propOffered("bob"))
	_, err = room.enc.Speak(context.Background(), &SpeakInput{
		Range: rsReach, Actor: "bob", Prop: lwBell, OptionID: lwRing, Skill: "athletics", DC: soCheckDC, Total: 8, Roller: wakeRollsOne{},
	})
	require.ErrorIs(t, err, ErrLineWeighed)
}
