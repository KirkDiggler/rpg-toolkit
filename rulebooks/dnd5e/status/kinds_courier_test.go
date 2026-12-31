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
	for _, c := range []struct {
		name string
		in   *status.GameInput
		want string
	}{
		{"a rulebook id with a space", &status.GameInput{Rulebook: []status.Status{{Name: "martial arts", Again: effects.Replace}}},
			`status: rulebook status id "martial arts" cannot name a ref`},
		{"a world id with a space", &status.GameInput{World: map[string]json.RawMessage{"marched to the cells": json.RawMessage(`{"name": "Marched"}`)}},
			`status: world status id "marched to the cells" cannot name a ref`},
		{"a rulebook status called turn", &status.GameInput{Rulebook: []status.Status{{Name: status.TurnCost, Again: effects.Replace}}},
			`status: "turn" is the turn's economy, not a status`},
		{"a world status called turn", &status.GameInput{World: map[string]json.RawMessage{"turn": json.RawMessage(`{"name": "Turn"}`)}},
			`status: world status "turn" has a name the rules reserve`},
		{"a rulebook status called pool", &status.GameInput{Rulebook: []status.Status{{Name: status.PoolCost, Again: effects.Replace}}},
			`status: "pool" is the payer's pools, not a status`},
		{"a world status called pool", &status.GameInput{World: map[string]json.RawMessage{"pool": json.RawMessage(`{"name": "Pool"}`)}},
			`status: world status "pool" has a name the rules reserve`},
		{"a world status that is a kept record", &status.GameInput{World: map[string]json.RawMessage{"drunk-kept": json.RawMessage(`{"name": "Drunk"}`)}},
			`status: world status "drunk-kept" has a name the rules reserve`},
		{"a world status that is a group", &status.GameInput{World: map[string]json.RawMessage{"group-song": json.RawMessage(`{"name": "Song"}`)}},
			`status: world status "group-song" has a name the rules reserve`},
	} {
		_, err := status.NewGame(c.in)
		s.ErrorContains(err, c.want, c.name)
	}
}

func (s *CourierSuite) TestTurnCosts() {
	g := siteGame(s.T(), `{
	  "shield": {"again": "replace", "effects": [
	    {"on": ["hit"], "do": [{"kind": "offer", "to": "holder", "for": "shield", "label": "Shield", "says": "Use Shield?", "costs": {"turn": {"reaction": 1}, "slots": {"slots": 1}}}]},
	    {"on": ["choice"], "when": [{"for": ["shield"], "choice": ["yes"]}], "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}
	  ]},
	  "shielded": {"again": "replace", "ends": [{"on": ["turn_start"]}], "effects": [{"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 5}]}]},
	  "slots": {"again": "replace", "resources": {"slots": {"max": 2, "start": 2}}},
	  "lunge": {"again": "replace", "effects": [
	    {"on": ["attack"], "do": [{"kind": "offer", "to": "holder", "for": "lunge", "label": "Lunge", "says": "Use Lunge?", "costs": {"turn": {"bonus": 1}}}]},
	    {"on": ["choice"], "when": [{"for": ["lunge"], "choice": ["yes"]}], "do": [{"kind": "bonus", "amount": 1}]}
	  ]}
	}`)
	s.Equal([]string{`lunge: effect 0 offers "lunge" for the turn's "bonus", which a turn does not have`}, messages(g.Check()),
		"a cost on turn needs no status; only its four resources are known")

	cost := effects.Cost{status.TurnCost: {status.CostReaction: 1, status.CostMovement: 5}, "slots": {"slots": 1}}
	turn, payer, held := status.SplitCost(cost)
	s.Equal(map[string]int{status.CostReaction: 1, status.CostMovement: 5}, turn)
	s.Empty(payer)
	s.Equal(effects.Cost{"slots": {"slots": 1}}, held)
	turn, payer, held = status.SplitCost(nil)
	s.Empty(turn)
	s.Empty(payer)
	s.Empty(held)
}

