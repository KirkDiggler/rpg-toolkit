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
// word beside its data (turned's form); a word hole and no way (an act a
// giving names); and holes a giving fills (commanded's form), a literal pace
// beside a direction hole included. Catches: a hole read as empty (a false
// "compels nothing", "no direction", "nobody" or unsaid pace).
func (s *CompelledDataSuite) TestWhatADriverCanReadChecksClean() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"cowed":   compelling(`"by": "$giver", "direction": "away", "pace": "walk", "cornered": "stand"`),
		"lured":   compelling(`"by": "siren-1", "direction": "toward", "pace": "dash", "cornered": "dodge"`),
		"grovels": compelling(`"word": "grovel", "by": "$giver"`),
		"acts":    compelling(`"word": "$word", "by": "$giver"`),
		"runs":    compelling(`"word": "turned", "by": "$giver", "direction": "away", "pace": "dash", "cornered": "dodge"`),
		"chosen":  compelling(`"word": "$word", "by": "$giver", "direction": "$direction", "pace": "$pace", "cornered": "$cornered"`),
		"led":     compelling(`"by": "$leader", "direction": "$direction", "pace": "walk", "cornered": "$cornered"`),
		"comes":   compelling(`"word": "approach", "by": "$giver", "direction": "toward", "pace": "walk", "cornered": "stand"`),
		"flees":   compelling(`"word": "flee", "by": "$giver", "direction": "away", "pace": "dash", "cornered": "stand"`),
	})
	s.Require().NoError(err)
	s.Empty(messages(g.Check()))
}

// Door: Game.Check. A Direction drives the turn; without one the Word is an
// act. So an act (grovel) beside a Direction is refused, and while the walk
// words are kept beside their data (approach, flee, turned) a walk word
// whose data goes the other way is refused: two ways to say one thing may
// not disagree. Catches: a compulsion whose word and data contradict
// loading, leaving a driver to pick a winner.
func (s *CompelledDataSuite) TestAWordAndItsDataThatDisagreeAreRefusedInWords() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"a_grovel": compelling(`"word": "grovel", "by": "$giver", "direction": "away", "pace": "walk", "cornered": "stand"`),
		"b_comes":  compelling(`"word": "approach", "by": "$giver", "direction": "away", "pace": "dash", "cornered": "dodge"`),
		"c_flees":  compelling(`"word": "flee", "by": "$giver", "direction": "toward", "pace": "dash", "cornered": "stand"`),
		"d_turned": compelling(`"word": "turned", "by": "$giver", "direction": "toward", "pace": "dash", "cornered": "dodge"`),
	})
	s.Require().NoError(err)
	s.ElementsMatch([]string{
		`a_grovel: effect 0, do 0 ("compelled"): compelled's word "grovel" is an act and it also goes away: a direction drives the turn, so an act takes none`,
		`b_comes: effect 0, do 0 ("compelled"): compelled's word "approach" goes toward and its direction says away: the word and the data must agree`,
		`c_flees: effect 0, do 0 ("compelled"): compelled's word "flee" goes away and its direction says toward: the word and the data must agree`,
		`d_turned: effect 0, do 0 ("compelled"): compelled's word "turned" goes away and its direction says toward: the word and the data must agree`,
	}, messages(g.Check()))
}

// Door: Game.Give (commanded, the rulebook's). The review's two probes,
// given through commanded's holes: approach with its data going away, and
// grovel with a direction. Each is refused at the giving, in words.
// Catches: the Check rule reading only shapes, never what a giving fills.
func (s *CompelledDataSuite) TestACommandWhoseWordAndDataDisagreeIsRefusedAtTheGiving() {
	g := status.RulebookGame()
	give := func(with map[string]any) error {
		with["giver"], with["turn_ends"] = "cleric-1", 1
		_, err := g.Give(&status.GiveInput{ID: "commanded", With: with})
		return err
	}
	s.ErrorContains(give(map[string]any{"word": "approach", "direction": "away", "pace": "dash", "cornered": "dodge"}),
		`compelled's word "approach" goes toward and its direction says away`)
	s.ErrorContains(give(map[string]any{"word": "grovel", "direction": "away", "pace": "walk", "cornered": "stand"}),
		`compelled's word "grovel" is an act and it also goes away`)
	s.ErrorContains(give(map[string]any{"word": "approach", "direction": "away", "pace": "", "cornered": ""}),
		`compelled goes away and does not say both its pace ("") and what it does cornered ("")`)
	s.NoError(give(map[string]any{"word": "approach", "direction": "toward", "pace": "walk", "cornered": "stand"}))
	s.NoError(give(map[string]any{"word": "grovel", "direction": "", "pace": "", "cornered": ""}))
}

// Door: Game.Check. A Direction needs its Pace and its Cornered, as an
// author's compelled change does: no silent default on either path. A hole
// counts as said (the giving fills it and is checked again). Catches: a
// driver left to invent how fast or what to do when cornered.
func (s *CompelledDataSuite) TestADirectionWithoutItsPaceOrCorneredIsRefusedInWords() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"a_bare":   compelling(`"by": "$giver", "direction": "away"`),
		"b_pace":   compelling(`"by": "$giver", "direction": "away", "pace": "walk"`),
		"c_corner": compelling(`"by": "$giver", "direction": "toward", "cornered": "stand"`),
		"d_holed":  compelling(`"by": "$giver", "direction": "$direction", "pace": "$pace"`),
	})
	s.Require().NoError(err)
	s.ElementsMatch([]string{
		`a_bare: effect 0, do 0 ("compelled"): compelled goes away and does not say both its pace ("") and what it does cornered (""): a direction needs both (pace: walk or dash; cornered: dodge or stand)`,
		`b_pace: effect 0, do 0 ("compelled"): compelled goes away and does not say both its pace ("walk") and what it does cornered (""): a direction needs both (pace: walk or dash; cornered: dodge or stand)`,
		`c_corner: effect 0, do 0 ("compelled"): compelled goes toward and does not say both its pace ("") and what it does cornered ("stand"): a direction needs both (pace: walk or dash; cornered: dodge or stand)`,
		`d_holed: effect 0, do 0 ("compelled"): compelled goes toward and does not say both its pace ("walk") and what it does cornered (""): a direction needs both (pace: walk or dash; cornered: dodge or stand)`,
	}, messages(g.Check()))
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
