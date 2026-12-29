// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// rpg-project#1700, as rpg-project#1932 leaves it: a site names the status a
// GAME gives by id, and its words are the world's, judged when the host writes
// them; a broken entry is refused at the game's giving
// (TestABrokenWorldStatusIsRefusedAtATableGamesGiving). What stays here is the
// written-contest site the table tests share. Every name is a placeholder of
// ours.

// goodTipsy is tipsy as the world's list writes it.
const goodTipsy = "statuses:\n  tipsy:\n    name: Tipsy\n    maintenance: [ { ends_on: rest } ]\n"

// writtenContestPairs is the site whose game is the written contest giving `tipsy`.
func writtenContestPairs(block string) []string {
	return []string{
		worldAt, block,
		ladysFavorBody, writtenContestBody,
		"        purse: \"3 gp\"\n", "        purse: \"1 cp\"\n",
		"        purse: \"3 gp\"\n", "        purse: \"1 cp\"\n",
	}
}

func compiledSite(t *testing.T, pairs []string) *dungeonspec.Compiled {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(tableSiteText(t, pairs...)))
	require.NoError(t, err, "the loader reads a status's shape, not its words")

	return withWorld(&compiled, tableWorld(t, pairs...))
}

// launchRefusal launches the compiled site with a fresh manager and returns the
// refusal, nil when it launched.
func launchRefusal(t *testing.T, compiled *dungeonspec.Compiled) error {
	t.Helper()
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{}, now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
	people := []string{"alice", "bob"}
	sheets := make([]*character.Data, 0, len(people))
	for _, id := range people {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(100)
		sheets = append(sheets, sheet)
	}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	_, err := hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: compiled, Party: people,
	})

	return err
}
