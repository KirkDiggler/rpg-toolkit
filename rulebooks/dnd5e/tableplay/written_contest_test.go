// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// writtenContestJSON is the drinking contest as dungeonspec compiles it (spelling
// page, section 5): every name and number a placeholder of ours.
const writtenContestJSON = `{
  "scores": {
    "kitty": {"shared": true},
    "dc": {"perHand": true, "start": 12},
    "drinks": {"perPlayer": true, "perHand": true}},
  "steps": [
    {"open": {"cost": "stake", "into": "kitty"}},
    {"repeat": {"until": [{"playersLeft": 1}], "raise": {"dc": 1},
      "steps": [{"round": {"moves": ["drink"]}}]}},
    {"settle": {"from": "kitty"}}],
  "moves": {"drink": {"onYourTurn": true, "asks": {"save": "constitution"}, "sets": "drinks", "outBelow": "dc"}},
  "on": [{"moment": "ask_failed", "move": "drink", "to": "the_player",
    "give": {"status": "tipsy", "block": {"name": "Tipsy (placeholder)"}}}],
  "winner": {"highest": "total"},
  "tie": "split"
}`

// TestTheWrittenContestPlaysAsTheBuiltInContestDid plays the same scripted hand
// (alice passes the first bar, bram fails it, alice takes the kitty) on the
// built-in contest and on the contest written in keys: every step told, every
// coin the Door is asked for, and the sitting's whole saved state must be equal,
// bar the game itself, which is saved as the form it was built from.
func TestTheWrittenContestPlaysAsTheBuiltInContestDid(t *testing.T) {
	builtin, err := tableplay.BuiltinGame(tableplay.BuiltinContest, contestStatus)
	require.NoError(t, err)
	written, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: tableplay.BuiltinContest, Name: builtin.Name, Written: json.RawMessage(writtenContestJSON)})
	require.NoError(t, err)

	play := func(g tableplay.Game) (steps []string, state string) {
		data, door := contestPlayers(t, func(s *tableplay.Settings) { s.Game = g })
		for _, turn := range []struct {
			member string
			total  int
		}{{"alice", 15}, {"bram", 5}} {
			out, _, err := drinkBy(t, data, turn.member, turn.total)
			require.NoError(t, err, "%s drinks", turn.member)
			for _, st := range out.Steps {
				st.View = tableplay.View{}
				raw, _ := json.Marshal(st)
				steps = append(steps, string(raw))
			}
			door.with(out.Wallets)
			raw, _ := json.Marshal(out.Wallets)
			steps = append(steps, "wallets "+string(raw))
			data = out.Data
		}
		data.Settings.Game = tableplay.Game{}
		raw, err := json.Marshal(data)
		require.NoError(t, err)

		return steps, string(raw)
	}
	wasSteps, wasState := play(builtin)
	nowSteps, nowState := play(written)

	require.Len(t, wasSteps, len(nowSteps))
	require.Greater(t, len(wasSteps), 4, "positive first: the hand told something")
	require.Equal(t, wasSteps, nowSteps)
	require.Equal(t, wasState, nowState)
}
