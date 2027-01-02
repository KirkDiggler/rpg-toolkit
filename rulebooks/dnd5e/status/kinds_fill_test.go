// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FillSuite covers what the courier reads off the dos: Fill (named and
// stepped amounts at fire time), Taken (damage as taken), and SayDo (each
// kind in a player's words).
type FillSuite struct{ suite.Suite }

func TestFillSuite(t *testing.T) { suite.Run(t, new(FillSuite)) }

func (s *FillSuite) TestFill() {
	dos := []status.Do{
		status.Bonus{Amount: 1, AmountFrom: "con_mod"},
		status.Bonus{By: &status.Steps{Number: "level", Amount: map[int]int{1: 2, 9: 3, 16: 4}, Dice: map[int]string{1: "1d6", 3: "2d6", 5: "3d6"}}},
		status.AskSave{To: "holder", Ability: status.Con, DC: 10, DCFrom: "damage", DCHalf: true},
		status.AskSave{To: "holder", Ability: status.Con, DC: 10, DCFrom: "damage", DCHalf: true, DCPlus: 2},
		status.DealDamage{Amount: 1, AmountFrom: "damage", Type: status.Cold, To: "attacker"},
		status.Mode{Toward: status.ModeAdvantage},
	}
	filled, err := status.Fill(dos, map[string]int{"con_mod": 3, "level": 10, "damage": 25})
	s.Require().NoError(err)
	s.Equal([]status.Do{
		status.Bonus{Amount: 4},
		status.Bonus{Amount: 3, Dice: "3d6"},
		status.AskSave{To: "holder", Ability: status.Con, DC: 12},
		status.AskSave{To: "holder", Ability: status.Con, DC: 14},
		status.DealDamage{Amount: 25, Type: status.Cold, To: "attacker"},
		status.Mode{Toward: status.ModeAdvantage},
	}, filled)
	s.Equal(status.Bonus{Amount: 1, AmountFrom: "con_mod"}, dos[0], "dos is left alone")

	low, err := status.Fill(dos[2:3], map[string]int{"damage": 9})
	s.Require().NoError(err)
	s.Equal([]status.Do{status.AskSave{To: "holder", Ability: status.Con, DC: 10}}, low, "never below DC")

	for _, d := range dos[:5] {
		_, err := status.Fill([]status.Do{d}, nil)
		s.Require().Error(err)
		s.Contains(err.Error(), "no number called")
	}
}

func (s *FillSuite) TestTaken() {
	s.Equal(11, status.Taken(11, nil))
	s.Equal(5, status.Taken(11, []status.Do{status.Resistance{}}), "halved, rounding down")
	s.Equal(5, status.Taken(11, []status.Do{status.Resistance{}, status.Resistance{}}), "resistance does not stack")
	s.Equal(22, status.Taken(11, []status.Do{status.Vulnerability{}}))
	s.Equal(10, status.Taken(11, []status.Do{status.Vulnerability{}, status.Resistance{}}), "halved, then doubled")
	s.Equal(0, status.Taken(11, []status.Do{status.Vulnerability{}, status.Immunity{}}), "immunity wins")
}

func (s *FillSuite) TestSayDo() {
	for _, x := range []struct {
		do   status.Do
		says string
	}{
		{status.Mode{Toward: status.ModeAdvantage}, "advantage"},
		{status.Bonus{Amount: 2}, "+2"},
		{status.Bonus{Amount: -10}, "-10"},
		{status.Bonus{Dice: "1d4"}, "+1d4"},
		{status.Bonus{Amount: 1, Dice: "1d4"}, "+1 and 1d4"},
		{status.Resistance{}, "half damage"},
		{status.Immunity{}, "no damage"},
		{status.Vulnerability{}, "double damage"},
		{status.Reroll{Below: 2}, "rerolls damage dice of 2 or less"},
		{status.AutoFail{}, "fails"},
		{status.Stop{}, "stops it"},
		{status.Apply{Status: "prone", To: "saver"}, "gives prone to saver"},
		{status.Apply{Status: "rest_song", To: "hearers", Only: effects.When{status.FacetRecipientAlly: {status.Yes}}}, "gives rest_song to hearers on the giver's side"},
		{status.Apply{Status: "taunted", To: "targets", Only: effects.When{status.FacetRecipientAlly: {status.No}}}, "gives taunted to targets not on the giver's side"},
		{status.End{Link: "bless#1", To: "everyone"}, "ends bless#1 on everyone"},
		{status.AskSave{To: "target", Ability: status.Str, DC: 13}, "target saves with Strength against 13"},
		{status.AskRoll{To: "holder", Against: 10}, "holder rolls against 10"},
		{status.Offer{For: "trip attack"}, "offers trip attack"},
		{status.MakeAttack{To: "mover"}, "attacks mover"},
		{status.MakeAttack{To: "target", Reach: status.Melee, Opportunity: true}, "makes an opportunity attack on target, melee"},
		{status.DealDamage{Amount: 5, Type: status.Cold, To: "attacker"}, "5 cold damage to attacker"},
		{status.Move{Away: "giver", Feet: "speed"}, "moves speed feet away from giver"},
		{status.Show{What: "flames"}, "flames"},
	} {
		s.Equal(x.says, status.SayDo(x.do))
	}
}

func (s *FillSuite) TestRows() {
	answers := []status.Answer{
		{Status: "bless", State: effects.Applies, Do: []status.Do{status.Bonus{Dice: "1d4"}, status.Mode{Toward: status.ModeAdvantage}}},
		{Status: "rage", State: effects.Depends, Why: "ability is missing", Do: []status.Do{status.Bonus{Amount: 2}}},
	}
	held := status.Held{{Name: "bless", Title: "Bless"}, {Name: "rage"}}
	s.Equal([]status.Row{
		{ID: "fighter:bless#0:", Who: "fighter", Status: "bless", Title: "Bless", State: effects.Applies, Does: "+1d4, advantage", Takes: status.TakesNow},
		{ID: "fighter:rage#1:", Who: "fighter", Status: "rage", Title: "Rage", State: effects.Depends, Does: "+2", Takes: status.TakesNow, Why: "ability is missing"},
	}, status.RulebookGame().Rows(&status.RowsInput{Who: "fighter", Held: held, Answers: answers}), "the title, or the id when there is none")
}

func (s *FillSuite) TestOfCancelSum() {
	dos := []status.Do{status.Bonus{Amount: 2}, status.Mode{Toward: status.ModeAdvantage}, status.Bonus{Dice: "1d4"},
		status.Mode{Toward: status.ModeAdvantage}, status.Mode{Toward: status.ModeDisadvantage}}
	s.Equal([]status.Bonus{{Amount: 2}, {Dice: "1d4"}}, status.Of[status.Bonus](dos))
	s.Equal(status.ModeNormal, status.Cancel(status.Of[status.Mode](dos)), "any advantage and any disadvantage cancel")
	s.Equal(status.ModeAdvantage, status.Cancel(status.Of[status.Mode](dos[:4])))
	amount, dice := status.Sum(status.Of[status.Bonus](dos))
	s.Equal(2, amount)
	s.Equal([]string{"1d4"}, dice)
}
