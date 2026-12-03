// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// a_row_hands_a_held_thing_over_test.go is A ROW HANDS A HELD THING OVER
// (rpg-project#1496, story #1448), the trip through the compiler and the running
// encounter on the small site (testdata/a-row-hands-a-held-thing-over-site.yaml),
// never the castle: the guard holds the brass key from the first moment, a purse
// lies beside the party, and his lines hand a held thing from one living party
// to the other, offered only while whoever is to hand it over holds it.

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const handOverFixture = "testdata/a-row-hands-a-held-thing-over-site.yaml"

// handOverReach is how far a line is said, wide enough for the gatehouse.
const handOverReach = 10

// openTheHandOverSite opens the site with the hero and the pilgrim beside the
// gate, and the guard holding the key.
func openTheHandOverSite(t *testing.T) *kingScene {
	t.Helper()

	return openTheCastleAs(t, castleHost{
		at: spatial.Position{X: 0, Y: 7}, fixture: handOverFixture,
		players: []encounter.MemberInput{{ID: rowPilgrim, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 7}}},
	})
}

// handsOver says one of the guard's lines as who, told what they have.
func (s *kingScene) handsOver(who encounter.MemberID, option string, has ...encounter.HasKey) (*encounter.SpeakOutput, error) {
	s.t.Helper()

	return s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: handOverReach, Actor: who, Target: rowGuard1, OptionID: option, Roller: rollsOne{},
		Revision: s.revisionOf(who, rowGuard1, option), Has: has,
	})
}

// holdsNow is the props a member carries.
func (s *kingScene) holdsNow(who encounter.MemberID) []encounter.PropID {
	s.t.Helper()
	held, err := s.enc.HeldProps(&encounter.ViewInput{Member: who})
	require.NoError(s.t, err)

	return held
}

// heldBeatsOf is the raw `held` beats a member was told, in order.
func (s *kingScene) heldBeatsOf(who encounter.MemberID) []string {
	s.t.Helper()
	story, err := s.enc.Story(&encounter.StoryInput{Audience: who})
	require.NoError(s.t, err)
	var out []string
	for _, entry := range story {
		if strings.Contains(string(entry.Payload), `"beat":"`+encounter.BeatHeld+`"`) {
			out = append(out, string(entry.Payload))
		}
	}

	return out
}

// TEST 3: the line that gives the key is offered while the guard holds it; said,
// the member holds the key and the guard does not, and the member opens the gate.
func TestTheGuardHandsTheKeyOverAndTheMemberOpensTheGate(t *testing.T) {
	t.Parallel()
	s := openTheHandOverSite(t)
	require.Contains(t, s.offeredHaving(hero, rowGuard1), "ask-for-the-key", "he holds the key, so the line is there")
	require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(rowGuard1), "precondition: the key is his")
	require.Empty(t, s.holdsNow(hero), "and the member holds nothing")

	_, err := s.handsOver(hero, "ask-for-the-key")

	require.NoError(t, err)
	require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(hero), "the member holds the key now")
	require.Empty(t, s.holdsNow(rowGuard1), "and the guard does not")
	gate := s.gate()
	got, ok := s.enc.HeldKeyFor(hero, gate)
	require.True(t, ok, "the scene answers the key for the member")
	require.Equal(t, encounter.HeldKey{Key: "brass-key", Label: "Brass key"}, got)
	_, err = s.enc.Unlock(&encounter.UnlockInput{Door: gate, Actor: hero, Beaten: true, Applied: encounter.CheckApproach{Key: "brass-key"}})
	require.NoError(t, err, "and the member's Unlock opens the key-only door")
}

// TEST 4: once the key has gone from the guard's hands the line that gives it is
// not offered, to anybody, while another line of his still is.
func TestTheLineThatGivesTheKeyIsGoneOnceTheGuardHasNone(t *testing.T) {
	t.Parallel()
	s := openTheHandOverSite(t)
	require.Contains(t, s.offeredHaving(rowPilgrim, rowGuard1), "ask-for-the-key", "precondition: offered while he holds it")
	_, err := s.handsOver(hero, "ask-for-the-key")
	require.NoError(t, err)

	for _, who := range []encounter.MemberID{hero, rowPilgrim} {
		offered := s.offeredHaving(who, rowGuard1)
		require.Contains(t, offered, "greet", "another line of his still is offered to %s", who)
		require.NotContains(t, offered, "ask-for-the-key", "the key is gone from his hands, for %s", who)
	}
	again, err := s.handsOver(rowPilgrim, "ask-for-the-key")
	require.ErrorIs(t, err, encounter.ErrNoOption)
	require.Nil(t, again)
	require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(hero), "and the hero still holds it")
}

