// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RulebookSuite holds the six families together as the rulebook's one
// set, and against the old conditions registry they replace.
type RulebookSuite struct{ suite.Suite }

func TestRulebookSuite(t *testing.T) { suite.Run(t, new(RulebookSuite)) }

func (s *RulebookSuite) TestTheSetIsSound() {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.Empty(g.Check())
}

// The leaf refuses a drain, a fill or an offer's price that names a
// resource no status declares (pools.Undeclared): every rulebook status
// names only resources its owner declares, the status itself or the one
// its effect draws From, so none leans on a pool being planted.
func (s *RulebookSuite) TestEveryResourceNamedIsDeclared() {
	byName := map[string]status.Status{}
	for _, st := range status.Rulebook() {
		byName[st.Name] = st
	}
	declared := func(owner, name string) bool {
		_, ok := byName[owner].Resources[name]
		return ok
	}
	for _, st := range status.Rulebook() {
		for _, e := range st.Effects {
			owner := st.Name
			if e.From != "" {
				owner = e.From
			}
			for _, change := range []map[string]pools.Amount{e.Drain, e.Fill} {
				for name := range change {
					s.True(declared(owner, name), "%s, effect %q: %s declares %q", st.Name, e.Name, owner, name)
				}
			}
			for _, offer := range status.Of[status.Offer](e.Do) {
				for payer, price := range offer.Costs {
					for name, n := range price {
						s.GreaterOrEqual(n, 0, "%s's offer: a price is never negative", st.Name)
						if payer != status.TurnCost && payer != status.PoolCost {
							s.True(declared(payer, name), "%s's offer: %s declares %q", st.Name, payer, name)
						}
					}
				}
			}
		}
	}
}

func (s *RulebookSuite) TestIdsAreUnique() {
	seen := map[string]bool{}
	for _, st := range status.Rulebook() {
		s.False(seen[st.Name], "%q is declared twice", st.Name)
		seen[st.Name] = true
	}
}

// Every rulebook status goes through the data form and comes back as it
// was: what a Go value says, its JSON says.
func (s *RulebookSuite) TestEveryStatusRoundTrips() {
	for _, st := range status.Rulebook() {
		text, err := status.Encode(st)
		s.Require().NoError(err, st.Name)
		back, err := status.Decode("decoded", text)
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
			rows := status.RulebookGame().Rows(&status.RowsInput{Who: "someone", Held: held, Asked: e.On,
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
	rulebookMartial = []string{"raging", "frenzied", "brutal_critical", "reckless_attack", "danger_sense", "unarmored_defense",
		"unarmored_movement", "improved_critical", "martial_arts", "sneak_attack", "open_hand_technique",
		"assassinate"}
	rulebookSpellsclocks = []string{"blade_ward", "true_strike", "vicious_mockery", "guiding_bolt", "shillelagh",
		"sanctuary", "sanctuary_immune", "commanded"}
	rulebookSpellscreature = []string{"blessed", "baned", "shield_of_faith", "faerie_fire", "divine_favor",
		"guided", "resistance", "inspired"}
	rulebookStandard = []string{"prone", "poisoned", "blinded", "dodging", "disengaging", "hidden", "helped",
		"opportunity_attack", "surprised", "yet_to_act"}
	rulebookStyles = []string{"fighting_style_archery", "fighting_style_defense", "fighting_style_dueling",
		"fighting_style_great_weapon_fighting", "fighting_style_protection", "fighting_style_two_weapon_fighting"}
	rulebookTraits        = []string{"immunity", "vulnerability", "pack_tactics", "undead_fortitude", "nimble_escape"}
	rulebookCleric        = []string{"warding_flare", "wrath_of_the_storm", "war_priest", "disciple_of_life", "turned"}
	rulebookBard          = []string{"jack_of_all_trades", "song_of_rest", "rest_song", "lore_bonus_proficiencies", "cutting_words"}
	rulebookSorcerer      = []string{"draconic_resilience", "dragon_ancestor"}
	rulebookRaces         = []string{"dwarven_toughness"}
	rulebookExhaustion    = []string{"exhaustion"}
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
	for _, ids := range [][]string{rulebookStandard, rulebookExhaustion, rulebookTraits, rulebookMartial, rulebookStyles,
		rulebookSpellscreature, rulebookSpellsclocks, rulebookCleric, rulebookBard, rulebookSorcerer, rulebookRaces, rulebookConcentration, rulebookLasting, rulebookPlaces, rulebookSenses} {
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
