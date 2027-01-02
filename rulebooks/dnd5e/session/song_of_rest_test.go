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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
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
func songHall(t *testing.T) *surgeScene {
	t.Helper()
	return songHallWith(t, encounter.StanceNeutral)
}

// songHallWith is [songHall] with the guard's faction standing toward the
// party as stance: neutral (the plain hall), hostile, or allied (a friendly
// NPC).
func songHallWith(t *testing.T, stance encounter.Stance) *surgeScene {
	t.Helper()
	return songHallIn(t, hallStanding(stance), noticeGuard(2, 3))
}

// songHallIn is the song's hall on field, with guard placed as given.
func songHallIn(t *testing.T, field encounter.FieldInput, guard dungeonspec.MonsterPlacement) *surgeScene {
	t.Helper()
	sessions := newFakeSessions()
	encounters := newFakeEncounters()
	chars := newFakeCharacters(armedFighter("alice"), armedFighter("bob"), armedFighter("carol"))
	stream := &actCapture{}
	mgr, err := newTestManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(stream), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: sessions, Encounters: encounters, Characters: chars,
	})
	require.NoError(t, err)
	launchScene(t, mgr, scene{
		Field:    field,
		Party:    []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1), seatAt("carol", 3, 1)},
		Monsters: []dungeonspec.MonsterPlacement{guard},
	})
	chars.byID["alice"] = hurtFighter()
	chars.byID["bob"] = levelTwoBard(t, "bob")
	lookAgainOnStatuses(t, mgr, chars, sessions, testSession)
	return &surgeScene{t: t, mgr: mgr, characters: chars, encounters: encounters, sessions: sessions, stream: stream}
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

// hallStanding is [noticeHall] with the guard's faction standing toward the
// party as stance.
func hallStanding(stance encounter.Stance) encounter.FieldInput {
	field := noticeHall()
	field.Dispositions[0].Stance = stance
	return field
}

// restTold is everything one short rest told member: the story beats it
// added for her and the acts her stream was handed, each as JSON, and her
// view after it. The rest is [alice, bob].
func restTold(t *testing.T, hall *surgeScene, member string) (story, acts []string, view string) {
	t.Helper()
	beatsBefore := storyBeats(t, hall.mgr, testSession, member)
	var after uint64
	if n := len(beatsBefore); n > 0 {
		after = beatsBefore[n-1].Seq
	}
	actsBefore := len(hall.stream.of(member))

	hall.restShort(session.Rester{Member: "alice", HitDice: 1}, session.Rester{Member: "bob"})

	for _, beat := range storyBeatsAfter(t, hall.mgr, testSession, member, after) {
		raw, err := json.Marshal(beat.Fields)
		require.NoError(t, err)
		story = append(story, string(raw))
	}
	for _, act := range hall.stream.of(member)[actsBefore:] {
		raw, err := json.Marshal(act)
		require.NoError(t, err)
		acts = append(acts, string(raw))
	}
	seen, err := hall.mgr.View(context.Background(), &session.ViewInput{Session: testSession, Member: member})
	require.NoError(t, err)
	raw, err := json.Marshal(seen)
	require.NoError(t, err)
	return story, acts, string(raw)
}

// songNextDoor is the song's hall with the guard in a side room through an
// open door, in earshot of bob and out of everyone's sight, so a hostile
// guard there forms no fight and the party can rest.
func songNextDoor(t *testing.T, stance encounter.Stance) *surgeScene {
	t.Helper()
	field := hallStanding(stance)
	field.Regions = []encounter.RegionInput{rectRegion("hall", 0, 0, 6, 5), rectRegion("room", 6, 0, 6, 5)}
	field.Walls = hexSeamWallsFrom(6, 0, 5, 1)
	field.Doors = []encounter.DoorInput{{ID: "door", Edges: []encounter.DoorEdge{{From: hexCell(5, 1), To: hexCell(6, 1)}}, State: encounter.DoorIsOpen()}}
	return songHallIn(t, field, noticeGuard(7, 3))
}

// guardGivenSong is whether the run's record holds the song given to the
// guard: a creature's giving is told to nobody, so it is read off the record,
// the host's read, not any story.
func guardGivenSong(t *testing.T, hall *surgeScene) bool {
	t.Helper()
	rec, err := hall.mgr.Record(context.Background(), &session.RecordReadInput{Session: testSession})
	require.NoError(t, err)
	for _, e := range rec.Events {
		fields := string(e.Fields)
		if strings.Contains(fields, `"target":"guard","ref":"dnd5e:statuses:rest_song"`) {
			return true
		}
	}
	return false
}