// TEST 5: the line that takes the purse is not offered to one who holds none, is
// offered to one who picked it up, and said, the guard holds the purse; a member
// who fells and loots him gets it back.
func TestAMemberHandsThePurseOverAndLootsItBack(t *testing.T) {
	t.Parallel()
	s := openTheHandOverSite(t)
	require.Contains(t, s.offeredHaving(hero, rowGuard1), "greet")
	require.NotContains(t, s.offeredHaving(hero, rowGuard1), "pay-with-the-purse", "the hero holds no purse")
	_, err := s.enc.Hold(&encounter.HoldInput{Member: hero, Target: "purse", Range: 30})
	require.NoError(t, err)
	require.Contains(t, s.offeredHaving(hero, rowGuard1), "pay-with-the-purse", "now they do")
	require.NotContains(t, s.offeredHaving(rowPilgrim, rowGuard1), "pay-with-the-purse", "and the pilgrim still holds none")

	_, err = s.handsOver(hero, "pay-with-the-purse")

	require.NoError(t, err)
	require.Equal(t, []encounter.PropID{"brass-key", "purse"}, s.holdsNow(rowGuard1), "the guard holds the purse as well as the key")
	require.Empty(t, s.holdsNow(hero), "and the hero does not")
	s.standing.down[rowGuard1] = true
	_, err = s.enc.Loot(&encounter.LootInput{Member: hero, Target: rowGuard1, Range: 30})
	require.NoError(t, err)
	require.Contains(t, s.holdsNow(hero), encounter.PropID("purse"), "the one who fells and loots him has it back")
}

// TEST 6: a purchase is one row: the coins are returned to the host as ever, and
// no prop is, while the key moves; the line is offered only to one told to have
// the coins.
func TestAPurchaseHandsBackTheCoinsAndMovesTheKey(t *testing.T) {
	t.Parallel()
	s := openTheHandOverSite(t)
	require.Contains(t, s.offeredHaving(hero, rowGuard1, "5 gp"), "buy-the-key", "told to have the coins, the line is there")
	require.NotContains(t, s.offeredHaving(hero, rowGuard1), "buy-the-key", "and told nothing, it is not")
	refused, err := s.handsOver(hero, "buy-the-key")
	require.ErrorIs(t, err, encounter.ErrNoOption)
	require.Nil(t, refused)
	require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(rowGuard1), "nothing moved")

	out, err := s.handsOver(hero, "buy-the-key", "5 gp")

	require.NoError(t, err)
	require.Equal(t, []encounter.HandedOverThing{{Member: hero, Coins: "5 gp"}}, out.HandedOver, "the coins, and no prop")
	require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(hero), "the key moved")
	require.Empty(t, s.holdsNow(rowGuard1))
}

// TEST 7: a member who sees it is told by the `held` beat naming the new holder
// and the one it came from; a pick-up's beat has no `from`.
func TestWhoSeesAHandOverIsToldWhoHoldsItAndFromWhom(t *testing.T) {
	t.Parallel()
	s := openTheHandOverSite(t)
	_, err := s.enc.Hold(&encounter.HoldInput{Member: rowPilgrim, Target: "purse", Range: 30})
	require.NoError(t, err)
	require.Equal(t, []string{`{"beat":"held","holder":"pilgrim","prop":"purse"}`}, s.heldBeatsOf(hero),
		"a pick-up's beat is what it always was: no `from`")

	_, err = s.handsOver(hero, "ask-for-the-key")

	require.NoError(t, err)
	require.Equal(t, []string{
		`{"beat":"held","holder":"pilgrim","prop":"purse"}`,
		`{"beat":"held","from":"guard-1","holder":"hero","prop":"brass-key"}`,
	}, s.heldBeatsOf(rowPilgrim), "the pilgrim sees it handed over")
}

// rollsFor opens a roll window on a line of the guard's for who, the die made.
func (s *kingScene) rollsFor(who encounter.MemberID, option string) uint64 {
	s.t.Helper()
	opened, err := s.enc.RecordRollWindow(&encounter.RollWindowInput{
		Audience: who, Offer: encounter.ReactionIdentity{Ref: "dnd5e:conditions:inspired", Name: "Bardic Inspiration"},
		Roll: 15, Total: 15,
		For: &encounter.RollFor{Target: rowGuard1, OptionID: option, Revision: s.revisionOf(who, rowGuard1, option), Range: handOverReach},
	})
	require.NoError(s.t, err)

	return opened.Seq
}