// A cost may name a pool on whoever pays, by its key, under the reserved
// outer key "pool": the check needs no status for it and cannot know the
// payer's sheet, so it refuses only an amount that is not whole and above
// zero. SplitCost hands that part to the payer's pools, apart from the
// turn and from held statuses.
func (s *CourierSuite) TestPoolCosts() {
	g := siteGame(s.T(), `{
	  "flare": {"again": "ignore", "effects": [
	    {"on": ["attack_proceeds"], "do": [{"kind": "offer", "to": "holder", "for": "flare", "label": "Flare", "says": "Flare?", "costs": {"turn": {"reaction": 1}, "pool": {"warding_flare": 1}}}]},
	    {"on": ["choice"], "when": [{"for": ["flare"], "choice": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}
	  ]},
	  "free": {"again": "ignore", "effects": [
	    {"on": ["attack_proceeds"], "do": [{"kind": "offer", "to": "holder", "for": "free", "label": "Free", "says": "Free?", "costs": {"pool": {"ki": 0}}}]},
	    {"on": ["choice"], "when": [{"for": ["free"], "choice": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}
	  ]},
	  "half": {"again": "ignore", "effects": [
	    {"on": ["attack_proceeds"], "do": [{"kind": "offer", "to": "holder", "for": "half", "label": "Half", "says": "Half?", "costs": {"pool": {"ki": 1.5}}}]},
	    {"on": ["choice"], "when": [{"for": ["half"], "choice": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}
	  ]},
	  "owed": {"again": "ignore", "effects": [
	    {"on": ["attack_proceeds"], "do": [{"kind": "offer", "to": "holder", "for": "owed", "label": "Owed", "says": "Owed?", "costs": {"pool": {"ki": -1}}}]},
	    {"on": ["choice"], "when": [{"for": ["owed"], "choice": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}
	  ]}
	}`)
	problems := messages(g.Check())
	s.Contains(problems, `free: effect 0 offers "free" for 0 of the payer's pool "ki"; a pool cost is a whole number above zero`)
	s.Contains(problems, `owed: effect 0 offers "owed" for -1 of the payer's pool "ki"; a pool cost is a whole number above zero`)
	s.Contains(problems, `half: effect 0 offers "half" for 1.5 of the payer's pool "ki"; a pool cost is a whole number above zero`,
		"a fraction is refused in the pool cost's own words")
	for _, p := range problems {
		s.NotContains(p, "flare:", "a pool cost needs no status and names any key; only its amount is checked")
	}

	turn, payer, held := status.SplitCost(effects.Cost{
		status.TurnCost: {status.CostReaction: 1}, status.PoolCost: {"warding_flare": 1}, "slots": {"slots": 1},
	})
	s.Equal(map[string]int{status.CostReaction: 1}, turn)
	s.Equal(map[string]int{"warding_flare": 1}, payer, "the payer's own pool, by key")
	s.Equal(effects.Cost{"slots": {"slots": 1}}, held, "and nothing of it is taken from a held status")
}

// WithShapes refuses the two reserved outer keys of a cost as status ids.
func (s *CourierSuite) TestWithShapesRefusesTheCostsReservedNames() {
	for id, want := range map[string]string{
		status.TurnCost: `status: "turn" is the turn's economy, not a status`,
		status.PoolCost: `status: "pool" is the payer's pools, not a status`,
	} {
		_, err := status.RulebookGame().WithShapes(map[string]json.RawMessage{id: json.RawMessage(`{"name": "X"}`)})
		s.EqualError(err, want, id)
	}
}

