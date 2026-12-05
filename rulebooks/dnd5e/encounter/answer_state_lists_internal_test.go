// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// answer_state_lists_internal_test.go is A STATE NAMES THE LIST A GAME ASKS
// ANSWERS FROM (ruling 20 on rpg-project#851): asked at a table, a creature
// answers from the list its routine's CURRENT state names; a state that names
// none answers from the routine's own list of the ask, as before. Small
// fixtures, never the castle.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// slDie rolls the one face it was given, for every die.
type slDie struct{ face int }

func (d slDie) Roll(context.Context, int) (int, error) { return d.face, nil }
func (d slDie) RollN(_ context.Context, count, _ int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		out[i] = d.face
	}
	return out, nil
}

const slDrunk = "drunk"

// slLists is a routine's lists: the table's own, and the two a state may name.
func slLists() Table {
	return Table{
		AnswerTime:  {{Weight: 1, Hold: true}},
		AnswerTable: {{Weight: 1, Play: "own-table"}},
		"steady":    {{Weight: 1, Play: "careful"}},
		"wild":      {{Weight: 3, Play: "reckless"}, {Weight: 2, Play: "only-threes"}, {Weight: 1, Play: "best-two"}},
	}
}

// slGambler is a routine sober -> drunk on being told `told`, each state naming
// the list it answers the table from (a name may be left empty for none).
func slGambler(t *testing.T, sober, drunk string) *machine.Recipe {
	t.Helper()
	answers := func(list string) map[string]string {
		if list == "" {
			return nil
		}

		return map[string]string{string(AnswerTable): list}
	}

	return recipe(t, "sober", map[string]machine.State{
		"sober": {Answers: answers(sober), Transitions: []machine.Transition{{On: twBeat(twTold), To: slDrunk, Reason: "he has had a drink"}}},
		slDrunk: {Answers: answers(drunk)},
	})
}

// slHall is the posted hall with a gambler (guard A, carrying the line that
// tells `told`) beside alice and guard B.
func slHall(t *testing.T, r *machine.Recipe, table Table) *Encounter {
	t.Helper()
	enc, err := NewEncounter(slHallSetup(t, r, table))
	require.NoError(t, err)

	return enc
}

// slHallSetup is [slHall]'s setup, so a test may load a save against the same
// capabilities.
func slHallSetup(t *testing.T, r *machine.Recipe, table Table) *SetupInput {
	t.Helper()
	a := soListener(t, tlA, 2, 1, r, nil)
	a.Behaviors.Instances[0].Instance.Table = table
	a.Options = []Option{twTells("pour", twTold, "", "")}
	b := soListener(t, tlB, 4, 2, r, nil)
	b.Behaviors.Instances[0].Instance.Table = table

	return postedSetup(everyoneSeesTheWholeMap{}, a, b,
		MemberInput{ID: tlBob, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}})
}

func slAsk(t *testing.T, enc *Encounter, face int) string {
	t.Helper()
	out, err := enc.AnswerNow(&AnswerNowInput{Creature: tlA, Key: AnswerTable, Die: slDie{face: face}})
	require.NoError(t, err)

	return out.Value
}

// slRecord is every record beat of a kind, in order.
func slRecord(t *testing.T, enc *Encounter, kind string) []map[string]any {
	t.Helper()
	read, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	var out []map[string]any
	for _, entry := range read.Entries {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == kind {
			out = append(out, beat)
		}
	}

	return out
}

// THE REASON FOR THE SLICE, end to end through a told topic: the drink is a
// line that TELLS the gambler a topic, which wakes his machine at once, inside
// the one Speak, so his state is drunk before his next ask.
func TestAGamblerChangesHisListWhenToldThroughALine(t *testing.T) {
	enc := slHall(t, slGambler(t, "steady", "wild"), slLists())

	require.Equal(t, "careful", slAsk(t, enc, 1), "positive first: sober, he answers from steady")
	require.Equal(t, "sober", stateOf(enc, tlA))
	sober := slRecord(t, enc, BeatAnswered)
	require.Len(t, sober, 1)
	require.Equal(t, "steady", sober[0]["list"])
	require.Equal(t, "sober", sober[0]["state"])
	require.Equal(t, "policy", sober[0]["routine"])

	twSaysPlain(t, enc, tlA, "pour")
	require.Equal(t, slDrunk, stateOf(enc, tlA), "the telling moved his state inside the same Speak")
	var entered bool
	for _, b := range slRecord(t, enc, BeatState) {
		entered = entered || (b["member"] == string(tlA) && b["to"] == slDrunk)
	}
	require.True(t, entered, "and the record holds the state beat")

	require.Equal(t, "reckless", slAsk(t, enc, 1), "drunk, he answers from wild: the first row")
	require.Equal(t, "best-two", slAsk(t, enc, 600), "and the same creature at the last row of that list")
	answered := slRecord(t, enc, BeatAnswered)
	last := answered[len(answered)-1]
	require.Equal(t, slDrunk, last["state"])
	require.Equal(t, "wild", last["list"])
	require.Equal(t, "policy", last["routine"])
	require.Equal(t, float64(2), last["entry"], "the row within the list the table beat describes")
	require.Equal(t, float64(0), last["from"], "the list starts at the first joined row")

	tables := slRecord(t, enc, BeatTable)
	lastTable := tables[len(tables)-1]
	require.Len(t, lastTable["rows"], 3, "the table beat describes the rows of wild")
	require.Len(t, lastTable["lists"], 1)
}

