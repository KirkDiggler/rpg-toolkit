// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// AuthoredWaysSuite is part 1 of rpg-project#1562: a game defines ways of
// playing under the author's own names, each a keep rule, and a guard may be
// told to play one. Played on a small game of two dice (Lady's Favor's faces
// and scores: the face 3 scores 0, the face 1 scores 1, low wins), keep one.
type AuthoredWaysSuite struct{ suite.Suite }

func TestAuthoredWaysSuite(t *testing.T) { suite.Run(t, new(AuthoredWaysSuite)) }

var twoDice = tablegame.Rules{Dice: 2, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}

func (s *AuthoredWaysSuite) game(ways map[tableplay.Way]tableplay.WayDef) tableplay.Settings {
	settings := messHall()
	settings.Game.Rules = rulesCopy(twoDice)
	settings.Game.Ways = ways
	return settings
}

var authored = map[tableplay.Way]tableplay.WayDef{
	"threes": {KeepFaces: []int{3}},
	"ones":   {KeepFaces: []int{1}},
	"quick":  {Keep: tableplay.WayReckless},
}

// firstKept plays the deal with each guard asked for the way in per (best-two
// for a seat not named) against the script, and returns the faces each guard
// kept on its first keep.
func (s *AuthoredWaysSuite) firstKept(settings tableplay.Settings, per map[string]tableplay.Way, calls ...rollCall) map[string][]int {
	data := newTable(s.T(), settings, "ana")
	roller := newRoller(s.T(), calls...)
	d := &recordingDecider{log: &log{}, answer: tableplay.WayBestTwo, per: per}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 100}, Roller: roller, Decider: d,
	})
	s.Require().NoError(err)
	roller.assertDone()
	first := map[string][]int{}
	for _, st := range out.Steps {
		if _, seen := first[st.Seat]; st.Kind == tableplay.StepKept && !seen {
			first[st.Seat] = st.Faces
		}
	}

	return first
}

func (s *AuthoredWaysSuite) TestABuiltInWayNeedsNoDefinition() {
	kept := s.firstKept(s.game(nil), map[string]tableplay.Way{"guard-a": tableplay.WayReckless, "guard-b": tableplay.WayCareful},
		[]rollCall{{2, 6, []int{3, 1}, nil}, {1, 6, []int{4}, nil}, {2, 6, []int{3, 1}, nil}}...)
	s.Equal([]int{3}, kept["guard-a"], "reckless, with no definition on the game: the least, the best die")
	s.Equal([]int{3, 1}, kept["guard-b"], "careful, with no definition on the game: the best three scores")
}

func (s *AuthoredWaysSuite) TestAnAuthoredWayKeepsByItsRule() {
	kept := s.firstKept(s.game(authored), map[string]tableplay.Way{"guard-a": "quick"},
		[]rollCall{{2, 6, []int{3, 1}, nil}, {1, 6, []int{4}, nil}, {2, 6, []int{3, 1}, nil}}...)
	s.Equal([]int{3}, kept["guard-a"], "quick is reckless under its own name: it keeps one die")
	s.Equal([]int{3, 1}, kept["guard-b"], "the control: best-two keeps both on the same roll")
}

func (s *AuthoredWaysSuite) TestAWayKeepingFacesKeepsExactlyThoseFaces() {
	kept := s.firstKept(s.game(authored), map[string]tableplay.Way{"guard-a": "threes", "guard-b": "ones"},
		[]rollCall{
			{2, 6, []int{3, 1}, nil}, {1, 6, []int{4}, nil},
			{2, 6, []int{3, 1}, nil}, {1, 6, []int{4}, nil},
		}...)
	s.Equal([]int{3}, kept["guard-a"], "[3] keeps the 3, though the 1 is a good score too")
	s.Equal([]int{1}, kept["guard-b"], "[1] keeps the 1, though the 3 scores better")
}

// On Lady's Favor's scores the face 3 is also the best score, so a high game
// is what shows the faces are matched by face and not by score: here the
// best-scoring die is the 6, and [3] still keeps the 3.
func (s *AuthoredWaysSuite) TestFacesAreMatchedByFaceNotByScore() {
	settings := s.game(authored)
	settings.Game.Rules.Low = false
	kept := s.firstKept(settings, map[string]tableplay.Way{"guard-a": "threes"},
		[]rollCall{{2, 6, []int{6, 3}, nil}, {1, 6, []int{4}, nil}, {2, 6, []int{3, 1}, nil}, {1, 6, []int{4}, nil}}...)
	s.Equal([]int{3}, kept["guard-a"], "the 3 is kept, not the 6 that scores best")
}

func (s *AuthoredWaysSuite) TestEveryDieShowingAKeptFaceIsKept() {
	kept := s.firstKept(s.game(authored), map[string]tableplay.Way{"guard-a": "threes"},
		[]rollCall{{2, 6, []int{3, 3}, nil}, {2, 6, []int{1, 1}, nil}}...)
	s.Equal([]int{3, 3}, kept["guard-a"], "both 3s are kept, so the guard is done")
}

