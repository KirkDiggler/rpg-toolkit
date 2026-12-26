// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// a_broken_world_status_test.go is A BROKEN WORLD STATUS IS REFUSED LOUDLY
// WHEREVER IT IS GIVEN (rpg-project#1932). A site names its statuses by id;
// their words are the world's, judged when the host writes them
// (status.CheckWorld, the server's to call on every write). The world's list
// is live, so an entry can break after launch: a site launches over its
// world, and each road that gives a broken entry refuses the giving in the
// rules' own words, holding nothing and spending nothing. A held status
// whose entry breaks loads inert, `broken`
// (TestAnInertWorldStatusDoesNothingAndItsHolderActs/broken).
//
// One test per road: a line here, a thing here, a table game here, a place's
// opening (BurningPitSuite.TestABrokenWorldStatusIsRefusedAtAPlacesOpening).
// A state's due giving is the one road that does not refuse the verb: a
// creature's machine never refuses a player's verb, so it is not given and
// is told to the host
// (StateStatusSuite.TestABrokenWorldStatusIsNotGivenAtAStatesGivingAndIsTold).

// brokenWorldWords is a world entry that does not compile: a status that
// changes nothing and names no end; brokenWorldSays is the rules' word for it.
var brokenWorldWords = json.RawMessage(`{"name":"Broken","again":"refused"}`)

const brokenWorldSays = "a status that changes nothing needs an end"

// brokenWords are entries the rules refuse, each with the rules' own word
// for what is wrong: a misspelt word, a word built in the rules and not yet
// released to sites (turns_halve_when_given is an example; when it is
// released the example moves to another of status.HeldBackWords()), a
// maintenance with only one_at_a_time (no ending), and an initiative change
// of nothing.
var brokenWords = []struct {
	name, words, says string
}{
	{"misspelt", `{"name":"Bull's strength","maintenance":[{"ends_onn":"rest"}]}`, "ends_onn"},
	{"held back", `{"name":"Bull's strength","maintenance":[{"turns_halve_when_given":"shaken"}]}`, "not yet released to sites"},
	{"only one at a time", `{"name":"Bull's strength","maintenance":[{"one_at_a_time":"music"}],"again":"refused"}`, "needs at least one rule"},
	{"nothing changed", `{"name":"Bull's strength","changes":[{"initiative":0}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`, "changes[0].initiative"},
}

// TestABrokenWorldStatusIsRefusedAtALinesGiving: the site launches over its
// world; the world's Bull's strength is then edited, for each of
// [brokenWords], while the run goes on. The guard's `bull-me` line is
// refused in the rules' own words, and alice holds nothing.
func TestABrokenWorldStatusIsRefusedAtALinesGiving(t *testing.T) {
	for _, tc := range brokenWords {
		t.Run(tc.name, func(t *testing.T) {
			s := launchWorldScene(t, nil, fighter("alice", 40))
			s.editWorld(worldBulls, json.RawMessage(tc.words))

			_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
				Session: s.run, Member: "alice", Target: "guard-1", OptionID: "bull-me",
			})

			require.ErrorIs(t, err, session.ErrUnknownContent, "the line is refused, loudly")
			require.ErrorIs(t, err, status.ErrBroken, "as an entry on the list that does not compile")
			require.ErrorContains(t, err, tc.says, "in the rules' own words")
			require.Empty(t, s.heldIDs("alice"), "and nothing is held")
		})
	}
}

// TestABrokenWorldStatusIsRefusedAtAThingsGiving: alice carries the tonic;
// its world entry breaks. Her tonic's row is offered, not available, saying
// why in the rules' own words, and she holds nothing; the tonic is still
// hers, nothing spent.
func TestABrokenWorldStatusIsRefusedAtAThingsGiving(t *testing.T) {
	s := launchWorldScene(t, nil, fighter("alice", 40))
	s.givenBy("alice", "give-tonic")
	require.NotEmpty(t, s.rowsNamed("alice", tonicRow), "positive first: the tonic is offered")
	pack := s.stored("alice").Inventory
	s.editWorld(worldBulls, brokenWorldWords)

	var row *session.Declaration
	for _, d := range s.activateRows("alice") {
		if d.Ability.Ref == "dnd5e:actions:status" {
			row = &d
		}
	}
	require.NotNil(t, row, "the tonic's row is still offered")
	require.False(t, row.Available, "and not available")
	require.NotNil(t, row.Why)
	require.Contains(t, row.Why.Text, brokenWorldSays, "saying why in the rules' own words")
	require.Empty(t, s.heldIDs("alice"), "nothing is held")
	require.Equal(t, pack, s.stored("alice").Inventory, "and nothing spent")
}

// TestABrokenWorldStatusIsRefusedAtATableGamesGiving: the written contest
// gives tipsy on a failed drink; tipsy's world entry breaks after the two
// sit, for each of [brokenWords]. The drink that would give it fails in the
// rules' own words, with nothing paid, nothing held and no step recorded.
func TestABrokenWorldStatusIsRefusedAtATableGamesGiving(t *testing.T) {
	for _, tc := range brokenWords {
		t.Run(tc.name, func(t *testing.T) {
			s := contestScene(t, writtenContestPairs(goodTipsy))
			worldsOf(s.mgr).put("sess", "tipsy", json.RawMessage(tc.words))
			wallet := storedSheet(t, s.chars, "alice").Wallet
			steps := len(recordSteps(t, s))

			_, err := s.play("alice", contestMove, 1)

			require.ErrorIs(t, err, session.ErrUnknownContent, "the drink is refused, loudly")
			require.ErrorIs(t, err, status.ErrBroken, "as an entry on the list that does not compile")
			require.ErrorContains(t, err, tc.says, "in the rules' own words")
			require.Equal(t, wallet, storedSheet(t, s.chars, "alice").Wallet, "nothing paid")
			require.Equal(t, 0, s.holdsStatus("alice", tipsyName), "nothing held")
			require.Len(t, recordSteps(t, s), steps, "no step recorded")
		})
	}
}
