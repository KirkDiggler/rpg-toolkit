// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ConditionsAsGoSuite writes five of the real conditions as Go values with
// the words this package adds for them, and asks and fires them at the
// status level: unarmored defense, martial arts, bane, asleep (the castle's
// cannot status) and guidance (an offer on rolled).
type ConditionsAsGoSuite struct {
	suite.Suite
	game *status.Game
}

func TestConditionsAsGoSuite(t *testing.T) { suite.Run(t, new(ConditionsAsGoSuite)) }

var (
	unarmoredDefenseAsGo = status.Status{
		Name: "unarmored-defense", Again: effects.Ignore,
		Effects: []status.Effect{{
			On:   []effects.Subject{status.ArmorClass},
			When: []effects.When{{status.FacetArmored: {status.No}}},
			Do:   []status.Do{status.Base{Amount: 10, AmountFrom: []string{"dex_mod", "con_mod"}}},
		}},
	}
	unarmoredDefenseMonkAsGo = status.Status{
		Name: "unarmored-defense-monk", Again: effects.Ignore,
		Effects: []status.Effect{{
			On:   []effects.Subject{status.ArmorClass},
			When: []effects.When{{status.FacetArmored: {status.No}, status.FacetShield: {status.No}}},
			Do:   []status.Do{status.Base{Amount: 10, AmountFrom: []string{"dex_mod", "wis_mod"}}},
		}},
	}
	martialArtsAsGo = status.Status{
		Name: "martial-arts", Again: effects.Ignore,
		Effects: []status.Effect{
			{
				Name: "unarmed", On: []effects.Subject{status.Wield},
				When: []effects.When{{status.FacetUnarmed: {status.Yes}}},
				Do: []status.Do{status.Use{Ability: []effects.Value{status.Dex},
					DiceBy: &status.Steps{Number: "monk_level", Dice: map[int]string{1: "1d4", 5: "1d6", 11: "1d8", 17: "1d10"}}}},
			},
			{
				Name: "monk weapon", On: []effects.Subject{status.Wield},
				When: []effects.When{{status.FacetMonkWeapon: {status.Yes}}},
				Do:   []status.Do{status.Use{Ability: []effects.Value{status.Dex}}},
			},
		},
	}
	banedAsGo = status.Status{
		Name: "baned", Again: effects.Overlap,
		Ends: []effects.Ending{{On: []effects.Subject{status.ShortRest}}, {On: []effects.Subject{status.LongRest}}},
		Effects: []status.Effect{{
			On: []effects.Subject{status.Attack, status.Save},
			Do: []status.Do{status.Bonus{Dice: "1d4", Subtract: true}},
		}},
	}
	asleepAsGo = status.Status{
		Name: "asleep", Again: effects.Replace,
		Ends: []effects.Ending{
			{On: []effects.Subject{status.Hurt}}, {On: []effects.Subject{status.ShortRest}}, {On: []effects.Subject{status.LongRest}},
		},
		Effects: []status.Effect{
			{
				On: []effects.Subject{status.Can},
				Do: []status.Do{status.Cannot{What: []effects.Value{status.CanMove, status.CanAct, status.CanNotice, status.CanSpeak}}},
			},
			{
				On: []effects.Subject{status.Appearance},
				Do: []status.Do{status.Show{Does: "dnd5e:activities:sleeping"}},
			},
		},
	}
	guidedAsGo = status.Status{
		Name: "guided", Again: effects.Replace,
		Resources:     pools.Pool{"die": {Max: 1, Have: 1}},
		EndsWhenEmpty: []string{"die"},
		Ends:          []effects.Ending{{On: []effects.Subject{status.ShortRest}}, {On: []effects.Subject{status.LongRest}}},
		Effects: []status.Effect{
			{
				Name: "offer", On: []effects.Subject{status.Rolled},
				When: []effects.When{{status.FacetRollKind: {status.RollCheck}}},
				Do:   []status.Do{status.Offer{To: "holder", For: "guidance", Label: "Guidance", Says: "Add your Guidance die to this ability check."}},
			},
			{
				// The yes spends the die: a cost on the offer would empty
				// guided at the payment and end it before the yes is heard.
				Name: "taken", On: []effects.Subject{status.Choice},
				When:   []effects.When{{status.FacetFor: {"guidance"}, status.FacetChoice: {status.Yes}}},
				Change: pools.Change{Drain: map[string]pools.Amount{"die": {N: 1}}},
				Do:     []status.Do{status.Bonus{Dice: "1d4"}},
			},
		},
	}
)