// A state that names no list answers from the routine's own list of the ask:
// the walk site's shape, which no table beat or answer says anything new about.
func TestAStateThatNamesNoListAnswersFromTheTableAsBefore(t *testing.T) {
	plain := slLists()
	delete(plain, "steady") // no state names these: the table's rules refuse a `play` row in a list nobody asks
	delete(plain, "wild")
	enc := slHall(t, slGambler(t, "", ""), plain)
	require.Equal(t, "own-table", slAsk(t, enc, 1))
	twSaysPlain(t, enc, tlA, "pour")
	require.Equal(t, slDrunk, stateOf(enc, tlA), "precondition: the machine moved")
	require.Equal(t, "own-table", slAsk(t, enc, 1), "still the table's list in the new state")

	for _, table := range slRecord(t, enc, BeatTable) {
		require.NotContains(t, table, "lists", "a creature whose states name none writes the table beat it always wrote")
	}
	for _, answered := range slRecord(t, enc, BeatAnswered) {
		if answered["key"] != "table" {
			continue // the line he was told is a spoken answer, which names no list
		}
		require.Equal(t, "table", answered["list"])
		require.Equal(t, "policy", answered["routine"])
	}
}

// A creature may be bound to several routines: each has its own state, and the
// rows are joined in bind order, each by its own routine's current state.
func TestSeveralRoutinesJoinTheListsTheirOwnStatesName(t *testing.T) {
	second := recipe(t, "idle", map[string]machine.State{"idle": {}})
	table := slLists()
	a := soListener(t, tlA, 2, 1, slGambler(t, "steady", "wild"), nil)
	a.Behaviors.Instances[0].Instance.Table = table
	a.Behaviors.Instances = append(a.Behaviors.Instances, BoundBehavior{Instance: behavior.InstanceSpec{
		ID: "second", Recipe: *second, Table: Table{AnswerTable: {{Weight: 1, Play: "second-row"}}},
	}})
	a.Options = []Option{twTells("pour", twTold, "", "")}
	enc, err := NewEncounter(postedSetup(everyoneSeesTheWholeMap{}, a,
		MemberInput{ID: tlBob, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}}))
	require.NoError(t, err)

	// sober: steady (1 row) then second's own table (1 row): face 600 is the second routine's row.
	require.Equal(t, "careful", slAsk(t, enc, 1))
	require.Equal(t, "second-row", slAsk(t, enc, 150))
	answered := slRecord(t, enc, BeatAnswered)
	last := answered[len(answered)-1]
	require.Equal(t, "second", last["routine"])
	require.Equal(t, "table", last["list"], "the second routine names none: its own list")
	require.Equal(t, float64(1), last["from"], "its run starts after the first routine's")
	require.Equal(t, float64(1), last["entry"], "the joined index the table beat describes")

	twSaysPlain(t, enc, tlA, "pour")
	require.Equal(t, "second-row", slAsk(t, enc, 650), "drunk, the first routine answers from wild (6 weights) and the second is last")
	answered = slRecord(t, enc, BeatAnswered)
	last = answered[len(answered)-1]
	require.Equal(t, "second", last["routine"])
	require.Equal(t, float64(3), last["from"], "wild has three rows before it")
}

// A state naming a list the routine lacks is refused by the engine, with its
// reason, on a fresh construction; a state naming a list it has is not.
func TestAStateNamingAListTheRoutineLacksIsRefused(t *testing.T) {
	setup := func(list string) error {
		a := soListener(t, tlA, 2, 1, slGambler(t, list, ""), nil)
		table := slLists()
		delete(table, "wild") // no state names it here, and a `play` row outside the table's lists is refused
		a.Behaviors.Instances[0].Instance.Table = table
		_, err := NewEncounter(postedSetup(everyoneSeesTheWholeMap{}, a,
			MemberInput{ID: tlBob, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}}))

		return err
	}
	require.NoError(t, setup("steady"), "positive first: a list the routine has")
	err := setup("nowhere")
	require.ErrorIs(t, err, ErrInvalidData)
	require.Contains(t, err.Error(), `state "sober" answers "table" from the list "nowhere", and the routine has no such list`)
}

