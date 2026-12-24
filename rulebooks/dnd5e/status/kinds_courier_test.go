// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CourierSuite covers what the courier plan asks of the package: a
// status's ref, the turn's economy as a cost, hurt and damaged apart,
// declares_attack's order, the radiant fact, and numbers given at the
// giving.
type CourierSuite struct{ suite.Suite }

func TestCourierSuite(t *testing.T) { suite.Run(t, new(CourierSuite)) }

func (s *CourierSuite) TestRefOf() {
	ref := status.RefOf("marched-to-the-cells")
	s.Equal(&core.Ref{Module: "dnd5e", Type: "statuses", ID: "marched-to-the-cells"}, ref)
	s.Require().NoError(ref.IsValid())
	s.Equal("dnd5e:statuses:marched-to-the-cells", ref.String())
	parsed, err := core.ParseString(ref.String())
	s.Require().NoError(err)
	s.Equal(ref, parsed)

	s.Require().NoError(status.CheckID("undead_fortitude"))
	s.ErrorContains(status.CheckID("bardic inspiration"), `status id "bardic inspiration" cannot name a ref`)
	s.Error(status.CheckID(""))
}

func (s *CourierSuite) TestNewGameRefusesIDs() {
	plain := status.Status{Again: effects.Replace}
	for _, c := range []struct {
		name string
		in   *status.GameInput
		want string
	}{
		{"a rulebook id with a space", &status.GameInput{Rulebook: []status.Status{{Name: "martial arts", Again: effects.Replace}}},
			`status: rulebook status id "martial arts" cannot name a ref`},
		{"a rulebook status called turn", &status.GameInput{Rulebook: []status.Status{{Name: status.TurnCost, Again: effects.Replace}}},
			`status: "turn" is the turn's economy, not a status`},
		{"a site status called turn", &status.GameInput{Site: map[string]json.RawMessage{"turn": json.RawMessage(`{"again": "replace"}`)}},
			`status: "turn" is the turn's economy, not a status`},
		{"sized, not a rulebook status", &status.GameInput{Sized: map[string]map[string]string{"ghost": {"turns": "turns"}}},
			`status: sized "ghost", which is not a rulebook status`},
		{"sized, no such resource", &status.GameInput{Rulebook: []status.Status{func() status.Status { p := plain; p.Name = "plain"; return p }()},
			Sized: map[string]map[string]string{"plain": {"turns": "turns"}}},
			`status: rulebook status "plain": sized resource "turns", which it does not declare`},
	} {
		_, err := status.NewGame(c.in)
		s.ErrorContains(err, c.want, c.name)
	}
}

func (s *CourierSuite) TestTurnCosts() {
	g := siteGame(s.T(), `{
	  "shield": {"again": "replace", "effects": [
	    {"on": ["hit"], "do": [{"kind": "offer", "to": "holder", "for": "shield", "costs": {"turn": {"reaction": 1}, "slots": {"slots": 1}}}]},
	    {"on": ["choice"], "when": [{"for": ["shield"], "choice": ["yes"]}], "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}
	  ]},
	  "shielded": {"again": "replace", "ends": [{"on": ["turn_start"]}], "effects": [{"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 5}]}]},
	  "slots": {"again": "replace", "resources": {"slots": {"max": 2, "start": 2}}},
	  "lunge": {"again": "replace", "effects": [
	    {"on": ["attack"], "do": [{"kind": "offer", "to": "holder", "for": "lunge", "costs": {"turn": {"bonus": 1}}}]},
	    {"on": ["choice"], "when": [{"for": ["lunge"], "choice": ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}
	  ]}
	}`)
	s.Equal([]string{`lunge: effect 0 offers "lunge" for the turn's "bonus", which a turn does not have`}, messages(g.Check()),
		"a cost on turn needs no status; only its four resources are known")

	cost := effects.Cost{status.TurnCost: {status.CostReaction: 1, status.CostMovement: 5}, "slots": {"slots": 1}}
	turn, held := status.SplitCost(cost)
	s.Equal(map[string]int{status.CostReaction: 1, status.CostMovement: 5}, turn)
	s.Equal(effects.Cost{"slots": {"slots": 1}}, held)
	turn, held = status.SplitCost(nil)
	s.Empty(turn)
	s.Empty(held)
}

