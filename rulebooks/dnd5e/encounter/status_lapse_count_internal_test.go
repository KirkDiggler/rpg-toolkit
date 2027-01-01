// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	countedApplication = "status:held:bob"
	namedCount         = "after-coffee"
	scaleCause         = "served coffee"
)

func armCount(t *testing.T, enc *Encounter, application, count string, rounds int) {
	t.Helper()
	require.NoError(t, enc.ArmStatusLapse(&ArmStatusLapseInput{
		Member: "bob", Status: "held", Application: application, Count: count, Rounds: rounds,
	}))
}

func TestStatusLapseCountsFallDueSeparately(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, "first", 2)
	armCount(t, enc, countedApplication, "second", 4)
	raise(t, enc, 2)
	first := Boundary{Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: "first"}
	require.Equal(t, []Boundary{first}, rec.lapsesSeen())
	raise(t, enc, 1)
	require.Equal(t, []Boundary{first}, rec.lapsesSeen())
	raise(t, enc, 1)
	require.Equal(t, []Boundary{first, {Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: "second"}}, rec.lapsesSeen())
}

func TestStatusLapseRearmingOneCountLeavesTheOther(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, namedCount, 2)
	armCount(t, enc, countedApplication, "", 3)
	armCount(t, enc, countedApplication, namedCount, 4)
	raise(t, enc, 2)
	require.Empty(t, rec.lapsesSeen(), "the named count's old due round no longer fires")
	raise(t, enc, 1)
	own := Boundary{Kind: StatusLapsed, Subject: "bob", Application: countedApplication}
	require.Equal(t, []Boundary{own}, rec.lapsesSeen(), "the unnamed count still comes due at three")
	raise(t, enc, 1)
	require.Equal(t, []Boundary{own, {Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: namedCount}}, rec.lapsesSeen())
}

func TestStatusLapseCountKeysKeepOpaqueNamesDistinctAndOrdered(t *testing.T) {
	enc, rec := lapseScene(t)
	// Joining the fields with an unescaped delimiter would alias these keys.
	armCount(t, enc, "a\x00b", "c", 1)
	armCount(t, enc, "a", "b\x00c", 1)
	armCount(t, enc, "a", "", 1)
	raise(t, enc, 1)
	require.Equal(t, []Boundary{
		{Kind: StatusLapsed, Subject: "bob", Application: "a"},
		{Kind: StatusLapsed, Subject: "bob", Application: "a", Count: "b\x00c"},
		{Kind: StatusLapsed, Subject: "bob", Application: "a\x00b", Count: "c"},
	}, rec.lapsesSeen(), "same due round, in application then count order")
}

func TestStatusLapseClearTakesEveryCountOfOnlyThatApplication(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, "", 2)
	armCount(t, enc, countedApplication, namedCount, 3)
	armCount(t, enc, "another-application", namedCount, 4)
	require.Len(t, enc.WorldView().Lapses, 3, "both counts and the unrelated application must be armed before clearing")
	require.NoError(t, enc.ClearStatusLapse(&ClearStatusLapseInput{Application: countedApplication}))
	raise(t, enc, 4)
	require.Equal(t, []Boundary{{Kind: StatusLapsed, Subject: "bob", Application: "another-application", Count: namedCount}}, rec.lapsesSeen())
}

func TestStatusLapseLeavingDropsEveryCountOfTheLeaver(t *testing.T) {
	enc, rec := lapseScene(t)
	armCount(t, enc, countedApplication, "", 2)
	armCount(t, enc, countedApplication, namedCount, 3)
	arm(t, enc, "alice", "alices", 4)
	require.Len(t, enc.WorldView().Lapses, 3, "both counts must exist before bob leaves")
	_, err := enc.Exit(&ExitInput{Member: "bob"})
	require.NoError(t, err)
	raise(t, enc, 4)
	require.Equal(t, []Boundary{{Kind: StatusLapsed, Subject: "alice", Application: "alices"}}, rec.lapsesSeen())
}

