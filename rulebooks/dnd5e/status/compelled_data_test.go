// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CompelledDataSuite is the compulsion as data on a status (rpg-project#1949,
// call 21b): whom, which way, how fast and what it does cornered, checked
// in words, read off the sheet and said on it.
type CompelledDataSuite struct {
	suite.Suite
}

func TestCompelledDataSuite(t *testing.T) { suite.Run(t, new(CompelledDataSuite)) }

// compelling is a shape whose one effect compels as do (a compelled do's
// JSON fields) on the sheet.
func compelling(do string) json.RawMessage {
	return json.RawMessage(`{"again": "replace", "effects": [{"on": ["sheet"], "do": [{"kind": "compelled", ` + do + `}]}]}`)
}

// Door: Game.Check. A compulsion that cannot be carried out is refused in
// words naming what is wrong: one that compels nothing; a way measured from
// nobody; a word outside its set, for each of the three; a pace or a
// cornered with no way to go. Catches: a rule dropped, or a word let
// through that no driver could read.
func (s *CompelledDataSuite) TestACompulsionThatCannotBeCarriedOutIsRefusedInWords() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"a_nothing":  compelling(`"by": "$giver"`),
		"b_nobody":   compelling(`"direction": "away", "pace": "walk", "cornered": "stand"`),
		"c_sideways": compelling(`"by": "$giver", "direction": "sideways"`),
		"d_crawl":    compelling(`"by": "$giver", "direction": "away", "pace": "crawl"`),
		"e_weep":     compelling(`"by": "$giver", "direction": "away", "cornered": "weep"`),
		"f_nowhere":  compelling(`"word": "grovel", "by": "$giver", "pace": "dash"`),
		"g_cornered": compelling(`"word": "grovel", "by": "$giver", "cornered": "dodge"`),
	})
	s.Require().NoError(err)
	s.ElementsMatch([]string{
		`a_nothing: effect 0, do 0 ("compelled"): compelled compels nothing: it names no word and no direction`,
		`b_nobody: effect 0, do 0 ("compelled"): compelled goes away nobody: it names no one to measure from (by: $giver, or a creature)`,
		`c_sideways: effect 0, do 0 ("compelled"): direction cannot be "sideways": toward or away`,
		`d_crawl: effect 0, do 0 ("compelled"): pace cannot be "crawl": walk or dash`,
		`e_weep: effect 0, do 0 ("compelled"): cornered cannot be "weep": dodge or stand`,
		`f_nowhere: effect 0, do 0 ("compelled"): compelled says a pace ("dash") or what it does cornered ("") and no direction to go in`,
		`g_cornered: effect 0, do 0 ("compelled"): compelled says a pace ("") or what it does cornered ("dodge") and no direction to go in`,
	}, messages(g.Check()))
}

// Door: Game.Check. What a driver can read checks clean: a way from the
// giver; a way from a named creature; a word that is an act and no way; a
// word beside its data (turned's form); and holes a giving fills (commanded's
// form), a literal pace beside a direction hole included. Catches: a hole
// read as empty (a false "no direction" or "nobody").
func (s *CompelledDataSuite) TestWhatADriverCanReadChecksClean() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"cowed":   compelling(`"by": "$giver", "direction": "away", "pace": "walk", "cornered": "stand"`),
		"lured":   compelling(`"by": "siren-1", "direction": "toward", "pace": "dash", "cornered": "dodge"`),
		"grovels": compelling(`"word": "grovel", "by": "$giver"`),
		"runs":    compelling(`"word": "turned", "by": "$giver", "direction": "away", "pace": "dash", "cornered": "dodge"`),
		"chosen":  compelling(`"word": "$word", "by": "$giver", "direction": "$direction", "pace": "$pace", "cornered": "$cornered"`),
		"led":     compelling(`"by": "$leader", "direction": "$direction", "pace": "walk"`),
	})
	s.Require().NoError(err)
	s.Empty(messages(g.Check()))
}

