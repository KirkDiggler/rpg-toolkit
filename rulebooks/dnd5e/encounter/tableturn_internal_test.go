// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// tableturn_internal_test.go is A CREATURE'S SEAT PLAYED FROM HIS OWN MACHINE
// (rpg-project#1562, ruling 21): the table steps his machine on a table beat,
// the step picks a list, the picked row answers with a move. Small fixtures,
// never the castle.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const ttMoves = "moves"

func ttNumberAtLeast(name string, n int) []When {
	return []When{{Number: &behavior.NumberWhen{Name: name, AtLeast: &n}}}
}

// ttList is a list of moves: with at least two threes showing he keeps the
// threes; otherwise he turns and keeps his best two.
func ttList() []Answer {
	return []Answer{
		{Weight: 1, When: ttNumberAtLeast("showing.3", 2), Move: &behavior.Move{Keep: &behavior.Keep{Faces: []int{3}}}},
		{Weight: 1, When: []When{{Not: &ttNumberAtLeast("showing.3", 2)[0]}},
			Move: &behavior.Move{Turn: "worst", Keep: &behavior.Keep{Best: 2}}},
	}
}

func ttTable() Table {
	return Table{AnswerTime: {{Weight: 1, Hold: true}}, ttMoves: ttList()}
}

// ttRecipe is a creature who answers a roll from the list `moves` and, when a
// hand is dealt, moves to `wary` and answers too.
func ttRecipe(t *testing.T) *machine.Recipe {
	t.Helper()

	return recipe(t, "sober", map[string]machine.State{
		"sober": {Transitions: []machine.Transition{
			{On: TableBeatRolled, Do: []machine.Act{{Pick: ttMoves}}},
			{On: TableBeatDealt, To: "wary", Reason: "a hand is dealt", Do: []machine.Act{{Pick: ttMoves}}},
		}},
		"wary": {Transitions: []machine.Transition{{On: TableBeatRolled, Do: []machine.Act{{Pick: ttMoves}}}}},
	})
}

func ttSetup(t *testing.T, r *machine.Recipe, table Table) *SetupInput {
	t.Helper()
	a := soListener(t, tlA, 2, 1, r, nil)
	a.Behaviors.Instances[0].Instance.Table = table

	return postedSetup(everyoneSeesTheWholeMap{}, a,
		MemberInput{ID: tlBob, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}})
}

func ttHall(t *testing.T, r *machine.Recipe, table Table) *Encounter {
	t.Helper()
	enc, err := NewEncounter(ttSetup(t, r, table))
	require.NoError(t, err)

	return enc
}

func ttTurn(t *testing.T, enc *Encounter, beat machine.Beat, die *slDieCount, numbers map[string]int) *TableTurnOutput {
	t.Helper()
	out, err := enc.TableTurn(&TableTurnInput{Creature: tlA, Beat: beat, Die: die, Numbers: numbers})
	require.NoError(t, err)

	return out
}

// slDieCount counts the rolls asked of it.
type slDieCount struct {
	slDie
	asked int
}

func (d *slDieCount) Roll(ctx context.Context, n int) (int, error) {
	d.asked++

	return d.slDie.Roll(ctx, n)
}

func ttDie() *slDieCount { return &slDieCount{slDie: slDie{face: 1}} }

// THE REASON FOR THE DOOR: his machine answers with a move, and the numbers the
// table hands decide which row.
func TestATableTurnReturnsTheMoveOfTheRowTheNumbersChoose(t *testing.T) {
	enc := ttHall(t, ttRecipe(t), ttTable())

	threes := ttTurn(t, enc, TableBeatRolled, ttDie(), map[string]int{"showing.3": 2})
	require.NotNil(t, threes.Move, "positive first: a row answered")
	require.Empty(t, threes.Why)
	require.Equal(t, &behavior.Move{Keep: &behavior.Keep{Faces: []int{3}}}, threes.Move)

	best := ttTurn(t, enc, TableBeatRolled, ttDie(), map[string]int{"showing.3": 1})
	require.Equal(t, &behavior.Move{Turn: "worst", Keep: &behavior.Keep{Best: 2}}, best.Move,
		"one three showing: the other row, turn then keep")
}