func (s *ConditionsAsGoSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{
		unarmoredDefenseAsGo, unarmoredDefenseMonkAsGo, martialArtsAsGo, banedAsGo, asleepAsGo, guidedAsGo,
	}})
	s.Require().NoError(err)
	s.game = g
}

func (s *ConditionsAsGoSuite) TestTheSetIsSound() {
	s.Empty(s.game.Check())
}

func (s *ConditionsAsGoSuite) TestUnarmoredDefense() {
	numbers := map[string]int{"dex_mod": 2, "con_mod": 3, "wis_mod": 4}
	barbarian := status.Held{given(s.T(), s.game, "unarmored-defense", nil)}
	ac := func(held status.Held, f facts, sheet int) int {
		n, err := status.ArmorClassOf(sheet, asked(held, event(status.ArmorClass, f)), numbers)
		s.Require().NoError(err)
		return n
	}
	s.Equal(15, ac(barbarian, facts{status.FacetArmored: status.No, status.FacetShield: status.Yes}, 12), "10 + dex + con, shield kept")
	s.Equal(16, ac(barbarian, facts{status.FacetArmored: status.Yes}, 16), "armored: the sheet's own")
	s.Equal(17, ac(barbarian, facts{status.FacetArmored: status.No}, 17), "the sheet's own when higher")

	monk := status.Held{given(s.T(), s.game, "unarmored-defense-monk", nil)}
	s.Equal(16, ac(monk, facts{status.FacetArmored: status.No, status.FacetShield: status.No}, 12), "10 + dex + wis")
	s.Equal(12, ac(monk, facts{status.FacetArmored: status.No, status.FacetShield: status.Yes}, 12), "a monk with a shield gets nothing")

	_, err := status.ArmorClassOf(12, asked(barbarian, event(status.ArmorClass, facts{status.FacetArmored: status.No})), map[string]int{"dex_mod": 2})
	s.EqualError(err, `no number called "con_mod"`)
}

func (s *ConditionsAsGoSuite) TestMartialArts() {
	monk := status.Held{given(s.T(), s.game, "martial-arts", nil)}
	wield := func(f facts, level int) status.Use {
		filled, err := status.Fill(asked(monk, event(status.Wield, f)), map[string]int{"monk_level": level})
		s.Require().NoError(err)
		return useOf(s.T(), status.Of[status.Use](filled))
	}
	s.Equal(status.Use{Ability: []effects.Value{status.Dex}, Dice: "1d4"}, wield(facts{status.FacetUnarmed: status.Yes, status.FacetMonkWeapon: status.No}, 1))
	s.Equal(status.Use{Ability: []effects.Value{status.Dex}, Dice: "1d6"}, wield(facts{status.FacetUnarmed: status.Yes, status.FacetMonkWeapon: status.No}, 5))
	s.Equal(status.Use{Ability: []effects.Value{status.Dex}, Dice: "1d10"}, wield(facts{status.FacetUnarmed: status.Yes, status.FacetMonkWeapon: status.No}, 20))
	s.Equal(status.Use{Ability: []effects.Value{status.Dex}}, wield(facts{status.FacetUnarmed: status.No, status.FacetMonkWeapon: status.Yes}, 5), "a monk weapon keeps its die")
	s.Equal(status.Use{}, wield(facts{status.FacetUnarmed: status.No, status.FacetMonkWeapon: status.No}, 5), "any other weapon")

	_, err := status.Fill(asked(monk, event(status.Wield, facts{status.FacetUnarmed: status.Yes, status.FacetMonkWeapon: status.No})), nil)
	s.EqualError(err, `no number called "monk_level"`, "no level is never read as level one")
}

