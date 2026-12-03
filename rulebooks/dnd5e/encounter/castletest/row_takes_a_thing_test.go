// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// row_takes_a_thing_test.go is A ROW TAKES AN ITEM OR COINS (rpg-project#1470,
// story #1448), the trip through the compiler and the encounter on the small
// site (testdata/row-takes-a-thing-site.yaml), never the castle: the author
// writes NO `has`, and the line is still offered and said only for a member
// the host says has what its row takes; when it lands the verb returns what was
// handed over.

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const rowTakesFixture = "testdata/row-takes-a-thing-site.yaml"

func openTheRowTakesSite(t *testing.T) *kingScene {
	t.Helper()

	return openTheCastleAs(t, castleHost{
		at: besideTheRowGuards, fixture: rowTakesFixture,
		players: []encounter.MemberInput{{ID: rowPilgrim, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 11}}},
	})
}

func (s *kingScene) says(who, target encounter.MemberID, option string, has ...encounter.HasKey) (*encounter.SpeakOutput, error) {
	s.t.Helper()

	return s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: speakReach, Actor: who, Target: target, OptionID: option, Roller: rollsOne{},
		Revision: s.revisionOf(who, target, option), Has: has,
	})
}

func (s *kingScene) offeredHaving(who, target encounter.MemberID, has ...encounter.HasKey) []string {
	s.t.Helper()
	options, err := s.enc.OptionsForHaving(who, target, has)
	require.NoError(s.t, err)
	ids := []string{}
	for _, o := range options {
		ids = append(ids, o.ID)
	}

	return ids
}

// TEST 1 and 2: said by a member the host says has it, the verb returns what
// was handed over, an item and then coins as written.
func TestARowTakesAThingIsReturnedToTheHost(t *testing.T) {
	t.Parallel()
	s := openTheRowTakesSite(t)

	item, err := s.says(hero, rowGuard1, "hand-over-soldier", "toy-soldier")
	require.NoError(t, err)
	require.Len(t, item.HandedOver, 1)
	require.Equal(t, hero, item.HandedOver[0].Member)
	require.Equal(t, "toy-soldier", item.HandedOver[0].Item.ID)
	require.Equal(t, "Toy soldier", item.HandedOver[0].Item.Name)

	coins, err := s.says(hero, rowGuard1, "pay-toll", "5 gp")
	require.NoError(t, err)
	require.Equal(t, []encounter.HandedOverThing{{Member: hero, Coins: "5 gp"}}, coins.HandedOver)
}

// TEST 3 and 4: the author wrote no `has`, and the line is not offered, and
// saying it is refused, where the host does not say the thing is there; on a
// FAILURE row's take as well.
func TestALineThatTakesIsNotOfferedAndIsRefusedWithoutTheThing(t *testing.T) {
	t.Parallel()
	s := openTheRowTakesSite(t)

	require.NotContains(t, s.offeredHaving(hero, rowGuard1), "hand-over-soldier")
	require.NotContains(t, s.offeredHaving(hero, rowGuard1, "5 gp"), "hand-over-soldier", "another thing is not this one")
	require.Contains(t, s.offeredHaving(hero, rowGuard1, "toy-soldier"), "hand-over-soldier")
	require.NotContains(t, s.offeredHaving(hero, rowGuard1), "haggle", "its FAILURE row takes coins")
	require.Contains(t, s.offeredHaving(hero, rowGuard1, "5 gp"), "haggle")
	require.Contains(t, s.offeredHaving(hero, rowGuard1), "greet", "a line that takes nothing is untouched")

	out, err := s.says(hero, rowGuard1, "hand-over-soldier")
	require.ErrorIs(t, err, encounter.ErrNoOption)
	require.Nil(t, out)
	require.Empty(t, s.handedOverBeats(hero), "nothing was written")
}

// handedOverBeats is how many `handed_over` beats a member holds.
func (s *kingScene) handedOverBeats(who encounter.MemberID) []string {
	s.t.Helper()
	story, err := s.enc.Story(&encounter.StoryInput{Audience: who})
	require.NoError(s.t, err)
	var out []string
	for _, entry := range story {
		if strings.Contains(string(entry.Payload), `"`+encounter.BeatHandedOver+`"`) {
			out = append(out, string(entry.Payload))
		}
	}

	return out
}

// TEST 5: the compiled site and the running encounter both list the taken
// things among their `has` requirements, once each, and the same list.
func TestTheTakenThingsAreListedAsWhatTheSiteRequires(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(rowTakesFixture)
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	s := openTheRowTakesSite(t)
	want := []encounter.HasRequirement{
		{Key: "3 gp", Coins: "3 gp"},
		{Key: "5 gp", Coins: "5 gp"},
		{Key: "toy-soldier", Item: "toy-soldier"},
	}

	require.Equal(t, want, compiled.HasRequirements(), "the dish's sum, the toll and the toy, once each")
	require.Equal(t, want, s.enc.HasRequirements())
	s.reloadAlways()
	require.Equal(t, want, s.enc.HasRequirements(), "and after a save and a load")
}

// TEST 8: a waiting roll: the checked line is said with the sum in hand and
// waits on a die; at landing the host says nothing and the landing is refused,
// and nothing is handed over.
func TestAWaitingRollWhoseSumIsGoneHandsNothingOver(t *testing.T) {
	t.Parallel()
	s := openTheRowTakesSite(t)
	revision := s.revisionOf(hero, rowGuard1, "haggle")
	opened, err := s.enc.RecordRollWindow(&encounter.RollWindowInput{
		Audience: hero, Offer: encounter.ReactionIdentity{Ref: "dnd5e:conditions:inspired", Name: "Bardic Inspiration"},
		Roll: 8, Total: 8, Has: []encounter.HasKey{"5 gp"},
		For: &encounter.RollFor{Target: rowGuard1, OptionID: "haggle", Revision: revision, Range: speakReach},
	})
	require.NoError(t, err, "the sum in hand, the window opens")
	land := &encounter.SpeakInput{
		Range: speakReach, Actor: hero, Target: rowGuard1, OptionID: "haggle", Revision: revision,
		Skill: "persuasion", DC: 11, Total: 8, Beaten: false, Roller: rollsOne{}, RollWindow: opened.Seq,
	}

	_, err = s.enc.Speak(context.Background(), land)
	require.ErrorIs(t, err, encounter.ErrNoOption, "spent while the roll waited")
	require.Empty(t, s.handedOverBeats(hero), "nothing was handed over")

	land.Has = []encounter.HasKey{"5 gp"}
	out, err := s.enc.Speak(context.Background(), land)
	require.NoError(t, err)
	require.Equal(t, []encounter.HandedOverThing{{Member: hero, Coins: "5 gp"}}, out.HandedOver, "the failure row takes the toll")
}
