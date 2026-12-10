// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// S24a. The one tool: a move turns a face, choosing which die (Pick) and from
// which faces (Faces). Every list and number here is a PLACEHOLDER OF OURS. In
// ladysFavor the face 3 is worth 0 and every other face is worth its number.

// palmTable is a table whose "palm" move is made with the pick and the faces
// given, with alice's cup holding the faces rolled (counting from 1).
func palmTable(t *testing.T, pick string, faces []int, rolled ...int) *handplay.Table {
	t.Helper()
	rules := ladysFavor()
	for i := range rules.Verbs {
		if rules.Verbs[i].Move == "palm" {
			rules.Verbs[i].Pick, rules.Verbs[i].Faces = pick, faces
		}
	}
	tb, err := handplay.New(&handplay.NewInput{Rules: rules})
	require.NoError(t, err)
	opened(t, tb, 5, alice, bram, cora)
	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: rolled, At: t0})
	require.NoError(t, err)
	return tb
}

func palm(tb *handplay.Table, index, face int) (*handplay.Output, error) {
	return tb.Move(&handplay.MoveInput{Player: alice, Move: "palm", Index: index, Face: face, At: t0})
}

func TestAnyTakesTheMoversDie(t *testing.T) {
	tb := palmTable(t, handplay.PickAny, []int{3, 1}, 5, 5, 5, 5, 5)
	out, err := palm(tb, 2, 1)
	require.NoError(t, err)
	assert.Equal(t, []handplay.Event{{Kind: handplay.FaceSet, Seat: alice, Zone: "cup", Index: 2, From: 5, To: 1}}, out.Events)
}

func TestHighestAndLowestReadValueNotFace(t *testing.T) {
	// values: [2 5 0 6 1 ...]; face 3 is worth 0, so it is the LOWEST, not face 1.
	for name, tc := range map[string]struct {
		pick   string
		rolled []int
		index  int
		from   int
	}{
		"lowest is the 3 worth 0, not the 1":      {handplay.PickLowest, []int{2, 5, 3, 6, 1}, 2, 3},
		"highest is the 6":                        {handplay.PickHighest, []int{2, 5, 3, 6, 1}, 3, 6},
		"a tie goes to the lower index (highest)": {handplay.PickHighest, []int{6, 1, 6, 1, 2}, 0, 6},
		"a tie goes to the lower index (lowest)":  {handplay.PickLowest, []int{4, 1, 4, 1, 2}, 1, 1},
	} {
		t.Run(name, func(t *testing.T) {
			tb := palmTable(t, tc.pick, []int{4}, tc.rolled...)
			// the index the mover gives is not read: the pick chooses the die.
			out, err := palm(tb, 4, 0)
			require.NoError(t, err)
			assert.Equal(t, []handplay.Event{{Kind: handplay.FaceSet, Seat: alice, Zone: "cup", Index: tc.index, From: tc.from, To: 4}}, out.Events)
		})
	}
}

func TestANamedFaceOutsideTheListIsRefusedByItsReason(t *testing.T) {
	tb := palmTable(t, handplay.PickAny, []int{3, 1}, 5, 5, 5, 5, 5)
	before := tb.ToData()
	_, err := palm(tb, 0, 2)
	require.ErrorIs(t, err, pieces.ErrBadFace)
	assert.ErrorContains(t, err, "2", "names the face")
	assert.ErrorContains(t, err, "[3 1]", "names what the move allows")
	assert.Equal(t, before, tb.ToData(), "nothing moved and no use was spent")

	// positive on a fresh table: a face in the list is taken.
	fresh := palmTable(t, handplay.PickAny, []int{3, 1}, 5, 5, 5, 5, 5)
	_, err = palm(fresh, 0, 1)
	assert.NoError(t, err)
}