// lands is the verdict of a waiting roll landing on the guard's checked line.
func (s *kingScene) lands(who encounter.MemberID, option string, window uint64) (*encounter.SpeakOutput, error) {
	s.t.Helper()

	return s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: handOverReach, Actor: who, Target: rowGuard1, OptionID: option, Revision: s.revisionOf(who, rowGuard1, option),
		Skill: "persuasion", DC: 11, Total: 15, Beaten: true, Roller: rollsOne{}, RollWindow: window,
	})
}

// TEST 8: a checked line hands nothing over while its verdict waits, and hands it
// over when it lands only if whoever hands it over still holds it.
func TestAWaitingVerdictHandsTheKeyOverOnlyWhileTheGuardStillHoldsIt(t *testing.T) {
	t.Parallel()
	const line = "talk-him-round"

	t.Run("it lands on success and the key moves", func(t *testing.T) {
		t.Parallel()
		s := openTheHandOverSite(t)
		window := s.rollsFor(hero, line)
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(rowGuard1), "nothing moves while the verdict waits")
		require.Empty(t, s.holdsNow(hero))

		_, err := s.lands(hero, line, window)

		require.NoError(t, err)
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(hero))
		require.Empty(t, s.holdsNow(rowGuard1))
	})

	t.Run("the guard felled and looted while it waits: it lands on nothing and the key stays with the looter", func(t *testing.T) {
		t.Parallel()
		s := openTheHandOverSite(t)
		window := s.rollsFor(hero, line)
		s.standing.down[rowGuard1] = true
		_, err := s.enc.Loot(&encounter.LootInput{Member: rowPilgrim, Target: rowGuard1, Range: 30})
		require.NoError(t, err)
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(rowPilgrim), "precondition: the looter holds the key")

		out, err := s.lands(hero, line, window)

		require.ErrorIs(t, err, encounter.ErrMemberDown, "the landing is refused: he is down and cannot answer")
		require.Nil(t, out)
		require.Empty(t, s.holdsNow(hero), "the hero was handed nothing")
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(rowPilgrim), "and the key stays with the looter")
	})

	t.Run("the key given away by another line while it waits: the landing is refused by the same door", func(t *testing.T) {
		t.Parallel()
		s := openTheHandOverSite(t)
		window := s.rollsFor(hero, line)
		_, err := s.handsOver(rowPilgrim, "ask-for-the-key")
		require.NoError(t, err)
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(rowPilgrim), "precondition: the pilgrim was given it")

		out, err := s.lands(hero, line, window)

		require.ErrorIs(t, err, encounter.ErrNoOption, "the guard no longer holds it, so the line is not one he offers")
		require.Nil(t, out)
		require.Empty(t, s.holdsNow(hero))
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(rowPilgrim))
	})
}

// TEST 9: a save and a load between the offer and the saying, and between the
// saying and a waiting verdict's landing, leaves the hand-over landing once.
func TestAHandOverLandsOnceAcrossASaveAndLoad(t *testing.T) {
	t.Parallel()

	t.Run("between the offer and the saying", func(t *testing.T) {
		t.Parallel()
		s := openTheHandOverSite(t)
		require.Contains(t, s.offeredHaving(hero, rowGuard1), "ask-for-the-key")
		s.reloadAlways()
		require.Contains(t, s.offeredHaving(hero, rowGuard1), "ask-for-the-key", "still offered after the load")

		_, err := s.handsOver(hero, "ask-for-the-key")

		require.NoError(t, err)
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(hero))
		s.reloadAlways()
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(hero), "and it stays handed over after another")
		require.Empty(t, s.holdsNow(rowGuard1))
		_, err = s.handsOver(hero, "ask-for-the-key")
		require.ErrorIs(t, err, encounter.ErrNoOption, "it does not land twice")
	})

	t.Run("between the saying and the landing of a waiting verdict", func(t *testing.T) {
		t.Parallel()
		s := openTheHandOverSite(t)
		window := s.rollsFor(hero, "talk-him-round")
		s.reloadAlways()
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(rowGuard1), "still the guard's after the load")

		_, err := s.lands(hero, "talk-him-round", window)

		require.NoError(t, err)
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(hero))
		_, err = s.lands(hero, "talk-him-round", window)
		require.Error(t, err, "the verdict lands once")
		require.Equal(t, []encounter.PropID{"brass-key"}, s.holdsNow(hero))
	})
}
