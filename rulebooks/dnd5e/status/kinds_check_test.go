// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GameCheckSuite is the bench's compile_test.go, against a game's
// statuses: the whole-set check, and building a game from the rulebook's
// statuses and a site's.
type GameCheckSuite struct{ suite.Suite }

func TestGameCheckSuite(t *testing.T) { suite.Run(t, new(GameCheckSuite)) }

// messages is problems as their messages.
func messages(problems []error) []string {
	out := []string{}
	for _, p := range problems {
		out = append(out, p.Error())
	}
	return out
}

// A set with one of each thing the check finds.
func (s *GameCheckSuite) TestEachThingTheCheckFinds() {
	s.Equal([]string{
		`battle-master: effect 0 offers "trip attack" for "dise", which "battle-master" does not have`,
		`battle-master: effect 0 offers "trip attack" at a cost from "battle-mastr", which the game does not have`,
		`battle-master: effect 0 offers "riposte", and nothing here hears a yes`,
		`bless: effect 0 applies "blesed", which the game does not have`,
		`bless: effect 0 applies "concentrating" and leaves its $link empty`,
		`bless: effect 0 applies "concentrating": given "lnik", which the status has no hole, resource or number for`,
		`bless: effect 0 ends "bane", which the game does not have`,
		`concentrating: effect 0 asks for a save for "concentration", and nothing here hears the result`,
		`divine-smite: effect 0 works from "spell-slot", which the game does not have`,
		`divine-smite: effect 1: unknown fact "slot"`,
		`divine-smite: effect 1 uses "slits", which "spell-slots" does not have`,
	}, messages(siteGame(s.T(), benchBroken).Check()))
}

// Every set the other suites use is sound, but one: the wet-match gives
// burning without the damage it needs.
func (s *GameCheckSuite) TestEveryBenchSet() {
	for name, set := range map[string]string{
		"book": benchBook, "endings": benchEndings, "choices": benchChoices, "spells": benchSpells,
		"pooled": benchPooled, "stored": benchStored, "saves": benchSaves, "shared": benchShared,
		"conditions": benchConditions, "survey": benchSurvey, "lifecycle": benchLifecycle,
		"reactions": benchReactions, "fight": benchFight, "refusals": benchRefusals,
	} {
		s.Empty(messages(siteGame(s.T(), set).Check()), name)
	}
	s.Equal([]string{`wet-match: effect 0 applies "burning" and leaves its $damage empty`},
		messages(siteGame(s.T(), benchFires).Check()))
}

// The three refusals the plan names: a status that does not exist, a roll
// nobody hears, a hole nobody fills.
func (s *GameCheckSuite) TestTheThreeRefusals() {
	g := siteGame(s.T(), `{
	  "hex": {"again": "replace", "effects": [{"on": ["cast"], "do": [
	    {"kind": "apply", "status": "hexd", "to": "target"},
	    {"kind": "apply", "status": "cursed", "to": "target"},
	    {"kind": "roll", "to": "target", "against": 10, "for": "hex"}]}]},
	  "cursed": {"again": "replace", "effects": [{"on": ["check"], "do": [{"kind": "bonus", "dice": "$die"}]}]}
	}`)
	s.Equal([]string{
		`hex: effect 0 applies "hexd", which the game does not have`,
		`hex: effect 0 applies "cursed" and leaves its $die empty`,
		`hex: effect 0 asks for a roll for "hex", and nothing here hears the result`,
	}, messages(g.Check()))
}

// A hand-written offer carries the words a player is shown: an offer with
// no label, or no sentence, is refused, naming the status and the offer.
func (s *GameCheckSuite) TestAWordlessOfferIsRefused() {
	g := siteGame(s.T(), `{
	  "parry": {"again": "replace", "effects": [
	    {"on": ["attack"], "do": [{"kind": "offer", "to": "holder", "for": "parry"}]},
	    {"on": ["hit"], "do": [{"kind": "offer", "to": "holder", "for": "riposte", "label": "Riposte"}]},
	    {"on": ["damage"], "do": [{"kind": "offer", "to": "holder", "for": "duck", "says": "Duck under the blow?"}]},
	    {"on": ["choice"], "when": [{"for": ["parry", "riposte", "duck"], "choice": ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}]}
	}`)
	s.Equal([]string{
		`parry: effect 0 offers "parry" with no label: a player is shown the offer's words, never its for`,
		`parry: effect 0 offers "parry" with no says: a player is shown the offer's words, never its for`,
		`parry: effect 1 offers "riposte" with no says: a player is shown the offer's words, never its for`,
		`parry: effect 2 offers "duck" with no label: a player is shown the offer's words, never its for`,
	}, messages(g.Check()))
}