// What the asking does not do: it tells nobody and moves no state.
func TestAskingFromAStatesListMovesNoState(t *testing.T) {
	enc := slHall(t, slGambler(t, "steady", "wild"), slLists())
	for range 3 {
		slAsk(t, enc, 1)
	}
	require.Equal(t, "sober", stateOf(enc, tlA))
	require.Len(t, beatsTagged(t, enc, BeatState), 0, "no state beat from asking")
	require.Empty(t, beatsTagged(t, enc, BeatAnswered), "and no member's story holds an answered beat")
}

// A creature told the topic and saved, loaded: his state, and the list it names,
// come back, and he answers from it.
func TestAGamblersStateAndListSurviveASaveAndLoad(t *testing.T) {
	setup := slHallSetup(t, slGambler(t, "steady", "wild"), slLists())
	enc, err := NewEncounter(setup)
	require.NoError(t, err)
	twSaysPlain(t, enc, tlA, "pour")
	require.Equal(t, "reckless", slAsk(t, enc, 1), "precondition: drunk, from wild")

	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var data EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: setup.Capabilities})
	require.NoError(t, err)
	require.Equal(t, slDrunk, stateOf(loaded, tlA))
	require.Equal(t, "reckless", slAsk(t, loaded, 1), "he answers from the list his saved state names")
	require.Equal(t, "careful", slAsk(t, slHall(t, slGambler(t, "steady", "wild"), slLists()), 1), "and a fresh one is still sober")
}

// A saved copy of a routine shares no map with the live one: changing the
// answers of the copy ToData hands back changes nothing the creature answers.
func TestASavedCopyOfAStatesAnswersIsItsOwn(t *testing.T) {
	enc := slHall(t, slGambler(t, "steady", "wild"), slLists())
	require.Equal(t, "careful", slAsk(t, enc, 1), "positive first")

	data := enc.ToData()
	var changed bool
	for i := range data.Members {
		if MemberID(data.Members[i].ID) != tlA || data.Members[i].Behaviors == nil {
			continue
		}
		for _, bound := range data.Members[i].Behaviors.Instances {
			for _, st := range bound.Instance.Recipe.States {
				for key := range st.Answers {
					st.Answers[key] = "wild"
					changed = true
				}
			}
		}
	}
	require.True(t, changed, "precondition: the copy carries the answers")
	require.Equal(t, "careful", slAsk(t, enc, 1), "the live routine still answers from steady")
}

// A list a state names holds `play` rows and nothing else, judged by the
// engine itself for every host that builds an encounter (not only the site).
func TestANamedListHoldingAWordThatIsNotPlayIsRefusedByTheEngine(t *testing.T) {
	build := func(wild []Answer) error {
		table := slLists()
		table["wild"] = wild
		a := soListener(t, tlA, 2, 1, slGambler(t, "steady", "wild"), nil)
		a.Behaviors.Instances[0].Instance.Table = table
		b := soListener(t, tlB, 4, 2, slGambler(t, "steady", "wild"), nil)
		b.Behaviors.Instances[0].Instance.Table = table
		_, err := NewEncounter(postedSetup(everyoneSeesTheWholeMap{}, a, b,
			MemberInput{ID: tlBob, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}}))

		return err
	}
	require.NoError(t, build([]Answer{{Weight: 1, Play: "reckless"}}), "positive first: a named list of play rows compiles")

	err := build([]Answer{{Weight: 1, Hold: true}})
	require.ErrorIs(t, err, ErrBadAnswer)
	require.Contains(t, err.Error(), `the list "wild", which a state answers the table from`)
	require.Contains(t, err.Error(), "takes only `play`", "and the table's own sentence follows")
}

// A state's list that holds no row says which list, rather than blaming the
// table key.
func TestAStatesEmptyListIsNamedInTheReason(t *testing.T) {
	table := slLists()
	table["wild"] = nil
	enc := slHall(t, slGambler(t, "steady", "wild"), table)
	_, err := enc.AnswerNow(&AnswerNowInput{Creature: tlA, Key: AnswerTable, Die: slDie{face: 1}})
	require.NoError(t, err, "positive first: sober answers from steady")

	twSaysPlain(t, enc, tlA, "pour")
	_, err = enc.AnswerNow(&AnswerNowInput{Creature: tlA, Key: AnswerTable, Die: slDie{face: 1}})
	require.ErrorIs(t, err, ErrNoAnswer)
	require.Contains(t, err.Error(), `in the state "drunk" of "policy", answers "table" from the list "wild", which holds no row`)
}
