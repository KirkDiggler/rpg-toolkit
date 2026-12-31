// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HolderFactsSuite is what a sheet question is asked with, written once
// (rpg-project#2072): what the check lets an effect on one read, what an
// asker puts on it, and what a creature must say to hold a status at all.
type HolderFactsSuite struct{ suite.Suite }

func TestHolderFactsSuite(t *testing.T) { suite.Run(t, new(HolderFactsSuite)) }

// sheetRows is every sheet question and the facts it is asked with, as the
// rpg-project#2072 rests-on rules them. It is written out here, not read
// from the table, so a row dropped from the table turns this red.
var sheetRows = map[string][]string{
	"armor_class":    {"armored", "shield"},
	"speed":          {"armored", "shield"},
	"appearance":     nil,
	"sheet":          nil,
	"initiative":     nil,
	"max_hit_points": nil,
	"sight":          nil,
}

// Door: Game.Check. For every sheet question, an effect narrowed by a fact
// outside its row is refused naming the fact and what the question does
// carry; each fact in its row is answerable.
func (s *HolderFactsSuite) TestEverySheetQuestionTakesOnlyTheFactsItIsAskedWith() {
	for subject, row := range sheetRows {
		s.Run(subject, func() {
			g := siteGame(s.T(), fmt.Sprintf(`{"odd": {"again": "replace", "effects": [
			  {"on": [%q], "when": [{"reach": ["melee"]}], "do": [{"kind": "bonus", "amount": 1}]}]}}`, subject))
			words := "it is asked with no facts"
			if len(row) > 0 {
				words = "it is asked with armored and shield"
			}
			s.Contains(messages(g.Check()), fmt.Sprintf(
				`odd: effect 0 narrows %q by "reach", which it is never asked with; %s`, subject, words))
			for _, fact := range row {
				g := siteGame(s.T(), fmt.Sprintf(`{"fine": {"again": "replace", "effects": [
				  {"on": [%q], "when": [{%q: ["no"]}], "do": [{"kind": "bonus", "amount": 1}]}]}}`, subject, fact))
				for _, m := range messages(g.Check()) {
					s.NotContains(m, "never asked with", fact)
				}
			}
		})
	}
}

// Door: Game.Check. Every alternative of a when is read: the second,
// narrowed by reach, is refused though the first is answerable.
func (s *HolderFactsSuite) TestEveryAlternativeOfAWhenIsChecked() {
	g := siteGame(s.T(), `{"split": {"again": "replace", "effects": [
	  {"on": ["speed"], "when": [{"armored": ["no"]}, {"reach": ["melee"]}], "do": [{"kind": "bonus", "amount": 5}]}]}}`)
	s.Equal([]string{
		`split: effect 0 narrows "speed" by "reach", which it is never asked with; it is asked with armored and shield`,
	}, messages(g.Check()))
}

// Door: Game.Check. A can a sheet asks (move, act, notice, see, speak, or
// any what at all, or a hole that may be any of them) carries only what: one narrowed by reach would refuse
// every offer, action and step of its holder, and is refused. A can told
// apart by another door's what (unequip) carries that
// door's facts, and passes.
func (s *HolderFactsSuite) TestACanTheSheetAsksTakesOnlyWhat() {
	g := siteGame(s.T(), `{
	  "rooted": {"again": "replace", "effects": [
	    {"on": ["can"], "when": [{"what": ["act"], "reach": ["melee"]}], "do": [{"kind": "cannot"}]}]},
	  "shy": {"again": "replace", "effects": [
	    {"on": ["can"], "when": [{"reach": ["melee"]}], "do": [{"kind": "cannot"}]}]},
	  "mixed": {"again": "replace", "effects": [
	    {"on": ["can"], "when": [{"what": ["unequip", "speak"], "reach": ["melee"]}], "do": [{"kind": "cannot"}]}]},
	  "held_back": {"again": "replace", "effects": [
	    {"on": ["can"], "when": [{"what": ["$what"], "reach": ["melee"]}], "do": [{"kind": "cannot"}]}]},
	  "gripped": {"again": "replace", "effects": [
	    {"on": ["can"], "when": [{"what": ["unequip"], "reach": ["melee"]}], "do": [{"kind": "cannot"}]}]}
	}`)
	s.Equal([]string{
		`held_back: effect 0 narrows "can" by "reach", which it is never asked with; it is asked with what`,
		`mixed: effect 0 narrows "can" by "reach", which it is never asked with; it is asked with what`,
		`rooted: effect 0 narrows "can" by "reach", which it is never asked with; it is asked with what`,
		`shy: effect 0 narrows "can" by "reach", which it is never asked with; it is asked with what`,
	}, messages(g.Check()))
}

// Door: Game.Check. A speed is feet: a bonus on it with dice or a damage
// type is refused where it is written, not at every read.
func (s *HolderFactsSuite) TestASpeedWithDiceIsRefusedWhereItIsWritten() {
	g := siteGame(s.T(), `{"lurching": {"again": "replace", "effects": [
	  {"on": ["speed"], "do": [{"kind": "bonus", "dice": "1d4"}]}]}}`)
	s.Equal([]string{
		`lurching: effect 0 answers "speed" with a bonus's "dice", and a speed is feet, never dice or a damage type`,
	}, messages(g.Check()))
}