// Door: the sheet (Game.View, SayDo). Turned reads off the sheet as data
// and says it in words: away from the one who turned it, dashing, dodging
// when cornered, its word kept beside. A word-only compulsion reads as it
// always did. Catches: the data carried and never shown.
func (s *CompelledDataSuite) TestTheSheetSaysTheCompulsionInWords() {
	g := status.RulebookGame()
	turned := given(s.T(), g, "turned", map[string]any{"giver": "cleric-1"})
	var does []string
	for _, row := range g.View(status.Held{turned}) {
		does = append(does, row.Does...)
	}
	s.Contains(does, "runs: compelled to go away from cleric-1, dashing, and to dodge when cornered (turned)")
	s.Equal("compelled to go toward siren-1, walking, and to stand when cornered",
		status.SayDo(status.Compelled{By: "siren-1", Direction: status.CompelToward, Pace: status.PaceWalk, Cornered: status.CorneredStand}))
	s.Equal("compelled to grovel by cleric-1", status.SayDo(status.Compelled{Word: "grovel", By: "cleric-1"}))
}

// Door: the world list (Game.WithWorld) and the compiler below the line. An
// author's own compulsion, "cowed" (away from the one who gave it, walking,
// standing when cornered), is written in a world's words. Until resolution
// and session read the data, the word is held back: a world list refuses it
// in words, as every held word is refused. Below the line it compiles and
// its giving reads back off the sheet as data, no word at all. Catches: a
// compelled change that loads as something else, or that a world could use
// before anything carries it out.
func (s *CompelledDataSuite) TestAnAuthorsCowedReadsBackAsData() {
	cowed := json.RawMessage(`{"name": "Cowed", "changes": [{"compelled": {"moves": "away", "pace": "walk", "cornered": "stand"}}],
	  "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`)
	world, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"cowed": cowed})
	s.Require().NoError(err)
	_, err = world.Give(&status.GiveInput{ID: "cowed", With: map[string]any{"giver": "ogre-1"}})
	s.Require().ErrorContains(err, `changes[0].compelled: "compelled" is built in the rules and not yet released to sites`)

	out, err := status.CompileStatus(&status.CompileInput{ID: "cowed", Status: cowed, AllowUnreleased: true})
	s.Require().NoError(err)
	g, err := status.RulebookGame().WithShapes(out.Statuses)
	s.Require().NoError(err)
	s.Empty(messages(g.Check()))
	_, held, _ := took(s.T(), status.Held{}, given(s.T(), g, "cowed", map[string]any{"giver": "ogre-1", status.LinkHole: "giving#1"}))
	read, err := status.ReadSheet(held, status.SheetFacts{})
	s.Require().NoError(err)
	s.Require().NotNil(read.Compelled)
	s.Equal(status.Compelled{By: "ogre-1", Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand}, *read.Compelled)
	s.Equal("cowed", read.CompelledBy)
}

// Door: the compiler, below the line. A compelled change writes all three
// of its words, each from its set, and no when: an author never gets a
// silent default in what a compulsion does. Catches: a missing word filled
// in, a when accepted that nothing reads, an unknown word let through.
func (s *CompelledDataSuite) TestACompelledChangeWritesAllThreeWordsAndNoWhen() {
	compile := func(change string) error {
		doc := `{"name": "Cowed", "changes": [` + change + `], "maintenance": [{"ends_on": "next turn"}], "again": "starts over"}`
		_, err := status.CompileStatus(&status.CompileInput{ID: "cowed", Status: json.RawMessage(doc), AllowUnreleased: true})
		return err
	}
	s.ErrorContains(compile(`{"compelled": {"moves": "away", "pace": "walk"}}`), "changes[0].compelled.cornered: is missing; write cornered: <dodge or stand>")
	s.ErrorContains(compile(`{"compelled": {"moves": "away", "cornered": "stand"}}`), "changes[0].compelled.pace: is missing; write pace: <walk or dash>")
	s.ErrorContains(compile(`{"compelled": {"pace": "walk", "cornered": "stand"}}`), "changes[0].compelled.moves: is missing; write moves: <away or toward>")
	s.ErrorContains(compile(`{"compelled": {"moves": "away", "pace": "walk", "cornered": "stand"}, "when": {"attack": "melee"}}`),
		"changes[0].when: compelled takes no when; it is in force while held")
	s.ErrorContains(compile(`{"compelled": {"moves": "sideways", "pace": "walk", "cornered": "stand"}}`), "changes[0].compelled.moves")
	s.ErrorContains(compile(`{"compelled": {"moves": "away", "pace": "walk", "cornered": "stand", "shout": "boo"}}`), "changes[0].compelled.shout: not a word of compelled")
	s.NoError(compile(`{"compelled": {"moves": "toward", "pace": "dash", "cornered": "dodge"}}`))
}
