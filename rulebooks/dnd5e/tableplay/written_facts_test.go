// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A GUARD'S ANSWER IS JUDGED AGAINST THE WRITTEN DIE: the dice and faces a row may
// keep are the written game's.
func TestACheckedAnswerIsJudgedAgainstTheWrittenDie(t *testing.T) {
	game := writtenLadysFavorAsHarness()
	require.NoError(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best":5}}`)), "positive first: five dice are kept of five")
	require.NoError(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best_scores":6}}`)), "six faces of six")
	require.NoError(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"faces":[6]}}`)))
	require.ErrorIs(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best":6}}`)), tableplay.ErrBadAnswer, "and six dice are not")
	require.ErrorContains(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best":6}}`)), "and the game has 5")
	require.ErrorIs(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"faces":[7]}}`)), tableplay.ErrBadAnswer, "a seventh face is not on the die")

	three := tableplay.WrittenDice(tableplay.DiceNumbers{Dice: 3, Sides: 4, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4}}, nil, 0)
	require.ErrorIs(t, tableplay.CheckAnswer(three, []byte(`{"keep":{"best":5}}`)), tableplay.ErrBadAnswer, "a three-dice game keeps three")
	require.NoError(t, tableplay.CheckAnswer(three, []byte(`{"keep":{"best":3}}`)))
}

// THE KEEP FLOOR IS THE WRITTEN ONE: a game that keeps at least two refuses a keep
// of one, as written.
func TestTheKeepFloorIsTheWrittenOne(t *testing.T) {
	raw := strings.Replace(writtenLadysFavorJSON, `"atLeast": 1`, `"atLeast": 2`, 1)
	written, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(raw)})
	require.NoError(t, err)
	settings := harnessSettings()
	settings.Game = written
	for i := range settings.Seats {
		settings.Seats[i].Purse = currency.Money{} // the guards are not dealt in
	}
	data := newTable(t, settings, "ana", "bo")
	data.Button = "ana"
	door := doorFor(data, map[string]int{"ana": 400, "bo": 400})
	log := &drawLog{}
	rolls := &stream{state: 3, log: log}
	checker := streamChecker{s: rolls}
	clock := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(checker, door, nil), Roller: rolls, At: clock})
	require.NoError(t, err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: dealt.Data, Member: "ana", Roller: rolls, At: clock, Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: rolled.Data, Member: "ana", At: clock.Add(3 * time.Second), Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)

	keep := func(picks ...int) error {
		_, err := tableplay.Keep(ctx(), &tableplay.KeepInput{
			Data: shown.Data, Member: "ana", Picks: picks, Roller: rolls, Host: tableplay.HostOf(checker, door, nil), At: clock.Add(4 * time.Second),
		})
		return err
	}
	require.NoError(t, keep(0, 1), "positive first: two dice are kept")
	err = keep(0)
	require.ErrorIs(t, err, tableplay.ErrKeepTooFew, "one die is not enough")
	require.ErrorContains(t, err, "kept 1, need at least 2", "the game keeps at least two, as written")
}

// EACH OF A WRITTEN GAME'S FACE-TURNING MOVES IS PLAYED BY ITS NAME, through the
// facts' cheats: Swap and Palm each turn a die under the cup, and a name the game
// does not write is refused.
func TestEachOfTwoFaceTurningMovesIsPlayedByItsName(t *testing.T) {
	raw := strings.ReplaceAll(writtenLadysFavorJSON, "palm", "Palm")
	raw = strings.Replace(raw, `"keep", "watch", "Palm"]`, `"keep", "watch", "Palm", "Swap"]`, 1)
	raw = strings.Replace(raw, `"Palm": {"when"`, `"Swap": {"when": [{"place": "cup", "empty": false}], "does": {"turn": "cup", "pick": "any"}, "asks": {"skill": "acrobatics"}},
    "Palm": {"when"`, 1)
	written, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(raw)})
	require.NoError(t, err)
	settings := harnessSettings()
	settings.Game = written
	for i := range settings.Seats {
		settings.Seats[i].Purse = currency.Money{}
	}
	data := newTable(t, settings, "ana", "bo")
	data.Button = "ana"
	door := doorFor(data, map[string]int{"ana": 400, "bo": 400})
	log := &drawLog{}
	rolls := &stream{state: 5, log: log}
	checker := streamChecker{s: rolls}
	clock := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	host := func() tableplay.Host { return tableplay.HostOf(checker, door, nil) }
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: host(), Roller: rolls, At: clock})
	require.NoError(t, err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: dealt.Data, Member: "ana", Roller: rolls, At: clock, Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)

	turn := func(move string, index int) error {
		_, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Data: rolled.Data, Member: "ana", Move: move, Index: index, Face: 3, Host: host()})
		return err
	}
	require.NoError(t, turn("Palm", 0), "positive first: the palm turns a die")
	require.NoError(t, turn("Swap", 1), "and the swap turns a die")
	require.ErrorIs(t, turn("Slip", 0), tableplay.ErrCheatNotAllowed, "a move the game does not write is not one")
}
