// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// One rule for a compulsion's shape (rpg-project#1949, call 21b;
// rpg-toolkit#3321 review S1): [status.Compelled.Check] is the one reading,
// at Game.Check, at the giving and on the author's path. The three shapes
// the review found loading and refused only at the turn are refused here:
// an act nothing knows (dance), an act with no whom (grovel, no by), and a
// walk word with no direction (approach, no data).

// Door: Game.Check. Catches: a shape that loads and is refused only in
// play, when the compelled creature's turn errors.
func (s *CompelledDataSuite) TestTheThreeShapesObeyRefusedAreRefusedAtCheck() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"a_dance":    compelling(`"word": "dance", "by": "$giver"`),
		"b_grovel":   compelling(`"word": "grovel"`),
		"c_approach": compelling(`"word": "approach", "by": "$giver"`),
	})
	s.Require().NoError(err)
	s.ElementsMatch([]string{
		`a_dance: effect 0, do 0 ("compelled"): compelled's word "dance" is not an act this rulebook carries out: the acts are grovel, or give a direction`,
		`b_grovel: effect 0, do 0 ("compelled"): compelled to grovel by nobody: an act names whom it answers (by: $giver, or a creature)`,
		`c_approach: effect 0, do 0 ("compelled"): compelled's word "approach" is a walk and it says no direction: a walk is read from its direction (toward or away), its pace and what it does cornered`,
	}, messages(g.Check()))
}

// Door: Game.Give. The same three, filled at the giving through holes a
// shape leaves open: each is refused at the giving, in the same words, and
// nothing is given. Catches: the rule read only on what a shape writes,
// never on what a giving fills.
func (s *CompelledDataSuite) TestTheThreeShapesObeyRefusedAreRefusedAtTheGiving() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"holed": compelling(`"word": "$word", "by": "$whom"`),
	})
	s.Require().NoError(err)
	s.Empty(messages(g.Check()))
	give := func(with map[string]any) error {
		with["giver"] = "ogre-1"
		_, err := g.Give(&status.GiveInput{ID: "holed", With: with})
		return err
	}
	s.ErrorContains(give(map[string]any{"word": "dance", "whom": "ogre-1"}),
		`compelled's word "dance" is not an act this rulebook carries out`)
	s.ErrorContains(give(map[string]any{"word": "grovel", "whom": ""}),
		`compelled to grovel by nobody`)
	s.ErrorContains(give(map[string]any{"word": "approach", "whom": "ogre-1"}),
		`compelled's word "approach" is a walk and it says no direction`)
	s.NoError(give(map[string]any{"word": "grovel", "whom": "ogre-1"}))
}

// Door: Compelled.Check, the exported rule a driver calls on what it is
// handed. Every shape a driver can carry out passes; every one it cannot is
// refused, with no "effect 0" around it. Catches: the rule unexported, or
// differing from what Game.Check reads.
func (s *CompelledDataSuite) TestCompelledCheckIsTheRuleADriverCalls() {
	for name, c := range map[string]struct {
		c    status.Compelled
		says string
	}{
		"grovel":       {status.Compelled{Word: status.CompelGrovel, By: "cleric-1"}, ""},
		"holes":        {status.Compelled{Word: "$word", By: "$giver"}, ""},
		"away":         {status.Compelled{By: "cleric-1", Direction: status.CompelAway, Pace: status.PaceDash, Cornered: status.CorneredDodge}, ""},
		"bridge":       {status.Compelled{Word: "turned", By: "cleric-1", Direction: status.CompelAway, Pace: status.PaceDash, Cornered: status.CorneredDodge}, ""},
		"dance":        {status.Compelled{Word: "dance", By: "cleric-1"}, `compelled's word "dance" is not an act this rulebook carries out: the acts are grovel, or give a direction`},
		"nobody":       {status.Compelled{Word: status.CompelGrovel}, `compelled to grovel by nobody: an act names whom it answers (by: $giver, or a creature)`},
		"blank by":     {status.Compelled{Word: status.CompelGrovel, By: "  "}, `compelled to grovel by nobody: an act names whom it answers (by: $giver, or a creature)`},
		"bare walk":    {status.Compelled{Word: "flee", By: "cleric-1"}, `compelled's word "flee" is a walk and it says no direction: a walk is read from its direction (toward or away), its pace and what it does cornered`},
		"nothing":      {status.Compelled{By: "cleric-1"}, "compelled compels nothing: it names no word and no direction"},
		"way, nobody":  {status.Compelled{Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand}, "compelled goes away nobody: it names no one to measure from (by: $giver, or a creature)"},
		"act and away": {status.Compelled{Word: status.CompelGrovel, By: "cleric-1", Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand}, `compelled's word "grovel" is an act and it also goes away: a direction drives the turn, so an act takes none`},
	} {
		err := c.c.Check()
		if c.says == "" {
			s.NoError(err, name)
			continue
		}
		s.EqualError(err, c.says, name)
	}
}

