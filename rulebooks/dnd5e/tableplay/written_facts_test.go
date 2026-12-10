// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE CUP CODE READS THE WRITTEN GAME, NOT WHAT IS STORED BESIDE IT
// (rpg-project#1682). A written game of pieces is saved with the dice, faces and
// cheats read off it; the table must play by the game as written. The same seeded
// hands are played on the written game and on a copy whose stored dice, faces,
// winning end and cheats are all wrong: every draw, step, hand result, view and
// wallet must be equal.
func playedByWhatIsWritten(t *testing.T, name string, tamper func(g *tableplay.Game)) {
	t.Helper()
	right := harnessSettings()
	right.Game, right.Cheats = writtenLadysFavorAsHarness(t), nil
	wrong := harnessSettings()
	wrong.Game, wrong.Cheats = writtenLadysFavorAsHarness(t), nil
	tamper(&wrong.Game)
	was := runSeedOn(t, 1, 2, right)
	require.NotEmpty(t, was.Hands, "positive first: the untampered game settles a hand")
	now := runSeedOn(t, 1, 2, wrong)
	require.Equal(t, withoutGame(t, was.Views), withoutGame(t, now.Views), "%s stored wrong: every viewer's view", name)
	was.Views, now.Views = nil, nil
	require.Equal(t, was, now, "%s stored wrong: every draw, step, result, door and wallet", name)
}

// Each stored field is tampered ALONE, in a test of its own (a table of them in one
// test would outrun the time budget on a slow runner).
func TestAWrittenGameIsNotPlayedByTheStoredDice(t *testing.T) {
	playedByWhatIsWritten(t, "the dice", func(g *tableplay.Game) { g.Rules.Dice = 9 })
}

func TestAWrittenGameIsNotPlayedByTheStoredSides(t *testing.T) {
	playedByWhatIsWritten(t, "the sides", func(g *tableplay.Game) { g.Rules.Sides = 3 })
}

func TestAWrittenGameIsNotPlayedByTheStoredKeepFloor(t *testing.T) {
	playedByWhatIsWritten(t, "the keep floor", func(g *tableplay.Game) { g.Rules.KeepAtLeast = 2 })
}

func TestAWrittenGameIsNotPlayedByTheStoredFaceValues(t *testing.T) {
	playedByWhatIsWritten(t, "the faces' values", func(g *tableplay.Game) { g.Rules.FaceScores = []int{7, 7, 7, 7, 7, 7} })
}

func TestAWrittenGameIsNotPlayedByTheStoredWinningEnd(t *testing.T) {
	playedByWhatIsWritten(t, "the winning end", func(g *tableplay.Game) { g.Rules.Low = false })
}

func TestAWrittenGameIsNotPlayedByTheStoredCheats(t *testing.T) {
	playedByWhatIsWritten(t, "the cheats", func(g *tableplay.Game) { g.Cheats = nil })
}