// A returned move is the caller's own copy: changing it changes nothing he holds.
func TestTheMoveReturnedIsACopy(t *testing.T) {
	enc := ttHall(t, ttRecipe(t), ttTable())
	first := ttTurn(t, enc, TableBeatRolled, ttDie(), map[string]int{"showing.3": 2})
	first.Move.Keep.Faces[0] = 9
	again := ttTurn(t, enc, TableBeatRolled, ttDie(), map[string]int{"showing.3": 2})
	require.Equal(t, []int{3}, again.Move.Keep.Faces)
}

// The step that fires changes his state, and the list the NEW state's step
// picks answers the next ask.
func TestADealtBeatMovesHisStateAndAnswers(t *testing.T) {
	enc := ttHall(t, ttRecipe(t), ttTable())
	require.Equal(t, "sober", stateOf(enc, tlA))
	out := ttTurn(t, enc, TableBeatDealt, ttDie(), map[string]int{"showing.3": 0})
	require.NotNil(t, out.Move)
	require.Equal(t, "wary", stateOf(enc, tlA), "the transition fired in the player's move")
	require.NotNil(t, ttTurn(t, enc, TableBeatRolled, ttDie(), map[string]int{"showing.3": 0}).Move, "and he answers from wary")
}

// ASKING TELLS NOBODY: every beat the ask writes is told to no one, no member's
// story grows, and no clock is spent. The widening mutant (a state beat told to
// the roster) fails the audience check here.
func TestAskingATableTurnTellsNobodyAndSpendsNoTime(t *testing.T) {
	enc := ttHall(t, ttRecipe(t), ttTable())
	bobBefore := len(beatsTagged(t, enc, BeatState)) + len(beatsTagged(t, enc, BeatAnswered)) + len(beatsTagged(t, enc, BeatTable))
	before, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	at := enc.clock.ToData().HighWater

	require.NotNil(t, ttTurn(t, enc, TableBeatDealt, ttDie(), map[string]int{"showing.3": 3}).Move)

	after, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	var written []string
	for _, entry := range after.Entries[len(before.Entries):] {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		written = append(written, beat["beat"].(string))
		require.Empty(t, entry.Audience, "%v is told to no one", beat["beat"])
	}
	require.Contains(t, written, BeatState, "positive first: the state beat was written")
	require.Contains(t, written, BeatAnswered, "and the pick")
	require.Contains(t, written, BeatTable, "and the symbols of the list")
	require.Equal(t, bobBefore, len(beatsTagged(t, enc, BeatState))+len(beatsTagged(t, enc, BeatAnswered))+len(beatsTagged(t, enc, BeatTable)),
		"no member's story grew")
	require.Equal(t, at, enc.clock.ToData().HighWater, "no clock was spent")
}

// The record says which row answered, which beat asked, which numbers, and the
// move as written.
func TestTheAnsweredBeatSaysWhatAskedWhichRowAndTheMove(t *testing.T) {
	enc := ttHall(t, ttRecipe(t), ttTable())
	ttTurn(t, enc, TableBeatRolled, ttDie(), map[string]int{"showing.3": 2})
	read, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	var answered map[string]any
	for _, entry := range read.Entries {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == BeatAnswered {
			answered = beat
		}
	}
	require.NotNil(t, answered)
	require.Equal(t, "rolled", answered["asked"])
	require.Equal(t, "move", answered["word"])
	require.Equal(t, ttMoves, answered["list"])
	require.Equal(t, "sober", answered["state"], "the state he was asked in")
	require.Equal(t, float64(0), answered["entry"])
	require.Equal(t, map[string]any{"keep": map[string]any{"faces": []any{float64(3)}}}, answered["move"])
	require.Equal(t, []any{map[string]any{"name": "showing.3", "value": float64(2)}}, answered["numbers"])
}

