// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A GUARD WHO DECIDES BY THE FIRST ROW THAT HOLDS (rpg-project#1717), through the
// real session. A list of rows says `select: first` and the guard's machine
// makes the first row, in written order, whose condition holds: no die.
//
// Every name and number here is a PLACEHOLDER OF OURS: the game's moves `drink`
// and `second`, the status `tipsy`, the score `dc` (12, rising by 1), the lists
// `steady-go` and `drunk-go`, the routine `drinker`.

// firstDice is the test's dice, and what tells a pick's roll from a save's.
//
// A SAVE is rolled on a d20. A PICK, the weighted draw of a list that rolls, is
// rolled on a die of 100 a row that holds (the record of the draw says "of":
// 100, or 200 for two rows). So the dice know them apart by the size asked:
//   - a d20 is a save: it hands out the next of `saves`, then 20s;
//   - any other size is a pick (the saves here are strictly d20): it hands out `pick` (clamped to the die:
//     1 lands on the first row, a big number on the last) and, when `noPick` is
//     set, it FAILS THE TEST (and the roll), because under `select: first`
//     nobody may ask for it.
type firstDice struct {
	t      *testing.T
	saves  []int // the d20s to hand out first, in order; 20 after them
	pick   int   // the face of every d100
	noPick bool  // asking for a d100 fails the test
	sizes  []int // every size asked since the last mark
}

var errPickDieAsked = errors.New("the pick's die was asked under select: first")

func (d *firstDice) Roll(_ context.Context, size int) (int, error) {
	d.sizes = append(d.sizes, size)
	if size != 20 {
		if d.noPick {
			d.t.Errorf("the pick's die (a d%d) was asked of a list that says select: first", size)

			return 0, errPickDieAsked
		}

		return onTheDie(d.pick, size), nil
	}
	if len(d.saves) > 0 {
		face := d.saves[0]
		d.saves = d.saves[1:]

		return onTheDie(face, size), nil
	}

	return onTheDie(20, size), nil
}

func (d *firstDice) RollN(ctx context.Context, count, size int) ([]int, error) {
	out := make([]int, 0, count)
	for i := 0; i < count; i++ {
		face, err := d.Roll(ctx, size)
		if err != nil {
			return nil, err
		}
		out = append(out, face)
	}

	return out, nil
}

func (d *firstDice) asked(size int) int {
	n := 0
	for _, got := range d.sizes {
		if got == size || size == 100 && got != 20 {
			n++
		}
	}

	return n
}

// withDice restarts the scene's manager over the same stores, handed these dice.
func (s *tableScene) withDice(d *firstDice) {
	s.t.Helper()
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: s.statusesLive,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: d,
		TurnDriver: s.turnDriver(), Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(s.t, err)
}

// selectBody is the game: no pieces, two moves on a turn that each ask a save,
// the bar `dc` at 12 and rising by 1 a pass, a failed ask gives `tipsy`, and
// `second` once a hand. Liar's toast's body with its second move renamed.
var selectBody = strings.ReplaceAll(writtenToastBody, "bluff", "second")

// selectRoutines is the guard's machine as the story writes it.
const selectRoutines = `  drinker:
    recipe:
      ref: site:behaviors:drinker
      initial: steady
      states:
        steady:
          transitions:
            - { on: "status_given:tipsy", to: drunk }
            - { on: table-turn, do: [ { pick: steady-go } ] }
        drunk:
          transitions:
            - { on: table-turn, do: [ { pick: drunk-go } ] }
    table:
      steady-go: { from: table, rows: [ { make: { drink: {} } } ] }
      drunk-go:
        from: table
        select: first
        rows:
          - { when: [{ number: { name: dc, at_least: 14 } }], make: { second: {} } }
          - { make: { drink: {} } }
`

// theControl is the same routine with `select: first` taken out: the list is
// drawn by weight again.
var theControl = strings.Replace(selectRoutines, "        select: first\n", "", 1)

// goOf is one go of the guard: the bar when he saved, and the move he saved.
type goOf struct {
	dc   int
	move string
}

type selectRun struct {
	s     *tableScene
	dice  *firstDice
	hand1 []goOf
	hand2 []goOf
	// hand2Sizes is every die asked from the second hand's deal on.
	hand2Sizes []int
	// stateAfterHand1 is the guard's machine when the first hand is over.
	stateAfterHand1 string
	// hand1Picks is how many pick dice were asked in the first hand, while he was steady.
	hand1Picks int
}

