// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

// BystanderFactsSuite is what a bystander's moment carries (other_rolled,
// other_attacked), written once: a status narrowed by a fact its moment
// never carries would depend at every roll near its holder, so the check
// refuses it in words, as it does a sheet question's.
type BystanderFactsSuite struct{ suite.Suite }

func TestBystanderFactsSuite(t *testing.T) { suite.Run(t, new(BystanderFactsSuite)) }

// bystanderRows is what each bystander's moment carries, as resolution's
// askers put it (other_attacked: statusOtherAttackedEvent). It is written
// out here, not read from the table, so a fact dropped from the table turns
// this red.
var bystanderRows = map[string][]string{
	"other_rolled": {"roll_kind", "roller", "roller_ally", "seen", "within_60ft", "holder_heard"},
	"other_attacked": {
		"ability", "reach", "opportunity", "by", "attacker", "target", "within_5ft",
		"enemy_beside_target", "ally_beside_target", "target_hurt",
		"weapon", "finesse", "hands", "weapon_slot", "off_hand", "unarmed", "weapon_kind", "monk_weapon", "weapon_item",
		"spends", "target_ally", "beside_holder", "seen", "shield", "armored",
	},
}

// Door: Game.Check. The review's three probes on rpg-toolkit#3312: a
// second user at 30 feet, an armored narrowing on other_rolled, and
// roller_ally on other_attacked each passed the check and would have
// depended at every nearby roll. Each is refused, naming the fact and what
// the moment does carry.
func (s *BystanderFactsSuite) TestAFactTheMomentNeverCarriesIsRefused() {
	for _, tc := range []struct{ subject, fact, carries string }{
		{"other_rolled", "within_30ft", "roll_kind, roller, roller_ally, seen, within_60ft and holder_heard"},
		{"other_rolled", "armored", "roll_kind, roller, roller_ally, seen, within_60ft and holder_heard"},
		{"other_attacked", "roller_ally", ""},
	} {
		s.Run(tc.subject+"/"+tc.fact, func() {
			g := siteGame(s.T(), fmt.Sprintf(`{"odd": {"again": "replace", "effects": [
			  {"on": [%q], "when": [{%q: ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}]}}`, tc.subject, tc.fact))
			want := fmt.Sprintf(`odd: effect 0 narrows %q by %q, which that moment never carries; it carries `, tc.subject, tc.fact)
			got := messages(g.Check())
			s.Require().Len(got, 1, got)
			s.Contains(got[0], want)
			s.Contains(got[0], tc.carries)
		})
	}
}

// Door: Game.Check. An ending on a bystander's moment narrowed by a fact
// it never carries would never come: refused the same way.
func (s *BystanderFactsSuite) TestAnEndingIsCheckedToo() {
	g := siteGame(s.T(), `{"odd": {"again": "replace",
	  "ends": [{"on": ["other_rolled"], "when": [{"within_30ft": ["yes"]}]}],
	  "effects": [{"on": ["save"], "do": [{"kind": "bonus", "amount": 1}]}]}}`)
	got := messages(g.Check())
	s.Require().Len(got, 1, got)
	s.Contains(got[0], `odd: ending 0 narrows "other_rolled" by "within_30ft", which that moment never carries`)
}

// bystanderValue is a value each fact of [bystanderRows] may take: "no",
// but for the facts whose values are closed words of their own.
var bystanderValue = map[string]string{
	"ability": "str", "reach": "melee", "by": "attack_roll", "weapon_kind": "melee", "spends": "none", "roll_kind": "attack",
}

// Door: Game.Check. Every fact each moment carries is answerable, and a
// word that is no event's fact (a resource the status answers itself) is
// not the moment's to carry.
func (s *BystanderFactsSuite) TestEachCarriedFactPasses() {
	for subject, row := range bystanderRows {
		for _, fact := range row {
			s.Run(subject+"/"+fact, func() {
				value, ok := bystanderValue[fact]
				if !ok {
					value = "no"
				}
				g := siteGame(s.T(), fmt.Sprintf(`{"fine": {"again": "replace", "effects": [
				  {"on": [%q], "when": [{%q: [%q]}], "do": [{"kind": "bonus", "amount": 1}]}]}}`, subject, fact, value))
				s.Empty(messages(g.Check()))
			})
		}
	}
	g := siteGame(s.T(), `{"fine": {"again": "replace", "resources": {"luck": {"max": 1}}, "effects": [
	  {"on": ["other_rolled"], "when": [{"luck": ["1+"]}], "do": [{"kind": "bonus", "amount": 1}]}]}}`)
	s.Empty(messages(g.Check()))
}

// Door: Game.Check. Every alternative of a when is read, and the roller's
// own moment (rolled) is not a bystander's: it is not bound by the rows.
func (s *BystanderFactsSuite) TestEveryAlternativeIsReadAndOnlyBystanders() {
	g := siteGame(s.T(), `{"split": {"again": "replace", "effects": [
	  {"on": ["other_rolled"], "when": [{"seen": ["yes"]}, {"within_30ft": ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}]}}`)
	got := messages(g.Check())
	s.Require().Len(got, 1, got)
	s.Contains(got[0], `narrows "other_rolled" by "within_30ft"`)

	g = siteGame(s.T(), `{"own": {"again": "replace", "effects": [
	  {"on": ["rolled"], "when": [{"within_30ft": ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}]}}`)
	s.Empty(messages(g.Check()))
}