// No answer is no answer, not an error: nobody listens, or no row applies, and
// the caller decides what that means. The die is not touched.
func TestNoAnswerIsSaidAndConsumesNoDie(t *testing.T) {
	enc := ttHall(t, ttRecipe(t), ttTable())
	die := ttDie()
	require.NotNil(t, ttTurn(t, enc, TableBeatRolled, die, map[string]int{"showing.3": 2}).Move, "positive first")
	used := die.asked

	silent := recipe(t, "deaf", map[string]machine.State{"deaf": {}})
	deaf := ttHall(t, silent, Table{AnswerTime: {{Weight: 1, Hold: true}}})
	out := ttTurn(t, deaf, TableBeatRolled, die, nil)
	require.Nil(t, out.Move)
	require.Equal(t, "no step of its state picks a list on rolled", out.Why)
	require.Equal(t, used, die.asked, "a creature nobody listens for rolls nothing")

	// A list whose rows are all off the table answers nothing.
	gated := Table{AnswerTime: {{Weight: 1, Hold: true}}, ttMoves: {
		{Weight: 1, When: ttNumberAtLeast("showing.3", 9), Move: &behavior.Move{Keep: &behavior.Keep{Best: 1}}}}}
	none := ttHall(t, ttRecipe(t), gated)
	out = ttTurn(t, none, TableBeatRolled, die, map[string]int{"showing.3": 1})
	require.Nil(t, out.Move)
	require.Equal(t, "no row of the list moves applies", out.Why)
	require.Equal(t, used, die.asked, "and an empty candidate set rolls nothing")
}

// A creature with no machine is no answer either.
func TestACreatureWithNoMachineGivesNoAnswer(t *testing.T) {
	enc, err := NewEncounter(postedSetup(everyoneSeesTheWholeMap{},
		MemberInput{ID: tlBob, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}}))
	require.NoError(t, err)
	out, err := enc.TableTurn(&TableTurnInput{Creature: tlBob, Beat: TableBeatDealt, Die: ttDie()})
	require.NoError(t, err)
	require.Nil(t, out.Move)
	require.Equal(t, "the creature has no machine", out.Why)
}

// Each refusal is by its own reason, and a refused ask records nothing.
func TestATableTurnRefusalsAreByTheirReasonAndWriteNothing(t *testing.T) {
	enc := ttHall(t, ttRecipe(t), ttTable())
	require.NotNil(t, ttTurn(t, enc, TableBeatRolled, ttDie(), map[string]int{"showing.3": 2}).Move, "positive first")
	before, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)

	for name, c := range map[string]struct {
		in   *TableTurnInput
		is   error
		want string
	}{
		"nil":       {nil, ErrNilInput, "table turn: "},
		"no die":    {&TableTurnInput{Creature: tlA, Beat: TableBeatRolled}, ErrNilInput, "a die is required"},
		"time beat": {&TableTurnInput{Creature: tlA, Beat: beatTime, Die: ttDie()}, ErrBadAnswer, `this door asks the beats "dealt" and "rolled", and "time" was asked`},
		"no member": {&TableTurnInput{Creature: "nobody", Beat: TableBeatRolled, Die: ttDie()}, ErrNotMember, "is not a member"},
		"blank":     {&TableTurnInput{Creature: tlA, Beat: TableBeatRolled, Die: ttDie(), Numbers: map[string]int{"": 1}}, ErrBadAnswer, "a handed number has no name"},
	} {
		_, err := enc.TableTurn(c.in)
		require.ErrorIs(t, err, c.is, name)
		require.Contains(t, err.Error(), c.want, name)
	}
	after, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	require.Len(t, after.Entries, len(before.Entries), "a refused ask wrote nothing")
}