func (s *ConditionsAsGoSuite) TestBane() {
	var fighter status.Held
	for _, link := range []string{"bane#1", "bane#2"} {
		b := given(s.T(), s.game, "baned", nil)
		b.Link = link
		_, fighter, _ = took(s.T(), fighter, b)
	}
	blessed := status.Status{Name: "blessed", Again: effects.Overlap, Effects: []status.Effect{
		{On: []effects.Subject{status.Attack, status.Save}, Do: []status.Do{status.Bonus{Dice: "1d4"}}},
	}}
	_, fighter, _ = took(s.T(), fighter, blessed)

	t := status.Tally(status.Of[status.Bonus](asked(fighter, event(status.Attack, nil))))
	s.Equal([]string{"1d4"}, t.Minus, "two banes overlap: one 1d4 off")
	s.Equal([]string{"1d4"}, t.Dice, "bless still adds")
	s.Empty(status.Tally(status.Of[status.Bonus](asked(fighter, event(status.Check, nil)))).Minus, "not on checks")
	s.Equal([]status.Row{
		{ID: "fighter:baned@bane#1:#0", Who: "fighter", Status: "baned", Title: "baned", State: effects.Applies, Does: "-1d4", To: "to its saving throws", Takes: status.TakesNow},
		{ID: "fighter:baned@bane#2:#0", Who: "fighter", Status: "baned", Title: "baned", State: effects.DoesNotApply, Does: "-1d4", To: "to its saving throws", Takes: status.TakesNow,
			Why: "Another one already applies to you"},
		{ID: "fighter:blessed#2:#0", Who: "fighter", Status: "blessed", Title: "blessed", State: effects.Applies, Does: "+1d4", To: "to its saving throws", Takes: status.TakesNow},
	}, rowsAt("fighter", fighter, event(status.Save, nil)))
}

func (s *ConditionsAsGoSuite) TestAsleep() {
	guard := status.Held{given(s.T(), s.game, "asleep", nil)}
	for _, what := range []effects.Value{status.CanMove, status.CanAct, status.CanNotice, status.CanSpeak} {
		cannot, by := status.CannotAny(guard.Ask(event(status.Can, facts{status.FacetWhat: what})), what)
		s.True(cannot, string(what))
		s.Equal([]string{"asleep"}, by, string(what))
	}
	s.Equal(status.Seen{Body: []status.SeenDoing{{Activity: "dnd5e:activities:sleeping", Status: "asleep"}}},
		status.SeenFrom(guard.Ask(event(status.Appearance, nil))))

	_, guard = guard.Fire(event(status.Hurt, nil))
	cannot, by := status.CannotAny(guard.Ask(event(status.Can, facts{status.FacetWhat: status.CanMove})), status.CanMove)
	s.False(cannot, "woken by damage")
	s.Empty(by)
}

func (s *ConditionsAsGoSuite) TestGuidance() {
	cleric := status.Held{given(s.T(), s.game, "guided", nil)}
	guidance := status.Offer{To: "holder", For: "guidance", Label: "Guidance", Says: "Add your Guidance die to this ability check."}

	s.Empty(asked(cleric, event(status.Rolled, facts{status.FacetRollKind: status.RollSave})), "not on a save")
	s.Equal([]status.Do{guidance}, asked(cleric, event(status.Rolled, facts{status.FacetRollKind: status.RollCheck,
		status.FacetAbility: status.Wis})), "offered after the check's d20")

	// Declined: nothing is spent.
	dos, cleric, gone := cleric.Hear(event(status.Choice, facts{status.FacetFor: "guidance", status.FacetChoice: status.No}))
	s.Empty(dos)
	s.Empty(gone)

	// Taken: the courier fires the choice back, and the 1d4 joins the
	// pending roll; guidance is spent and ends.
	dos, cleric, gone = cleric.Hear(event(status.Choice, facts{status.FacetFor: "guidance", status.FacetChoice: status.Yes,
		status.FacetRollKind: status.RollCheck}))
	s.Equal([]string{"1d4"}, bonusDice(dos))
	s.Equal([]effects.Gone{{Status: "guided", Why: effects.Emptied}}, gone)
	s.Empty(cleric)
}