func TestWithNoFaceNamedTheFirstNotAlreadyShowing(t *testing.T) {
	tb := palmTable(t, handplay.PickAny, []int{3, 1}, 3, 5, 5, 5, 5)
	out, err := palm(tb, 0, 0) // showing 3: the first listed is 3, so 1
	require.NoError(t, err)
	assert.Equal(t, 1, out.Events[0].To)

	other := palmTable(t, handplay.PickAny, []int{3, 1}, 3, 5, 5, 5, 5)
	out, err = palm(other, 1, 0) // showing 5: the first listed
	require.NoError(t, err)
	assert.Equal(t, 3, out.Events[0].To)
}

func TestADieShowingEveryListedFaceIsRefusedBeforeAnyRollOrPay(t *testing.T) {
	tb := palmTable(t, handplay.PickAny, []int{3}, 3, 5, 5, 5, 5)
	require.Equal(t, 3, mustUses(t, tb), "positive first: the uses are all there")
	before := tb.ToData()
	_, err := palm(tb, 0, 0)
	require.ErrorIs(t, err, pieces.ErrBadFace)
	assert.ErrorContains(t, err, "already", "refused by its reason: the die shows every face the move allows")
	assert.Equal(t, before, tb.ToData(), "no ask was opened and no use was paid")
	assert.Equal(t, 3, mustUses(t, tb))
}

func mustUses(t *testing.T, tb *handplay.Table) int {
	t.Helper()
	n, err := tb.Score("palm-uses", alice)
	require.NoError(t, err)
	return n
}

func TestAMoveWithNoListAllowsAnyFaceThePieceHas(t *testing.T) {
	// "tech anything": no list is every face of the piece, not a list of one.
	for face := 1; face <= 6; face++ {
		tb := palmTable(t, handplay.PickAny, nil, 5, 5, 5, 5, 5)
		out, err := palm(tb, 0, face)
		require.NoError(t, err, "face %d", face)
		assert.Equal(t, face, out.Events[0].To)
	}
	tb := palmTable(t, handplay.PickAny, nil, 5, 5, 5, 5, 5)
	before := tb.ToData()
	_, err := palm(tb, 0, 7)
	require.ErrorIs(t, err, pieces.ErrBadFace)
	assert.ErrorContains(t, err, "7")
	assert.ErrorContains(t, err, "1..6", "names the faces the piece has")
	assert.Equal(t, before, tb.ToData())
	// with no list and no face named there is nothing to default to.
	_, err = palm(tb, 0, 0)
	require.ErrorIs(t, err, pieces.ErrBadFace)
	assert.ErrorContains(t, err, "name a face")
	assert.Equal(t, before, tb.ToData())
}

func TestATurnRuleIsRefusedByNameWhenItCannotWork(t *testing.T) {
	for name, tc := range map[string]struct {
		pick  string
		faces []int
		want  string
	}{
		"a face the die lacks": {handplay.PickAny, []int{7}, "Faces"},
		"face zero":            {handplay.PickAny, []int{0}, "Faces"},
		"an unknown pick":      {"sneakiest", []int{3}, "sneakiest"},
		"no pick":              {"", []int{3}, "Pick"},
	} {
		t.Run(name, func(t *testing.T) {
			rules := ladysFavor()
			for i := range rules.Verbs {
				if rules.Verbs[i].Move == "palm" {
					rules.Verbs[i].Pick, rules.Verbs[i].Faces = tc.pick, tc.faces
				}
			}
			_, err := handplay.New(&handplay.NewInput{Rules: rules})
			require.ErrorIs(t, err, handplay.ErrBadRules)
			assert.ErrorContains(t, err, tc.want)
		})
	}
	good := ladysFavor()
	_, err := handplay.New(&handplay.NewInput{Rules: good})
	assert.NoError(t, err, "positive: the fixture's own turn is a rule")
}