// A roll is heard by an ending as well as by an effect.
func (s *GameCheckSuite) TestARollHeardByAnEnding() {
	g := siteGame(s.T(), `{
	  "frozen": {"again": "replace", "ends": [{"on": ["roll_result"], "when": [{"for": ["thaw"], "roll": ["passed"]}]}],
	    "effects": [{"on": ["turn_start"], "do": [{"kind": "roll", "to": "holder", "against": 10, "for": "thaw"}]}]}
	}`)
	s.Empty(g.Check())
}

// Each status's own check is part of the whole: a status without again,
// and a hole that stands in where a pool's size goes.
func (s *GameCheckSuite) TestEachStatusIsReadToo() {
	g := siteGame(s.T(), `{
	  "careless": {"effects": [{"on": ["attack"], "do": [{"kind": "bonus", "amount": 1}]}]},
	  "ward": {"again": "replace", "resources": {"ward": {"max": "$ward", "start": "$ward"}}, "ends_when_empty": ["ward"],
	    "effects": [{"on": ["hurt"], "drain": {"ward": "damage"}, "do": [{"kind": "show", "what": "$glow"}]}]},
	  "lucky": {"again": "replace", "effects": [{"on": ["damage"], "once_per": "turn_start", "do": [{"kind": "bonus", "dice": "$die"}]}]}
	}`)
	s.Equal([]string{
		`careless: again is not set: write "replace", "stack", "overlap", "ignore" or "deepen"`,
		`lucky: effect 0 is once per turn_start and has no name to keep its mark under`,
	}, messages(g.Check()))
}

// A world entry with a rulebook status's id is left out, not refused: the
// game is built, the name is the rulebook's, and the rest of the list
// plays.
func (s *GameCheckSuite) TestAWorldEntryWithARulebookIDIsLeftOut() {
	blessed := status.Status{Name: "blessed", Title: "Blessed", Again: effects.Overlap, Effects: []status.Effect{
		{On: []effects.Subject{status.Attack, status.Save}, Do: []status.Do{status.Bonus{Dice: "1d4"}}},
	}}
	g, err := status.NewGame(&status.GameInput{
		Rulebook: []status.Status{blessed},
		World: map[string]json.RawMessage{
			"drunk":   json.RawMessage(`{"name": "Drunk"}`),
			"blessed": json.RawMessage(`{"name": "Blessed by the cook"}`),
		},
	})
	s.Require().NoError(err)
	s.True(g.Has("drunk"))
	got := given(s.T(), g, "blessed", nil)
	s.NotEmpty(got.Effects, "the rulebook's blessed, not the world's")
}

func (s *GameCheckSuite) TestOtherRefusalsBuildingAGame() {
	plain := status.Status{Name: "plain", Again: effects.Replace}
	for _, bad := range []struct {
		name string
		in   *status.GameInput
		err  string
	}{
		{"no input", nil, "status: a game needs an input"},
		{"a rulebook status with no name", &status.GameInput{Rulebook: []status.Status{{Again: effects.Replace}}},
			"status: rulebook status 0 has no name"},
		{"two rulebook statuses with one name", &status.GameInput{Rulebook: []status.Status{plain, plain}},
			`status: two rulebook statuses are called "plain"`},
		{"a nil do", &status.GameInput{Rulebook: []status.Status{{Name: "odd", Again: effects.Replace,
			Effects: []status.Effect{{On: []effects.Subject{status.Attack}, Do: []status.Do{nil}}}}}},
			`status: rulebook status "odd": effect 0, do 0: <nil> is not a kind`},
		{"a world status with no id", &status.GameInput{World: map[string]json.RawMessage{"": json.RawMessage(`{}`)}},
			`status: world status id "" cannot name a ref: id cannot be empty`},
		{"an empty world status", &status.GameInput{World: map[string]json.RawMessage{"drunk": nil}},
			`status: world status "drunk" is empty`},
	} {
		_, err := status.NewGame(bad.in)
		s.EqualError(err, bad.err, bad.name)
	}
}

