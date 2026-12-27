// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// AnswerLabelsSuite holds the words a rulebook status shows for the source
// of each answer: the cases the old conditions named more finely than
// their titles, and the one rule that keeps a status from half naming
// them.
type AnswerLabelsSuite struct {
	suite.Suite
}

func TestAnswerLabelsSuite(t *testing.T) { suite.Run(t, new(AnswerLabelsSuite)) }

// rulebookStatus is the rulebook's status called name.
func (s *AnswerLabelsSuite) rulebookStatus(name string) status.Status {
	for _, st := range status.Rulebook() {
		if st.Name == name {
			return st
		}
	}
	s.FailNow("no rulebook status " + name)
	return status.Status{}
}

// labels is each effect of st's labelled answers, by effect name.
func labels(st status.Status) map[string]string {
	out := map[string]string{}
	for _, effect := range st.Effects {
		for _, d := range effect.Do {
			if l := status.LabelOf(d); l != "" {
				out[effect.Name] = l
			}
		}
	}
	return out
}

// The old conditions' own words, one by one.
func (s *AnswerLabelsSuite) TestTheOldConditionsNamedCases() {
	for name, want := range map[string]map[string]string{
		// conditions/prone.go attackedOnTheFloor and attackedWhileProne
		"prone": {"on the floor": "Prone attacker", "stood over": "Prone target within 5 feet",
			"shot at lying down": "Prone target beyond 5 feet"},
		// conditions/reckless_attack.go: Reason "Reckless Attack", fixedLabel "Target is reckless"
		"reckless_attack": {"reckless": "Reckless Attack", "exposed": "Target is reckless"},
		// conditions/trait_pack_tactics.go Reason
		"pack_tactics": {"packmate beside": "Pack Tactics - ally adjacent to target"},
		// conditions/trait_immunity.go and trait_vulnerability.go RollSource Name
		"immunity":      {"immune": "Immunity"},
		"vulnerability": {"vulnerable": "Vulnerability"},
	} {
		s.Equal(want, labels(s.rulebookStatus(name)), name)
	}
	s.Equal("Damage Vulnerability", s.rulebookStatus("vulnerability").Title, "the title stays")
}

// The rule: a status that names one of its answers' sources names every
// answer that has a source, each differently, so no case of it falls back
// to the bare title beside a named sibling.
func (s *AnswerLabelsSuite) TestAStatusThatNamesOneCaseNamesThemAll() {
	for _, st := range status.Rulebook() {
		named, unnamed := map[string]string{}, []string{}
		for _, effect := range st.Effects {
			for _, d := range effect.Do {
				if !hasLabelField(d) {
					continue
				}
				if l := status.LabelOf(d); l != "" {
					if other, twice := named[l]; twice && other != effect.Name {
						s.Failf("two cases share a label", "%s: %q and %q are both %q", st.Name, other, effect.Name, l)
					}
					named[l] = effect.Name
				} else {
					unnamed = append(unnamed, effect.Name)
				}
			}
		}
		if len(named) > 0 {
			s.Empty(unnamed, "%s names some of its cases and not these", st.Name)
		}
	}
}

// hasLabelField is whether d is an answer kind that carries a Label.
func hasLabelField(d status.Do) bool {
	switch d.(type) {
	case status.Mode, status.Bonus, status.Resistance, status.Immunity, status.Vulnerability,
		status.AutoFail, status.Reroll, status.Base, status.Use, status.CritRange, status.Cannot:
		return true
	}
	return false
}

func (s *AnswerLabelsSuite) TestLabelOfIsEmptyForAStepAndAnUnlabelledAnswer() {
	s.Equal("", status.LabelOf(status.Offer{Label: "an offer's label is its own field"}))
	s.Equal("", status.LabelOf(status.Mode{Toward: status.ModeAdvantage}))
	s.Equal("Prone attacker", status.LabelOf(status.Mode{Toward: status.ModeDisadvantage, Label: "Prone attacker"}))
}

func (s *AnswerLabelsSuite) TestALabelIsDataToo() {
	dos, err := status.EncodeDos([]status.Do{status.Vulnerability{Label: "Vulnerability"}})
	s.Require().NoError(err)
	s.JSONEq(`[{"kind":"vulnerability","label":"Vulnerability"}]`, string(dos))
}

func (s *AnswerLabelsSuite) TestTheMonsterTraitsAreKnown() {
	for _, id := range []string{"immunity", "vulnerability", "pack_tactics", "undead_fortitude", "nimble_escape"} {
		s.True(status.IsMonsterTrait(id), id)
	}
	for _, id := range []string{"prone", "raging", "blessed", "no-such-status"} {
		s.False(status.IsMonsterTrait(id), id)
	}
}