// playSelect plays two hands at the toast with guard-1 on the routines given.
//
// Hand one: guard-1 is steady and drinks; his save fails (the d20 is 1), so he
// is given Tipsy and his machine turns to drunk. The others fail on in turn and
// the hand ends. Hand two: every save passes; he is drunk and the bar rises
// 12, 13, 14, 15. `pick` is the face of every d100 and `noPick` fails the test
// on one in the second hand. reloadAt, when above 0, restarts the manager
// after that many rounds of the second hand.
func playSelect(t *testing.T, routines string, pick int, noPick bool, reloadAt int) *selectRun {
	t.Helper()
	s := machinedScene(t, machinedPairs(selectBody, routines, "drinker"))
	// guard-1's save fails; alice's and bob's second-round saves fail. The d20s
	// in order: guard-1, guard-2, alice, bob, guard-2, alice, bob.
	d := &firstDice{t: t, pick: pick, saves: []int{1, 20, 20, 20, 20, 1, 1}}
	s.withDice(d)
	require.Equal(t, "steady", s.guardState("guard-1"), "positive first: he starts steady")

	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the toast is dealt")
	s.playTheTableOn()
	for _, round := range []struct {
		who string
	}{{"alice"}, {"bob"}, {"alice"}, {"bob"}} {
		_, err := s.play(round.who, contestMove)
		require.NoError(t, err)
	}
	require.Nil(t, mustView(t, s.sitting()).Hand, "the first hand is over")
	run := &selectRun{s: s, dice: d, stateAfterHand1: s.guardState("guard-1")}
	run.hand1 = goesOf(t, s, "guard-1")
	run.hand1Picks = d.asked(100)

	// THE SECOND HAND: nothing fails; from here a d100 is a failure when asked.
	d.noPick = noPick
	d.mark()
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	s.playTheTableOn()
	for round := 0; round < 4; round++ {
		if reloadAt > 0 && round == reloadAt {
			s.withDice(d)
			require.Equal(t, "drunk", s.guardState("guard-1"), "saved mid-hand, he reloads drunk")
		}
		for _, who := range []string{"alice", "bob"} {
			if _, err := s.play(who, contestMove); err != nil {
				break
			}
		}
	}
	run.hand2Sizes = append([]int{}, d.sizes...)
	run.hand2 = goesOf(t, s, "guard-1")[len(run.hand1):]

	return run
}

func (d *firstDice) mark() { d.sizes = nil }

// goesOf is every save guard-1 has made, with the bar at the time.
func goesOf(t *testing.T, s *tableScene, seat string) []goOf {
	t.Helper()
	var out []goOf
	for _, step := range recordStepsOf(t, s, tableplay.StepSaved) {
		if step.Seat != seat {
			continue
		}
		dc := -1
		for _, sc := range step.View.Scores {
			if sc.Name == "dc" {
				dc = sc.Value
			}
		}
		out = append(out, goOf{dc: dc, move: step.Move})
	}

	return out
}

// answeredBy is the record's answered beats of the guard's list, oldest first,
// decoded loosely so a missing key is a missing key.
func answeredBy(t *testing.T, s *tableScene, list string) []map[string]interface{} {
	t.Helper()
	out, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	var beats []map[string]interface{}
	for _, ev := range out.Events {
		if ev.Beat != encounter.BeatAnswered {
			continue
		}
		var body map[string]interface{}
		require.NoError(t, json.Unmarshal(ev.Fields, &body))
		if body["list"] == list {
			beats = append(beats, body)
		}
	}

	return beats
}

// THE ACCEPTANCE: while he is steady he drinks; given Tipsy his machine is in
// drunk; there he drinks at 12 and 13 and makes `second` at 14; his next go that
// hand `second` is spent, so the record says it was skipped and the default was
// played. THE DICE FAIL THE TEST if the pick's die is asked in the second hand.
func TestAGuardWhoseListSaysFirstMakesTheFirstRowThatHoldsThroughTheSession(t *testing.T) {
	run := playSelect(t, selectRoutines, 100, true, 0)

	assert.Equal(t, []goOf{{12, "drink"}}, run.hand1, "while steady he drinks")
	assert.Equal(t, "drunk", run.stateAfterHand1, "given Tipsy, his machine is in drunk")
	assert.Equal(t, []goOf{{12, "drink"}, {13, "drink"}, {14, "second"}, {15, "drink"}}, run.hand2,
		"drunk, he drinks at 12 and 13, makes second at 14, and at 15 (second spent) plays the default")

	// THE SKIP IS RECORDED: the default is played and the record says why.
	var skipped []string
	for _, step := range recordStepsOf(t, run.s, tableplay.StepMoved) {
		if step.Seat == "guard-1" {
			skipped = append(skipped, strings.Join(step.Detail, " "))
		}
	}
	require.Len(t, skipped, 1, "one skip, his, at 15")
	assert.Contains(t, skipped[0], "skipped second")
	assert.Contains(t, skipped[0], "played the default: drink")

	// THE DICE: the pick's die (d100) was asked while he was steady (positive:
	// the detector sees it), and not once in the second hand, where saves were.
	assert.Positive(t, run.hand1Picks, "positive first: while he was steady his list rolled, and the dice saw the pick")
	assert.Zero(t, countOf(run.hand2Sizes, 100), "no d100 in the second hand: first did the choosing")
	assert.Positive(t, countOf(run.hand2Sizes, 20), "positive first: the second hand's saves were d20s")

	// THE RECORD OF THE PICK says `method: first` and carries no die.
	drunk := answeredBy(t, run.s, "drunk-go")
	require.Len(t, drunk, 4, "one pick a go")
	for _, beat := range drunk {
		assert.Equal(t, "first", beat["method"])
		assert.NotContains(t, beat, "roll", "no die: no roll")
		assert.NotContains(t, beat, "of")
	}
	steady := answeredBy(t, run.s, "steady-go")
	require.Len(t, steady, 1)
	assert.NotContains(t, steady[0], "method", "a list that rolled is the beat it always was")
	assert.Equal(t, float64(100), steady[0]["of"], "and says it rolled a d100")
}

