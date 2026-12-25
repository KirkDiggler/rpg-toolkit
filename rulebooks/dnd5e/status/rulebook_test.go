// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RulebookSuite holds the six families together as the rulebook's one
// set, and against the old conditions registry they replace.
type RulebookSuite struct{ suite.Suite }

func TestRulebookSuite(t *testing.T) { suite.Run(t, new(RulebookSuite)) }

// rulebookExceptions are the old registry's ids that have no status of the
// same bare id, each with why.
var rulebookExceptions = map[string]string{
	// The carrier every site status and every linked giving landed as
	// (conditions/linked_condition.go): a coordinator record and one record
	// per recipient, not a condition. A site status is now its own status by
	// its own id, and a giving to several creatures shares a link (law 13,
	// Apply.Link and End.Link), so nothing takes its place here.
	"linked-effects": "machinery: the linked-record carrier, replaced by statuses with links",
}

func (s *RulebookSuite) TestTheSetIsSound() {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.Empty(g.Check())
}

func (s *RulebookSuite) TestIdsAreUnique() {
	seen := map[string]bool{}
	for _, st := range status.Rulebook() {
		s.False(seen[st.Name], "%q is declared twice", st.Name)
		seen[st.Name] = true
	}
}

func (s *RulebookSuite) TestEveryOldConditionHasAStatus() {
	ids := map[string]bool{}
	for _, st := range status.Rulebook() {
		ids[st.Name] = true
	}
	for _, text := range conditions.RegisteredRefs() {
		ref, err := core.ParseString(text)
		s.Require().NoError(err)
		if _, excepted := rulebookExceptions[ref.ID]; excepted {
			s.False(ids[ref.ID], "%s is excepted but has a status: drop the exception", ref.ID)
			continue
		}
		s.True(ids[ref.ID], "%s (%s) has no status and no exception", ref.ID, text)
	}
}

// Every rulebook status goes through the data form and comes back as it
// was: what a Go value says, its JSON says.
func (s *RulebookSuite) TestEveryStatusRoundTrips() {
	for _, st := range status.Rulebook() {
		text, err := status.Encode(st)
		s.Require().NoError(err, st.Name)
		back, err := status.Decode(text)
		s.Require().NoError(err, "%s: %s", st.Name, text)
		back.Name = st.Name
		s.Equal(st, back, st.Name)
	}
}

// Every effect of every rulebook status reads as words: each do has
// SayDo text, and its row carries the status's title and what it does; an
// effect that does nothing changes its resources.
func (s *RulebookSuite) TestEveryEffectSaysWhatItDoes() {
	for _, st := range status.Rulebook() {
		held := status.Held{st}
		for i, e := range st.Effects {
			for j, do := range e.Do {
				s.NotEmpty(status.SayDo(do), "%s effect %d do %d (%T)", st.Name, i, j, do)
			}
			if len(e.Do) == 0 {
				s.NotEmpty(e.Change, "%s effect %d does nothing and changes nothing", st.Name, i)
				continue // a row that does nothing a player sees is left out
			}
			rows := status.Rows(&status.RowsInput{Who: "someone", Held: held, Asked: e.On,
				Answers: []status.Answer{{Status: st.Name, Effect: e.Name, State: effects.Applies, Do: e.Do}}})
			s.Require().NotEmpty(rows, "%s effect %d", st.Name, i)
			s.Equal(effects.Applies, rows[0].State, "%s effect %d", st.Name, i)
			s.NotEmpty(rows[0].Title, "%s effect %d", st.Name, i)
			s.NotEmpty(rows[0].Does, "%s effect %d", st.Name, i)
		}
	}
}

