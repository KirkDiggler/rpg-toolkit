// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// status_lapse_holder_internal_test.go is A COUNT IS ITS HOLDER'S (Kirk's
// ruling 23a, 2027-01-01, rpg-project#1949): the encounter keys a timer by
// holder as well as application and count. A status given to several
// holders under one link (Song of Rest's hearers, an authored place's
// occupants, a multi-target cast) is one application with one timer per
// holder: each lapses, is stopped and is scaled on its own.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	sharedLink  = "song_of_rest"
	sharedCount = "song of rest"
)

// armShared arms member's count of the shared link.
func armShared(t *testing.T, enc *Encounter, member MemberID, rounds int) {
	t.Helper()
	require.NoError(t, enc.ArmStatusLapse(&ArmStatusLapseInput{
		Member: member, Status: "rest_song", Application: sharedLink, Count: sharedCount, Rounds: rounds,
	}))
}

// sharedLapsed is member's count of the shared link lapsing.
func sharedLapsed(member MemberID) Boundary {
	return Boundary{Kind: StatusLapsed, Subject: member, Application: sharedLink, Count: sharedCount}
}

func TestTwoHoldersOfOneApplicationAndCountEachKeepTheirOwn(t *testing.T) {
	enc, rec := lapseScene(t)
	armShared(t, enc, "alice", 2)
	armShared(t, enc, "bob", 3)
	require.Len(t, enc.ToData().Lapses, 2, "bob's arming does not replace alice's timer")

	raise(t, enc, 2)
	require.Equal(t, []Boundary{sharedLapsed("alice")}, rec.lapsesSeen(), "alice's lapses at her round")
	raise(t, enc, 1)
	require.Equal(t, []Boundary{sharedLapsed("alice"), sharedLapsed("bob")}, rec.lapsesSeen(), "bob's at his")
}

func TestRearmingOneHoldersCountReplacesOnlyHers(t *testing.T) {
	enc, rec := lapseScene(t)
	armShared(t, enc, "alice", 2)
	armShared(t, enc, "bob", 2)
	armShared(t, enc, "alice", 4)

	raise(t, enc, 2)
	require.Equal(t, []Boundary{sharedLapsed("bob")}, rec.lapsesSeen())
	raise(t, enc, 2)
	require.Equal(t, []Boundary{sharedLapsed("bob"), sharedLapsed("alice")}, rec.lapsesSeen())
}

func TestStoppingOneHoldersCountLeavesTheOther(t *testing.T) {
	enc, rec := lapseScene(t)
	armShared(t, enc, "alice", 2)
	armShared(t, enc, "bob", 2)

	require.NoError(t, enc.ClearStatusLapse(&ClearStatusLapseInput{Application: sharedLink, Member: "bob", Count: sharedCount}))
	require.Equal(t, []StatusLapseData{{Member: "alice", Status: "rest_song", Application: sharedLink, Count: sharedCount, At: 2}},
		enc.ToData().Lapses, "only bob's came off")

	raise(t, enc, 2)
	require.Equal(t, []Boundary{sharedLapsed("alice")}, rec.lapsesSeen(), "alice's lapses on time; bob's never")
}

func TestScalingOneHoldersCountLeavesTheOther(t *testing.T) {
	enc, rec := lapseScene(t)
	armShared(t, enc, "alice", 4)
	armShared(t, enc, "bob", 4)

	out, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "bob", Application: sharedLink, Count: sharedCount, Times: 0, Over: 1})
	require.NoError(t, err)
	require.Equal(t, &ScaleStatusLapseOutput{Found: true}, out)
	require.Equal(t, []Boundary{sharedLapsed("bob")}, rec.lapsesSeen(), "bob's ends at once")

	out, err = enc.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "alice", Application: sharedLink, Count: sharedCount, Times: 1, Over: 2})
	require.NoError(t, err)
	require.Equal(t, uint64(2), out.RoundsLeft, "alice's is her own four rounds, halved")

	raise(t, enc, 2)
	require.Equal(t, []Boundary{sharedLapsed("bob"), sharedLapsed("alice")}, rec.lapsesSeen())
}

func TestScalingNamesExactlyOneHolder(t *testing.T) {
	enc, rec := lapseScene(t)
	armShared(t, enc, "alice", 4)
	for name, in := range map[string]ScaleStatusLapseInput{
		"neither": {Application: sharedLink, Count: sharedCount, Times: 0, Over: 1},
		"both":    {Member: "alice", Place: "pit", Application: sharedLink, Count: sharedCount, Times: 0, Over: 1},
	} {
		_, err := enc.ScaleStatusLapse(&in)
		require.ErrorIs(t, err, ErrInvalidData, name)
		require.Contains(t, err.Error(), "a holder is a member or a place, exactly one", name)
	}
	out, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "bob", Application: sharedLink, Count: sharedCount, Times: 0, Over: 1})
	require.NoError(t, err)
	require.False(t, out.Found, "bob holds no count of it: alice's is not his to scale")
	require.Empty(t, rec.lapsesSeen())
	require.Len(t, enc.ToData().Lapses, 1)
}