// A player cannot keep nothing (the game requires min(KeepAtLeast, showing) dice
// kept from every roll), so a roll with none of the author's faces tops up with
// the best-scoring die, as every built-in way does.
func (s *AuthoredWaysSuite) TestARollWithNoSuchFaceKeepsTheBestDieTheGameRequires() {
	kept := s.firstKept(s.game(authored), map[string]tableplay.Way{"guard-a": "threes"},
		[]rollCall{{2, 6, []int{1, 5}, nil}, {1, 6, []int{4}, nil}, {2, 6, []int{3, 1}, nil}}...)
	s.Equal([]int{1}, kept["guard-a"], "no 3 showing: the best score, the 1, because the game needs one kept")
}

func (s *AuthoredWaysSuite) TestTwoGuardsAtOneTableKeepByTheirOwnWay() {
	calls := []rollCall{
		{2, 6, []int{3, 1}, nil}, {1, 6, []int{4}, nil},
		{2, 6, []int{3, 1}, nil}, {1, 6, []int{4}, nil},
	}
	kept := s.firstKept(s.game(authored), map[string]tableplay.Way{"guard-a": "threes", "guard-b": "ones"}, calls...)
	s.Equal([]int{3}, kept["guard-a"])
	s.Equal([]int{1}, kept["guard-b"])
	swapped := s.firstKept(s.game(authored), map[string]tableplay.Way{"guard-a": "ones", "guard-b": "threes"}, calls...)
	s.Equal([]int{1}, swapped["guard-a"], "swapped, each follows its own way")
	s.Equal([]int{3}, swapped["guard-b"])
}

func (s *AuthoredWaysSuite) TestAWayNeitherBuiltInNorOnTheGameIsUnknown() {
	data := newTable(s.T(), s.game(authored), "ana")
	d := &recordingDecider{log: &log{}, answer: "wild"}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 100}, Roller: newRoller(s.T()), Decider: d,
	})
	s.Require().ErrorIs(err, tableplay.ErrUnknownWay)
	s.Nil(out)
	s.Contains(err.Error(), "wild")
	// and a way defined on ANOTHER game is not this game's
	other := newTable(s.T(), s.game(nil), "ana")
	d.answer = "threes"
	_, err = tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: other, Member: "ana", Wallets: map[string]int{"ana": 100}, Roller: newRoller(s.T()), Decider: d,
	})
	s.Require().ErrorIs(err, tableplay.ErrUnknownWay)
}

func (s *AuthoredWaysSuite) TestEachRefusalSaysItsReason() {
	s.Require().NotEmpty(s.sit(authored), "the control: the defined ways are accepted") // positive first
	for name, tc := range map[string]struct {
		ways map[tableplay.Way]tableplay.WayDef
		says string
	}{
		"unknown keep rule": {map[tableplay.Way]tableplay.WayDef{"x": {Keep: "wild"}}, `way "x" keeps by "wild", which is not a keep rule: they are best-two, careful, reckless`},
		"face not on die":   {map[tableplay.Way]tableplay.WayDef{"x": {KeepFaces: []int{7}}}, `way "x" keeps face 7, which is not a face of the die: they are 1 to 6`},
		"face zero":         {map[tableplay.Way]tableplay.WayDef{"x": {KeepFaces: []int{0}}}, `keeps face 0, which is not a face of the die`},
		"duplicate":         {map[tableplay.Way]tableplay.WayDef{"x": {KeepFaces: []int{3, 1, 3}}}, `way "x" lists face 3 twice`},
		"empty faces":       {map[tableplay.Way]tableplay.WayDef{"x": {KeepFaces: []int{}}}, `way "x" has no keep faces`},
		"both":              {map[tableplay.Way]tableplay.WayDef{"x": {Keep: "careful", KeepFaces: []int{3}}}, `way "x" names both a keep rule and keep faces`},
		"neither":           {map[tableplay.Way]tableplay.WayDef{"x": {}}, `way "x" has no keep rule`},
		"built-in name":     {map[tableplay.Way]tableplay.WayDef{"careful": {KeepFaces: []int{3}}}, `way "careful" is a built-in way and exists without a definition`},
		"blank name":        {map[tableplay.Way]tableplay.WayDef{"": {KeepFaces: []int{3}}}, `a way has no name`},
	} {
		s.Run(name, func() {
			_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.game(tc.ways)})
			s.Require().ErrorIs(err, tableplay.ErrBadSettings)
			s.Contains(err.Error(), tc.says)
		})
	}
}

func (s *AuthoredWaysSuite) sit(ways map[tableplay.Way]tableplay.WayDef) string {
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.game(ways)})
	s.Require().NoError(err)

	return marshal(s.T(), out.Data)
}

// A game that defines no ways saves exactly as it did, and a save with ways
// loads and saves again byte for byte.
func (s *AuthoredWaysSuite) TestTheNewFieldsAreOmittedWhenEmptyAndRoundTrip() {
	s.NotContains(s.sit(nil), "ways", "no ways: no key")
	s.NotContains(s.sit(map[tableplay.Way]tableplay.WayDef{}), "ways", "an empty map: no key")

	saved := s.sit(authored)
	s.Contains(saved, `"ways":{"ones":{"keep_faces":[1]},"quick":{"keep":"reckless"},"threes":{"keep_faces":[3]}}`)
	var back tableplay.SittingData
	s.Require().NoError(json.Unmarshal([]byte(saved), &back))
	s.Equal(saved, marshal(s.T(), back), "load and save: byte-identical")
}
