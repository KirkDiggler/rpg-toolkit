// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"
)

type CompelledRefusalFormSuite struct{ suite.Suite }

func TestCompelledRefusalFormSuite(t *testing.T) { suite.Run(t, new(CompelledRefusalFormSuite)) }

// A compelled whom the giving leaves out is refused in the form the status
// was written in (review 6586316207 on rpg-toolkit#3324): "given leader"
// for a world entry compiled from an author's words, "$leader" for a
// status handed in as a shape. compelled is held back from a world's list,
// so no world entry reaches the author's form today; the template a world
// compile makes is marked authored (world.go), and this pins the words it
// gives. Catches: one form said for both; the mark not read.
func (s *CompelledRefusalFormSuite) TestAWhomLeftOutIsSaidInTheFormItWasWritten() {
	out, err := CompileStatus(&CompileInput{ID: "lured", AllowUnreleased: true, Status: json.RawMessage(
		`{"name": "Lured", "changes": [{"compelled": {"moves": "toward", "pace": "dash", "cornered": "dodge", "whom": "given leader"}}],
		  "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`)})
	s.Require().NoError(err)
	g, err := RulebookGame().WithShapes(out.Statuses)
	s.Require().NoError(err)
	give := func() error {
		_, err := g.Give(&GiveInput{ID: "lured", With: map[string]any{GiverHole: "ogre-1", LinkHole: "giving#1"}})
		return err
	}
	s.EqualError(give(), `lured: is compelled by "$leader", and this giving gives no leader`, "a shape")
	g.written["lured"].authored = true
	err = give()
	s.EqualError(err, `lured: is compelled by "given leader", and this giving gives no leader`, "an author's words")
	s.True(errors.Is(err, ErrNothingGiven))
}

// A world's compile marks each template it makes as authored; a shape
// handed in is not. Catches: the mark never set, so the author's form is
// never said.
func (s *CompelledRefusalFormSuite) TestAWorldCompileMarksItsTemplatesAuthored() {
	g, err := RulebookGame().WithWorld(map[string]json.RawMessage{"shaken": json.RawMessage(
		`{"name":"Shaken","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	s.Require().NoError(err)
	t, ok, err := g.lookup("shaken")
	s.Require().NoError(err)
	s.Require().True(ok)
	s.True(t.authored, "a world entry")
	for id, t := range g.written {
		s.Require().False(t.authored, "%s is the rulebook's", id)
	}
}