func TestScaleStatusLapseRoundsDownInFreeRoam(t *testing.T) {
	for _, tc := range []struct {
		name              string
		left, times, over int
		want              uint64
	}{
		{"seven leaves three", 7, 1, 2, 3},
		{"two leaves one", 2, 1, 2, 1},
		{"large ratio does not overflow", 7, math.MaxInt - 1, math.MaxInt, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enc, rec := lapseScene(t)
			armCount(t, enc, countedApplication, namedCount, tc.left+5)
			raise(t, enc, 5)
			clock := enc.WorldView().Clock
			out, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{
				Member: "bob", Application: countedApplication, Count: namedCount, Times: tc.times, Over: tc.over, Cause: scaleCause,
			})
			require.NoError(t, err)
			require.Equal(t, &ScaleStatusLapseOutput{Found: true, RoundsLeft: tc.want}, out)
			require.Equal(t, clock, enc.WorldView().Clock, "scaling spends nothing")
			require.Empty(t, rec.lapsesSeen(), "still running")
			raise(t, enc, int(tc.want)-1)
			require.Empty(t, rec.lapsesSeen(), "not due early")
			raise(t, enc, 1)
			require.Equal(t, []Boundary{{Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: namedCount}},
				rec.lapsesSeen(), "a later lapse has no immediate-scale cause")
		})
	}
}

func TestScaleStatusLapseAnnouncesImmediatelyWhenNoneRemain(t *testing.T) {
	for _, tc := range []struct {
		name          string
		rounds, times int
	}{{"one halved", 1, 1}, {"zero times", 7, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			enc, rec := lapseScene(t)
			armCount(t, enc, countedApplication, "", 3)
			armCount(t, enc, countedApplication, namedCount, tc.rounds)
			clock := enc.WorldView().Clock
			in := &ScaleStatusLapseInput{Member: "bob", Application: countedApplication, Count: namedCount, Times: tc.times, Over: 2, Cause: scaleCause}
			out, err := enc.ScaleStatusLapse(in)
			require.NoError(t, err)
			require.Equal(t, &ScaleStatusLapseOutput{Found: true}, out)
			require.Equal(t, clock, enc.WorldView().Clock, "even an immediate lapse spends no round")
			lapsed := Boundary{Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: namedCount, Cause: scaleCause}
			require.Equal(t, []Boundary{lapsed}, rec.lapsesSeen())
			out, err = enc.ScaleStatusLapse(in)
			require.NoError(t, err)
			require.Equal(t, &ScaleStatusLapseOutput{}, out, "the count is already off")
			raise(t, enc, 7)
			require.Equal(t, []Boundary{lapsed, {Kind: StatusLapsed, Subject: "bob", Application: countedApplication}}, rec.lapsesSeen())
		})
	}
}

func TestScaleStatusLapseTwiceDuringAFight(t *testing.T) {
	enc, rec := lapseSceneInTheDark(t)
	_, err := enc.form(&FormInput{Order: []MemberID{"alice", "bob", "goblin"}})
	require.NoError(t, err)
	lightUp(t, enc, "alice", "bob", "goblin")
	arm(t, enc, "bob", countedApplication, 8)
	before := enc.WorldView()
	for _, want := range []uint64{4, 2} {
		out, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "bob", Application: countedApplication, Times: 1, Over: 2})
		require.NoError(t, err)
		require.Equal(t, &ScaleStatusLapseOutput{Found: true, RoundsLeft: want}, out)
	}
	after := enc.WorldView()
	require.Equal(t, before.Clock, after.Clock, "the world clock did not move")
	require.Equal(t, before.Bubbles, after.Bubbles, "the turn clock did not move")
	endRound := func() {
		for _, member := range []MemberID{"alice", "bob"} {
			_, err := enc.EndTurn(&EndTurnInput{Member: member})
			require.NoError(t, err)
		}
	}
	endRound()
	require.Empty(t, rec.lapsesSeen())
	endRound()
	require.Equal(t, []Boundary{{Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Round: 3}}, rec.lapsesSeen(),
		"a fighter's count lapses at its fight's wrap, under the fight's round")
}