// QuestionFacts is what an asker puts on a sheet question: armored and
// shield as the sheet says them, an unsaid one left out, and nothing on a
// question asked with no facts.
func (s *HolderFactsSuite) TestAQuestionCarriesWhatTheSheetSays() {
	worn := status.SheetFacts{Armored: status.SaysYes, Shield: status.SaysNo}
	s.Equal(effects.Facts{status.FacetArmored: status.Yes, status.FacetShield: status.No},
		status.QuestionFacts(status.Speed, worn))
	s.Equal(effects.Facts{status.FacetArmored: status.Yes, status.FacetShield: status.No},
		status.QuestionFacts(status.ArmorClass, worn))
	s.Equal(effects.Facts{status.FacetShield: status.No},
		status.QuestionFacts(status.Speed, status.SheetFacts{Shield: status.SaysNo}), "a stat block does not say armored")
	s.Empty(status.QuestionFacts(status.Initiative, worn))
}

// monkFacts is a level-2 monk's sheet, unarmored.
func monkFacts() status.SheetFacts {
	return status.SheetFacts{Armored: status.SaysNo, Shield: status.SaysNo, Speed: 30,
		Numbers: map[string]int{"monk_level": 2, "wis_mod": 2, "dex_mod": 3, "proficiency": 2}}
}

// Holdable is whether a creature can hold a status: a monk can hold
// Unarmored Movement; a fighter, with no monk level, cannot, and nor can a
// monster, whose stat block does not say whether it wears armor. Each
// refusal names the status, its effect, the question and what is missing.
func (s *HolderFactsSuite) TestOnlyACreatureThatCanAnswerAStatusHoldsIt() {
	movement := given(s.T(), status.RulebookGame(), "unarmored_movement", nil)
	s.Require().NoError(status.Holdable(movement, monkFacts()))

	fighter := monkFacts()
	delete(fighter.Numbers, "monk_level")
	err := status.Holdable(movement, fighter)
	s.Require().ErrorIs(err, status.ErrCannotHold)
	s.Contains(err.Error(), `unarmored_movement's "unarmored" on "speed"`)
	s.Contains(err.Error(), "monk_level")

	monster := monkFacts()
	monster.Armored = status.Unsaid
	err = status.Holdable(movement, monster)
	s.Require().ErrorIs(err, status.ErrCannotHold)
	s.EqualError(err, `status: its holder cannot answer it: unarmored_movement's "unarmored" on "speed" reads whether its holder is armored, which its sheet does not say`)
}

// AnyoneCanHold is Holdable for the least a sheet says: Unarmored Movement
// is not for anyone; a status every creature can answer is.
func (s *HolderFactsSuite) TestAStatusForAnyoneReadsNothingOnlySomeCreaturesSay() {
	s.ErrorIs(status.AnyoneCanHold(given(s.T(), status.RulebookGame(), "unarmored_movement", nil)), status.ErrCannotHold)
	s.NoError(status.AnyoneCanHold(given(s.T(), status.RulebookGame(), "dodging", nil)))
}

// Holdable reads a can the sheet asks, and only that one: a can on act
// reading a number its holder lacks cannot be held; the same reading under
// another door's what (unequip) is that door's to answer.
func (s *HolderFactsSuite) TestHoldableReadsOnlyACanTheSheetAsks() {
	g := siteGame(s.T(), `{
	  "weary": {"again": "replace", "effects": [
	    {"on": ["can"], "when": [{"what": ["act"]}], "do": [{"kind": "cannot"}, {"kind": "bonus", "amount_from": "monk_level"}]}]},
	  "clenched": {"again": "replace", "effects": [
	    {"on": ["can"], "when": [{"what": ["unequip"]}], "do": [{"kind": "cannot"}, {"kind": "bonus", "amount_from": "monk_level"}]}]}
	}`)
	fighter := monkFacts()
	delete(fighter.Numbers, "monk_level")
	s.ErrorIs(status.Holdable(given(s.T(), g, "weary", nil), fighter), status.ErrCannotHold)
	s.NoError(status.Holdable(given(s.T(), g, "clenched", nil), fighter))
}

// A can with no when answers every what a sheet asks, so it is bound: one
// reading a monk level cannot be held by a fighter, nor by anyone at all;
// it would refuse every offer, action and step of its holder.
func (s *HolderFactsSuite) TestACanWithNoWhenIsBound() {
	g := siteGame(s.T(), `{"spent": {"again": "replace", "effects": [
	  {"on": ["can"], "do": [{"kind": "cannot"}, {"kind": "bonus", "amount_from": "monk_level"}]}]}}`)
	spent := given(s.T(), g, "spent", nil)
	fighter := monkFacts()
	delete(fighter.Numbers, "monk_level")
	err := status.Holdable(spent, fighter)
	s.Require().ErrorIs(err, status.ErrCannotHold)
	s.ErrorContains(err, `spent's effect 0 on "can"`)
	s.ErrorContains(err, "monk_level")
	s.ErrorIs(status.AnyoneCanHold(spent), status.ErrCannotHold)
	s.NoError(status.Holdable(spent, monkFacts()))
}
