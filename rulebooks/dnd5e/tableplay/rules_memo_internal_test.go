// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// rpg-project#1701: the table builds a written game's rules once per game.

func ladysFavorGame(t *testing.T) Game {
	t.Helper()
	g, err := WrittenGame(&WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(writtenLadysFavor)})
	require.NoError(t, err)

	return g
}

// loaded is the game as a host reads it back: saved and loaded, so a new copy
// that shares nothing with the first.
func loaded(t *testing.T, g Game) Game {
	t.Helper()
	raw, err := json.Marshal(g)
	require.NoError(t, err)
	var back Game
	require.NoError(t, json.Unmarshal(raw, &back))

	return back
}

func TestAGameAndItsLoadedCopyAreBuiltOnce(t *testing.T) {
	g := ladysFavorGame(t)
	first, err := rulesOf(Settings{Game: g})
	require.NoError(t, err)
	built := rulesBuilds.Load()

	again, err := rulesOf(Settings{Game: g})
	require.NoError(t, err)
	copyOfIt, err := rulesOf(Settings{Game: loaded(t, g)})
	require.NoError(t, err)

	require.Equal(t, built, rulesBuilds.Load(), "the same game, and its saved-and-loaded copy, built nothing more")
	require.Equal(t, first, again)
	require.Equal(t, first, copyOfIt, "a loaded sitting reads the rules it was written with")
}

func TestAGameChangedBetweenTwoSittingsDoesNotReuseTheOthersRules(t *testing.T) {
	a := ladysFavorGame(t)
	b := loaded(t, a)
	require.NotEmpty(t, b.Authored.Play.Scores, "positive first: there is a score to change")
	b.Authored.Play.Scores[0].Start += 7 // the same id and name, one number different

	rulesA, err := rulesOf(Settings{Game: a})
	require.NoError(t, err)
	rulesB, err := rulesOf(Settings{Game: b})
	require.NoError(t, err)
	require.NotEqual(t, rulesA.Play.Scores, rulesB.Play.Scores, "each reads its own score")
	require.Equal(t, b.Authored.Play.Scores[0].Start, rulesB.Play.Scores[0].Start)

	// and back: the first still reads its own, not the other's.
	again, err := rulesOf(Settings{Game: a})
	require.NoError(t, err)
	require.Equal(t, rulesA, again)

	// a game edited in place after it was read is a different game too.
	a.Authored.Play.Scores[0].Start += 3
	edited, err := rulesOf(Settings{Game: a})
	require.NoError(t, err)
	require.Equal(t, a.Authored.Play.Scores[0].Start, edited.Play.Scores[0].Start)
	require.NotEqual(t, rulesA.Play.Scores, edited.Play.Scores)
}

func TestWhatACallerChangesInItsRulesIsNotWhatTheNextCallerReads(t *testing.T) {
	g := ladysFavorGame(t)
	first, err := rulesOf(Settings{Game: g})
	require.NoError(t, err)
	want := first.Clone() // what the rules read before anyone touched them
	require.NotEmpty(t, first.Play.Moves)
	first.Play.Moves[0].Name = "scribbled"
	first.Play.Scores[0].Name = "scribbled"
	first.Pieces.Places[0].ID = "scribbled"

	next, err := rulesOf(Settings{Game: g})
	require.NoError(t, err)
	require.Equal(t, want, next)
}

func TestAGameTheTableRefusesIsRefusedTheSameWayEachTime(t *testing.T) {
	g := ladysFavorGame(t)
	_, err := rulesOf(Settings{Game: g})
	require.NoError(t, err, "positive first: the game builds")
	bad := loaded(t, g)
	bad.Authored.Play.Moves = append(bad.Authored.Play.Moves, bad.Authored.Play.Moves[0]) // a move twice

	_, first := rulesOf(Settings{Game: bad})
	require.ErrorIs(t, first, ErrBadSettings)
	_, second := rulesOf(Settings{Game: bad})
	require.EqualError(t, second, first.Error())
}

func TestTwoGamesOfOneIdThatDifferOnlyInAMapKeyOrAFlagAreTwoKeys(t *testing.T) {
	g := ladysFavorGame(t)
	flag := g
	flag.Cup = !g.Cup
	require.NotEqual(t, keyOf("cup", g), keyOf("cup", flag))
	require.NotEqual(t, keyOf("cup", g), keyOf("authored", g), "the build is part of the key")
	require.Equal(t, keyOf("cup", g), keyOf("cup", loaded(t, g)), "positive first: equal games are one key")
	other := loaded(t, g)
	other.ID = strings.ToUpper(g.ID)
	require.NotEqual(t, keyOf("cup", g), keyOf("cup", other))
}

func TestTheMemoIsSafeForManyTablesAtOnce(t *testing.T) {
	base := ladysFavorGame(t)
	var wg sync.WaitGroup
	for n := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g := loaded(t, base)
			g.Authored.Play.Scores[0].Start += n % 4 // four different games between sixteen sittings
			for range 50 {
				r, err := rulesOf(Settings{Game: g})
				if err != nil || r.Play.Scores[0].Start != g.Authored.Play.Scores[0].Start {
					t.Errorf("sitting %d read another game's rules: %v", n, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}
