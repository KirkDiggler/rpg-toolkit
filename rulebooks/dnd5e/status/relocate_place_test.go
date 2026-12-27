// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RelocatePlaceSuite covers a relocate whose place is the giving's: the
// status's words name no site's region, and a giving that names no place
// is refused in words.
type RelocatePlaceSuite struct {
	suite.Suite
	game *status.Game
}

func TestRelocatePlaceSuite(t *testing.T) { suite.Run(t, new(RelocatePlaceSuite)) }

const marchedWords = `{"name":"Marched to the cells","when_given":["fade_out",{"words":"The guards march you to the cells."},{"rounds":5},"relocate","fade_in"]}`

func (s *RelocatePlaceSuite) SetupTest() {
	var err error
	s.game, err = status.RulebookGame().WithWorld(map[string]json.RawMessage{"marched-to-the-cells": json.RawMessage(marchedWords)})
	s.Require().NoError(err)
}

func (s *RelocatePlaceSuite) relocations(st status.Status) []status.Relocate {
	var out []status.Relocate
	for _, effect := range st.Effects {
		for _, do := range effect.Do {
			if r, ok := do.(status.Relocate); ok {
				out = append(out, r)
			}
		}
	}
	return out
}

func (s *RelocatePlaceSuite) TestTheGivingNamesThePlace() {
	out, err := s.game.Give(&status.GiveInput{ID: "marched-to-the-cells", With: map[string]any{status.PlaceHole: "region-cells"}})
	s.Require().NoError(err)

	s.Equal([]status.Relocate{{To: "region-cells"}}, s.relocations(out.Status))
}

func (s *RelocatePlaceSuite) TestTheSameStatusSetsDownWhereEachGivingSays() {
	out, err := s.game.Give(&status.GiveInput{ID: "marched-to-the-cells", With: map[string]any{status.PlaceHole: "region-dungeon"}})
	s.Require().NoError(err)

	s.Equal([]status.Relocate{{To: "region-dungeon"}}, s.relocations(out.Status))
}

func (s *RelocatePlaceSuite) TestAGivingThatNamesNoPlaceIsRefused() {
	for name, with := range map[string]map[string]any{
		"no place":         nil,
		"an empty place":   {status.PlaceHole: ""},
		"a blank place":    {status.PlaceHole: "  "},
		"a number":         {status.PlaceHole: 3},
		"a list of places": {status.PlaceHole: []any{"region-cells"}},
	} {
		_, err := s.game.Give(&status.GiveInput{ID: "marched-to-the-cells", With: with})

		s.Require().ErrorIs(err, status.ErrNothingGiven, name)
		s.Equal("marched-to-the-cells: sets its holder down where its giving says, and this giving names no place", err.Error(), name)
	}
}

func (s *RelocatePlaceSuite) TestAStatusNamesNoPlaceOfItsOwn() {
	written := `{"name":"Marched","when_given":[{"relocate":"region-cells"}]}`

	problems := status.CheckWorld(map[string]json.RawMessage{"marched": json.RawMessage(written)}, "marched")

	s.Require().Len(problems, 1)
	s.ErrorIs(problems[0], status.ErrBadStatus)
	s.Contains(problems[0].Error(), "when_given[0].relocate: is written alone, with no value: - relocate")
}

func (s *RelocatePlaceSuite) TestTheWorldsListAndASiteTakeTheBareWord() {
	words := map[string]json.RawMessage{"marched-to-the-cells": json.RawMessage(marchedWords)}

	s.Empty(status.CheckWorld(words, "marched-to-the-cells"))
	s.Empty(status.CheckAuthored(words, []status.Authored{{ID: "marched-to-the-cells", Status: json.RawMessage(marchedWords), At: "statuses.marched-to-the-cells"}}))
}

func (s *RelocatePlaceSuite) TestARelocateToNoPlaceDoesNotDecode() {
	for name, doc := range map[string]string{
		"no to":    `{"fleeting":true,"effects":[{"name":"when_given","on":["taken"],"do":[{"kind":"relocate"}]}]}`,
		"blank to": `{"fleeting":true,"effects":[{"name":"when_given","on":["taken"],"do":[{"kind":"relocate","to":" "}]}]}`,
	} {
		_, err := status.Decode("decoded", []byte(doc))

		s.Require().Error(err, name)
		s.Contains(err.Error(), "relocate names no place", name)
	}
}

func (s *RelocatePlaceSuite) TestAuthorTextThatStartsWithAHoleIsRefused() {
	for name, tc := range map[string]struct{ doc, says, path string }{
		"words": {`{"name":"M","when_given":["fade_out",{"words":"$x"},"fade_in"]}`,
			`when_given[1].words: cannot start with "$"`, "when_given[1].words"},
		"name": {`{"name":"$who","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
			`name: cannot start with "$"`, "name"},
		"when_refused": {`{"name":"M","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused","when_refused":"$no"}`,
			`when_refused: cannot start with "$"`, "when_refused"},
		"drawn_on": {`{"name":"M","changes":[{"drawn_on":"$mark"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
			`cannot start with "$"`, ""},
	} {
		_, err := status.CompileStatus(&status.CompileInput{ID: "m", Status: json.RawMessage(tc.doc)})

		s.Require().ErrorIs(err, status.ErrBadStatus, name)
		s.Contains(err.Error(), tc.says, name)
		if tc.path != "" {
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal, name)
			s.Equal(tc.path, refusal.Path, name)
		}
	}
}

func (s *RelocatePlaceSuite) TestADollarInsideTextIsText() {
	doc := `{"name":"Paid $5","when_given":["fade_out",{"words":"It costs $5."},"fade_in"]}`

	out, err := status.CompileStatus(&status.CompileInput{ID: "paid", Status: json.RawMessage(doc)})

	s.Require().NoError(err)
	s.Equal("Paid $5", out.Name)
}
