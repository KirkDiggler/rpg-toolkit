// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S27c (rpg-project#1717): a guard's own machine picks his move at a game with no
// pieces. Every name and number is a PLACEHOLDER OF OURS: liar's toast with its
// moves `drink` and `bluff`, the lists `steady-go` and `drunk-go`.

// writtenToastBody is liar's toast as the spelling page writes it: the contest,
// but a seat chooses between a drink and a bluff, the bluff once a hand.
const writtenToastBody = `    name: The site's own toast (placeholder)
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
            - round: { moves: [drink, bluff] }
      - settle: { from: kitty }
    moves:
      drink:
        onYourTurn: true
        asks: { save: constitution }
        sets: drinks
        outBelow: dc
      bluff:
        onYourTurn: true
        oncePerHand: true
        asks: { save: charisma }
        sets: drinks
        outBelow: dc
    on:
      - { moment: ask_failed, move: drink, to: the_player, give: { status: tipsy } }
      - { moment: ask_failed, move: bluff, to: the_player, give: { status: tipsy } }
    winner: { highest: total }
    tie: split
`

// drinkerRoutines is a guard whose machine, on his go, makes a drink the first time
// and a bluff after: the state is the machine's, the move is its row's.
const drinkerRoutines = `  drinker:
    recipe:
      ref: site:behaviors:drinker
      initial: steady
      states:
        steady:
          transitions:
            - on: table-turn
              to: drunk
              reason: his first go is made
              do:
                - pick: steady-go
        drunk:
          transitions:
            - on: table-turn
              do:
                - pick: drunk-go
    table:
      steady-go:
        from: table
        rows:
          - { make: { drink: {} } }
      drunk-go:
        from: table
        rows:
          - { make: { bluff: {} } }
`

// pickingRoutines is a guard whose machine picks the one list on the moment given,
// the row given.
func pickingRoutines(moment, row string) string {
	return "  picker:\n    recipe:\n      ref: site:behaviors:picker\n      initial: calm\n" +
		"      states:\n        calm:\n          transitions:\n            - on: " + moment + "\n              do:\n                - pick: go\n" +
		"    table:\n      go:\n        from: table\n        rows:\n          - " + row + "\n"
}

// machinedPairs is the table site with the written game's body, the routines and
// guard-1 bound to the routine named; the guards' purses stay as the site has them.
func machinedPairs(gameBody, routines, id string) []string {
	return []string{
		worldAt, goodTipsy,
		"games:\n  ladys-favor:", "behaviorDefinitions:\n" + routines + "games:\n  ladys-favor:",
		ladysFavorBody, gameBody,
		guard1Own, guard1Own + "        behaviors: [ { id: " + id + ", use: " + id + " } ]\n",
	}
}

func loadPairs(t *testing.T, pairs []string) error {
	t.Helper()
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(tableSiteText(t, pairs...)), SendersFor: session.SendersFor})

	return err
}

// machinedScene launches the site with the session's driver, alice and bob sit.
func machinedScene(t *testing.T, pairs []string) *tableScene {
	t.Helper()
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{},
		now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC), driver: session.Driver(), machined: true}
	people := []string{"alice", "bob", "carol"}
	sheets := make([]*character.Data, 0, len(people))
	for _, id := range people {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(1000)
		sheets = append(sheets, sheet)
	}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(tableSiteText(t, pairs...)), SendersFor: session.SendersFor})
	require.NoError(t, err, "the site loads with the table's senders")
	_, err = hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: withWorld(&compiled, tableWorld(t, pairs...)), Party: people,
	})
	require.NoError(t, err)

	return s
}

func savedMovesOf(steps []tableplay.Step, seat string) []string {
	var out []string
	for _, st := range steps {
		if st.Kind == tableplay.StepSaved && st.Seat == seat {
			out = append(out, st.Move)
		}
	}

	return out
}

// THE MACHINE CHOOSES: through the real session, a guard at liar's toast whose
// machine, on `table-turn`, makes a drink first and a bluff after; the bluff is once
// a hand, so his third go is skipped, the default played. One save a go.
func TestAGuardAtAGameWithNoPiecesPlaysTheMoveHisMachinePicks(t *testing.T) {
	s := machinedScene(t, machinedPairs(writtenToastBody, drinkerRoutines, "drinker"))
	passing := make([]int, 60)
	for i := range passing {
		passing[i] = 15
	}
	s.script(passing...)
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the toast is dealt")
	s.playTheTableOn()
	for round := 0; round < 3; round++ {
		for _, who := range []string{"alice", "bob"} {
			if _, err := s.play(who, contestMove, passing...); err != nil {
				break
			}
		}
	}
	steps := recordSteps(t, s)
	assert.Equal(t, []string{"drink", "bluff", "drink"}, savedMovesOf(steps, "guard-1")[:3], "his machine chose: a drink, then the bluff, then (the bluff used) the default")
	assert.Equal(t, []string{"drink", "drink", "drink"}, savedMovesOf(steps, "guard-2")[:3], "a guard with no machine plays the default")
}

