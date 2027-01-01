// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The follow-up to review 6586179868 on rpg-toolkit#3323: the act set is a
// read a driver can guard; Compelled.Check is pinned on the author's path
// and the load path; and its refusals say what the author wrote.

// CompelActs is the closed set of acts, as a copy: a driver guards that it
// has an arm for each, and changing the copy changes nothing. Catches: the
// set handed out as the rulebook's own slice.
func (s *CompelledDataSuite) TestCompelActsIsAReadOfTheClosedSet() {
	acts := status.CompelActs()
	s.Equal([]string{status.CompelGrovel}, acts)
	acts[0] = "dance"
	s.Equal([]string{status.CompelGrovel}, status.CompelActs(), "a read, not the rulebook's slice")
	for _, act := range status.CompelActs() {
		s.NoError(status.Compelled{Word: act, By: "cleric-1"}.Check(), "every act in the set checks clean")
	}
}

// lured is an author's compulsion whose whom is a value its giving names.
const lured = `{"name": "Lured", "changes": [{"compelled": {"moves": "toward", "pace": "dash", "cornered": "dodge", "whom": "given leader"}}],
  "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`

// luredGame is a game with lured compiled below the line.
func (s *CompelledDataSuite) luredGame() *status.Game {
	out, err := status.CompileStatus(&status.CompileInput{ID: "lured", Status: json.RawMessage(lured), AllowUnreleased: true})
	s.Require().NoError(err)
	g, err := status.RulebookGame().WithShapes(out.Statuses)
	s.Require().NoError(err)
	return g
}

// Door: the author's path, at its giving. An author's compulsion whose
// whom its giving names as no one is refused by Compelled.Check. Handed
// in as a shape (compelled is held back from a world's list, so a shape
// is how it is given today), one whose giving leaves the value out is
// refused in the shape's form, "$leader", the hole as the shape writes it;
// the author's form is pinned in compelled_refusal_form_internal_test.go.
// Catches: Check skipped on an authored status; a form the status was not
// written in.
func (s *CompelledDataSuite) TestAnAuthorsCompulsionIsCheckedAtItsGiving() {
	g := s.luredGame()
	var err error
	give := func(with map[string]any) error {
		with["giver"], with[status.LinkHole] = "ogre-1", "giving#1"
		_, err := g.Give(&status.GiveInput{ID: "lured", With: with})
		return err
	}
	s.ErrorContains(give(map[string]any{"leader": ""}), "compelled goes toward nobody")
	err = give(map[string]any{})
	s.Require().EqualError(err, `lured: is compelled by "$leader", and this giving gives no leader`)
	s.True(errors.Is(err, status.ErrNothingGiven), "a giving that left it out")
	s.NoError(give(map[string]any{"leader": "wolf-7"}))

	// Only a compulsion's whom is said so: a hole another do reads at
	// "by" (a bonus's steps) is refused as the hole it is.
	g, err = gameOfShapes(map[string]json.RawMessage{"stepped": json.RawMessage(
		`{"again": "replace", "effects": [{"on": ["save"], "do": [{"kind": "bonus", "amount": 1, "by": "$steps"}]}]}`)})
	s.Require().NoError(err)
	_, err = g.Give(&status.GiveInput{ID: "stepped", With: map[string]any{}})
	s.EqualError(err, `stepped: nothing given for "$steps"`)
}

// Door: the load path. A saved compulsion Compelled.Check refuses does not
// load: an act nothing carries out, a walk word with no direction.
// Catches: Check skipped when a sheet is read back.
func (s *CompelledDataSuite) TestASavedCompulsionIsCheckedAsItLoads() {
	g := status.RulebookGame()
	load := func(word string) error {
		_, err := g.Load(&status.LoadInput{Saved: status.Data{ID: "commanded",
			With: map[string]any{"giver": "cleric-9", "word": word, "direction": "", "pace": "", "cornered": "", status.NumberTurnEnds: 1},
			Have: map[string]int{"turns": 1}}})
		return err
	}
	s.ErrorContains(load("dance"), `compelled's word "dance" is not an act this rulebook carries out`)
	s.ErrorContains(load("approach"), `compelled's word "approach" is a walk and it says no direction`)
	s.NoError(load(status.CompelGrovel))
}

// Door: Game.Check. A word hole with no one it answers is refused naming
// the hole as written, not the act it stands in as. Catches: the stand-in
// leaking into an author's sentence.
func (s *CompelledDataSuite) TestAWordHoleAnsweringNobodyIsRefusedByItsHole() {
	g, err := gameOfShapes(map[string]json.RawMessage{"holed": compelling(`"word": "$word"`)})
	s.Require().NoError(err)
	s.Equal([]string{
		`holed: effect 0, do 0 ("compelled"): compelled to $word by nobody: an act names whom it answers (by: $giver, or a creature)`,
	}, messages(g.Check()))
}

// Door: the compiler. whom's two words are written as they are: "giver"
// and "given <name>". One that differs only by case is refused in words,
// not read as a creature's id or folded silently: an author sees what to
// write. Catches: "Giver" read as a creature named Giver.
func (s *CompelledDataSuite) TestWhomsWordsAreRefusedInAnotherCase() {
	compile := func(whom string) error {
		doc := `{"name": "Lured", "changes": [{"compelled": {"moves": "toward", "pace": "dash", "cornered": "dodge", "whom": ` + whom + `}}],
		  "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`
		_, err := status.CompileStatus(&status.CompileInput{ID: "lured", Status: json.RawMessage(doc), AllowUnreleased: true})
		return err
	}
	s.ErrorContains(compile(`"Giver"`), `changes[0].compelled.whom: "Giver" is whom's word in another case: write it giver (whom's words are lower-case: giver, given <name>)`)
	s.ErrorContains(compile(`"GIVEN leader"`), `changes[0].compelled.whom: "GIVEN leader" is whom's word in another case: write it given (whom's words are lower-case: giver, given <name>)`)
	s.NoError(compile(`"giver"`))
	s.NoError(compile(`"given leader"`))
	s.NoError(compile(`"Siren-1"`), "a creature's id keeps its case")

	doc := `{"name": "Lured", "changes": [{"compelled": {"moves": "toward", "pace": "dash", "cornered": "dodge", "whom": "Giver"}}],
	  "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`
	_, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "lured", Status: json.RawMessage(doc)})
	s.ErrorContains(err, `compelled.whom: "Giver" is whom's word in another case: write it giver`, "Say reads whom as the compiler does")
}
