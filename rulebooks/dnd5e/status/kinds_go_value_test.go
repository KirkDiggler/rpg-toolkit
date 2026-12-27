// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GoValueSuite shows a status written as a Go value: rage and bless as
// composite literals with the typed constants, held in a game as the
// rulebook's, given and fired; and Encode writing any status as the data
// Decode reads.
type GoValueSuite struct{ suite.Suite }

func TestGoValueSuite(t *testing.T) { suite.Run(t, new(GoValueSuite)) }

// rage is the bench's rage, written in Go.
var rage = status.Status{
	Name:  "rage",
	Again: effects.Replace,
	Ends: []effects.Ending{
		{Name: "keeps going", On: []effects.Subject{status.TurnEnd}, Unless: []effects.Subject{status.Attack, status.Hurt}},
	},
	Effects: []status.Effect{
		{
			Name: "strong", On: []effects.Subject{status.Check, status.Save},
			When: []effects.When{{status.FacetAbility: {status.Str}}},
			Do:   []status.Do{status.Mode{Toward: status.ModeAdvantage}},
		},
		{
			Name: "hits harder", On: []effects.Subject{status.Damage},
			When: []effects.When{{status.FacetReach: {status.Melee}, status.FacetAbility: {status.Str}}},
			Do:   []status.Do{status.Bonus{Amount: 2}},
		},
		{
			Name: "shrugs it off", On: []effects.Subject{status.Damaged},
			When: []effects.When{{status.FacetType: {status.Bludgeoning, status.Piercing, status.Slashing}}},
			Do:   []status.Do{status.Resistance{}},
		},
	},
}

// bless is the bench's bless as a spell: it gives blessed and
// concentrating under the casting's link, a hole a Go value can hold.
var bless = status.Status{
	Name:  "bless",
	Again: effects.Replace,
	Effects: []status.Effect{{
		On: []effects.Subject{status.Cast},
		Do: []status.Do{
			status.Apply{Status: "blessed", To: "targets", Link: "$link"},
			status.Apply{Status: "concentrating", To: "holder", Link: "$link", With: map[string]any{"link": "$link"}},
		},
	}},
}

func (s *GoValueSuite) game() *status.Game {
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{rage, bless}})
	s.Require().NoError(err)
	g, err = g.WithShapes(map[string]json.RawMessage{
		"blessed":       json.RawMessage(`{"again": "overlap", "effects": [{"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}]}`),
		"concentrating": json.RawMessage(`{"again": "replace", "ends": [{"on": ["hurt"], "when": [{"save": ["failed"]}]}], "effects": [{"on": ["ends"], "do": [{"kind": "end", "link": "$link", "to": "everyone"}]}]}`),
	})
	s.Require().NoError(err)
	return g
}

func (s *GoValueSuite) TestTheSetIsSound() {
	s.Empty(s.game().Check())
}

func (s *GoValueSuite) TestRageGivenAndFired() {
	barbarian := status.Held{given(s.T(), s.game(), "rage", nil)}
	s.Equal(status.ModeAdvantage, rollMode(asked(barbarian, event(status.Save, facts{status.FacetAbility: status.Str}))))
	s.Equal(2, bonusAmount(asked(barbarian, event(status.Damage, facts{status.FacetReach: status.Melee, status.FacetAbility: status.Str}))))
	said := asked(barbarian, event(status.Damaged, facts{status.FacetType: status.Slashing}))
	s.Equal(5, status.Taken(11, said), "slashing is halved")

	_, barbarian = barbarian.Fire(event(status.Attack, nil))
	_, barbarian = barbarian.Fire(event(status.TurnEnd, nil))
	s.Equal([]string{"rage"}, heldNames(barbarian), "a turn with an attack")
	_, barbarian = barbarian.Fire(event(status.TurnEnd, nil))
	s.Empty(barbarian, "a turn of nothing")
}

func (s *GoValueSuite) TestBlessFillsItsLink() {
	g := s.game()
	cleric := status.Held{given(s.T(), g, "bless", map[string]any{"link": "bless#1"})}
	dos, _ := cleric.Fire(event(status.Cast, nil))
	s.Equal([]status.Do{
		status.Apply{Status: "blessed", To: "targets", Link: "bless#1"},
		status.Apply{Status: "concentrating", To: "holder", Link: "bless#1", With: map[string]any{"link": "bless#1"}},
	}, dos)

	_, err := g.Give(&status.GiveInput{ID: "bless"})
	s.EqualError(err, `bless: nothing given for "$link"`)
}

