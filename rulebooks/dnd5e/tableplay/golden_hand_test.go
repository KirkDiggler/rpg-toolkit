// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

const goldenDefaultHand = "testdata/default-hand.golden.json"

// seeded is a die source with a fixed sequence: a linear congruential
// generator, so the hand it plays is the same every run.
type seeded struct{ state uint32 }

func (r *seeded) RollN(_ context.Context, count, size int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		r.state = r.state*1664525 + 1013904223
		out[i] = 1 + int(r.state>>16)%size
	}

	return out, nil
}

// storyOf is what a hand said, step by step, with the audience each step went
// to (which the steps' own data leaves out).
type storyStep struct {
	Step       tableplay.Step `json:"step"`
	Told       []string       `json:"told"`
	RecordOnly bool           `json:"record_only"`
}

// threeGuards is a table of three guards, each with the purse of the mess hall.
func threeGuards() tableplay.Settings {
	s := messHall()
	s.Seats = append(s.Seats, tableplay.GuardSeat{Member: "guard-c", Purse: currency.FromGold(3)})

	return s
}

// playTheFixedHand plays one hand from the deal to the settle on a seeded
// roller: three guards, one player who keeps one die at a time. It returns
// every step and the final sitting, as JSON.
func playTheFixedHand(t *testing.T, mod func(*tableplay.DealInput, *tableplay.KeepInput)) []byte {
	t.Helper()
	data := newTable(t, threeGuards(), "ana")
	roller := &seeded{state: 20261205}
	var story []storyStep
	add := func(steps []tableplay.Step) {
		for _, st := range steps {
			story = append(story, storyStep{Step: st, Told: st.Told, RecordOnly: st.RecordOnly})
		}
	}

	deal := &tableplay.DealInput{Data: data, Member: "ana", Wallets: map[string]int{"ana": 100}, Roller: roller}
	if mod != nil {
		mod(deal, nil)
	}
	dealt, err := tableplay.Deal(ctx(), deal)
	require.NoError(t, err)
	add(dealt.Steps)
	data = dealt.Data

	for i := 0; i < 5; i++ {
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: data, Member: "ana", Roller: roller})
		require.NoError(t, err)
		add(rolled.Steps)
		shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: rolled.Data, Member: "ana"})
		require.NoError(t, err)
		add(shown.Steps)
		keep := &tableplay.KeepInput{Data: shown.Data, Member: "ana", Picks: []int{0}, Roller: roller}
		if mod != nil {
			mod(nil, keep)
		}
		kept, err := tableplay.Keep(ctx(), keep)
		require.NoError(t, err)
		add(kept.Steps)
		data = kept.Data
	}
	require.Equal(t, 1, data.Hands, "the hand settled")

	raw, err := json.MarshalIndent(map[string]any{"story": story, "data": data}, "", "  ")
	require.NoError(t, err)

	return append(raw, '\n')
}

// TestAHandWithTheDefaultIsStepForStepAsOnMain pins a seeded hand of three
// guards and one player, played to the settle, to a file written from the code
// before a guard's way had a name: with no decider, and with the default one,
// the hand is byte for byte what it was.
func TestAHandWithTheDefaultIsStepForStepAsOnMain(t *testing.T) {
	got := playTheFixedHand(t, nil)
	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(goldenDefaultHand, got, 0o644))
	}
	want, err := os.ReadFile(goldenDefaultHand)
	require.NoError(t, err, "run once with UPDATE_GOLDEN=1 on the code before the change")
	require.Equal(t, string(want), string(got), "a nil decider")

	withDefault := playTheFixedHand(t, func(deal *tableplay.DealInput, keep *tableplay.KeepInput) {
		if deal != nil {
			deal.Decider = tableplay.DefaultDecider{}
		}
		if keep != nil {
			keep.Decider = tableplay.DefaultDecider{}
		}
	})
	require.Equal(t, string(want), string(withDefault), "the default decider")
}