// Steps fire on hurt; damaged is asked per component, and the check says
// so.
func (s *CourierSuite) TestHurtAndDamagedApart() {
	g := siteGame(s.T(), `{
	  "old-concentrating": {"again": "replace", "ends": [{"on": ["damaged"]}, {"name": "x", "on": ["turn_end"], "unless": ["damaged"]}], "effects": [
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
		`old-concentrating: effect 1 changes its resources on "damaged", a question that changes nothing; use "hurt"`,
		`old-concentrating: ending 0 is on "damaged", a question that is never heard; use "hurt"`,
		`old-concentrating: ending 1 is on "damaged", a question that is never heard; use "hurt"`,
		`old-concentrating: effect 0: a save is a step, and "damaged" is asked per damage component and carries out none; fire it on "hurt"`,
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
	st := given(s.T(), g, "warded", map[string]any{"save_dc": 13})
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
		Resources:     pools.Pool{"turns": {From: "turns"}},
		EndsWhenEmpty: []string{"turns"},
		Effects:       []status.Effect{{On: []effects.Subject{status.TurnEnd}, Change: pools.Change{Drain: map[string]pools.Amount{"turns": {N: 1}}}}},
	}
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{commanded}})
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
	s.EqualError(err, `commanded: resource "turns" is sized by "turns", and nothing whole was given for it`)
	_, err = g.Give(&status.GiveInput{ID: "commanded", With: map[string]any{"turns": "two"}})
	s.Error(err, "a word is not a size")

	// The data form says it the same way, round trips, and a giving that
	// applies it must fill it.
	text, err := status.Encode(commanded)
	s.Require().NoError(err)
	s.Contains(string(text), `"turns":{"max":0,"start":0,"from":"turns"}`)
	back, err := status.Decode("decoded", text)
	s.Require().NoError(err)
	back.Name = commanded.Name
	s.Equal(commanded, back)
	site := siteGame(s.T(), `{
	  "command": {"again": "replace", "effects": [{"on": ["cast"], "do": [{"kind": "apply", "status": "commanded", "to": "targets"}]}]},
	  "commanded": {"again": "replace", "resources": {"turns": {"max": 0, "start": 0, "from": "turns"}}, "ends_when_empty": ["turns"]}
	}`)
	s.Equal([]string{`command: effect 0 applies "commanded" and leaves its $turns empty`}, messages(site.Check()))
	both := status.Status{Name: "both", Again: effects.Replace, Resources: pools.Pool{"turns": {Max: 2, Have: 2, From: "turns"}}}
	g2, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{both}})
	s.Require().NoError(err)
	s.Equal([]string{`both: resource "turns" is sized by "turns" and also sets max 2 and have 2; write one or the other`}, messages(g2.Check()))

	// Saved and loaded, it keeps its size and where it got to.
	held = status.Held{given(s.T(), g, "commanded", map[string]any{"turns": 3})}
	_, held, _ = held.Hear(event(status.TurnEnd, nil))
	data, err := status.ToData(held[0])
	s.Require().NoError(err)
	loaded, err := g.Load(&status.LoadInput{Saved: data})
	s.Require().NoError(err)
	s.Equal(pools.Resource{Max: 3, Have: 2}, loaded.Status.Resources["turns"])
}

// An ending's reason goes through the data form and comes back as the
// Gone's Why; one outside the reasons is refused.
func (s *CourierSuite) TestEndingReasons() {
	st := decoded(s.T(), `{"again": "replace", "ends": [{"on": ["long_rest"], "why": "rested"}, {"on": ["fight_end"], "why": "fight_ended"}]}`)
	s.Equal(status.ReasonRested, st.Ends[0].Why)
	text, err := status.Encode(st)
	s.Require().NoError(err)
	back, err := status.Decode("decoded", text)
	s.Require().NoError(err)
	s.Equal(st, back)

	st.Name = "inspired"
	_, _, gone := status.Held{st}.Hear(event(status.FightEnd, nil))
	s.Equal([]effects.Gone{{Status: "inspired", Why: status.ReasonFightEnded}}, gone)

	_, err = status.Decode("decoded", []byte(`{"again": "replace", "ends": [{"on": ["long_rest"], "why": "napped"}]}`))
	s.EqualError(err, `ending 0: unknown reason "napped"`)
	_, err = status.Decode("decoded", []byte(`{"again": "replace", "ends": [{"on": ["long_rest"], "why": "emptied"}]}`))
	s.Error(err, "the leaf's own reasons are the leaf's")
}

// A hole filled with a value its fact or field cannot take is refused at
// the giving.
func (s *CourierSuite) TestAFilledHoleIsHeldToItsValues() {
	g := siteGame(s.T(), `{
	  "warded-against": {"again": "replace", "effects": [
	    {"on": ["damaged"], "when": [{"type": ["$type"]}], "do": [{"kind": "resistance"}]},
	    {"on": ["hurt"], "do": [{"kind": "damage", "amount": 2, "type": "$type", "to": "attacker"}]}
	  ]}
	}`)
	s.Empty(g.Check())
	given(s.T(), g, "warded-against", map[string]any{"type": "fire"})
	_, err := g.Give(&status.GiveInput{ID: "warded-against", With: map[string]any{"type": "poisn"}})
	s.EqualError(err, `warded-against: effect 0: "type" cannot be "poisn"`)

	_, err = status.Decode("decoded", []byte(`{"again": "replace", "effects": [{"on": ["save"], "do": [{"kind": "save", "to": "holder", "ability": "luck", "dc": 10}]}]}`))
	s.EqualError(err, `effect 0, do 0 ("save"): ability cannot be "luck"`)
	values, closed := status.Values(status.FacetRollKind)
	s.True(closed)
	s.ElementsMatch([]effects.Value{status.RollAttack, status.RollSave, status.RollCheck}, values)
	_, closed = status.Values(status.FacetFor)
	s.False(closed, "what is offered is open")
}

// Numbers given with the status: a rage's fixed bonus (every giving
// supplies it) and a keen weapon's crit_from.
func (s *CourierSuite) TestNumbersFromTheGiving() {
	rage := status.Bonus{AmountFrom: "damage_bonus"}
	keen := status.CritRange{From: 20, FromNumber: "crit_from"}
	ogre := status.Status{Name: "raging", Given: map[string]any{"damage_bonus": 4, "crit_from": 19}}
	out, err := status.FillFor(ogre, []status.Do{rage, keen}, nil)
	s.Require().NoError(err)
	s.Equal([]status.Do{status.Bonus{Amount: 4}, status.CritRange{From: 19}}, out)
	_, err = status.Fill([]status.Do{keen}, nil)
	s.EqualError(err, `no number called "crit_from"`)
}

// A Bonus with both By and AmountFrom adds them: the stepped amount, plus
// the named number.
func (s *CourierSuite) TestStepsAndANamedNumberAdd() {
	both := status.Bonus{AmountFrom: "con_mod", By: &status.Steps{Number: "level", Amount: map[int]int{1: 2, 9: 3}}}
	out, err := status.Fill([]status.Do{both}, map[string]int{"con_mod": 2, "level": 9})
	s.Require().NoError(err)
	s.Equal([]status.Do{status.Bonus{Amount: 5}}, out)
	floored := status.Bonus{AmountFrom: "dex_mod", AtLeast: new(0), By: &status.Steps{Number: "level", Amount: map[int]int{1: 1}}}
	out, err = status.Fill([]status.Do{floored}, map[string]int{"dex_mod": -3, "level": 1})
	s.Require().NoError(err)
	s.Equal([]status.Do{status.Bonus{Amount: 0}}, out, "the floor comes after both")
}

// Brutal critical reads the weapon's die from the number the courier
// supplies.
func (s *CourierSuite) TestWeaponDie() {
	brutal := status.Bonus{DieFrom: status.NumberWeaponDie, NoCrit: true,
		By: &status.Steps{Number: "barbarian_level", Count: map[int]int{9: 1, 13: 2, 17: 3}}}
	out, err := status.Fill([]status.Do{brutal}, map[string]int{status.NumberWeaponDie: 12, "barbarian_level": 13})
	s.Require().NoError(err)
	s.Equal([]status.Do{status.Bonus{Dice: "2d12", NoCrit: true}}, out)
}

// An offer carries the sentence its chooser reads.
func (s *CourierSuite) TestOfferSays() {
	o := status.Offer{To: "holder", For: "warding flare", Says: "Use your reaction to impose disadvantage on the attack?"}
	s.Equal("offers warding flare: Use your reaction to impose disadvantage on the attack?", status.SayDo(o))
	s.Equal("offers warding flare", status.SayDo(status.Offer{For: "warding flare"}))
}

// Raging lasts ten rounds from when it was given: a Count started on
// taken, and an ending on the lapsed count.
func (s *CourierSuite) TestTenRoundsFromTheGiving() {
	g := siteGame(s.T(), `{
	  "raging": {"again": "replace",
	    "ends": [{"on": ["lapsed"], "when": [{"count": ["rage"]}], "why": "expired"}],
	    "effects": [{"on": ["taken"], "do": [{"kind": "count", "name": "rage", "rounds": 10}]}]}
	}`)
	s.Empty(g.Check())
	var barbarian status.Held
	dos, barbarian, _ := took(s.T(), barbarian, given(s.T(), g, "raging", nil))
	s.Equal([]status.Do{status.Count{Name: "rage", Rounds: 10}}, dos, "the host starts the count")
	_, barbarian, gone := barbarian.Hear(event(status.Lapsed, facts{status.FacetCount: "other"}))
	s.Empty(gone)
	_, _, gone = barbarian.Hear(event(status.Lapsed, facts{status.FacetCount: "rage"}))
	s.Equal([]effects.Gone{{Status: "raging", Why: status.ReasonExpired}}, gone)
	s.Equal("counts 10 rounds as rage", status.SayDo(status.Count{Name: "rage", Rounds: 10}))
}
