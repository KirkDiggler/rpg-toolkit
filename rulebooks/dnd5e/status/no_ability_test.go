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

// A roll can use no ability at all: a death save, in the 2014 rules, is a
// saving throw tied to no ability score (rpg-project#1994). NoAbility is
// a value of the ability fact, so a When can name it and an event can
// state it. It is never a score: nothing rolled or looked up takes it.
type NoAbilitySuite struct{ suite.Suite }

func TestNoAbilitySuite(t *testing.T) { suite.Run(t, new(NoAbilitySuite)) }

// answerFor is the answer of the effect called name among said.
func (s *NoAbilitySuite) answerFor(said []status.Answer, name string) status.Answer {
	for _, a := range said {
		if a.Effect == name && !a.Ending {
			return a
		}
	}
	s.Failf("no answer", "no answer from %q in %+v", name, said)
	return status.Answer{}
}

// Dodging's Dexterity-save advantage does not apply to a save that uses no
// ability: the event says what is true of it, so the When is decided, not
// left depending on a missing fact.
func (s *NoAbilitySuite) TestADexWhenDoesNotApplyToASaveWithNoAbility() {
	dodging := given(s.T(), status.RulebookGame(), "dodging", nil)
	held := status.Held{dodging}

	said, _, _ := held.Preview(event(status.Save, facts{status.FacetAbility: status.NoAbility}))
	got := s.answerFor(said, "dex saves")

	s.Equal(effects.DoesNotApply, got.State, got.Why)
	s.Equal(status.FacetAbility, got.Facet)
	s.Equal(status.NoAbility, got.Got)
	s.Equal("It uses no ability", status.WhyInWords(got, ""))
	s.Empty(status.Of[status.Mode](asked(held, event(status.Save, facts{status.FacetAbility: status.NoAbility}))),
		"no advantage on a save with no ability")

	said, _, _ = held.Preview(event(status.Save, facts{}))
	s.Equal(effects.Depends, s.answerFor(said, "dex saves").State, "a save that says nothing still depends")
}

// A When may name NoAbility: it decodes, applies to an event that states
// it, and does not apply to one that uses a score.
func (s *NoAbilitySuite) TestAWhenNamingNoAbilityApplies() {
	st := decoded(s.T(), `{"again": "replace", "effects": [
	  {"name": "steady", "on": ["save"], "when": [{"ability": ["none"]}], "do": [{"kind": "mode", "toward": "advantage"}]}
	]}`)
	held := status.Held{st}

	said, _, _ := held.Preview(event(status.Save, facts{status.FacetAbility: status.NoAbility}))
	s.Equal(effects.Applies, s.answerFor(said, "steady").State)
	said, _, _ = held.Preview(event(status.Save, facts{status.FacetAbility: status.Dex}))
	s.Equal(effects.DoesNotApply, s.answerFor(said, "steady").State)

	values, closed := status.Values(status.FacetAbility)
	s.True(closed)
	s.ElementsMatch([]effects.Value{status.Str, status.Dex, status.Con, status.Int, status.Wis, status.Cha, status.NoAbility}, values)
}

// NoAbility is never a score: a save a status asks for and an ability an
// attack may use are rolled or looked up, so each refuses it at decode.
func (s *NoAbilitySuite) TestWhatIsRolledOrLookedUpRefusesNoAbility() {
	_, err := status.Decode("asks", []byte(`{"again": "replace", "effects": [
	  {"on": ["save"], "do": [{"kind": "save", "to": "holder", "ability": "none", "dc": 10}]}]}`))
	s.EqualError(err, `effect 0, do 0 ("save"): ability cannot be "none"`)

	_, err = status.Decode("uses", []byte(`{"again": "replace", "effects": [
	  {"on": ["weapon"], "do": [{"kind": "use", "ability": ["dex", "none"]}]}]}`))
	s.EqualError(err, `effect 0, do 0 ("use"): ability cannot be "none"`)
}

// An author narrows a change with the When word list: "no ability" is one
// of its values there. Every list that names a score refuses it.
func (s *NoAbilitySuite) TestAnAuthorNamesNoAbilityOnlyInAWhen() {
	out, err := status.CompileStatus(&status.CompileInput{ID: "authored",
		Status: json.RawMessage(compileStatusDoc(`{"damage":1,"when":{"ability":"no ability"}}`, ""))})
	s.Require().NoError(err)
	st := decoded(s.T(), string(out.Status))
	s.Equal([]effects.When{{status.FacetAbility: {status.NoAbility}}}, st.Effects[0].When)
	said, err := status.Say(&status.SayInput{ID: "authored",
		Status: json.RawMessage(compileStatusDoc(`{"advantage":"saves","when":{"ability":"no ability"}}`, ""))})
	s.Require().NoError(err)
	s.Equal("advantage on saving throws, only when no ability is used", said.Parts[0].Text)

	for name, doc := range map[string]string{
		"concentration": compileStatusDoc("", `{"concentration":"no ability"}`),
		"save when":     compileStatusDoc("", `{"save_when":{"on":"turn ends","ability":"no ability","dc":12,"ends_on":"success"}}`),
	} {
		_, err := status.CompileStatus(&status.CompileInput{ID: "authored", Status: json.RawMessage(doc)})
		s.ErrorIs(err, status.ErrBadStatus, name)
	}
	_, err = status.CompileStatus(&status.CompileInput{ID: "held-fast", Status: json.RawMessage(heldFastDoc),
		Until: &status.Until{Save: &status.UntilSave{Ability: "no ability", DC: 13}}})
	s.EqualError(err, `status: not a status this engine can run: until.save.ability: "no ability" is not one of: "strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"`)
}