// Steps fire on hurt; damaged is asked per component, and the check says
// so.
func (s *CourierSuite) TestHurtAndDamagedApart() {
	g := siteGame(s.T(), `{
	  "old concentrating": {"again": "replace", "ends": [{"on": ["damaged"]}, {"name": "x", "on": ["turn_end"], "unless": ["damaged"]}], "effects": [
	    {"on": ["damaged"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "concentration"}]},
	    {"on": ["damaged"], "drain": {"hp": 1}},
	    {"on": ["save_result"], "when": [{"for": ["concentration"]}], "do": [{"kind": "cancel"}]}
	  ], "resources": {"hp": {"max": 3, "start": 3}}},
	  "concentrating": {"again": "replace", "ends": [{"on": ["hurt"], "when": [{"save": ["failed"]}]}], "effects": [
	    {"on": ["hurt"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "dc_from": "damage", "dc_half": true, "for": "concentration"}]},
	    {"on": ["damaged"], "when": [{"type": ["psychic"]}], "do": [{"kind": "resistance"}]},
	    {"on": ["save_result"], "when": [{"for": ["concentration"]}], "do": [{"kind": "cancel"}]}
	  ]}
	}`)
	s.Equal([]string{
		`old concentrating: effect 1 changes its resources on "damaged", a question that changes nothing; use "hurt"`,
		`old concentrating: ending 0 is on "damaged", a question that is never heard; use "hurt"`,
		`old concentrating: ending 1 is on "damaged", a question that is never heard; use "hurt"`,
		`old concentrating: effect 0: a save is a step, and "damaged" is asked per damage component and carries out none; fire it on "hurt"`,
	}, messages(g.Check()))

	cleric := status.Held{given(s.T(), g, "concentrating", nil)}
	blow := effects.Event{Subject: status.Hurt, Facts: facts{status.FacetBy: status.ByAttackRoll, status.FacetCritical: status.No,
		status.FacetRadiant: status.No}, Numbers: map[string]int{"damage": 24}}
	dos, cleric, _ := cleric.Hear(blow)
	filled, err := status.Fill(dos, blow.Numbers)
	s.Require().NoError(err)
	s.Equal([]status.Do{status.AskSave{To: "holder", Ability: status.Con, DC: 12, For: "concentration"}}, filled, "one save on the whole blow")
	s.Equal([]status.Resistance{{}}, status.Of[status.Resistance](asked(cleric, event(status.Damaged, facts{status.FacetType: status.Psychic}))))
}

// Undead fortitude: the save is asked on dropped_to_zero, with the blow
// pending, and its passed result leaves the zombie at 1.
func (s *CourierSuite) TestUndeadFortitude() {
	fortitude := status.Status{
		Name: "undead_fortitude", Again: effects.Ignore,
		Effects: []status.Effect{
			{On: []effects.Subject{status.DroppedToZero}, When: []effects.When{{status.FacetRadiant: {status.No}, status.FacetCritical: {status.No}}},
				Do: []status.Do{status.AskSave{To: "holder", Ability: status.Con, DC: 5, DCFrom: "damage", DCPlus: 5, For: "fortitude"}}},
			{On: []effects.Subject{status.SaveResult}, When: []effects.When{{status.FacetFor: {"fortitude"}, status.FacetSave: {status.Passed}}},
				Do: []status.Do{status.LeaveAt{HP: 1}}},
		},
	}
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{fortitude}})
	s.Require().NoError(err)
	s.Empty(g.Check())
	zombie := status.Held{given(s.T(), g, "undead_fortitude", nil)}

	lethal := func(radiant effects.Value) effects.Event {
		return effects.Event{Subject: status.DroppedToZero, Facts: facts{status.FacetRadiant: radiant, status.FacetCritical: status.No},
			Numbers: map[string]int{"damage": 9}}
	}
	dos, zombie, _ := zombie.Hear(lethal(status.No))
	filled, err := status.Fill(dos, lethal(status.No).Numbers)
	s.Require().NoError(err)
	s.Equal([]status.Do{status.AskSave{To: "holder", Ability: status.Con, DC: 14, For: "fortitude"}}, filled)
	dos, _, _ = zombie.Hear(event(status.SaveResult, facts{status.FacetFor: "fortitude", status.FacetSave: status.Passed}))
	s.Equal([]status.Do{status.LeaveAt{HP: 1}}, dos, "joins the pending blow")

	dos, _, _ = zombie.Hear(lethal(status.Yes))
	s.Empty(dos, "any radiant in the blow denies the save")
}

