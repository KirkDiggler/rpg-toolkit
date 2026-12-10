// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE WRITTEN GAMES' GOLDEN RUNS (rpg-project#1682). The dice settings were the
// last witness that a written Lady's Favor and a written contest play as the table
// always played them; they are deleted, and these runs, recorded on the table
// BEFORE the deletion (UPDATE_WRITTEN_GOLDEN=1 on that tree), are what is left: the
// same seeded hands and scripted contests must hash to the same bytes after it.
// Each hash is of one part of a run (every draw, every step told and to whom, every
// hand's result, every wallet, every Door payment, every viewer's view with its
// saved game left out).

const goldenFile = "testdata/written-games.golden.json"

// zeroGame is the JSON of a game left empty (a blanked view's, a saved sitting's with
// its game taken out) as one shape: the game's own fields are not what a golden
// pins, and they are the one thing the deletion of the dice settings changed.
var (
	// facts is the view's one field added since the goldens were recorded.
	facts           = regexp.MustCompile(`,\\?"facts\\?":\{[^{}]*\}`)
	zeroGame        = regexp.MustCompile(`"game":\{"id":"","name":""(?:,"rules":\{[^}]*\})?\}`)
	zeroGameEscaped = regexp.MustCompile(`\\"game\\":\{\\"id\\":\\"\\",\\"name\\":\\"\\"(?:,\\"rules\\":\{[^}]*\})?\}`)
)

func hashOf(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)

	raw = zeroGame.ReplaceAll(raw, []byte(`"game":{}`))
	raw = zeroGameEscaped.ReplaceAll(raw, []byte(`\"game\":{}`))
	raw = facts.ReplaceAll(raw, nil)

	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func readGolden(t *testing.T) map[string]string {
	t.Helper()
	golden := map[string]string{}
	raw, err := os.ReadFile(goldenFile)
	if err == nil {
		require.NoError(t, json.Unmarshal(raw, &golden))
	}

	return golden
}

// checkGolden compares the run's hashes to the file's, or records them.
func checkGolden(t *testing.T, got map[string]string) {
	t.Helper()
	if os.Getenv("UPDATE_WRITTEN_GOLDEN") != "" {
		golden := readGolden(t)
		for k, v := range got {
			golden[k] = v
		}
		raw, err := json.MarshalIndent(golden, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(goldenFile, append(raw, '\n'), 0o644))
	}
	golden := readGolden(t)
	keys := make([]string, 0, len(got))
	for k := range got {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	require.NotEmpty(t, keys)
	for _, k := range keys {
		require.Equal(t, golden[k], got[k], "%s", k)
	}
}

// ladysFavorRun is one seed of the written Lady's Favor, two hands, hashed by part.
func ladysFavorRun(t *testing.T, seed int) map[string]string {
	t.Helper()
	settings := harnessSettings()
	settings.Game = writtenLadysFavorAsHarness()
	log := runSeedOn(t, seed, 2, settings)
	require.NotEmpty(t, log.Hands, "positive first: seed %d settles a hand", seed)
	prefix := fmt.Sprintf("ladys-favor seed %02d ", seed)

	return map[string]string{
		prefix + "draws":   hashOf(t, log.Draws),
		prefix + "hands":   hashOf(t, log.Hands),
		prefix + "steps":   hashOf(t, log.Steps),
		prefix + "wallets": hashOf(t, log.Wallets),
		prefix + "doors":   hashOf(t, log.Doors),
		prefix + "wallet":  hashOf(t, log.Wallet),
		prefix + "views":   hashOf(t, withoutGame(t, log.Views)),
	}
}

func ladysFavorSeeds(t *testing.T, from, to int) {
	t.Helper()
	got := map[string]string{}
	for seed := from; seed <= to; seed++ {
		for k, v := range ladysFavorRun(t, seed) {
			got[k] = v
		}
	}
	checkGolden(t, got)
}

func TestTheWrittenLadysFavorGoldenSeeds01To06(t *testing.T) { ladysFavorSeeds(t, 1, 6) }
func TestTheWrittenLadysFavorGoldenSeeds07To12(t *testing.T) { ladysFavorSeeds(t, 7, 12) }
func TestTheWrittenLadysFavorGoldenSeeds13To18(t *testing.T) { ladysFavorSeeds(t, 13, 18) }
func TestTheWrittenLadysFavorGoldenSeeds19To23(t *testing.T) { ladysFavorSeeds(t, 19, 23) }

// contestRun plays one scripted contest on the written game and hashes what every
// step told, every wallet change and the sitting saved at the end (its game aside).
type contestTurn struct {
	member string
	totals []int
}

func contestRun(t *testing.T, name string, guards bool, hands int, turns ...contestTurn) map[string]string {
	t.Helper()
	game, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "drinking-contest", Name: "The drinking contest (placeholder)", Written: json.RawMessage(writtenContestJSON)})
	require.NoError(t, err)
	data, door := contestPlayers(t, func(s *tableplay.Settings) {
		s.Game = game
		if guards {
			for i := range s.Seats {
				s.Seats[i].Purse = currency.FromGold(3)
			}
		}
	})
	var steps []string
	var wallets []tableplay.WalletChange
	for _, turn := range turns {
		out, _, err := drinkBy(t, data, turn.member, turn.totals...)
		require.NoError(t, err, "%s: %s drinks", name, turn.member)
		for _, st := range out.Steps {
			st.View = tableplay.View{}
			raw, err := json.Marshal(st)
			require.NoError(t, err)
			steps = append(steps, string(raw))
		}
		door.with(out.Wallets)
		wallets = append(wallets, out.Wallets...)
		data = out.Data
	}
	require.NotEmpty(t, steps, "positive first: %s told something", name)
	data.Settings.Game = tableplay.Game{}
	prefix := "contest " + name + " "

	return map[string]string{prefix + "steps": hashOf(t, steps), prefix + "wallets": hashOf(t, wallets), prefix + "saved": hashOf(t, data)}
}

func TestTheWrittenContestGoldenScenes(t *testing.T) {
	got := map[string]string{}
	add := func(m map[string]string) {
		for k, v := range m {
			got[k] = v
		}
	}
	add(contestRun(t, "alice wins", false, 1, contestTurn{"alice", []int{15}}, contestTurn{"bram", []int{5}}))
	add(contestRun(t, "everyone fails", false, 1, contestTurn{"alice", []int{3}}, contestTurn{"bram", []int{2}}))
	add(contestRun(t, "three rounds", false, 1,
		contestTurn{"alice", []int{15}}, contestTurn{"bram", []int{12}},
		contestTurn{"alice", []int{15}}, contestTurn{"bram", []int{13}},
		contestTurn{"alice", []int{15}}, contestTurn{"bram", []int{13}}))
	add(contestRun(t, "bar rises", false, 1,
		contestTurn{"alice", []int{12}}, contestTurn{"bram", []int{12}},
		contestTurn{"alice", []int{12}}, contestTurn{"bram", []int{20}}))
	checkGolden(t, got)
}