// THE CONTROL: the same site with `select: first` taken out and the pick's die
// scripted to land on the second row (a face past the end clamps to the last row). At 14 both rows hold, the
// draw lands on the second, and he drinks. Without this the test above proves nothing: it is
// `first`, and not luck, that made `second`.
func TestTheSameSiteWithoutFirstDrinksAt14WhenTheDieLandsOnTheSecondRow(t *testing.T) {
	run := playSelect(t, theControl, 1000, false, 0)

	assert.Equal(t, "drunk", run.stateAfterHand1, "positive first: the same machine, the same turn")
	assert.Equal(t, []goOf{{12, "drink"}, {13, "drink"}, {14, "drink"}, {15, "drink"}}, run.hand2,
		"drawn by weight, the die on the second row: he drinks at 14")
	assert.Positive(t, countOf(run.hand2Sizes, 100), "the pick's die was asked: the very roll the test above forbids")
	rolled := answeredBy(t, run.s, "drunk-go")
	require.Len(t, rolled, 4, "one pick a go")
	for _, beat := range rolled {
		assert.NotContains(t, beat, "method", "no method key: the list rolled")
		assert.Contains(t, beat, "roll")
	}

	// AND THE DIE IS THE CHOOSER: land it on the first row and he makes second.
	high := playSelect(t, theControl, 1, false, 0)
	require.Len(t, high.hand2, 4)
	assert.Equal(t, goOf{14, "second"}, high.hand2[2], "the same site, the die on the first row: second at 14")
}

// A RUN SAVED MID-HAND WITH THE GUARD IN drunk reloads and still decides by
// `first`, the pick's die still not asked.
func TestARunSavedMidHandWithTheGuardDrunkStillDecidesByFirst(t *testing.T) {
	run := playSelect(t, selectRoutines, 100, true, 2)

	assert.Equal(t, []goOf{{12, "drink"}, {13, "drink"}, {14, "second"}, {15, "drink"}}, run.hand2,
		"restarted after the 13, he still makes second at 14 and then the default")
	assert.Zero(t, countOf(run.hand2Sizes, 100))
}

// A PLAYER'S STORY GAINS NOTHING: first, that a player's story CAN hold a table
// step (alice is told the guard's save); then that the pick's record and the
// steps the record keeps for no one are not in it.
func TestAPlayersStoryGainsNothingFromTheFirstPick(t *testing.T) {
	run := playSelect(t, selectRoutines, 100, true, 0)
	s := run.s

	// POSITIVE FIRST: alice's story holds table steps, among them the guard's saves.
	seen := tableActs(t, s.mgr, "alice")
	require.NotEmpty(t, seen, "a player's story can hold a table step")
	guardSaves := 0
	for _, act := range seen {
		if act.Step.Kind == tableplay.StepSaved && act.Step.Seat == "guard-1" {
			guardSaves++
		}
	}
	require.Equal(t, 5, guardSaves, "alice is told each of the guard's five saves")

	// THE GM'S RECORD holds what her story must not: the picks, and steps told to no one.
	require.Len(t, answeredBy(t, s, "drunk-go"), 4, "positive first: the record holds the picks")
	record, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	answered := 0
	for _, ev := range record.Events {
		if ev.Beat == encounter.BeatAnswered {
			answered++
			assert.Empty(t, ev.Audience, "a pick is told to no one")
		}
	}
	require.Positive(t, answered, "positive first: the record holds answered beats")
	recordOnly := map[tableplay.StepKind]bool{}
	for _, e := range tableEvents(t, s) {
		if len(e.event.Audience) == 0 {
			recordOnly[e.kind] = true
		}
	}
	require.True(t, recordOnly[tableplay.StepMoved], "positive first: the record holds the skip and the default, told to no one")

	// ABSENT from alice's story: no pick, no method, no `moved` step (the
	// default played and the skip are told to no one; a save_working is told to
	// its own seat, so it is judged by the audience above, not by its kind).
	for _, act := range actsOf(t, s.mgr, "alice", "").Acts {
		raw, err := json.Marshal(act)
		require.NoError(t, err)
		assert.NotEqual(t, session.FamilyTableAnswer, act.Family, "no pick reaches a player's story")
		assert.Empty(t, act.Undecoded, "no undecoded beat reaches a player's story")
		assert.NotContains(t, string(raw), "drunk-go")
		assert.NotContains(t, string(raw), "steady-go")
		if body, ok := act.Body.(session.TableStepAct); ok {
			assert.NotEqual(t, tableplay.StepMoved, body.Step.Kind, "a record-only step is not in a player's story")
		}
	}
}

func countOf(sizes []int, size int) int {
	n := 0
	for _, got := range sizes {
		if got == size || size == 100 && got != 20 {
			n++
		}
	}

	return n
}
