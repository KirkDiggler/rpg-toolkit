// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A seat taken with no hand open is seated at the game when he sits, so the
// game's `seated` list (and its per-player scores) holds seats that the first
// deal on main did not seat: one sitting out, one with no coin, one who sat and
// left. What a player can see or what happens must not move: who acts when, the
// dice, the coin, the views. testdata/first-hand-order.golden.json is what MAIN
// (20bce4d3, before this change) made for each scenario below, deal then call
// off then deal again; this test checks the head makes the same.

// traceScenario plays one scenario and returns, for each of two deals, the steps
// (with whom each was told), the wallet changes and the whole view, as JSON; and
// the saved game's `seated` list after the first deal.
func traceScenario(t *testing.T, name string) (stages []string, seated []string) {
	t.Helper()
	settings := messHall()
	settings.Game.RollBeatSeconds = 3
	host := tableplay.HostOf(nil, openDoor(), nil)
	var data tableplay.SittingData
	wallets := map[string]int{"ana": 100, "bo": 100, "cy": 100, "fi": 100}
	switch name {
	case "a seat sits out the first hand":
		data = newTable(t, settings, "ana", "bo", "cy")
		out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: host, Data: data, Member: "bo", Out: true})
		require.NoError(t, err)
		data = out.Data
	case "a seat with no coin":
		data = newTable(t, settings, "ana", "fi", "cy")
		delete(wallets, "fi")
	case "a seat that sat and left before the deal":
		data = newTable(t, settings, "ana", "bo")
		out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Host: host, Data: data, Member: "bo", Roller: threes{}})
		require.NoError(t, err)
		sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: host, Data: out.Data, Member: "cy"})
		require.NoError(t, err)
		data = sat.Data
	default:
		t.Fatalf("no scenario %q", name)
	}
	door := doorFor(data, wallets)
	roller := &seeded{state: 7}
	record := func(steps []tableplay.Step, changes []tableplay.WalletChange, d tableplay.SittingData) {
		view, err := tableplay.ViewOf(d, allKinds)
		require.NoError(t, err)
		stages = append(stages, marshal(t, steps)+"\n"+marshal(t, changes)+"\n"+marshal(t, view))
	}
	deal := func(d tableplay.SittingData) tableplay.SittingData {
		out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: d, Member: "ana", At: dealtAt, Host: tableplay.HostOf(newChecker(t), door, nil), Roller: roller, Teller: &scriptTeller{},
		})
		require.NoError(t, err)
		record(out.Steps, out.Wallets, out.Data)
		return out.Data
	}
	data = deal(data)
	require.NotNil(t, data.Play.Game)
	for _, p := range data.Play.Game.Seated {
		seated = append(seated, string(p))
	}
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: data, Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	data = called.Data
	if name == "a seat sits out the first hand" {
		in, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: host, Data: data, Member: "bo", Out: false})
		require.NoError(t, err)
		data = in.Data
	}
	deal(data)

	return stages, seated
}

var orderScenarios = []string{"a seat sits out the first hand", "a seat with no coin", "a seat that sat and left before the deal"}

// wantSeated is the game's `seated` list after the first deal on this build: the
// seats that sat with no hand open, in seat order, whether or not they were dealt
// into the hand. (On main it was only those dealt in.) The guards are seated
// from the first Sit.
var wantSeated = map[string][]string{
	"a seat sits out the first hand":           {"guard-a", "guard-b", "ana", "bo", "cy"},
	"a seat with no coin":                      {"guard-a", "guard-b", "ana", "fi", "cy"},
	"a seat that sat and left before the deal": {"guard-a", "guard-b", "ana", "bo", "cy"},
}

func TestWhatHappensAtTheFirstHandsIsWhatMainMade(t *testing.T) {
	got := map[string][]string{}
	for _, name := range orderScenarios {
		stages, seated := traceScenario(t, name)
		got[name] = stages
		if os.Getenv("FIRST_HAND_GOLDEN_OUT") == "" {
			require.Equal(t, wantSeated[name], seated, "%s: the game's seated list is the documented new one", name)
		}
	}
	if out := os.Getenv("FIRST_HAND_GOLDEN_OUT"); out != "" {
		raw, err := json.MarshalIndent(got, "", " ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(out, raw, 0o600))
		t.Skip("wrote the golden")
	}
	raw, err := os.ReadFile("testdata/first-hand-order.golden.json")
	require.NoError(t, err)
	var want map[string][]string
	require.NoError(t, json.Unmarshal(raw, &want))
	for _, name := range orderScenarios {
		require.Len(t, want[name], 2, "positive first: main's record holds both deals of %q", name)
		require.Equal(t, gamesAside(t, want[name]), gamesAside(t, got[name]), "%s: the order of play, the dice, the coin and the views are main's, the game aside", name)
	}
}

// gamesAside is a trace's stages (each: the steps, the wallet changes and the whole
// view, one JSON document a line) with the game left out of every view: the golden
// was written when a table's game was the dice settings, and it is saved as its
// written form now. Everything else a stage says is what the file says.
func gamesAside(t *testing.T, stages []string) []string {
	t.Helper()
	out := make([]string, 0, len(stages))
	for _, stage := range stages {
		lines := strings.Split(stage, "\n")
		require.Len(t, lines, 3, "a stage is its steps, its wallet changes and its view")
		var steps []tableplay.Step
		require.NoError(t, json.Unmarshal([]byte(lines[0]), &steps))
		for i := range steps {
			steps[i].View.Game, steps[i].View.Facts = tableplay.Game{}, nil
		}
		var view tableplay.View
		require.NoError(t, json.Unmarshal([]byte(lines[2]), &view))
		view.Game, view.Facts = tableplay.Game{}, nil
		out = append(out, marshal(t, steps)+"\n"+lines[1]+"\n"+marshal(t, view))
	}

	return out
}
