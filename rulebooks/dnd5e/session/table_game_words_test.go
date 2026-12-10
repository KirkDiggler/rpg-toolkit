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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A GAME NAMES ITS THINGS (rpg-project#1716, S28c): the table's refusal sentences say the
// game's own words where they say hand or turn. These go through the real session: a site
// with `words:` compiled, launched, and each refusal provoked. The words are a
// placeholder of ours (the design's contest).

const contestWordsYAML = `    words:
      pot: { one: kitty }
      hand: { one: round, many: rounds, a: a round }
      button: { one: first pour }
      turn: { one: go }
`

// wordsScene launches the contest site, with its words or without, and seats the
// players given; it deals only when asked.
func wordsScene(t *testing.T, words bool, sit []string, deal bool) *tableScene {
	t.Helper()
	pairs := contestSite("tipsy", tipsyBlock)
	if words {
		pairs = append(pairs, "    tie: split\n", "    tie: split\n"+contestWordsYAML)
	}
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{}, now: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)}
	people := []string{"alice", "bob", "carol"}
	sheets := make([]*character.Data, 0, len(people))
	for _, id := range people {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(100)
		sheets = append(sheets, sheet)
	}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	compiled, err := dungeonspec.Load([]byte(tableSiteText(t, pairs...)))
	require.NoError(t, err, "the site compiles")
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: &compiled, Party: people,
	})
	require.NoError(t, err)
	s.script()
	for _, member := range sit {
		_, err := s.rawMove(member, session.TableMoveSit)
		require.NoError(t, err)
	}
	s.sess.byID["sess"].Tables[0].Button = "alice"
	if deal {
		_, err = s.rawMove("alice", session.TableMoveDeal)
		require.NoError(t, err)
	}

	return s
}

// refusalOf is the sentence a refused move reads.
func refusalOf(t *testing.T, err error) string {
	t.Helper()
	require.Error(t, err)

	return err.Error()
}

// THE DESIGN'S TWO LINES, EXACTLY: with no words, today's; with the contest's, the game's.
func TestTheDesignsTwoRefusalLinesReadTheGamesWords(t *testing.T) {
	plain := wordsScene(t, false, []string{"alice", "bob"}, true)
	_, err := plain.rawMove("alice", session.TableMoveDeal)
	require.ErrorContains(t, err, "A hand is being played, so a new one cannot be dealt until it ends.", "positive first: no words, today's")
	_, err = plain.play("bob", contestMove, 12)
	require.ErrorContains(t, err, "It is not your turn at this table.")

	named := wordsScene(t, true, []string{"alice", "bob"}, true)
	_, err = named.rawMove("alice", session.TableMoveDeal)
	require.ErrorContains(t, err, "A round is being played, so a new one cannot be dealt until it ends.")
	_, err = named.play("bob", contestMove, 12)
	require.ErrorContains(t, err, "It is not your go at this table.")
}

// EVERY SENTENCE of the design's toolkit list that a real move provokes.
func TestEveryTableRefusalThatNamesAThingReadsTheGamesWordsThroughTheSession(t *testing.T) {
	// no hand yet
	s := wordsScene(t, true, []string{"alice", "bob"}, false)
	_, err := s.play("alice", contestMove, 12)
	require.ErrorContains(t, err, "No round is being played. Someone must deal first.")

	// one player alone
	alone := wordsScene(t, true, []string{"alice"}, false)
	_, err = alone.rawMove("alice", session.TableMoveDeal)
	require.ErrorContains(t, err, "A round needs at least two players who can be dealt in.")

	// a seat taken after the deal is not in the hand
	late := wordsScene(t, true, []string{"alice", "bob"}, true)
	_, err = late.rawMove("carol", session.TableMoveSit)
	require.NoError(t, err)
	_, err = late.play("carol", contestMove, 12)
	require.ErrorContains(t, err, "You were not dealt in to this round, so you cannot do that.")
}

// THE WORDS A SITE WRITES ARRIVE ON A MEMBER'S TABLE READ: a player, another seat and a
// bystander read the same words; a site with none sends none.
func TestTheWordsASiteWritesReachEveryMembersTableRead(t *testing.T) {
	want := map[string]tableplay.Forms{
		"pot": {One: "kitty"}, "hand": {One: "round", Many: "rounds", A: "a round"},
		"button": {One: "first pour"}, "turn": {One: "go"},
	}
	plain := wordsScene(t, false, []string{"alice", "bob"}, true)
	for _, view := range plain.tables("alice").Tables {
		require.Empty(t, view.Game.Words, "positive first: a site with no words sends none")
	}
	s := wordsScene(t, true, []string{"alice", "bob"}, true)
	for _, who := range []string{"alice", "bob", "carol"} {
		read := s.tables(who)
		require.NotEmpty(t, read.Tables, who)
		for _, view := range read.Tables {
			require.Equal(t, want, view.Game.Words, "%s reads the same words", who)
		}
	}
}