// The families' statuses, by id in the order each family declares them.
// They are read out of [status.Rulebook] by id, not through an
// export_test.go: a package-external type check (combat's
// member_widening_test.go) reads status_test without the internal test
// files, and must still type-check it.
var (
	rulebookMartial = []string{"raging", "brutal_critical", "reckless_attack", "unarmored_defense",
		"improved_critical", "martial_arts", "sneak_attack"}
	rulebookSpellsclocks = []string{"blade_ward", "true_strike", "vicious_mockery", "guiding_bolt", "shillelagh",
		"sanctuary", "sanctuary_immune", "commanded"}
	rulebookSpellscreature = []string{"blessed", "baned", "shield_of_faith", "faerie_fire", "divine_favor",
		"guided", "resistance", "inspired"}
	rulebookStandard = []string{"prone", "poisoned", "blinded", "dodging", "disengaging", "hidden", "helped",
		"opportunity_attack"}
	rulebookStyles = []string{"fighting_style_archery", "fighting_style_defense", "fighting_style_dueling",
		"fighting_style_great_weapon_fighting", "fighting_style_protection", "fighting_style_two_weapon_fighting"}
	rulebookTraits        = []string{"immunity", "vulnerability", "pack_tactics", "undead_fortitude", "nimble_escape"}
	rulebookCleric        = []string{"warding_flare", "wrath_of_the_storm"}
	rulebookConcentration = []string{status.ConcentratingID}
	rulebookLasting       = []string{status.SpellLastingID}
	rulebookPlaces        = []string{status.FogCloudID}
	rulebookSenses        = []string{status.DarkvisionID, status.BlindsightID, status.BlindsightOnlyID, status.TruesightID}
)

// rulebookFamily is the rulebook's statuses called ids, in that order. It
// fails the test if one is missing.
func rulebookFamily(t *testing.T, ids []string) []status.Status {
	t.Helper()
	byID := map[string]status.Status{}
	for _, st := range status.Rulebook() {
		byID[st.Name] = st
	}
	out := make([]status.Status, len(ids))
	for i, id := range ids {
		st, ok := byID[id]
		require.True(t, ok, "the rulebook has no %q", id)
		out[i] = st
	}
	return out
}

// Every rulebook status is in exactly one family, so a family's suite sees
// all of it.
func (s *RulebookSuite) TestTheFamiliesAreTheRulebook() {
	var all []string
	for _, ids := range [][]string{rulebookStandard, rulebookTraits, rulebookMartial, rulebookStyles,
		rulebookSpellscreature, rulebookSpellsclocks, rulebookCleric, rulebookConcentration, rulebookLasting, rulebookPlaces, rulebookSenses} {
		all = append(all, ids...)
	}
	var names []string
	for _, st := range status.Rulebook() {
		names = append(names, st.Name)
	}
	s.Equal(names, all)
}

// Every status the rulebook names — an Apply's or an End's, a When on
// FacetStatus, and the concentrating its spells' castings give under their
// link (rulebook_spellscreature.go) — is a rulebook status, but for the
// one a site writes: "antidote", which cures poisoned (an item's status,
// the old PoisonedCure). A hole ("$giver") names no status.
func (s *RulebookSuite) TestEveryNamedStatusIsInTheRulebook() {
	have := map[string]bool{}
	for _, st := range status.Rulebook() {
		have[st.Name] = true
	}
	named := map[string]string{
		status.ConcentratingID: "the castings of bless, bane, shield of faith, faerie fire, divine favor, guidance, resistance and true strike",
		status.SpellLastingID:  "every maintained spell's casting",
	}
	whens := func(at string, ws []effects.When) {
		for _, w := range ws {
			for _, v := range w[status.FacetStatus] {
				named[string(v)] = at
			}
		}
	}
	for _, st := range status.Rulebook() {
		for _, e := range st.Ends {
			whens(st.Name+" ending "+e.Name, e.When)
		}
		for _, e := range st.Effects {
			whens(st.Name+" effect "+e.Name, e.When)
			for _, d := range e.Do {
				switch d := d.(type) {
				case status.Apply:
					named[d.Status] = st.Name + " applies"
				case status.End:
					named[d.Status] = st.Name + " ends"
				}
			}
		}
	}
	for name, at := range named {
		if name == "" || strings.HasPrefix(name, "$") || name == "antidote" {
			continue
		}
		s.True(have[name], "%s names %q, which the rulebook does not have", at, name)
	}
	s.Contains(named, "antidote", "the one site status the rulebook names")
}
