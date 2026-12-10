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

// withoutTheGame is a played hand's JSON (the story and the saved sitting) with the
// game left out of every view and out of the settings: the golden file was written
// when a table's game was the dice settings, and a game is saved as its written form
// now. Everything else a hand says, step by step, is what the file says: the golden
// is compared with the game aside on both sides.
func withoutTheGame(t *testing.T, raw []byte) string {
	t.Helper()
	var doc struct {
		Story []storyStep           `json:"story"`
		Data  tableplay.SittingData `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &doc))
	for i := range doc.Story {
		doc.Story[i].Step.View.Game, doc.Story[i].Step.View.Facts = tableplay.Game{}, nil
	}
	doc.Data.Settings.Game = tableplay.Game{}
	out, err := json.MarshalIndent(doc, "", "  ")
	require.NoError(t, err)

	return string(out)
}

// playTheFixedHand plays one hand from the deal to the settle on a seeded
// roller: three guards, one player who keeps one die at a time. It returns
// every step and the final sitting, as JSON.
func playTheFixedHand(t *testing.T, mod func(*tableplay.DealInput, *tableplay.KeepInput, *testDoor)) []byte {
	t.Helper()
	data := newTable(t, threeGuards(), "ana")
	roller := &seeded{state: 20261205}
	// one Door for the whole hand: it holds the guards' purses, which the table
	// reads at the start of each verb and follows through it.
	door := doorFor(data, map[string]int{"ana": 100})
	var story []storyStep
	add := func(steps []tableplay.Step) {
		for _, st := range steps {
			story = append(story, storyStep{Step: st, Told: st.Told, RecordOnly: st.RecordOnly})
		}
	}

	deal := &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller}
	if mod != nil {
		mod(deal, nil, door)
	}
	dealt, err := playedDeal(ctx(), deal)
	require.NoError(t, err)
	add(dealt.Steps)
	data = dealt.Data
	door.apply(dealt.Wallets)

	for i := 0; i < 5; i++ {
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller})
		require.NoError(t, err)
		add(rolled.Steps)
		shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: rolled.Data, Member: "ana", Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		add(shown.Steps)
		keep := &tableplay.KeepInput{Host: tableplay.HostOf(nil, door, nil), Data: shown.Data, Member: "ana", Picks: []int{0}, Roller: roller}
		if mod != nil {
			mod(nil, keep, door)
		}
		kept, err := playedKeep(ctx(), keep)
		require.NoError(t, err)
		add(kept.Steps)
		data = kept.Data
		door.apply(kept.Wallets)
	}
	require.Equal(t, 1, data.Hands, "the hand settled")

	raw, err := json.MarshalIndent(map[string]any{"story": story, "data": data}, "", "  ")
	require.NoError(t, err)

	return append(raw, '\n')
}

// TestAHandWithTheDefaultIsStepForStepAsOnMain pins a seeded hand of three
// guards and one player, played to the settle, to a file written from the code
// before a guard's way had a name: with no Teller the hand is byte for byte
// what it was.
func TestAHandWithTheDefaultIsStepForStepAsOnMain(t *testing.T) {
	got := playTheFixedHand(t, nil)
	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(goldenDefaultHand, got, 0o644))
	}
	want, err := os.ReadFile(goldenDefaultHand)
	require.NoError(t, err, "run once with UPDATE_GOLDEN=1 on the code before the change")
	require.Equal(t, withoutTheGame(t, want), withoutTheGame(t, got), "a nil teller")
}

// everyGuard answers every roll the same way, for any guard.
type everyGuard struct{ answer string }

func (e everyGuard) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	if in.Moment != tableplay.MomentRolled {
		return &tableplay.Told{}, nil
	}

	return &tableplay.Told{Answer: json.RawMessage(e.answer)}, nil
}

// withoutMoved drops the record-only `moved` steps from a played hand's JSON:
// what the table says it did with an answer is the one addition an answer
// makes to the story.
func withoutMoved(t *testing.T, raw []byte) []byte {
	t.Helper()
	var doc struct {
		Story []json.RawMessage `json:"story"`
		Data  json.RawMessage   `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &doc))
	kept := doc.Story[:0:0]
	for _, one := range doc.Story {
		var probe struct {
			Step struct {
				Kind string `json:"kind"`
			} `json:"step"`
		}
		require.NoError(t, json.Unmarshal(one, &probe))
		if probe.Step.Kind != string(tableplay.StepMoved) {
			kept = append(kept, one)
		}
	}
	out, err := json.MarshalIndent(map[string]any{"story": kept, "data": doc.Data}, "", "  ")
	require.NoError(t, err)

	return append(out, '\n')
}

// TestTheDefaultKeepIsTheAnswerBestScoresTwo: a table whose every guard
// answers `best_scores: 2` plays the very hand the table played before it had
// answers, step for step, but for the record of what it did with each answer.
func TestTheDefaultKeepIsTheAnswerBestScoresTwo(t *testing.T) {
	want, err := os.ReadFile(goldenDefaultHand)
	require.NoError(t, err)
	answered := playTheFixedHand(t, func(deal *tableplay.DealInput, keep *tableplay.KeepInput, door *testDoor) {
		teller := everyGuard{`{"keep":{"best_scores":2}}`}
		if deal != nil {
			deal.Teller, deal.Host = teller, tableplay.HostOf(newChecker(t), door, nil)
		}
		if keep != nil {
			keep.Teller, keep.Host = teller, tableplay.HostOf(newChecker(t), door, nil)
		}
	})
	require.Contains(t, string(answered), `"moved"`, "positive first: the answers were carried out and recorded")
	require.Equal(t, withoutTheGame(t, want), withoutTheGame(t, withoutMoved(t, answered)))
}

// Asking tells nobody: a Teller that answers nothing leaves the very story, and
// the very sitting, a nil Teller does.
func TestAskingTellsNobody(t *testing.T) {
	want, err := os.ReadFile(goldenDefaultHand)
	require.NoError(t, err)
	asked := playTheFixedHand(t, func(deal *tableplay.DealInput, keep *tableplay.KeepInput, door *testDoor) {
		if deal != nil {
			deal.Teller, deal.Host = &scriptTeller{}, tableplay.HostOf(newChecker(t), door, nil)
		}
		if keep != nil {
			keep.Teller, keep.Host = &scriptTeller{}, tableplay.HostOf(newChecker(t), door, nil)
		}
	})
	require.Equal(t, withoutTheGame(t, want), withoutTheGame(t, asked))
}
