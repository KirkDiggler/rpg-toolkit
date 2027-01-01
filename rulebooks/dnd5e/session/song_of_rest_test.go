// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// song_of_rest_test.go is Song of Rest through the session's Rest
// (rpg-toolkit#3314): a level-2 bard's song is given to everyone who hears
// her at a short rest, herself included, and pays its die to each hearer
// who spends a hit die in that rest. Bob is a level-1 bard taken to level 2
// through LevelUp, so he holds what the level gives; alice is a fighter with
// hit dice to spend.

// levelTwoBard is id, a level-1 bard taken to level 2 through LevelUp.
func levelTwoBard(t *testing.T, id string) *character.Data {
	t.Helper()
	data := advancingBard(id)
	data.Name = id
	mgr, chars := advancementManager(t, testDice{}, data)
	_, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character: id, HitPointMethod: session.HitPointsAverage, Choices: bardTakesHealingWord(),
	})
	require.NoError(t, err)
	require.Equal(t, 2, chars.byID[id].Level)
	return chars.byID[id]
}

// hurtFighter is alice at 10 of 28 with three hit dice to spend.
func hurtFighter() *character.Data {
	alice := armedFighter("alice")
	alice.HitPoints = 10
	alice.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.HitDice: {Current: 3, Maximum: 3},
	}
	return alice
}

// songScene launches the duel world and lays alice the fighter and bob the
// level-2 bard over the launch's sheets (a launch is a long rest).
func songScene(t *testing.T) *surgeScene {
	t.Helper()
	s := newSurgeScene(t, hurtFighter(), false)
	s.characters.byID["bob"] = levelTwoBard(t, "bob")
	lookAgainOnStatuses(t, s.mgr, s.characters, s.sessions, testSession)
	return s
}

// TestAFighterAndABardRestingTogetherPaysTheFighterTheSong is the first run
// of Song of Rest through the session. The party is named [fighter, bard],
// the order a host is handed; the session rests the bard first
// (resolution.GivesAtShortRest), so her song is held by alice before alice
// spends her die. alice's one hit die is a d10 rolling 10, plus her
// Constitution's 2, plus the song's d6 rolling 6: 18, from 10 to 28.
func TestAFighterAndABardRestingTogetherPaysTheFighterTheSong(t *testing.T) {
	s := songScene(t)
	out, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort,
		Resters: []session.Rester{{Member: "alice", HitDice: 1}, {Member: "bob"}},
	})
	require.NoError(t, err)
	require.Len(t, out.Rested, 2)
	require.Equal(t, 28, s.characters.byID["alice"].HitPoints, "10 + 10 + 2 + the song's 6, at her maximum")
}

// songHall is the neutral guard's hall with alice the fighter, bob the
// level-2 bard and carol, who does not rest, all in earshot of bob; the
// guard (not of the party) hears him too.
func songHall(t *testing.T) (*session.Manager, *fakeCharacters, *fakeSessions, *actCapture) {
	t.Helper()
	sessions := newFakeSessions()
	chars := newFakeCharacters(armedFighter("alice"), armedFighter("bob"), armedFighter("carol"))
	stream := &actCapture{}
	mgr, err := newTestManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(stream), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: sessions, Encounters: newFakeEncounters(), Characters: chars,
	})
	require.NoError(t, err)
	launchScene(t, mgr, scene{
		Field:    noticeHall(),
		Party:    []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1), seatAt("carol", 3, 1)},
		Monsters: []dungeonspec.MonsterPlacement{noticeGuard(2, 3)},
	})
	chars.byID["alice"] = hurtFighter()
	chars.byID["bob"] = levelTwoBard(t, "bob")
	lookAgainOnStatuses(t, mgr, chars, sessions, testSession)
	return mgr, chars, sessions, stream
}

// songActs is every act told to member whose words name the song, as JSON.
func songActs(t *testing.T, stream *actCapture, member string) []string {
	t.Helper()
	var out []string
	for _, act := range stream.of(member) {
		raw, err := json.Marshal(act)
		require.NoError(t, err)
		if strings.Contains(string(raw), "Song of Rest") {
			out = append(out, string(raw))
		}
	}
	return out
}

// holds reports whether the stored sheet statuses hold id.
func holdsStatus(statuses []status.Data, id string) bool {
	for _, d := range statuses {
		if d.ID == id {
			return true
		}
	}
	return false
}

// TestTheSongIsToldToThePartyAndNeverNamesACreatureThatHeardIt: bob sings
// to every hearer, the neutral guard among them (resolution asks the
// encounter who hears him). A creature's giving is the record's only
// (encounter TellGiven: a non-party holder's giving is told to no member),
// so no player is told the guard heard; carol, who heard and did not rest,
// is told her own. What is left standing is named here as found, for call
// 23: carol and the guard keep the song after the rest, with no hour
// running, because the session lands no rest's count list.
func TestTheSongIsToldToThePartyAndNeverNamesACreatureThatHeardIt(t *testing.T) {
	mgr, chars, sessions, stream := songHall(t)
	_, err := mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort,
		Resters: []session.Rester{{Member: "alice", HitDice: 1}, {Member: "bob"}},
	})
	require.NoError(t, err)
	require.Equal(t, 28, chars.byID["alice"].HitPoints, "alice is paid the song")
	guardHeard := false
	for _, npc := range sessions.byID["sess"].NPCs {
		if npc.ID == "guard" {
			guardHeard = holdsStatus(npc.Statuses, "rest_song")
		}
	}
	require.True(t, guardHeard, "precondition: the guard heard bob and holds the song")

	for _, member := range []string{"alice", "bob", "carol"} {
		for _, act := range songActs(t, stream, member) {
			require.NotContains(t, act, `"guard"`, "%s is never told the guard heard the song", member)
		}
	}
	require.NotEmpty(t, songActs(t, stream, "carol"), "carol is told the song she was given")

	require.False(t, holdsStatus(chars.byID["alice"].Statuses, "rest_song"), "alice's song paid and ended")
	require.False(t, holdsStatus(chars.byID["bob"].Statuses, "rest_song"), "bob's own song paid and ended")
	// FOUND, NOT RULED (call 23): the rest's counts are not landed, so the
	// songs of hearers who did not rest have no hour. THE CONSEQUENCE: carol's
	// song PAYS at her next short rest, alone, with no bard resting (a probe:
	// one hit die, 18 regained, the calculation naming rest_song, Song of
	// Rest, source bob). Once each holder has its own timer, the song lapses
	// inside this rest's record step (armed at 0 for 600 rounds; the record
	// moves the clock to 600), with nothing else to build.
	require.True(t, holdsStatus(chars.byID["carol"].Statuses, "rest_song"), "as built: carol keeps the song, no hour running")
}

// TestARestResolvesTheGiversFirstAndTheRestInTheOrderAsked: bob's song is
// given as his rest passes, so his rest is resolved first; carol and alice,
// who give nothing, keep the order they were asked in, not their ids'.
// Rested reports the order resolved. Mutants: non-givers sorted by id;
// non-givers reversed.
func TestARestResolvesTheGiversFirstAndTheRestInTheOrderAsked(t *testing.T) {
	mgr, _, _, _ := songHall(t)
	out, err := mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort,
		Resters: []session.Rester{{Member: "carol"}, {Member: "alice", HitDice: 1}, {Member: "bob"}},
	})
	require.NoError(t, err)
	order := make([]string, 0, len(out.Rested))
	for _, r := range out.Rested {
		order = append(order, r.Member)
	}
	require.Equal(t, []string{"bob", "carol", "alice"}, order)
}
