// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// rpg-project#1700. The one content check reads the statuses a GAME gives too,
// so a bad body is refused at studio save and at launch by the status
// compiler's own sentence, the path naming the game and the status. Every name
// is a placeholder of ours.

const (
	goodTipsy       = "statuses:\n  tipsy:\n    name: Tipsy\n    maintenance: [ { ends_on: rest } ]\n"
	misspelledTipsy = "statuses:\n  tipsy:\n    name: Tipsy\n    maintenance: [ { ends_onn: rest } ]\n"
	heldBackTipsy   = "statuses:\n  tipsy:\n    name: Tipsy\n    maintenance: [ { ends_when_given: shaken } ]\n"
)

// writtenContestPairs is the site whose game is the written contest giving `tipsy`.
func writtenContestPairs(block string) []string {
	return []string{
		"games:\n  ladys-favor:", block + "games:\n  ladys-favor:",
		ladysFavorBody, writtenContestBody,
		"        purse: \"3 gp\"\n", "        purse: \"1 cp\"\n",
		"        purse: \"3 gp\"\n", "        purse: \"1 cp\"\n",
	}
}

// lineGivesPairs is the dice table's site with a dialogue line that gives `drunk`
// whose body is the one given: no game gives it.
func lineGivesPairs(maintenance string) []string {
	pairs := append([]string{}, drunkStatus...)
	pairs[1] = strings.Replace(pairs[1], "maintenance: [ { ends_on: rest } ]", "maintenance: "+maintenance, 1)

	return pairs
}

func compiledSite(t *testing.T, pairs []string) *dungeonspec.Compiled {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(tableSiteText(t, pairs...)))
	require.NoError(t, err, "the loader reads a status's shape, not its words")

	return &compiled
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
	_, err := s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: compiled, Party: people,
	})

	return err
}

// refusedAtSaveAndLaunch asserts a site's one status is refused by the same sentence at the
// content check and at launch, naming the status and the path.
func refusedAtSaveAndLaunch(t *testing.T, pairs []string, path, says string) {
	t.Helper()
	compiled := compiledSite(t, pairs)
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: compiled})
	require.NoError(t, err)
	require.Len(t, checked.Refusals, 1, "the one check refuses it at studio save")
	assert.Equal(t, "tipsy", checked.Refusals[0].StatusID)
	assert.Equal(t, path, checked.Refusals[0].Path)
	assert.Contains(t, checked.Refusals[0].Message, says)

	err = launchRefusal(t, compiled)
	require.ErrorIs(t, err, session.ErrUnknownContent, "and launch refuses it, not the first giving")
	assert.Contains(t, err.Error(), says)
	assert.Contains(t, err.Error(), path)
}

func TestAWrittenGamesStatusIsCheckedAtSaveAndLaunch(t *testing.T) {
	good := compiledSite(t, writtenContestPairs(goodTipsy))
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: good})
	require.NoError(t, err)
	require.Empty(t, checked.Refusals, "positive first: a good status the game gives is refused by nothing")
	require.NoError(t, launchRefusal(t, good), "and launches")

	refusedAtSaveAndLaunch(t, writtenContestPairs(misspelledTipsy), "games.ladys-favor.tipsy", "ends_onn")
}

func TestAWrittenGamesHeldBackWordIsRefusedAsEveryOtherStatusIs(t *testing.T) {
	refusedAtSaveAndLaunch(t, writtenContestPairs(heldBackTipsy), "games.ladys-favor.tipsy",
		`"ends_when_given" is built in the rules and not yet released to sites`)
}

func TestABuiltinGamesGivesIsCheckedAtSaveAndLaunch(t *testing.T) {
	good := compiledSite(t, builtinSite("tipsy", goodTipsy))
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: good})
	require.NoError(t, err)
	require.Empty(t, checked.Refusals, "positive first")
	require.NoError(t, launchRefusal(t, good))

	refusedAtSaveAndLaunch(t, builtinSite("tipsy", misspelledTipsy), "games.ladys-favor.tipsy", "ends_onn")
	refusedAtSaveAndLaunch(t, builtinSite("tipsy", heldBackTipsy), "games.ladys-favor.tipsy",
		`"ends_when_given" is built in the rules and not yet released to sites`)
}

// A STATUS A LINE GIVES with a held-back word is refused the same way, at its own
// path: asked by the status lane, observed here (it was only read from the code).
func TestALinesHeldBackWordIsRefusedAtSaveAndLaunch(t *testing.T) {
	released := compiledSite(t, lineGivesPairs("[ { ends_on: rest } ]"))
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: released})
	require.NoError(t, err)
	require.Empty(t, checked.Refusals, "positive first: a released word passes")
	require.NoError(t, launchRefusal(t, released))

	compiled := compiledSite(t, lineGivesPairs("[ { ends_when_given: shaken } ]"))
	checked, err = session.CheckContent(&session.CheckContentInput{Dungeon: compiled})
	require.NoError(t, err)
	require.Len(t, checked.Refusals, 1)
	assert.Equal(t, "drunk", checked.Refusals[0].StatusID)
	assert.Equal(t, "statuses.drunk", checked.Refusals[0].Path)
	assert.Contains(t, checked.Refusals[0].Message, `"ends_when_given" is built in the rules and not yet released to sites`)
	err = launchRefusal(t, compiled)
	require.ErrorIs(t, err, session.ErrUnknownContent)
	assert.Contains(t, err.Error(), "not yet released to sites")
}
