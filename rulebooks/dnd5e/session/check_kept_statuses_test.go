// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	keptTipsyBlock = `statuses:
  tipsy:
    name: Tipsy
    kept_by: giver
    changes: [{ cannot: [move] }]
    maintenance: [{ ends_on: damaged }]
    again: refused
`
	shelfGivesTipsy = "                apply_status: { status: tipsy, to: speaker }\n"
	guardGivesTipsy = "            apply_status: { status: tipsy, to: speaker }\n"
	propKeeperSays  = `Status "tipsy" is kept up by its giver, but the prop "shelf" has no sheet to keep it on (its option "search" gives it). Remove kept_by, or have a creature give it.`
	gameKeeperSays  = `Status "tipsy" is kept up by its giver, but the table game "ladys-favor" has no sheet to keep it on. Remove kept_by, or have a creature give it.`
)

func shelfGivingTipsy() []string {
	const row = "              - say: Behind the jars, a key.\n                give:\n                  - { item: brass-key, to: speaker }\n"
	return []string{row, "              - say: A puff of dust.\n" + shelfGivesTipsy}
}

func guardGivingTipsy() []string {
	const row = "          - say: Take it. The servants' door, round the back.\n            give:\n              - { item: brass-key, to: speaker }\n"
	return []string{row, "          - say: Here, have a sip.\n" + guardGivesTipsy}
}

func TestCheckKeptStatusGivers(t *testing.T) {
	propRefusal := session.StatusRefusal{StatusID: "tipsy", Path: "room.room.propBindings.shelf.options[0].success[0].apply_status.status", Message: propKeeperSays}
	gameRefusal := session.StatusRefusal{StatusID: "tipsy", Path: "games.ladys-favor.on[0].give.status", Message: gameKeeperSays}
	t.Run("control_ordinary_status_from_prop_and_game_passes", func(t *testing.T) {
		good := compiledSite(t, append(writtenContestPairs(goodTipsy), shelfGivingTipsy()...))
		checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: good, World: worldWordsOf(good)})
		require.NoError(t, err)
		require.Equal(t, &session.CheckContentOutput{}, checked)
		require.NoError(t, launchRefusal(t, good))
	})
	t.Run("prop_option", func(t *testing.T) {
		pairs := append([]string{worldAt, keptTipsyBlock}, shelfGivingTipsy()...)
		raw := tableSiteText(t, pairs...)
		require.Equal(t, []session.StatusRefusal{propRefusal}, checkSite(t, []byte(raw), tableWorld(t, pairs...)))
	})
	t.Run("table_game", func(t *testing.T) {
		compiled := compiledSite(t, writtenContestPairs(keptTipsyBlock))
		checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: compiled, World: worldWordsOf(compiled)})
		require.NoError(t, err)
		require.Equal(t, []session.StatusRefusal{gameRefusal}, checked.Refusals)
	})
	t.Run("same_status_also_given_by_creature", func(t *testing.T) {
		pairs := append(append(writtenContestPairs(keptTipsyBlock), shelfGivingTipsy()...), guardGivingTipsy()...)
		raw := tableSiteText(t, pairs...)
		require.ElementsMatch(t, []session.StatusRefusal{propRefusal, gameRefusal}, checkSite(t, []byte(raw), tableWorld(t, pairs...)))
	})
	t.Run("launch_uses_the_same_refusal", func(t *testing.T) {
		err := launchRefusal(t, compiledSite(t, writtenContestPairs(keptTipsyBlock)))
		require.ErrorIs(t, err, session.ErrUnknownContent)
		require.ErrorContains(t, err, `status "tipsy" at games.ladys-favor.on[0].give.status: `+gameKeeperSays)
	})
	t.Run("control_kept_status_from_creature_line_passes", func(t *testing.T) {
		pairs := append([]string{worldAt, keptTipsyBlock}, guardGivingTipsy()...)
		raw := tableSiteText(t, pairs...)
		require.Empty(t, checkSite(t, []byte(raw), tableWorld(t, pairs...)))
	})
	t.Run("control_kept_status_from_creature_state_passes", func(t *testing.T) {
		raw, err := os.ReadFile(guardMarchesSitePath)
		require.NoError(t, err)
		const name = "    name: A dose\n"
		world := worldWords(string(replaceOnce(t, []byte(worldText(guardMarchesSitePath)), name,
			name+"    kept_by: giver\n    changes: [{ cannot: [move] }]\n    maintenance: [{ ends_on: damaged }]\n    again: refused\n")))
		require.Empty(t, checkSite(t, raw, world))
	})
	t.Run("control_kept_status_only_from_used_things_passes", func(t *testing.T) {
		raw, err := os.ReadFile(statusSitePath)
		require.NoError(t, err)
		const name = "    name: Bull's strength\n"
		world := worldWords(string(replaceOnce(t, []byte(worldText(statusSitePath)), name, name+"    kept_by: giver\n")))
		raw = replaceOnce(t, raw, "            apply_status: { status: bulls-strength, to: speaker }\n", "")
		require.Contains(t, string(raw), "give: { status: bulls-strength,")
		require.NotContains(t, string(raw), "apply_status: { status: bulls-strength,")
		require.Empty(t, checkSite(t, raw, world))
	})
}
