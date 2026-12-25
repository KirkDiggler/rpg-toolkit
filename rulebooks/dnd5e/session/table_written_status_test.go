// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// writtenContestBody is the contest as the spelling page writes it (section 5),
// every name and number a placeholder of ours, whose failed drink gives `tipsy`.
const writtenContestBody = `    name: The site's own contest (placeholder)
    scores:
      kitty:  { shared: true }
      dc:     { perHand: true, start: 12 }
      drinks: { perPlayer: true, perHand: true }
    steps:
      - open: { cost: stake, into: kitty }
      - repeat:
          until: [{ playersLeft: 1 }]
          raise: { dc: 1 }
          steps:
            - round: { moves: [drink] }
      - settle: { from: kitty }
    moves:
      drink:
        onYourTurn: true
        asks: { save: constitution }
        sets: drinks
        outBelow: dc
    on:
      - { moment: ask_failed, move: drink, to: the_player, give: { status: tipsy } }
    winner: { highest: total }
    tie: split
`

// A STATUS ONLY A WRITTEN GAME GIVES is found by the run and given on a failed
// drink: nothing but the game's own effect names it (no line, no `gives:`). The
// site lists it once; a launch that left it off the world list leaves the run
// with no status to find, and the failed drink gives nothing.
func TestAFailedDrinkOfAWrittenContestGivesTheStatusOnlyTheGameGives(t *testing.T) {
	pairs := []string{
		"games:\n  ladys-favor:", tipsyBlock + "games:\n  ladys-favor:",
		ladysFavorBody, writtenContestBody,
		"        purse: \"3 gp\"\n", "        purse: \"1 cp\"\n",
		"        purse: \"3 gp\"\n", "        purse: \"1 cp\"\n",
	}
	site := strings.Join(pairs, "")
	require.NotContains(t, site, "apply_status", "positive first: no line of the site gives the status")
	require.NotContains(t, site, "gives:", "and no `gives:` of a built-in game does")
	s := contestScene(t, pairs)
	require.Equal(t, 0, s.holdsStatus("alice", tipsyName), "alice holds nothing before the drink")

	// The site lists it once; the world list holds it, the run being its
	// own world.
	list, err := session.RunWorldStatuses(s.sess).GetWorldStatuses(context.Background(), "sess")
	require.NoError(t, err)
	require.Contains(t, list, "tipsy", "the world list holds the status only the written game gives")

	_, err = s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.Equal(t, 1, s.holdsStatus("alice", tipsyName), "a failed drink gave the status the written game names")
}