func TestScaleStatusLapseAfterSavingAndLoadingCounts(t *testing.T) {
	enc, _ := lapseScene(t)
	armCount(t, enc, countedApplication, namedCount, 8)
	armCount(t, enc, countedApplication, "", 6)
	raise(t, enc, 1)
	ck, err := enc.ToCheckpoint(&ToCheckpointInput{})
	require.NoError(t, err)
	split, err := SplitPieces(&SplitPiecesInput{Data: &ck.Rest})
	require.NoError(t, err)
	pieces := make(map[PieceKey][]byte, len(split.Pieces))
	for key, piece := range split.Pieces {
		pieces[key] = piece.Bytes
	}
	joined, err := JoinPieces(&JoinPiecesInput{Pieces: pieces})
	require.NoError(t, err)
	require.Equal(t, []StatusLapseData{
		{Member: "bob", Status: "held", Application: countedApplication, At: 6},
		{Member: "bob", Status: "held", Application: countedApplication, Count: namedCount, At: 8},
	}, joined.Lapses, "same application, saved by count in the head piece")
	rec := &lapseAnnouncer{}
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: *joined, Capabilities: lapseCapabilities(rec)})
	require.NoError(t, err)
	out, err := loaded.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "bob", Application: countedApplication, Count: namedCount, Times: 1, Over: 2})
	require.NoError(t, err)
	require.Equal(t, &ScaleStatusLapseOutput{Found: true, RoundsLeft: 3}, out)
	raise(t, loaded, 3)
	named := Boundary{Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: namedCount}
	require.Equal(t, []Boundary{named}, rec.lapsesSeen())
	raise(t, loaded, 2)
	require.Equal(t, []Boundary{named, {Kind: StatusLapsed, Subject: "bob", Application: countedApplication}}, rec.lapsesSeen())
}

func TestScaleStatusLapseMissingCountIsANoop(t *testing.T) {
	enc, rec := lapseScene(t)
	arm(t, enc, "bob", countedApplication, 2)
	before := enc.WorldView()
	out, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "bob", Application: countedApplication, Count: namedCount, Times: 1, Over: 2})
	require.NoError(t, err)
	require.Equal(t, &ScaleStatusLapseOutput{}, out)
	require.Equal(t, before.Lapses, enc.WorldView().Lapses)
	require.Empty(t, rec.lapsesSeen())
}

func TestScaleStatusLapseRefusesRatiosBeforeMutation(t *testing.T) {
	enc, rec := lapseScene(t)
	arm(t, enc, "bob", countedApplication, 7)
	before := enc.WorldView()
	for _, tc := range []struct {
		name        string
		times, over int
	}{{"zero divisor", 0, 0}, {"negative divisor", 0, -1}, {"negative multiplier", -1, 2}, {"would lengthen", 3, 2}} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "bob", Application: countedApplication, Times: tc.times, Over: tc.over})
			require.ErrorIs(t, err, ErrInvalidData)
			require.ErrorContains(t, err, "a lapse scale needs 0 <= times <= over and over >= 1")
			require.Equal(t, before.Lapses, enc.WorldView().Lapses)
			require.Empty(t, rec.lapsesSeen())
		})
	}
}

// inspectingLapseAnnouncer lets the test observe the deletion at the instant
// a failing Announcer is called, not just after the verb returns.
type inspectingLapseAnnouncer func(*Encounter, []Boundary) error

func (a inspectingLapseAnnouncer) Announce(_ context.Context, enc *Encounter, crossed []Boundary) error {
	return a(enc, crossed)
}

func TestScaleStatusLapseDeletesBeforeAnnouncingEvenOnFailure(t *testing.T) {
	enc, _ := lapseScene(t)
	armCount(t, enc, countedApplication, namedCount, 1)
	calls := 0
	enc.announcer = inspectingLapseAnnouncer(func(enc *Encounter, crossed []Boundary) error {
		calls++
		require.Empty(t, enc.WorldView().Lapses)
		require.Equal(t, []Boundary{
			{Kind: StatusLapsed, Subject: "bob", Application: countedApplication, Count: namedCount, Cause: scaleCause},
		}, crossed)
		return ErrRefusingAnnouncer
	})
	_, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "bob", Application: countedApplication, Count: namedCount, Times: 1, Over: 2, Cause: scaleCause})
	require.ErrorIs(t, err, ErrRefusingAnnouncer)
	require.Equal(t, 1, calls)
}