// The live flaw: an authored place gives its marker to every occupant under
// the place's own link, and each marker's Taken starts a "touched" count
// outside a fight. Two occupants each lapse on their own.
func TestTwoOccupantsOfAPlaceEachLapseOnTheirOwn(t *testing.T) {
	enc, rec := lapseScene(t)
	for _, occupant := range []MemberID{"alice", "bob"} {
		require.NoError(t, enc.ArmStatusLapse(&ArmStatusLapseInput{
			Member: occupant, Status: "pit:touched", Application: "pit", Count: "touched", Rounds: 1,
		}))
	}
	raise(t, enc, 1)
	require.Equal(t, []Boundary{
		{Kind: StatusLapsed, Subject: "alice", Application: "pit", Count: "touched"},
		{Kind: StatusLapsed, Subject: "bob", Application: "pit", Count: "touched"},
	}, rec.lapsesSeen(), "both markers' counts lapse, in holder order within the round")
}

func TestClearingAllOfAnApplicationClearsEveryHolders(t *testing.T) {
	enc, rec := lapseScene(t)
	armShared(t, enc, "alice", 2)
	armShared(t, enc, "bob", 3)
	require.NoError(t, enc.ClearStatusLapse(&ClearStatusLapseInput{Application: sharedLink}))
	require.Empty(t, enc.ToData().Lapses)
	raise(t, enc, 3)
	require.Empty(t, rec.lapsesSeen(), "a cast ending or a broken concentration takes every holder's count")
}

func TestEveryHoldersCountIsSavedAndLoaded(t *testing.T) {
	enc, _ := lapseScene(t)
	armShared(t, enc, "bob", 3)
	armShared(t, enc, "alice", 2)
	data := enc.ToData()
	require.Equal(t, []StatusLapseData{
		{Member: "alice", Status: "rest_song", Application: sharedLink, Count: sharedCount, At: 2},
		{Member: "bob", Status: "rest_song", Application: sharedLink, Count: sharedCount, At: 3},
	}, data.Lapses, "sorted by application, count, then holder")

	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var decoded EncounterData
	require.NoError(t, json.Unmarshal(raw, &decoded))
	rec := &lapseAnnouncer{}
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: decoded, Capabilities: lapseCapabilities(rec)})
	require.NoError(t, err)
	raise(t, loaded, 3)
	require.Equal(t, []Boundary{sharedLapsed("alice"), sharedLapsed("bob")}, rec.lapsesSeen())

	decoded.Lapses = append(decoded.Lapses, decoded.Lapses[1])
	_, err = LoadEncounter(&LoadEncounterInput{Data: decoded, Capabilities: lapseCapabilities(&lapseAnnouncer{})})
	require.ErrorIs(t, err, ErrInvalidData)
	require.Contains(t, err.Error(), `count "song of rest" of "bob" is listed twice`, "one holder's count twice is still refused")
}

// Timers due in one round pop by application, then count, then holder: the
// holder comes last, so a single holder's timers keep the order they had
// before the holder was in the key.
func TestOneRoundsLapsesPopByApplicationCountThenHolder(t *testing.T) {
	enc, rec := lapseScene(t)
	arm(t, enc, "alice", "b", 1)
	arm(t, enc, "bob", "a", 1)
	arm(t, enc, "alice", "a", 1)
	raise(t, enc, 1)
	require.Equal(t, []Boundary{
		{Kind: StatusLapsed, Subject: "alice", Application: "a"},
		{Kind: StatusLapsed, Subject: "bob", Application: "a"},
		{Kind: StatusLapsed, Subject: "alice", Application: "b"},
	}, rec.lapsesSeen())
}

// A member and a place with the same id are two holders: the key says which
// kind of holder it names, and the count's NULs are escaped as the
// application's are, so no two holders' keys alias.
func TestLapseKeysNeverAliasHolders(t *testing.T) {
	require.NotEqual(t, lapseKey("pit", "", "a", "c"), lapseKey("", "pit", "a", "c"), "a member and a place of one name")
	require.NotEqual(t, lapseKey("", "", "a", "c\x00\x00my"), lapseKey("y\x00\x00m", "", "a", "c"), "a count cannot spill into the holder")
	require.Equal(t, lapseKey("bob", "", "a", "c"), StatusLapseData{Member: "bob", Application: "a", Count: "c"}.key())
}
