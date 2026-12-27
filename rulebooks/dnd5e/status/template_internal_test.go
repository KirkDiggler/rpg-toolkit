// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"
)

// TemplateSuite holds a game's statuses read once and shared by every
// giving: nothing a giving does reaches what the next one shares, and
// writing values over holes in place reads as filling the tree does.
type TemplateSuite struct{ suite.Suite }

func TestTemplateSuite(t *testing.T) { suite.Run(t, new(TemplateSuite)) }

func (s *TemplateSuite) TestEveryRulebookStatusIsReadOnce() {
	for id, t := range rulebookGame().written {
		s.True(t.plain != nil || t.cuts != nil, "%s is filled and decoded afresh at every giving", id)
	}
}

func (s *TemplateSuite) TestAGivingWritesNothingAnotherShares() {
	g := rulebookGame()
	with := map[string]any{NumberTurnEnds: 2}
	first, err := g.Give(&GiveInput{ID: "blade_ward", With: with})
	s.Require().NoError(err)
	shared := g.written["blade_ward"].plain
	s.Require().NotNil(shared)
	effects := len(shared.Effects)

	held := first.Status
	r := held.Resources["turns"]
	r.Have = 0
	held.Resources["turns"] = r
	held.Marks = map[string]bool{"once x": true}
	held.Effects = append(held.Effects, held.Effects[0])

	second, err := g.Give(&GiveInput{ID: "blade_ward", With: with})
	s.Require().NoError(err)
	s.Equal(2, second.Status.Resources["turns"].Have)
	s.Empty(second.Status.Marks)
	s.Len(second.Status.Effects, effects)
	s.Len(shared.Effects, effects)
	s.Empty(shared.Marks)
}

func (s *TemplateSuite) TestHolesWrittenInPlaceReadAsTheFilledTree() {
	t := rulebookGame().written[ConcentratingID]
	s.Require().NotNil(t.cuts)
	with := map[string]any{LinkHole: "bless#1", AbilityHole: "con", GiverHole: "cleric-1"}

	written, ok := cutsFill(t.text, t.cuts, with)
	s.Require().True(ok)
	inPlace, err := Decode("decoded", written)
	s.Require().NoError(err)

	var tree any
	s.Require().NoError(json.Unmarshal(t.text, &tree))
	filled, err := fillHoles(tree, with)
	s.Require().NoError(err)
	text, err := json.Marshal(filled)
	s.Require().NoError(err)
	fromTree, err := Decode("decoded", text)
	s.Require().NoError(err)

	s.Equal(fromTree, inPlace)
}

func (s *TemplateSuite) TestAHoleThePatternMissesLeavesNoCuts() {
	escaped := templateOf("t", json.RawMessage(`{"title":"a","link":"\u0024link","again":"replace"}`))
	s.Nil(escaped.plain)
	s.Nil(escaped.cuts)

	inside := templateOf("t", json.RawMessage(`{"title":"say \"$x","detail":"$y","again":"replace"}`))
	s.Nil(inside.plain)
	s.Nil(inside.cuts)
}

func (s *TemplateSuite) TestAKeyThatLooksLikeAHoleIsNotCut() {
	t := templateOf("t", json.RawMessage(`{"title":"$title","given":{"$key": 1},"again":"replace"}`))
	s.Require().Len(t.cuts, 1)
	s.Equal("title", t.cuts[0].name)
}

func (s *TemplateSuite) TestAGameBuiltOfTheRulebookSharesWhatItRead() {
	g, err := NewGame(&GameInput{Rulebook: Rulebook()})
	s.Require().NoError(err)
	for id, t := range rulebookGame().written {
		s.Same(t, g.written[id], id)
	}
}

func (s *TemplateSuite) TestAStatusWrittenOtherwiseIsReadAgain() {
	changed := Status{Name: "blade_ward", Title: "Blade ward, rewritten", Again: "replace"}
	g, err := NewGame(&GameInput{Rulebook: []Status{changed}})
	s.Require().NoError(err)
	s.NotSame(rulebookGame().written["blade_ward"], g.written["blade_ward"])
	given, err := g.Give(&GiveInput{ID: "blade_ward"})
	s.Require().NoError(err)
	s.Equal("Blade ward, rewritten", given.Status.Title)
}