// A GUARD'S ANSWER IS JUDGED AGAINST THE WRITTEN DIE: the dice and faces a row may
// keep are the written game's, not the ones stored beside it.
func TestACheckedAnswerIsJudgedAgainstTheWrittenDieNotTheStoredOne(t *testing.T) {
	game := writtenLadysFavorAsHarness(t)
	require.NoError(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best":5}}`)), "positive first: five dice are kept of five")
	require.ErrorIs(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best":6}}`)), tableplay.ErrBadAnswer, "and six are not")

	game.Rules = tablegame.Rules{Dice: 3, Sides: 3, KeepAtLeast: 1, FaceScores: []int{7, 7, 7}}
	require.NoError(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best":5}}`)), "the stored three dice are not the game's")
	require.NoError(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best_scores":6}}`)), "nor the stored three faces")
	require.NoError(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"faces":[6]}}`)))
	require.ErrorContains(t, tableplay.CheckAnswer(game, []byte(`{"keep":{"best":6}}`)), "and the game has 5")
}

// A VARIED WRITTEN GAME IS PLAYED BY WHAT IT SAYS: three dice, the highest total
// wins, other faces' values, a keep of at least two and two face-turning moves.
// The guards' default keep, the roll, the keep floor and the tellings follow the
// written values: the same seeded hands on the written game and on the dice
// settings that say the same are equal (every draw, step, result, wallet, Door
// payment and view, the saved game aside).
func TestAVariedWrittenGameIsPlayedByWhatItSays(t *testing.T) {
	raw := strings.ReplaceAll(writtenLadysFavorJSON, "palm", "Palm")
	raw = strings.Replace(raw, `"start": 3`, `"start": 9`, 1) // three dice roll more often: room for the harness's turns
	raw = strings.Replace(raw, `"pieces": 5`, `"pieces": 3`, 1)
	raw = strings.Replace(raw, `"holds": 5`, `"holds": 3`, 1)
	raw = strings.Replace(raw, `"lowest": "total"`, `"highest": "total"`, 1)
	raw = strings.Replace(raw, `"atLeast": 1`, `"atLeast": 2`, 1)
	raw = strings.Replace(raw, `"keep", "watch", "Palm"]`, `"keep", "watch", "Palm", "Swap"]`, 1)
	raw = strings.Replace(raw, `"Palm": {"when"`, `"Swap": {"when": [{"place": "cup", "empty": false}], "does": {"turn": "cup", "pick": "any"}, "asks": {"skill": "acrobatics"}},
    "Palm": {"when"`, 1)
	for face, value := range []int{2, 0, 3, 5, 1, 4} {
		old := regexp.MustCompile(`\{"face": ` + strconv.Itoa(face+1) + `, "value": \d+\}`)
		require.Regexp(t, old, raw)
		raw = old.ReplaceAllString(raw, `{"face": `+strconv.Itoa(face+1)+`, "value": `+strconv.Itoa(value)+`}`)
	}
	written, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(raw)})
	require.NoError(t, err)

	asWritten := harnessSettings()
	asWritten.Game, asWritten.Cheats = written, nil
	// What is stored beside the written game disagrees with it (Lady's Favor's own
	// values), so a reader of the stored fields plays another game.
	asWritten.Game.Rules = ladysFavorStored()
	asWritten.Game.Cheats = nil
	asSettings := harnessSettings()
	asSettings.Game.Rules = tablegame.Rules{Dice: 3, Sides: 6, KeepAtLeast: 2, FaceScores: []int{2, 0, 3, 5, 1, 4}, Low: false}
	asSettings.Game.Cheats = []tableplay.Cheat{
		{Name: "Palm", Kind: "turn", Skill: "sleight-of-hand", UsesPerHand: 9},
		{Name: "Swap", Kind: "turn", Skill: "acrobatics"},
	}
	asSettings.Cheats = []string{"Palm", "Swap"}

	for _, seed := range []int{1, 2, 3} {
		was := runSeedKeeping(t, seed, 2, asSettings, 2)
		require.NotEmpty(t, was.Hands, "positive first: seed %d settles a hand", seed)
		now := runSeedKeeping(t, seed, 2, asWritten, 2)
		require.Equal(t, withoutGame(t, was.Views), withoutGame(t, now.Views), "seed %d: every viewer's view", seed)
		was.Views, now.Views = nil, nil
		require.Equal(t, was, now, "seed %d: every draw, step, result, door and wallet", seed)
	}
}

// THE KEEP FLOOR IS THE WRITTEN ONE: a game that keeps at least two refuses a keep
// of one, whatever is stored beside it.
func TestTheKeepFloorIsTheWrittenOne(t *testing.T) {
	raw := strings.Replace(writtenLadysFavorJSON, `"atLeast": 1`, `"atLeast": 2`, 1)
	written, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(raw)})
	require.NoError(t, err)
	written.Rules.KeepAtLeast = 1 // stored wrong, on purpose
	settings := harnessSettings()
	settings.Game, settings.Cheats = written, nil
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
	require.ErrorIs(t, err, tablegame.ErrKeepTooFew, "one die is not enough")
	require.ErrorContains(t, err, "kept 1, need at least 2", "the game keeps at least two, as written")
}

// ladysFavorStored is Lady's Favor's own dice, as the settings of a table that
// plays it would store them.
func ladysFavorStored() tablegame.Rules {
	return tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}
}

// EACH OF A WRITTEN GAME'S FACE-TURNING MOVES IS PLAYED BY ITS NAME, through the
// facts' cheats: Swap and Palm each turn a die under the cup, and a name the game
// does not write is refused. Mutant: factsOf reads the stored cheats (none).
func TestEachOfTwoFaceTurningMovesIsPlayedByItsName(t *testing.T) {
	raw := strings.ReplaceAll(writtenLadysFavorJSON, "palm", "Palm")
	raw = strings.Replace(raw, `"keep", "watch", "Palm"]`, `"keep", "watch", "Palm", "Swap"]`, 1)
	raw = strings.Replace(raw, `"Palm": {"when"`, `"Swap": {"when": [{"place": "cup", "empty": false}], "does": {"turn": "cup", "pick": "any"}, "asks": {"skill": "acrobatics"}},
    "Palm": {"when"`, 1)
	written, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(raw)})
	require.NoError(t, err)
	written.Cheats = nil // stored nothing: the cheats are the written moves
	settings := harnessSettings()
	settings.Game, settings.Cheats = written, nil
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