// FIVE REFUSALS AT LOAD, each by name.
func TestTheSiteCheckRefusesWhatTheTableCannotCarryOut(t *testing.T) {
	require.NoError(t, loadPairs(t, machinedPairs(writtenToastBody, pickingRoutines("table-turn", "{ make: { drink: {} } }"), "picker")),
		"positive first: a step that picks on table-turn loads for a guard at a game with no pieces")

	for name, tc := range map[string]struct {
		pairs []string
		says  []string
	}{
		"a pick on table-turn for a guard at a game of pieces": {
			pairs: []string{
				"games:\n  ladys-favor:", "behaviorDefinitions:\n" + pickingRoutines("table-turn", "{ keep: { best: 1 } }") + "games:\n  ladys-favor:",
				guard1Own, guard1Own + "        behaviors: [ { id: picker, use: picker } ]\n",
			},
			says: []string{`the moment "table-turn" does not pick for guard-1`, "game of pieces", "tells the turn without asking"},
		},
		"a pick on dealt for a guard at a game with no pieces": {
			pairs: machinedPairs(writtenToastBody, pickingRoutines("dealt", "{ make: { drink: {} } }"), "picker"),
			says:  []string{`the moment "dealt" does not pick for guard-1`, "a game with no pieces", "table-turn"},
		},
		"a pick on rolled for a guard at a game with no pieces": {
			pairs: machinedPairs(writtenToastBody, pickingRoutines("rolled", "{ make: { drink: {} } }"), "picker"),
			says:  []string{`the moment "rolled" does not pick for guard-1`, "a game with no pieces", "table-turn"},
		},
		"a make of a move the game lacks": {
			pairs: machinedPairs(writtenToastBody, pickingRoutines("table-turn", "{ make: { sing: {} } }"), "picker"),
			says:  []string{`"sing"`, "has no such move to make", "drink, bluff"},
		},
		"a make of a move not made on a turn": {
			pairs: machinedPairs(strings.Replace(writtenToastBody, "      bluff:\n        onYourTurn: true\n", "      bluff:\n", 1), pickingRoutines("table-turn", "{ make: { bluff: {} } }"), "picker"),
			says:  []string{"`make` bluff is not a move a row can make", "not made on a turn"},
		},
		"a watch row for a guard at a game with no pieces": {
			pairs: machinedPairs(writtenToastBody, pickingRoutines("table-turn", "{ watch: true }"), "picker"),
			says:  []string{"no pieces", "a game with no pieces has no watch"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := loadPairs(t, tc.pairs)
			require.Error(t, err)
			for _, want := range tc.says {
				assert.Contains(t, err.Error(), want)
			}
		})
	}
}

// A LIVE SAVED RUN IS JUDGED AGAIN WHEN IT LOADS: a seat whose machine already picks
// on a moment the table now refuses for his game does not load. The saved run here is a
// guard of pieces whose machine picks on `rolled` (a legal site), then his table's game
// is swapped for one with no pieces, as a run saved before the hook would hold it; the
// reload names the creature and the moment.
func TestARunWhoseGuardPicksOnAMomentHisGameNeverTellsFailsToLoadByName(t *testing.T) {
	s := machineScene(t, sendersGambler("          - { keep: { faces: [3] } }\n"), "gambler", "")
	s.script(3, 3, 5, 1, 6, 1)
	require.NoError(t, s.deal(), "positive first: the guard of pieces plays by his row")

	s.sess.byID["sess"].Tables[0].Settings.Game = gameFor(t, contestSeats{})
	s.manager()
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.Error(t, err)
	assert.ErrorContains(t, err, "invalid encounter data")
	assert.ErrorContains(t, err, "member cannot be seated", "the seat is refused by name, as a site's own is")
	assert.ErrorContains(t, err, `the moment "rolled" does not pick for guard-1`)
	assert.ErrorContains(t, err, "a game with no pieces")
}

// THE REFUSAL SAYS WHO: at a site with a table of pieces and a table with none, a watch
// row is judged for the creature, by where he sits. The names are placeholders of ours.
func TestAWatchRowIsRefusedNamingTheCreatureWhoSitsOnlyAtGamesWithNoPieces(t *testing.T) {
	dice, err := dungeonspec.Load([]byte(tableSiteText(t)))
	require.NoError(t, err)
	bare, err := dungeonspec.Load([]byte(tableSiteText(t,
		worldAt, goodTipsy, ladysFavorBody, writtenToastBody)))
	require.NoError(t, err)
	require.NotEmpty(t, dice.GameTables)
	require.NotEmpty(t, bare.GameTables)
	tables := append([]dungeonspec.CompiledGameTable{}, dice.GameTables...)
	other := bare.GameTables[0]
	other.ID = "toast-table"
	other.Seats = []dungeonspec.CompiledTableSeat{{Member: "toast-guard", Purse: "3 gp"}}
	tables = append(tables, other)
	senders, err := session.SendersFor(tables)
	require.NoError(t, err)
	require.Len(t, senders, 1)
	check := func(creature string) error {
		return senders[0].CheckRow(&encounter.CheckRowInput{
			Key: "hand", Creature: encounter.MemberID(creature), Row: &behavior.Answer{Weight: 1, Host: json.RawMessage(`{"watch":true}`)},
		})
	}
	require.NoError(t, check("guard-1"), "positive first: a guard of pieces may watch")
	err = check("toast-guard")
	require.ErrorIs(t, err, encounter.ErrBadAnswer)
	assert.ErrorContains(t, err, "toast-guard sits only at games with no pieces")
	assert.ErrorContains(t, err, "a game with no pieces has no watch")
}
