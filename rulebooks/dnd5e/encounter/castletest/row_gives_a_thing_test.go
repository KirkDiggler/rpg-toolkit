// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// row_gives_a_thing_test.go is A ROW GIVES AN ITEM OR COINS (rpg-project#1451,
// story #1448): a line's row, or a prop's, gives the one who said it an item
// or coins, beside notes. The encounter lands nothing on a sheet: Speak and
// Interact RETURN what was given, once to each character in a run, and record
// it. Each test is one behaviour on the small site
// (testdata/row-gives-a-thing-site.yaml), never on the castle.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const rowThingFixture = "testdata/row-gives-a-thing-site.yaml"

const rowPilgrim = encounter.MemberID("pilgrim")

func openTheRowThingSite(t *testing.T) *kingScene {
	t.Helper()

	return openTheCastleAs(t, castleHost{
		at: besideTheRowGuards, fixture: rowThingFixture,
		players: []encounter.MemberInput{{ID: rowPilgrim, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 11}}},
	})
}

// saysPlain has who say a plain line to a guard and returns what it gave.
func (s *kingScene) saysPlain(who, target encounter.MemberID, option string) *encounter.SpeakOutput {
	s.t.Helper()
	out, err := s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: speakReach, Actor: who, Target: target, OptionID: option, Roller: rollsOne{},
		Revision: s.revisionOf(who, target, option),
	})
	require.NoError(s.t, err, "%s offers %q", target, option)

	return out
}

// reloadAlways saves the encounter and loads it back, whatever the suite's
// reload flag says.
func (s *kingScene) reloadAlways() {
	s.t.Helper()
	blob, err := json.Marshal(s.enc.ToData())
	require.NoError(s.t, err)
	var data encounter.EncounterData
	require.NoError(s.t, json.Unmarshal(blob, &data))
	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data, Capabilities: s.host.capabilities(s.strikes, s.standing),
	})
	require.NoError(s.t, err)
	s.enc = enc
}

// Test 2: a success row gives an item to the speaker.
func TestARowGivesAThingAnItemIsReturnedToTheSpeaker(t *testing.T) {
	t.Parallel()
	s := openTheRowThingSite(t)

	out := s.saysPlain(hero, rowGuard1, "hand-key")

	require.Len(t, out.Given, 1)
	require.Equal(t, hero, out.Given[0].Member)
	require.Empty(t, out.Given[0].Coins)
	require.NotNil(t, out.Given[0].Item)
	require.Equal(t, "brass-key", out.Given[0].Item.ID)
	require.Equal(t, "Brass key", out.Given[0].Item.Name)
	require.JSONEq(t, `{"name":"Brass key","unique":true}`, string(out.Given[0].Item.Item), "the block as the author wrote it, unread")
}

// Test 3: a row gives coins, returned as written.
func TestARowGivesAThingCoinsAreReturnedAsWritten(t *testing.T) {
	t.Parallel()
	s := openTheRowThingSite(t)

	out := s.saysPlain(hero, rowGuard1, "ask-pay")

	require.Equal(t, []encounter.GivenThing{{Member: hero, Coins: "5 gp"}}, out.Given)
}

// Test 4: a list gives a note, an item and coins, in the order written: the
// note lands as ever, the two things are returned in order.
func TestARowGivesAThingAListGivesANoteAnItemAndCoins(t *testing.T) {
	t.Parallel()
	s := openTheRowThingSite(t)

	out := s.saysPlain(hero, rowGuard1, "ask-all")

	require.True(t, s.recognizesOn(rowGuard1, hero, "knows-the-way"), "the note landed as ever")
	require.Len(t, out.Given, 2)
	require.Equal(t, "brass-key", out.Given[0].Item.ID, "the item first, as written")
	require.Equal(t, "5 gp", out.Given[1].Coins, "then the coins")
}

// A failure row gives too.
func TestARowGivesAThingAFailureRowGivesWhenTheLineIsMissed(t *testing.T) {
	t.Parallel()
	s := openTheRowThingSite(t)

	out, err := s.speak(rowGuard1, "bargain", "persuasion", false)
	require.NoError(t, err)

	require.Equal(t, []encounter.GivenThing{{Member: hero, Coins: "1 cp"}}, out.Given)
	require.True(t, s.recognizesOn(rowGuard1, hero, "refused-kindness"))
}

// Test 5: once to each character in a run.
func TestARowGivesAThingOnceToEachMember(t *testing.T) {
	t.Parallel()
	s := openTheRowThingSite(t)
	first := s.saysPlain(hero, rowGuard1, "ask-all")
	require.Len(t, first.Given, 2, "precondition")

	again := s.saysPlain(hero, rowGuard1, "ask-all")

	require.Empty(t, again.Given, "the same member is not given it twice")
	require.NotEmpty(t, again.Answered, "but the words happen as ever")
	other := s.saysPlain(rowPilgrim, rowGuard1, "ask-all")
	require.Len(t, other.Given, 2, "another member is given their own")
	require.Equal(t, rowPilgrim, other.Given[0].Member)
}

// Test 6: save and load between the two sayings: still once.
func TestARowGivesAThingOnceHoldsAcrossASaveAndLoad(t *testing.T) {
	t.Parallel()
	s := openTheRowThingSite(t)
	require.Len(t, s.saysPlain(hero, rowGuard1, "hand-key").Given, 1, "precondition")

	s.reloadAlways()

	require.Empty(t, s.saysPlain(hero, rowGuard1, "hand-key").Given)
}

// Test 7: a prop's option gives a thing the same way through Interact.
func TestARowGivesAThingAPropsOptionGivesAnItem(t *testing.T) {
	t.Parallel()
	s := openTheRowThingSite(t)
	search := func(who encounter.MemberID) *encounter.InteractOutput {
		out, err := s.enc.Interact(&encounter.InteractInput{
			Range: speakReach, Actor: who, Prop: "shelf", OptionID: "search", Roller: rollsOne{},
			Skill: "investigation", Beaten: true, DC: 10, Total: 20,
		})
		require.NoError(t, err)

		return out
	}

	out := search(hero)

	require.Len(t, out.Given, 1)
	require.Equal(t, hero, out.Given[0].Member)
	require.Equal(t, "brass-key", out.Given[0].Item.ID)
	require.Empty(t, search(hero).Given, "once to each character")
	require.Len(t, search(rowPilgrim).Given, 1, "and the other is given their own")
}

// Each give that landed is written for the run's record, told to the one given
// it alone.
func TestARowGivesAThingIsRecordedForTheReceiverAlone(t *testing.T) {
	t.Parallel()
	s := openTheRowThingSite(t)

	s.saysPlain(hero, rowGuard1, "ask-all")

	given := func(audience encounter.MemberID) []string {
		story, err := s.enc.Story(&encounter.StoryInput{Audience: audience})
		require.NoError(t, err)
		var out []string
		for _, e := range story {
			var b struct{ Beat, Member, Item, Coins string }
			require.NoError(t, json.Unmarshal(e.Payload, &b))
			if b.Beat == encounter.BeatGiven {
				require.Equal(t, string(audience), b.Member)
				out = append(out, b.Item+b.Coins)
			}
		}

		return out
	}
	require.Equal(t, []string{"brass-key", "5 gp"}, given(hero))
	require.Empty(t, given(rowPilgrim), "nobody else is told")
}
