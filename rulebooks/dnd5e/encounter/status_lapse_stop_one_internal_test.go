// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

const stopOneOther = "after-tea"

func stopOneCount(enc *Encounter, member MemberID, count string) error {
	return enc.ClearStatusLapse(&ClearStatusLapseInput{Application: countedApplication, Member: member, Count: count})
}

func TestStatusLapseStopOneCountLeavesTheSiblingRunningOnTime(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, "", 3)
	armCount(t, enc, countedApplication, namedCount, 2)
	armCount(t, enc, countedApplication, stopOneOther, 4)

	require.NoError(t, stopOneCount(enc, "bob", namedCount))
	require.Empty(t, rec.lapsesSeen(), "a stopped count sends back no lapse")
	require.Len(t, enc.WorldView().Lapses, 2, "only the named count came off")

	raise(t, enc, 2)
	require.Empty(t, rec.lapsesSeen(), "the stopped count never fires at its due round")
	raise(t, enc, 1)
	own := Boundary{Kind: StatusLapsed, Subject: "bob", Application: countedApplication}
	require.Equal(t, []Boundary{own}, rec.lapsesSeen(), "the giving's own count lapses on time")
	raise(t, enc, 1)
	require.Equal(t, []Boundary{own, {Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: stopOneOther}},
		rec.lapsesSeen(), "the other named count lapses on time")
}

func TestStatusLapseStopOneCountThatIsNotRunningIsNoError(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, "", 2)
	require.NoError(t, stopOneCount(enc, "bob", namedCount), "never armed")

	armCount(t, enc, countedApplication, namedCount, 1)
	raise(t, enc, 1)
	require.NoError(t, stopOneCount(enc, "bob", namedCount), "already lapsed")
	require.NoError(t, enc.ClearStatusLapse(&ClearStatusLapseInput{Application: "nobody's", Member: "bob", Count: namedCount}),
		"an application with no timers")
	raise(t, enc, 1)
	require.Equal(t, []Boundary{
		{Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: namedCount},
		{Kind: StatusLapsed, Subject: "bob", Application: countedApplication},
	}, rec.lapsesSeen(), "nothing else was touched")
}

func TestStatusLapseStopOneCountRefusesHalfANaming(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, "", 2)
	armCount(t, enc, countedApplication, namedCount, 2)

	err := enc.ClearStatusLapse(&ClearStatusLapseInput{Application: countedApplication, Member: "bob"})
	require.ErrorIs(t, err, ErrInvalidData)
	require.Contains(t, err.Error(), "needs both a member and a count")
	err = enc.ClearStatusLapse(&ClearStatusLapseInput{Application: countedApplication, Count: namedCount})
	require.ErrorIs(t, err, ErrInvalidData)
	require.Contains(t, err.Error(), "needs both a member and a count")

	require.Len(t, enc.WorldView().Lapses, 2, "a refused clearing takes nothing off")
	raise(t, enc, 2)
	require.Len(t, rec.lapsesSeen(), 2)
}

// A count is its holder's (ruling 23a): alice holds no count of bob's
// application, so stopping hers stops nothing and is no error (it was
// refused as "held by bob, not alice" while the key had no holder).
func TestStatusLapseStopOneCountLeavesAnotherHoldersCount(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, namedCount, 2)
	require.NoError(t, stopOneCount(enc, "alice", namedCount))
	require.Len(t, enc.WorldView().Lapses, 1, "the count keeps running")
	raise(t, enc, 2)
	require.Equal(t, []Boundary{{Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: namedCount}},
		rec.lapsesSeen(), "and lapses on time")
}

func TestStatusLapseClearWithNeitherNameStillClearsEveryCount(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, "", 2)
	armCount(t, enc, countedApplication, namedCount, 3)
	require.NoError(t, enc.ClearStatusLapse(&ClearStatusLapseInput{Application: countedApplication, Member: "", Count: ""}))
	raise(t, enc, 3)
	require.Empty(t, rec.lapsesSeen())
}

func TestStatusLapseStopOneCountIsSavedAsTheClearAllIs(t *testing.T) {
	enc, _ := lapseScene(t)
	armCount(t, enc, countedApplication, "", 3)
	armCount(t, enc, countedApplication, namedCount, 2)
	require.NoError(t, stopOneCount(enc, "bob", namedCount))

	data := enc.ToData()
	require.Equal(t, []StatusLapseData{{Member: "bob", Status: "held", Application: countedApplication, At: 3}}, data.Lapses,
		"the saved timers lose the stopped count and keep its sibling")
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var decoded EncounterData
	require.NoError(t, json.Unmarshal(raw, &decoded))
	rec := &lapseAnnouncer{}
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: decoded, Capabilities: lapseCapabilities(rec)})
	require.NoError(t, err)
	raise(t, loaded, 3)
	require.Equal(t, []Boundary{{Kind: StatusLapsed, Subject: "bob", Application: countedApplication}}, rec.lapsesSeen(),
		"after a load only the sibling fires")
}
