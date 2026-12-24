// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestASecondDodgeUnderTheSameLinkKeepsTheNewDodging: the hero dodges
// while she holds the dodging her first Dodge gave under the same link.
// The giving starts over: she holds dodging once, under the link, and no
// ending is told, since a removal landed at that address would take off
// the new holding with the old; the outcome says it started over.
func (s *ActivateStatusTestSuite) TestASecondDodgeUnderTheSameLinkKeepsTheNewDodging() {
	held := status.Data{ID: "dodging", Link: useLink, With: map[string]any{status.GiverHole: heroID}}
	out, err := s.activate(refs.CombatAbilities.Dodge(), "", facedRoller{d20: 20, other: 1},
		s.scene(s.fixtures.barbarian(2), held)...)
	s.Require().NoError(err)

	s.Equal(map[string]string{"dodging": useLink}, s.holds(out, heroID), "she holds the new dodging")
	s.Empty(endedReasons(out), "the old one started over; it is no ending")
	outcome, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok)
	s.True(outcome.StartedOver, "the outcome says the giving started over")
}

// ponderBlock is a status a thing gives that shows its words when given
// and starts over when given again.
const ponderBlock = `{"name":"Pondering","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],` +
	`"when_given":["fade_out",{"words":"You ponder the orb."},"fade_in"],"again":"starts over"}`

// ponderThing is a thing whose effect gives the hero pondering.
func ponderThing() *combatActions.Definition {
	return &combatActions.Definition{
		Ref:  core.Ref{Module: "site", Type: "items", ID: "orb"},
		Name: "Orb",
		Effect: &combatActions.EffectProfile{
			To: combatActions.EffectSelf, Status: &combatActions.StatusGiving{ID: "ponder", Defined: json.RawMessage(ponderBlock), Again: combatActions.StatusAgainStartsOver},
		},
	}
}

// TestAThingsStatusShowsItsWordsWhenGivenAndWhenItStartsOver: the hero
// uses the orb; its status's words, as the root compiled them, are on the
// outcome. Used again while she holds it, the status starts over: the
// outcome says so and carries the words again, and no ending is told.
func (s *ActivateStatusTestSuite) TestAThingsStatusShowsItsWordsWhenGivenAndWhenItStartsOver() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	compiled, err := status.CompileStatus(&status.CompileInput{ID: "ponder", Status: json.RawMessage(ponderBlock), AllowUnreleased: true})
	s.Require().NoError(err)
	maps.Copy(site, compiled.Site)
	s.scenes.game, err = status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	words := []WhenGivenDone{
		{Kind: status.WhenGivenFadeOut, ForCaller: true},
		{Kind: status.WhenGivenWords, Text: "You ponder the orb.", ForCaller: true},
		{Kind: status.WhenGivenFadeIn, ForCaller: true},
	}

	use := func(held ...status.Data) (*Output, ActivationOutcome) {
		machine, err := NewAction(&ActionInput{Definition: *ponderThing(), AttackerID: heroID, StatusApplicationID: "orb-1"})
		s.Require().NoError(err)
		out, err := s.resolve(machine, dice.NewRoller(), nil, s.scene(s.fixtures.barbarian(2), held...)...)
		s.Require().NoError(err)
		outcome, ok := out.Outcome.(ActivationOutcome)
		s.Require().True(ok)
		return out, outcome
	}

	first, outcome := use()
	s.Equal(map[string]string{"ponder": "orb-1"}, s.holds(first, heroID))
	s.False(outcome.StartedOver, "a first giving does not start over")
	s.Equal(words, outcome.WhenGiven, "the status's words are shown when given")

	again, outcome := use(statusesOf(first, heroID)...)
	after := statusesOf(again, heroID)
	if after == nil {
		after = statusesOf(first, heroID) // nothing changed on her sheet, so nothing was written back
	}
	s.Equal(map[string]string{"ponder": "orb-1"}, links(after), "she holds it once")
	s.True(outcome.StartedOver, "the second giving started over")
	s.Equal(words, outcome.WhenGiven, "and shows its words again")
	s.Empty(endedReasons(again), "the old holding is renewed, not ended")
}
