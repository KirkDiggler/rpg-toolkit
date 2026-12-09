// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func offeredNames(t *testing.T, data tableplay.SittingData, viewer string, kinds tableplay.Host) []string {
	t.Helper()
	view, err := tableplay.ViewFor(data, viewer, kinds)
	require.NoError(t, err)
	var out []string
	for _, m := range view.Offered {
		out = append(out, m.Name)
	}
	return out
}

// OFFER AND ACCEPTANCE AGREE: a view is judged exactly as a verb is. Under a host
// that cannot run the table (a kind the table's own rules ask, or one the game's move
// or effect names, is missing) the view is refused by that kind's name, as every verb
// is, so a seat is never offered a move the verb then refuses. No kind is recorded
// in the sitting: the host is handed to the view.
func TestAViewIsRefusedByNameUnderAHostThatCannotRunTheTable(t *testing.T) {
	dice := dealtPalm(t, palmTable(2, ""))
	full := fullHost(t, newChecker(t))
	require.Contains(t, offeredNames(t, dice, "ana", full), "roll", "positive first: offered under a host that answers everything")
	_, err := tableplay.ViewOf(dice, full)
	require.NoError(t, err, "positive first: and the author's view is drawn")

	for _, kind := range []string{
		tableplay.KindSkillCheck, tableplay.KindPassive, tableplay.KindRemake, tableplay.KindCoinHeld, tableplay.KindPay,
	} {
		t.Run("dice "+kind, func(t *testing.T) {
			lacking := full.without(kind)
			_, err := tableplay.ViewFor(dice, "ana", lacking)
			require.ErrorIs(t, err, tableplay.ErrBadSettings, "ViewFor")
			assert.Contains(t, err.Error(), `"`+kind+`"`)
			_, err = tableplay.ViewOf(dice, lacking)
			require.ErrorIs(t, err, tableplay.ErrBadSettings, "ViewOf, which has its own check")
			assert.Contains(t, err.Error(), `"`+kind+`"`)
			// and the verbs a seat would be offered are refused the same way.
			_, err = tableplay.Roll(ctx(), &tableplay.RollInput{
				Data: dice, Member: "ana", At: rolledAt, Roller: newRoller(t), Host: lacking,
			})
			require.ErrorIs(t, err, tableplay.ErrBadSettings, "Roll")
		})
	}

	contest := threePlayers(t)
	cfull := fullHost(t, newSaveChecker(t, nil))
	require.Contains(t, offeredNames(t, contest, "alice", cfull), contestMove, "positive first: the contest's move is offered")
	for _, kind := range []string{tableplay.KindSavingThrow, tableplay.KindGiveStatus, tableplay.KindPay, tableplay.KindCoinHeld} {
		t.Run("contest "+kind, func(t *testing.T) {
			lacking := cfull.without(kind)
			_, err := tableplay.ViewFor(contest, "alice", lacking)
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			assert.Contains(t, err.Error(), `"`+kind+`"`, "the view is refused by the kind's name")
			_, err = tableplay.Play(ctx(), &tableplay.PlayInput{Data: contest, Member: "alice", Move: contestMove, Host: lacking})
			require.ErrorIs(t, err, tableplay.ErrBadSettings, "and so is the verb")
		})
	}
}

// A move whose ask names a kind nobody answers is refused at build, at load and
// in the words, by name (the S19d pin: an ask the table could only offer).
func TestAnAuthoredMoveWithAnAskNobodyAnswersIsRefusedByNameAtBuildLoadAndWords(t *testing.T) {
	const nobody = "perception" // (placeholder) a kind no host answers
	settings := contestSettings()
	settings.Game.Authored.Play.Moves[0].Ask = &game.Request{Kind: nobody, Body: []byte(`{"skill":"perception"}`)}
	asking := fullHost(t, newSaveChecker(t, nil))
	asking.extra = []tableplay.KindInfo{{Kind: nobody}} // a host that does answer it

	// build
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: asking})
	require.NoError(t, err, "positive first: built under a host that answers the kind")
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: fullHost(t, newSaveChecker(t, nil))})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), `"`+nobody+`"`)
	assert.Contains(t, err.Error(), `move "`+contestMove+`"`)

	// the words
	table := tableplay.WordsTable{ID: "t", Game: settings.Game}
	_, err = tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{table}, Host: asking})
	require.NoError(t, err, "positive first: the words under a host that answers it")
	_, err = tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{table}, Host: fullHost(t, newSaveChecker(t, nil))})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), `"`+nobody+`"`)

	// load: a sitting built under the host that answers it, saved and loaded, then
	// seen and played under one that does not.
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: asking})
	require.NoError(t, err)
	data := out.Data
	for _, member := range []string{"alice", "bram"} {
		sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Data: data, Member: member, Host: asking})
		require.NoError(t, err)
		data = sat.Data
	}
	data.Button = "alice"
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var loaded tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &loaded))
	require.Contains(t, offeredNames(t, loaded, "alice", asking), "deal", "positive first: the loaded sitting is playable under the host that answers")
	lacking := fullHost(t, newSaveChecker(t, nil))
	_, err = tableplay.Deal(ctx(), &tableplay.DealInput{Data: loaded, Member: "alice", Roller: newRoller(t), Host: lacking})
	require.ErrorIs(t, err, tableplay.ErrBadSettings, "a loaded sitting is judged at every verb")
	assert.Contains(t, err.Error(), `"`+nobody+`"`)
}

// NO SITTING IS BUILT, NO VIEW IS DRAWN AND NO WORDS ARE MADE UNCHECKED: the host,
// or at least its kinds, is required wherever the table judges a game by them.
func TestAHostIsRequiredToBuildAViewAndTheWords(t *testing.T) {
	data := threePlayers(t)
	_, err := tableplay.ViewFor(data, "alice", allKinds)
	require.NoError(t, err, "positive first: with the kinds, a view is drawn")

	_, err = tableplay.ViewFor(data, "alice", nil)
	require.ErrorIs(t, err, tableplay.ErrNilInput)
	_, err = tableplay.ViewOf(data, nil)
	require.ErrorIs(t, err, tableplay.ErrNilInput)
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: contestSettings()})
	require.ErrorIs(t, err, tableplay.ErrNilInput, "no sitting is built unchecked")
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: contestSettings(), Host: anyHost})
	require.NoError(t, err, "positive first: and with a host it is")
	_, err = tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{{ID: "t", Game: contestSettings().Game}}})
	require.ErrorIs(t, err, tableplay.ErrNilInput)
}