// TurnTargets is what TurnOf accepts, read from the one rule: the pieces a move
// may turn and the faces it may turn them to.
func TestTurnTargetsAreExactlyWhatTurnOfAccepts(t *testing.T) {
	for name, tc := range map[string]struct {
		pick       string
		faces      []int
		rolled     []int
		wantPieces []int
		wantFaces  []int
	}{
		"any with no list: every die, every face":       {handplay.PickAny, nil, []int{2, 5, 3, 6, 1}, []int{0, 1, 2, 3, 4}, []int{1, 2, 3, 4, 5, 6}},
		"lowest with a list: the one die, the list":     {handplay.PickLowest, []int{3, 1}, []int{2, 5, 3, 6, 1}, []int{2}, []int{3, 1}},
		"highest with no list: the one die, every face": {handplay.PickHighest, nil, []int{2, 5, 3, 6, 1}, []int{3}, []int{1, 2, 3, 4, 5, 6}},
	} {
		t.Run(name, func(t *testing.T) {
			tb := palmTable(t, tc.pick, tc.faces, tc.rolled...)
			pcs, faces, err := tb.TurnTargets(alice, "palm")
			require.NoError(t, err)
			assert.Equal(t, tc.wantPieces, pcs)
			assert.Equal(t, tc.wantFaces, faces)
			// every offered pair is accepted, and a pair outside the offer is refused.
			for _, i := range pcs {
				for _, f := range faces {
					_, _, err := tb.TurnOf(alice, "palm", i, f)
					assert.NoError(t, err, "offered die %d face %d", i, f)
				}
			}
			for i := 0; i < len(tc.rolled); i++ {
				for f := 1; f <= 6; f++ {
					if _, _, err := tb.TurnOf(alice, "palm", i, f); err == nil {
						assert.Contains(t, faces, f, "accepted face %d is offered", f)
					}
				}
			}
		})
	}
}

// PickOf is the die a pick chooses among a player's pieces, read by value, by
// the one rule TurnOf uses: a row of a creature picks the way a move does.
func TestPickOfReadsValueAndTiesGoToTheLowerIndex(t *testing.T) {
	// values: face 3 is worth 0, every other face its number.
	tb := palmTable(t, handplay.PickAny, nil, 2, 5, 3, 6, 1)
	low, err := tb.PickOf(alice, "palm", handplay.PickLowest)
	require.NoError(t, err)
	assert.Equal(t, 2, low, "the 3 worth 0 is the lowest")
	high, err := tb.PickOf(alice, "palm", handplay.PickHighest)
	require.NoError(t, err)
	assert.Equal(t, 3, high)

	tied := palmTable(t, handplay.PickAny, nil, 6, 1, 6, 1, 2)
	i, err := tied.PickOf(alice, "palm", handplay.PickHighest)
	require.NoError(t, err)
	assert.Equal(t, 0, i, "ties go to the lower index")

	_, err = tb.PickOf(alice, "palm", handplay.PickAny)
	require.ErrorIs(t, err, handplay.ErrBadRules, "any is the mover's to choose, not a rule's")
	_, err = tb.PickOf(alice, "roll", handplay.PickLowest)
	require.ErrorIs(t, err, handplay.ErrBadRules, "a move that turns nothing has no die to pick")
}

// FacesIn is how many of a player's OWN pieces in a place show each face: the
// cup before it is shown, the showing place after, never another player's, and
// nothing for a place that only counts.
func TestFacesInIsThePlayersOwnPiecesInOnePlace(t *testing.T) {
	tb := palmTable(t, handplay.PickAny, nil, 3, 3, 5, 2, 6)
	cup, err := tb.FacesIn(alice, "cup")
	require.NoError(t, err)
	assert.Equal(t, []int{3, 3, 5, 2, 6}, cup, "positive first: the cup holds the roll")
	shown, err := tb.FacesIn(alice, "showing")
	require.NoError(t, err)
	assert.Empty(t, shown, "none is showing yet: one place each")
	other, err := tb.FacesIn(bram, "cup")
	require.NoError(t, err)
	assert.Empty(t, other, "another seat's cup is not his: only the player's own pieces are read")
	count, err := tb.FacesIn(alice, "unrolled")
	require.NoError(t, err)
	assert.Empty(t, count, "a place that only counts has no faces to read")
	_, err = tb.FacesIn(alice, "nowhere")
	assert.ErrorIs(t, err, handplay.ErrBadRules)
	assert.Equal(t, []string{"cup", "showing", "kept"}, tb.SeenPlaces())
}