// Door: the compiler, below the line. An author names whom the compulsion
// answers the way the Go shape can: "giver" (the one who gave it, as when
// whom is not written), a creature by its id, or "given <name>", a value
// the giving names (the shape's "$name"; an author never writes "$"). Each reads back off the sheet as that whom. The word stays
// held back with the rest of compelled (a world list refuses it). Catches:
// whom hard-coded to the giver, a hole let through unfilled, an empty whom.
func (s *CompelledDataSuite) TestAnAuthorNamesWhomACompulsionAnswers() {
	doc := func(whom string) json.RawMessage {
		w := ""
		if whom != "" {
			w = `, "whom": ` + whom
		}
		return json.RawMessage(`{"name": "Lured", "changes": [{"compelled": {"moves": "toward", "pace": "dash", "cornered": "dodge"` + w + `}}],
		  "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`)
	}
	for name, c := range map[string]struct {
		whom string
		with map[string]any
		by   string
	}{
		"not written":   {"", map[string]any{"giver": "ogre-1"}, "ogre-1"},
		"the giver":     {`"giver"`, map[string]any{"giver": "ogre-1"}, "ogre-1"},
		"a creature":    {`"siren-1"`, map[string]any{"giver": "ogre-1"}, "siren-1"},
		"a given value": {`"given leader"`, map[string]any{"giver": "ogre-1", "leader": "wolf-7"}, "wolf-7"},
	} {
		out, err := status.CompileStatus(&status.CompileInput{ID: "lured", Status: doc(c.whom), AllowUnreleased: true})
		s.Require().NoError(err, name)
		g, err := status.RulebookGame().WithShapes(out.Statuses)
		s.Require().NoError(err, name)
		s.Empty(messages(g.Check()), name)
		with := map[string]any{status.LinkHole: "giving#1"}
		for k, v := range c.with {
			with[k] = v
		}
		_, held, _ := took(s.T(), status.Held{}, given(s.T(), g, "lured", with))
		read, err := status.ReadSheet(held, status.SheetFacts{})
		s.Require().NoError(err, name)
		s.Require().NotNil(read.Compelled, name)
		s.Equal(status.Compelled{By: c.by, Direction: status.CompelToward, Pace: status.PaceDash, Cornered: status.CorneredDodge}, *read.Compelled, name)
	}

	_, err := status.CompileStatus(&status.CompileInput{ID: "lured", Status: doc(`""`), AllowUnreleased: true})
	s.Require().ErrorContains(err, "changes[0].compelled.whom")
	_, err = status.CompileStatus(&status.CompileInput{ID: "lured", Status: doc(`"given"`), AllowUnreleased: true})
	s.Require().ErrorContains(err, `changes[0].compelled.whom: "given" names no value; write giver, a creature's id, or given <name>`)
	_, err = status.CompileStatus(&status.CompileInput{ID: "lured", Status: doc(`"$leader"`), AllowUnreleased: true})
	s.Require().ErrorContains(err, `changes[0].compelled.whom: cannot start with "$"`)

	world, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"lured": doc(`"siren-1"`)})
	s.Require().NoError(err)
	_, err = world.Give(&status.GiveInput{ID: "lured", With: map[string]any{"giver": "ogre-1"}})
	s.Require().ErrorContains(err, "not yet released to sites")
}

// Door: Say, below the line. The compelled change says whom it answers:
// the one who gave it when whom is not written or says giver, the one its
// giving names, or the creature as written. Catches: whom dropped from the
// words an author reads back.
func (s *CompelledDataSuite) TestSayTellsWhomACompulsionAnswers() {
	say := func(whom string) string {
		w := ""
		if whom != "" {
			w = `, "whom": ` + whom
		}
		doc := `{"name": "Lured", "changes": [{"compelled": {"moves": "toward", "pace": "dash", "cornered": "dodge"` + w + `}}],
		  "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`
		out, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "lured", Status: json.RawMessage(doc)})
		s.Require().NoError(err, whom)
		s.Require().NotEmpty(out.Parts)
		return out.Parts[0].Text
	}
	const tail = ": it goes toward whom it answers, dashing, and dodges when it can get no farther"
	s.Equal("its turns are compelled by the one who gave it"+tail, say(""))
	s.Equal("its turns are compelled by the one who gave it"+tail, say(`"giver"`))
	s.Equal("its turns are compelled by the one its giving names as leader"+tail, say(`"given leader"`))
	s.Equal("its turns are compelled by siren-1"+tail, say(`"siren-1"`))
}