// Handed numbers are this ask's only: the save holds none.
func TestHandedTableNumbersAreNeverKept(t *testing.T) {
	enc := ttHall(t, ttRecipe(t), ttTable())
	require.Equal(t, []int{3}, ttTurn(t, enc, TableBeatRolled, ttDie(), map[string]int{"showing.3": 2}).Move.Keep.Faces, "positive first")
	require.Equal(t, 2, ttTurn(t, enc, TableBeatRolled, ttDie(), nil).Move.Keep.Best, "the next ask, none handed, does not see them")
	raw, err := json.Marshal(enc.ToData().Members)
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"showing.3":2`)
}

// SAVE AND LOAD: the state he stepped to, and the move words, come back.
func TestATableTurnSurvivesASaveAndLoad(t *testing.T) {
	setup := ttSetup(t, ttRecipe(t), ttTable())
	enc, err := NewEncounter(setup)
	require.NoError(t, err)
	require.NotNil(t, ttTurn(t, enc, TableBeatDealt, ttDie(), nil).Move)

	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var data EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: setup.Capabilities})
	require.NoError(t, err)
	require.Equal(t, "wary", stateOf(loaded, tlA))
	out := ttTurn(t, loaded, TableBeatRolled, ttDie(), map[string]int{"showing.3": 2})
	require.Equal(t, &behavior.Move{Keep: &behavior.Keep{Faces: []int{3}}}, out.Move, "the saved row still moves by words")
	require.Contains(t, string(raw), `"Move":{"Keep":{"Faces":[3]}}`, "the row is saved as words, and only the words it says")
}

// The same die and the same numbers pick the same row, run after run: nothing
// but the caller's die decides between eligible rows.
func TestATableTurnIsDecidedByTheCallersDieAlone(t *testing.T) {
	both := Table{AnswerTime: {{Weight: 1, Hold: true}}, ttMoves: {
		{Weight: 1, Move: &behavior.Move{Keep: &behavior.Keep{Best: 1}}},
		{Weight: 1, Move: &behavior.Move{Keep: &behavior.Keep{Best: 2}}},
	}}
	pick := func(face int) int {
		out, err := ttHall(t, ttRecipe(t), both).TableTurn(&TableTurnInput{Creature: tlA, Beat: TableBeatRolled, Die: slDie{face: face}})
		require.NoError(t, err)

		return out.Move.Keep.Best
	}
	require.Equal(t, 1, pick(1), "a low face: the first row")
	require.Equal(t, 2, pick(200), "a high face: the second")
	require.Equal(t, pick(1), pick(1), "same die, same pick")
}

// THE ENGINE JUDGES WHERE A MOVE MAY STAND, for every host that builds an
// encounter. Each refusal is by its reason, on a fresh build.
func TestAMoveStandsOnlyInAListATableBeatPicks(t *testing.T) {
	build := func(r *machine.Recipe, table Table) error {
		_, err := NewEncounter(ttSetup(t, r, table))

		return err
	}
	require.NoError(t, build(ttRecipe(t), ttTable()), "positive first: a move list picked by a table beat seats")

	// A move in a list nothing table-shaped picks.
	err := build(recipe(t, "s", map[string]machine.State{"s": {Transitions: []machine.Transition{
		{On: beatTime, Do: []machine.Act{{Pick: ttMoves}}}}}}), ttTable())
	require.ErrorIs(t, err, ErrBadAnswer)
	require.Contains(t, err.Error(), "`move` is what a creature does at a table game, and only a list a `dealt` or `rolled` step picks holds one")

	// A list a table beat picks that holds something else.
	err = build(ttRecipe(t), Table{AnswerTime: {{Weight: 1, Hold: true}}, ttMoves: {{Weight: 1, Hold: true}}})
	require.ErrorIs(t, err, ErrBadAnswer)
	require.Contains(t, err.Error(), "takes only `move`, not \"hold\"")

	// A move row that also says a line.
	err = build(ttRecipe(t), Table{AnswerTime: {{Weight: 1, Hold: true}}, ttMoves: {
		{Weight: 1, Say: "hm", Move: &behavior.Move{Keep: &behavior.Keep{Best: 1}}}}})
	require.ErrorIs(t, err, ErrBadAnswer)
	require.Contains(t, err.Error(), "a table move says no line")

	// A list picked by a table beat and by `time`.
	both := recipe(t, "s", map[string]machine.State{"s": {Transitions: []machine.Transition{
		{On: TableBeatRolled, Do: []machine.Act{{Pick: ttMoves}}},
		{On: beatTime, Do: []machine.Act{{Pick: ttMoves}}}}}})
	err = build(both, ttTable())
	require.ErrorIs(t, err, ErrBadAnswer)
	require.Contains(t, err.Error(), "picked by a table beat and by another beat")

	// A bad move: judged by mind/behavior.
	err = build(ttRecipe(t), Table{AnswerTime: {{Weight: 1, Hold: true}}, ttMoves: {
		{Weight: 1, Move: &behavior.Move{Keep: &behavior.Keep{Best: 1, BestScores: 1}}}}})
	require.ErrorIs(t, err, behavior.ErrBadMove)
}