// Every kind, with every field, written in Go, survives Encode and Decode.
func (s *GoValueSuite) TestEveryKindRoundTrips() {
	every := status.Status{
		Again:         effects.Stack,
		Resources:     pools.Pool{"uses": {Max: 3, Have: 2}, "ward": {Max: 5, Have: 5}},
		EndsWhenEmpty: []string{"ward"},
		Ends: []effects.Ending{
			{On: []effects.Subject{status.LongRest}},
			{Name: "lasts", On: []effects.Subject{status.TurnEnd}, When: []effects.When{{status.FacetSeen: {status.Yes}}}, Unless: []effects.Subject{status.Attack}},
		},
		Effects: []status.Effect{
			{
				Name: "all of it", OncePer: []effects.Subject{status.TurnStart}, On: []effects.Subject{status.Damage, status.Attack},
				When: []effects.When{{status.FacetReach: {status.Melee}}, {"uses": {effects.Some}}},
				Change: pools.Change{
					Drain: map[string]pools.Amount{"uses": {N: 1}, "ward": {From: "damage"}},
					Fill:  map[string]pools.Amount{"uses": {All: true}},
				},
				Do: []status.Do{
					status.Mode{Toward: status.ModeDisadvantage},
					status.Bonus{Amount: 1, Dice: "1d4", AmountFrom: "con_mod",
						By: &status.Steps{Number: "level", Amount: map[int]int{1: 2, 9: 3}, Dice: map[int]string{1: "1d6", 5: "2d6"}}},
					status.Resistance{}, status.Immunity{}, status.Vulnerability{}, status.AutoFail{},
					status.Become{ArmorClass: 13, Weapon: effects.Facts{status.FacetReach: status.Melee}, Damage: 7},
					status.Reroll{Below: 2},
					status.Apply{Status: "prone", To: "target", With: map[string]any{"die": "1d6", "turns": float64(2)}, Link: "trip#1"},
					status.End{Status: "frenzy", Link: "calm#1", To: "everyone"},
					status.AskSave{To: "holder", Ability: status.Con, DC: 10, For: "concentration", DCFrom: "damage", DCHalf: true, DCPlus: 1},
					status.AskRoll{To: "holder", Against: 10, For: "thaw"},
					status.Offer{To: "holder", For: "shield", Costs: effects.Cost{"turn": {"reaction": 1}}},
					status.MakeAttack{To: "mover"},
					status.DealDamage{Amount: 5, AmountFrom: "damage", Type: status.Cold, To: "attacker"},
					status.Stop{},
					status.Move{Away: "giver", Feet: "speed"},
					status.Show{What: "flames"},
				},
			},
			{On: []effects.Subject{status.ShortRest}, From: "spell-slots", Change: pools.Change{Fill: map[string]pools.Amount{"slots": {N: 1}}}},
		},
	}
	text, err := status.Encode(every)
	s.Require().NoError(err)
	back, err := status.Decode("every", text)
	s.Require().NoError(err)
	every.Name = "every" // Encode writes no name; Decode names what it reads
	s.Equal(every, back)
}

// Every status the bench wrote without a hole reads back the same after
// Encode: the Go form and the data form are one shape.
func (s *GoValueSuite) TestEveryBenchStatusRoundTrips() {
	for _, set := range []string{benchBook, benchEndings, benchSpells, benchConditions, benchLifecycle,
		benchPooled, benchSaves, benchSurvey, benchReactions, benchFight, benchRefusals} {
		var byID map[string]json.RawMessage
		s.Require().NoError(json.Unmarshal([]byte(set), &byID))
		for id, text := range byID {
			if strings.Contains(string(text), `"$`) {
				continue // a status with holes is read only once they are filled
			}
			st, err := status.Decode("decoded", text)
			s.Require().NoError(err, id)
			again, err := status.Encode(st)
			s.Require().NoError(err, id)
			back, err := status.Decode("decoded", again)
			s.Require().NoError(err, id)
			s.Equal(st, back, id)
		}
	}
}

// Encode writes the definition only: not the name, link, what filled the
// holes, or the marks of one giving.
func (s *GoValueSuite) TestEncodeWritesTheDefinitionOnly() {
	held := rage
	held.Link, held.Given, held.Marks = "rage#1", map[string]any{"x": "y"}, map[string]bool{"kept keeps going": true}
	text, err := status.Encode(held)
	s.Require().NoError(err)
	back, err := status.Decode("decoded", text)
	s.Require().NoError(err)
	want := rage
	want.Name = "decoded" // the name is Decode's to give, never Encode's to write
	s.Equal(want, back)
}