// The rulebook's statuses and those written beside them are one set: the
// check reads across them, and either can give the other.
func (s *GameCheckSuite) TestRulebookAndShapesAreOneSet() {
	prone := status.Status{Name: "prone", Again: effects.Replace, Effects: []status.Effect{
		{On: []effects.Subject{status.Attacked}, When: []effects.When{{status.FacetReach: {status.Melee}}},
			Do: []status.Do{status.Mode{Toward: status.ModeAdvantage}}},
	}}
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{prone}})
	s.Require().NoError(err)
	g, err = g.WithShapes(map[string]json.RawMessage{"tripwire": json.RawMessage(`{"again": "replace", "effects": [
		  {"on": ["damage"], "do": [{"kind": "apply", "status": "prone", "to": "target"}, {"kind": "apply", "status": "tangled", "to": "target"}]}]}`)})
	s.Require().NoError(err)
	s.Equal([]string{`tripwire: effect 0 applies "tangled", which the game does not have`}, messages(g.Check()))

	given := given(s.T(), g, "prone", nil)
	s.Equal(status.ModeAdvantage, rollMode(asked(status.Held{given}, event(status.Attacked, facts{status.FacetReach: status.Melee}))))
}

// A sheet number is asked with only the facts its question carries: speed
// and armor class with armored and shield, initiative (and maximum hit
// points, appearance, what compels a turn) with none. An effect on one that narrows by any other fact
// cannot be answered when it is asked, and the creature's read refuses:
// for speed, every turn crossing of its holder's fight (rpg-project#2072).
// So it is refused where it is written, naming the fact. Narrowing by
// armored, shield or the status's own resource is answerable.
func (s *GameCheckSuite) TestAStrictQuestionNarrowedByAFactItIsNotAskedWithIsRefused() {
	g := siteGame(s.T(), `{
	  "hobbled": {"again": "replace", "effects": [
	    {"on": ["speed"], "when": [{"reach": ["melee"]}], "do": [{"kind": "bonus", "amount": -10}]}]},
	  "braced": {"again": "replace", "effects": [
	    {"on": ["armor_class"], "when": [{"ability": ["str"]}], "do": [{"kind": "bonus", "amount": 1}]}]},
	  "eager": {"again": "replace", "effects": [
	    {"on": ["initiative"], "when": [{"reach": ["melee"]}], "do": [{"kind": "bonus", "amount": 2}]}]},
	  "nimble": {"again": "replace", "resources": {"steps": {"max": 3}}, "effects": [
	    {"on": ["speed"], "when": [{"armored": ["no"], "shield": ["no"]}], "do": [{"kind": "bonus", "amount": 10}]},
	    {"on": ["speed"], "when": [{"steps": ["some"]}], "do": [{"kind": "bonus", "amount": 5}]},
	    {"on": ["armor_class"], "when": [{"armored": ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}]}
	}`)
	s.Equal([]string{
		`braced: effect 0 narrows "armor_class" by "ability", which it is never asked with; it is asked with armored and shield`,
		`eager: effect 0 narrows "initiative" by "reach", which it is never asked with; it is asked with no facts`,
		`hobbled: effect 0 narrows "speed" by "reach", which it is never asked with; it is asked with armored and shield`,
	}, messages(g.Check()))
}

// Every rulebook status's answer to a strict question is answerable.
func (s *GameCheckSuite) TestTheRulebookNarrowsNoStrictQuestionByAFactItIsNotAskedWith() {
	s.Empty(messages(status.RulebookGame().Check()))
}

// A world's list is compiled through the same check, and its own words
// already refuse a when on a sheet number its change cannot take: the
// world vocabulary has no speed or armor class change today, and an
// initiative change takes no when.
func (s *GameCheckSuite) TestAWorldSheetNumberTakesNoFactItIsNotAskedWith() {
	problems := status.CheckWorld(map[string]json.RawMessage{"keen": json.RawMessage(
		`{"name":"Keen","changes":[{"initiative":2,"when":{"attack":"melee"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)}, "keen")
	s.Require().Len(problems, 1)
	s.Contains(problems[0].Error(), "initiative cannot be narrowed by attack")
}
