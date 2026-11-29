// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// show_test.go pins ONE MEMBER SHOWN SOMETHING (rpg-project#989, slice 6c2):
// [Encounter.Show] writes one entry to the member alone and changes nothing
// else. It is an internal test file because the member the guards hold is
// built by the internal [heldIn] fixture. The three cases of
// [Encounter.PassRounds] that need the engine's own state (a member the
// guards hold, a sneak, a held walk) sit here for the same reason; the rest of
// its tests are in pass_rounds_test.go.

var showCause = core.Ref{Module: "dnd5e", Type: "statuses", ID: "taken-away"}

const (
	showAlice MemberID = "alice"
	showBob   MemberID = "bob"
	showOrc   MemberID = "orc"
)

// showHall is a plain open room: alice, bob beside her, and whoever else.
func showHall(t *testing.T, more ...MemberInput) *Encounter {
	t.Helper()
	members := append([]MemberInput{
		{ID: showAlice, Kind: KindPlayer, Position: spatial.Position{X: 0, Y: 0}},
		{ID: showBob, Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 0}},
	}, more...)
	enc, err := NewEncounter(&SetupInput{
		Field:   FieldInput{Canvas: openAir(), Regions: []RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Members: members,
		Endings: []EndingInput{{Key: "withdrawn", Trigger: TriggerExternal{}}},
		Capabilities: Capabilities{
			Sight: everyoneSeesTheWholeMap{}, Equipment: UnobservedEquipment{}, Conditions: UnobservedEquipment{},
			Sheets: zeroSheets{}, Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: passDriver{},
			Actors: Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	})
	require.NoError(t, err)
	return enc
}

// showShown is every shown beat in member's story, decoded.
func showShown(t *testing.T, enc *Encounter, member MemberID) []map[string]any {
	t.Helper()
	entries, err := enc.Story(&StoryInput{Audience: member})
	require.NoError(t, err)
	var out []map[string]any
	for _, entry := range entries {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == BeatShown {
			out = append(out, beat)
		}
	}
	return out
}

func showStoryLen(t *testing.T, enc *Encounter, member MemberID) int {
	t.Helper()
	entries, err := enc.Story(&StoryInput{Audience: member})
	require.NoError(t, err)
	return len(entries)
}

// TestAFadeIsToldToTheMemberAlone: a fade out and a fade in are each one
// entry, tag and beat `shown`, for alice alone; bob beside her is told
// nothing. Neither carries a words key.
func TestAFadeIsToldToTheMemberAlone(t *testing.T) {
	for _, kind := range []ShowKind{ShowFadeOut, ShowFadeIn} {
		t.Run(string(kind), func(t *testing.T) {
			enc := showHall(t)
			bobBefore := showStoryLen(t, enc, showBob)
			aliceBefore := showStoryLen(t, enc, showAlice)

			out, err := enc.Show(&ShowInput{Member: showAlice, Show: kind, Cause: showCause})
			require.NoError(t, err)

			entries, err := enc.Story(&StoryInput{Audience: showAlice})
			require.NoError(t, err)
			require.Len(t, entries, aliceBefore+1, "one entry")
			last := entries[len(entries)-1]
			require.Equal(t, out.Seq, last.Seq)
			require.Equal(t, BeatShown, last.Tags["tag"])
			require.Equal(t, []core.EntityID{core.EntityID(showAlice)}, last.Audience, "alice alone")
			var beat map[string]any
			require.NoError(t, json.Unmarshal(last.Payload, &beat))
			require.Equal(t, map[string]any{
				"beat": BeatShown, "member": string(showAlice), "show": string(kind), "cause": showCause.String(),
			}, beat, "no words key")
			require.Equal(t, bobBefore, showStoryLen(t, enc, showBob), "bob's view has nothing new")
		})
	}
}

// TestWordsAreToldToTheMemberAlone: shown words carry the words, for alice
// alone.
func TestWordsAreToldToTheMemberAlone(t *testing.T) {
	enc := showHall(t)
	bobBefore := showStoryLen(t, enc, showBob)

	_, err := enc.Show(&ShowInput{Member: showAlice, Show: ShowWords, Words: "The guards march you away.", Cause: showCause})
	require.NoError(t, err)

	shown := showShown(t, enc, showAlice)
	require.Len(t, shown, 1)
	require.Equal(t, map[string]any{
		"beat": BeatShown, "member": string(showAlice), "show": "words", "words": "The guards march you away.",
		"cause": showCause.String(),
	}, shown[0])
	require.Equal(t, bobBefore, showStoryLen(t, enc, showBob), "bob is told nothing")
	require.Empty(t, showShown(t, enc, showBob))
}

// showWorld is what Show must leave exactly as it was: every member's cell,
// the clock, who sneaks, and what every member holds of the others.
type showWorld struct {
	Members  []Member
	Clock    interface{}
	Sneaking map[MemberID]bool
	Held     map[MemberID]interface{}
}

func readShowWorld(t *testing.T, enc *Encounter) showWorld {
	t.Helper()
	members, err := enc.Members()
	require.NoError(t, err)
	w := showWorld{Members: members, Clock: enc.ToData().Clock, Sneaking: map[MemberID]bool{}, Held: map[MemberID]interface{}{}}
	for _, m := range members {
		w.Sneaking[m.ID] = enc.Sneaking(m.ID)
		held, err := enc.View(&ViewInput{Member: m.ID})
		require.NoError(t, err)
		w.Held[m.ID] = held
	}
	return w
}

// TestShowChangesNothing: before and after each kind of show, alice's cell,
// the clock, her sneaking and every member's sight are equal, with alice
// sneaking.
func TestShowChangesNothing(t *testing.T) {
	enc := showHall(t)
	enc.members[showAlice].Sneaking = true
	require.True(t, enc.Sneaking(showAlice), "precondition")
	before := readShowWorld(t, enc)

	for _, in := range []*ShowInput{
		{Member: showAlice, Show: ShowFadeOut, Cause: showCause},
		{Member: showAlice, Show: ShowWords, Words: "x", Cause: showCause},
		{Member: showAlice, Show: ShowFadeIn, Cause: showCause},
	} {
		_, err := enc.Show(in)
		require.NoError(t, err)
	}
	require.Equal(t, before, readShowWorld(t, enc))
	require.True(t, enc.Sneaking(showAlice), "a show does not end a sneak")
}

// TestShowIsAllowedWhereAMoveIsNot: to a member in a fight, to a member the
// guards hold, to a creature, and while a walk is held.
func TestShowIsAllowedWhereAMoveIsNot(t *testing.T) {
	show := func(enc *Encounter, who MemberID) {
		t.Helper()
		_, err := enc.Show(&ShowInput{Member: who, Show: ShowFadeOut, Cause: showCause})
		require.NoError(t, err)
		require.Len(t, showShown(t, enc, who), 1, "told to %s", who)
	}

	t.Run("a member in a fight", func(t *testing.T) {
		enc := showHall(t, MemberInput{ID: showOrc, Kind: KindMonster, Position: spatial.Position{X: 2, Y: 0}})
		on, err := enc.ClockOf(&ClockOfInput{Member: showAlice})
		require.NoError(t, err)
		require.Equal(t, ClockTurn, on.Kind, "precondition: a fight")
		show(enc, showAlice)
	})
	t.Run("a member the guards hold", func(t *testing.T) {
		enc, _ := heldIn(t, CustodyHeld)
		require.True(t, enc.inCustody(doorwayWest), "precondition")
		show(enc, doorwayWest)
	})
	t.Run("a creature", func(t *testing.T) {
		enc := showHall(t, MemberInput{ID: showOrc, Kind: KindMonster, Position: spatial.Position{X: 7, Y: 7}})
		_, err := enc.Show(&ShowInput{Member: showOrc, Show: ShowWords, Words: "x", Cause: showCause})
		require.NoError(t, err)
	})
}

// TestShowRefuses: each refusal, in the order the verb asks, with its sentence.
func TestShowRefuses(t *testing.T) {
	closed := showHall(t)
	_, err := closed.End(&EndInput{Ending: "withdrawn"})
	require.NoError(t, err, "precondition: closed")

	for name, tc := range map[string]struct {
		enc  *Encounter
		in   *ShowInput
		want error
		say  string
	}{
		"nil":            {showHall(t), nil, ErrNilInput, "show: "},
		"closed":         {closed, &ShowInput{Member: showAlice, Show: ShowFadeOut, Cause: showCause}, ErrClosed, "show: "},
		"no member":      {showHall(t), &ShowInput{Show: ShowFadeOut, Cause: showCause}, ErrNoMember, "no member is shown it"},
		"not a member":   {showHall(t), &ShowInput{Member: "ghost", Show: ShowFadeOut, Cause: showCause}, ErrNotMember, `show "ghost"`},
		"unknown kind":   {showHall(t), &ShowInput{Member: showAlice, Show: "sparkle", Cause: showCause}, ErrInvalidData, "is not something to show"},
		"no cause":       {showHall(t), &ShowInput{Member: showAlice, Show: ShowFadeOut}, ErrInvalidData, "cause:"},
		"words no words": {showHall(t), &ShowInput{Member: showAlice, Show: ShowWords, Cause: showCause}, ErrInvalidData, "words shown with no words"},
		"fade with words": {
			showHall(t), &ShowInput{Member: showAlice, Show: ShowFadeIn, Words: "x", Cause: showCause}, ErrInvalidData, "a fade carries no words",
		},
	} {
		t.Run(name, func(t *testing.T) {
			before := showStoryLen(t, tc.enc, showAlice)
			out, err := tc.enc.Show(tc.in)
			require.ErrorIs(t, err, tc.want)
			require.Contains(t, err.Error(), tc.say)
			require.Nil(t, out)
			require.Equal(t, before, showStoryLen(t, tc.enc, showAlice), "nothing written")
		})
	}
}

// TestPassRoundsIsNotRefusedForTheHeld: time passes for a member the guards
// hold, as it does for one who waits.
func TestPassRoundsIsNotRefusedForTheHeld(t *testing.T) {
	enc, _ := heldIn(t, CustodyHeld)
	require.True(t, enc.inCustody(doorwayWest), "precondition")
	before := enc.ToData().Clock.HighWater

	_, err := enc.PassRounds(&PassRoundsInput{Members: []MemberID{doorwayWest}, Rounds: 2})
	require.NoError(t, err)
	require.Equal(t, before+2, enc.ToData().Clock.HighWater)
}

// TestPassRoundsKeepsASneak: standing still in hiding is hiding, as a wait
// keeps it.
func TestPassRoundsKeepsASneak(t *testing.T) {
	enc := showHall(t)
	enc.members[showAlice].Sneaking = true

	_, err := enc.PassRounds(&PassRoundsInput{Members: []MemberID{showAlice}, Rounds: 2})
	require.NoError(t, err)
	require.True(t, enc.Sneaking(showAlice), "still sneaking")
}

// TestPassRoundsIsRefusedWhileAWalkIsHeld: a walk held on an answer holds the
// world's time too, for a member who is in no fight.
func TestPassRoundsIsRefusedWhileAWalkIsHeld(t *testing.T) {
	enc := showHall(t)
	enc.pause = &pause{kind: PauseTurn, member: showBob}
	before := enc.ToData().Clock.HighWater

	out, err := enc.PassRounds(&PassRoundsInput{Members: []MemberID{showAlice}, Rounds: 1})
	require.ErrorIs(t, err, ErrTurnPaused)
	require.Contains(t, err.Error(), "is already waiting on an answer")
	require.Nil(t, out)
	require.Equal(t, before, enc.ToData().Clock.HighWater, "no round passed")
}