// Sanctuary: the attacker's declaration ends the attacker's own sanctuary;
// the ward on the target asks the attacker to save on attacked, and a
// failure stops the attack before the attacker hears attack.
func (s *CourierSuite) TestDeclaresAttackBeforeTheWard() {
	g := siteGame(s.T(), `{
	  "sanctuary": {"again": "replace", "ends": [{"on": ["declares_attack"]}, {"on": ["cast"], "when": [{"harms": ["yes"]}]}], "effects": [
	    {"on": ["attacked"], "do": [{"kind": "save", "to": "attacker", "ability": "wis", "dc": 13, "for": "sanctuary"}]},
	    {"on": ["save_result"], "when": [{"for": ["sanctuary"], "save": ["failed"]}], "do": [{"kind": "cancel"}]}
	  ]},
	  "helped": {"again": "replace", "ends": [{"on": ["attack"]}], "effects": [{"on": ["attack"], "do": [{"kind": "mode", "toward": "advantage"}]}]}
	}`)
	s.Empty(g.Check())
	attacker := status.Held{given(s.T(), g, "sanctuary", nil), given(s.T(), g, "helped", nil)}
	target := status.Held{given(s.T(), g, "sanctuary", nil)}

	_, attacker, gone := attacker.Hear(event(status.DeclaresAttack, nil))
	s.Equal([]effects.Gone{{Status: "sanctuary", Why: effects.ByRule}}, gone, "the attempt ends the attacker's own sanctuary")
	dos, target, _ := target.Hear(event(status.Attacked, facts{status.FacetAttacker: "orc"}))
	s.Equal([]status.Do{status.AskSave{To: "attacker", Ability: status.Wis, DC: 13, For: "sanctuary"}}, dos)
	dos, _, _ = target.Hear(event(status.SaveResult, facts{status.FacetFor: "sanctuary", status.FacetSave: status.Failed}))
	s.Equal([]status.Do{status.Stop{}}, dos, "the attack is lost")
	s.Equal([]string{"helped"}, heldNames(attacker), "a warded attack spends nothing: the attacker never hears attack")
}

// The numbers a status was given with join the event's in FillFor, and
// win over a name the event also has.
func (s *CourierSuite) TestFillForReadsTheGiving() {
	warded := status.Status{Name: "warded", Again: effects.Replace, Effects: []status.Effect{
		{On: []effects.Subject{status.Attacked}, Do: []status.Do{status.AskSave{To: "attacker", Ability: status.Wis, DCFrom: "save_dc", For: "ward"}}},
	}}
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{warded}})
	s.Require().NoError(err)
	st := given(s.T(), g, "warded", map[string]any{"save_dc": 13, "word": "halt"})
	dos := asked(status.Held{st}, event(status.Attacked, nil))

	filled, err := status.FillFor(st, dos, nil)
	s.Require().NoError(err)
	s.Equal([]status.Do{status.AskSave{To: "attacker", Ability: status.Wis, DC: 13, For: "ward"}}, filled)
	filled, err = status.FillFor(st, dos, map[string]int{"save_dc": 15})
	s.Require().NoError(err)
	s.Equal(13, status.Of[status.AskSave](filled)[0].DC, "the giving's number wins over the event's")
	_, err = status.Fill(dos, nil)
	s.EqualError(err, `no number called "save_dc"`, "Fill alone does not read the giving")

	// Saved and loaded, the given numbers come back as JSON numbers.
	data, err := status.ToData(st)
	s.Require().NoError(err)
	text, err := json.Marshal(data)
	s.Require().NoError(err)
	var saved status.Data
	s.Require().NoError(json.Unmarshal(text, &saved))
	loaded, err := g.Load(&status.LoadInput{Saved: saved})
	s.Require().NoError(err)
	s.Equal(map[string]int{"save_dc": 13}, status.GivenNumbers(loaded.Status))
	filled, err = status.FillFor(loaded.Status, dos, nil)
	s.Require().NoError(err)
	s.Equal(13, status.Of[status.AskSave](filled)[0].DC)
}

// A Go value's resource sized by the giving: commanded lasts the turns it
// was given with.
func (s *CourierSuite) TestSizedByTheGiving() {
	commanded := status.Status{
		Name: "commanded", Again: effects.Replace,
		Resources:     map[string]pools.Resource{"turns": {}},
		EndsWhenEmpty: []string{"turns"},
		Effects:       []status.Effect{{On: []effects.Subject{status.TurnEnd}, Change: pools.Change{Drain: map[string]pools.Amount{"turns": {N: 1}}}}},
	}
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{commanded},
		Sized: map[string]map[string]string{"commanded": {"turns": "turns"}}})
	s.Require().NoError(err)
	s.Empty(g.Check())

	held := status.Held{given(s.T(), g, "commanded", map[string]any{"turns": 2})}
	s.Equal(pools.Resource{Max: 2, Have: 2}, held[0].Resources["turns"])
	_, held, gone := held.Hear(event(status.TurnEnd, nil))
	s.Empty(gone)
	_, held, gone = held.Hear(event(status.TurnEnd, nil))
	s.Equal([]effects.Gone{{Status: "commanded", Why: effects.Emptied}}, gone)
	s.Empty(held)

	_, err = g.Give(&status.GiveInput{ID: "commanded"})
	s.EqualError(err, `commanded: nothing given for "$turns"`)
}