// TestTheSongReachesOnlyTheSingersSideAndTellsNobodyOfWhoIsLeftOut (Kirk's
// call 27a x1): bob sings to every hearer, and only his allies receive it.
// The guard in earshot, neutral (in the hall) or hostile (next door, where it
// forms no fight), holds no song, no count is armed for it, the record holds
// no song for it, and nothing about it is told to any player: not at the
// giving and not after (there is nothing to end). Carol, who heard and did
// not rest, is told her own song. No player is told that a creature was left
// out (resolution's Unaffected, which session leaves unread).
func TestTheSongReachesOnlyTheSingersSideAndTellsNobodyOfWhoIsLeftOut(t *testing.T) {
	for name, hall := range map[string]func(*testing.T) *surgeScene{
		"a neutral guard": func(t *testing.T) *surgeScene { return songHallWith(t, encounter.StanceNeutral) },
		"a hostile guard": func(t *testing.T) *surgeScene { return songNextDoor(t, encounter.StanceHostile) },
	} {
		t.Run(name, func(t *testing.T) {
			hall := hall(t)

			story, acts, view := restTold(t, hall, "carol")

			require.Equal(t, 28, hall.characters.byID["alice"].HitPoints, "alice is paid the song")
			require.False(t, guardGivenSong(t, hall), "the guard was never given the song, and nothing of its song ended")
			require.False(t, hall.npcHolds("guard", "rest_song"), "the guard holds no song")
			for _, lapse := range songLapses(hall) {
				require.NotEqual(t, encounter.MemberID("guard"), lapse.Member, "no count is armed for the guard")
			}
			require.NotEmpty(t, songActs(t, hall.stream, "carol"), "carol is told the song she was given")
			for _, member := range []string{"alice", "bob", "carol"} {
				for _, act := range songActs(t, hall.stream, member) {
					require.NotContains(t, act, `"guard"`, "%s is told nothing of the guard and the song", member)
				}
			}
			for _, told := range append(story, acts...) {
				require.NotContains(t, told, `"guard"`, "carol is told nothing of the guard across the rest")
			}
			require.NotContains(t, view, "rest_song", "carol's view shows nobody holding the song")
			for _, told := range append(append(story, acts...), view) {
				require.NotContains(t, told, "giver's side", "no player is told a creature was left out")
				require.NotContains(t, told, "side toward the giver", "no player is told a creature was left out")
			}
		})
	}
}

// TestTheHostileGuardNextDoorIsInEarshot is the hostile case's precondition:
// in the same room, a guard whose faction is allied to the party is given the
// song, so the hostile guard was left out for its side, not its distance.
func TestTheHostileGuardNextDoorIsInEarshot(t *testing.T) {
	hall := songNextDoor(t, encounter.StanceAllied)

	hall.restShort(session.Rester{Member: "alice", HitDice: 1}, session.Rester{Member: "bob"})

	require.True(t, guardGivenSong(t, hall), "an allied guard in that room hears bob and is given the song")
}

// TestAFriendlyNPCInEarshotHoldsTheSongAndTheTellingRuleStands: the guard's
// faction is allied to the party, so it is the singer's ally and receives the
// song; its count is its own and runs out inside the rest's hour. Its giving
// is a creature's, told to no member (encounter TellGiven); its ending is
// told by the encounter's ending rule (the holder and everyone whose sight
// reaches it), so carol, who sees it, is told its song ended.
func TestAFriendlyNPCInEarshotHoldsTheSongAndTheTellingRuleStands(t *testing.T) {
	hall := songHallWith(t, encounter.StanceAllied)

	hall.restShort(session.Rester{Member: "alice", HitDice: 1}, session.Rester{Member: "bob"})

	require.Equal(t, 28, hall.characters.byID["alice"].HitPoints, "alice is paid the song")
	require.True(t, guardGivenSong(t, hall), "the friendly guard was given the song")
	require.False(t, hall.npcHolds("guard", "rest_song"), "its own count ran out inside the rest's hour")
	for _, member := range []string{"alice", "bob", "carol"} {
		for _, act := range songActs(t, hall.stream, member) {
			if strings.Contains(act, `"status-given"`) {
				require.NotContains(t, act, `"guard"`, "%s is never told a creature was given the song", member)
			}
		}
	}
	endingSeen := false
	for _, act := range songActs(t, hall.stream, "carol") {
		endingSeen = endingSeen || (strings.Contains(act, `"guard"`) && strings.Contains(act, "status_ended"))
	}
	require.True(t, endingSeen, "carol, who sees the friendly guard, is told its song ended (the ending rule)")
}

// TestARestResolvesTheGiversFirstAndTheRestInTheOrderAsked: bob's song is
// given as his rest passes, so his rest is resolved first; carol and alice,
// who give nothing, keep the order they were asked in, not their ids'.
// Rested reports the order resolved. Mutants: non-givers sorted by id;
// non-givers reversed.
func TestARestResolvesTheGiversFirstAndTheRestInTheOrderAsked(t *testing.T) {
	mgr := songHall(t).mgr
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
