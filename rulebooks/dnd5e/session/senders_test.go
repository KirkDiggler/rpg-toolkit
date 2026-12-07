// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// senders_test.go is the table as a sender the encounter registers
// (rpg-project#1583, S6c): its moments, its notices, and the two levels of
// checking a row, over the site's own tables.

func tableSenderOf(t *testing.T) encounter.Sender {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(tableSiteText(t)))
	require.NoError(t, err)
	senders, err := session.SendersFor(compiled.GameTables)
	require.NoError(t, err)
	require.Len(t, senders, 1)

	return senders[0]
}

func TestASiteWithNoTableHasNoTableSender(t *testing.T) {
	senders, err := session.SendersFor(nil)
	require.NoError(t, err)
	require.Empty(t, senders, "a site with no table has the world's sender only")
}

func TestTheTableSenderIsRegisteredBesideTheWorldWithoutCollision(t *testing.T) {
	sender := tableSenderOf(t)
	require.Equal(t, session.TableSender, sender.Name())
	_, err := encounter.NewSenderSet(&encounter.NewSenderSetInput{Senders: []encounter.Sender{sender}})
	require.NoError(t, err, "its moments collide with none of the world's")

	words := map[string]encounter.BeatWord{}
	for _, m := range sender.Moments() {
		words[m.Word] = m
	}
	require.Len(t, words, 6)
	for _, picking := range []string{"dealt", "rolled"} {
		require.True(t, words[picking].Picks, "%s asks", picking)
	}
	for _, quiet := range []string{"dealing", "caught", "sat", "table-turn"} {
		require.False(t, words[quiet].Picks, "%s picks nothing", quiet)
	}
	for _, naming := range []string{"caught", "sat"} {
		require.True(t, words[naming].Names, "%s names the one it is about", naming)
		require.NotEmpty(t, words[naming].About)
	}
	require.NotContains(t, words, "turn", "the world's own `turn` is not the table's")
	for word, m := range words {
		require.True(t, m.StepStands, "%s: his step stands when no row is open", word)
		require.False(t, m.Timed, "%s: only the world's clock raises a timed moment", word)
		require.Equal(t, encounter.WrittenInOn, m.Written.In)
		require.NotEmpty(t, m.Label)
	}
}

func TestTheTableSenderDeclaresTheNoticesItHands(t *testing.T) {
	notices := tableSenderOf(t).Notices()
	for _, want := range []string{"pot", "stake", "kept", "dice_left", "turns_left", "roll", "best_showing", "showing.1", "showing.6"} {
		require.Contains(t, notices, want)
	}
	require.NotContains(t, notices, "showing.7", "the site's die has six faces")
}

// THE TWO LEVELS OF LEGALITY: a creature seated at a table is judged against
// the game he sits at, one seated nowhere against what some game on the site
// has. Never accepted at seating to fail at play.
func TestTheTableSenderJudgesARowAtTwoLevels(t *testing.T) {
	sender := tableSenderOf(t)
	row := func(raw string) *behavior.Answer { return &behavior.Answer{Weight: 1, Host: json.RawMessage(raw)} }
	check := func(raw, creature string) error {
		return sender.CheckRow(&encounter.CheckRowInput{Key: "hand", Row: row(raw), Creature: encounter.MemberID(creature)})
	}
	require.NoError(t, check(`{"keep":{"faces":[6]}}`, "guard-1"), "positive first: a face of his die")
	err := check(`{"keep":{"faces":[7]}}`, "guard-1")
	require.ErrorIs(t, err, encounter.ErrBadAnswer)
	require.Contains(t, err.Error(), "face 7 is not a face of the die")
	require.NoError(t, check(`{"keep":{"faces":[6]}}`, ""), "level 1: some game has a 6")
	require.ErrorIs(t, check(`{"keep":{"faces":[7]}}`, ""), encounter.ErrBadAnswer, "level 1: no game on the site has a 7")
	require.ErrorIs(t, check(`{}`, "guard-1"), encounter.ErrBadAnswer, "a row that says nothing")
	empty := sender.CheckRow(&encounter.CheckRowInput{Key: "hand", Row: &behavior.Answer{Weight: 1}})
	require.ErrorIs(t, empty, encounter.ErrBadAnswer, "a row with no host answer is not the table's")
}

func TestTheTableSenderReadsOnlyTheNumbersItWasHanded(t *testing.T) {
	sender := tableSenderOf(t)
	turn := &behavior.Answer{Weight: 1, Host: json.RawMessage(`{"turn":"worst"}`)}
	require.True(t, sender.Open(turn, behavior.Facts{Numbers: map[string]int{"turns_left": 1}}))
	require.False(t, sender.Open(turn, behavior.Facts{Numbers: map[string]int{"turns_left": 0}}))
	require.False(t, sender.Open(turn, behavior.Facts{}), "unhanded is closed")
	require.Equal(t, "", sender.Kind(turn))
}

func TestTheTableSenderSaysEveryRowAsAClauseThatFollowsTheCreature(t *testing.T) {
	sender := tableSenderOf(t)
	for _, raw := range []string{`{"keep":{"best":2}}`, `{"keep":{"best_scores":3}}`, `{"keep":{"faces":[3,5]}}`,
		`{"turn":"worst","keep":{"best":1}}`, `{"watch":true}`} {
		words, err := sender.Words(&encounter.RowWordsInput{Row: &behavior.Answer{Weight: 1, Host: json.RawMessage(raw)}, Who: "the guard"})
		require.NoError(t, err, raw)
		for _, clause := range []string{words.Full, words.Folded} {
			require.NotEmpty(t, clause)
			require.False(t, unicode.IsUpper([]rune(clause)[0]), "%q follows the creature", clause)
			require.False(t, strings.HasSuffix(clause, "."), "%q: the reader adds the stop", clause)
		}
	}
	_, err := sender.Decode([]byte(`{"keep":{"faces":[5,3]}}`))
	require.NoError(t, err)
	_, err = sender.Decode([]byte(`{"keep":{}}`))
	require.ErrorIs(t, err, encounter.ErrBadAnswer)
}
