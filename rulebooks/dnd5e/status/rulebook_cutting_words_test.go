// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CuttingWordsSuite gives and fires the College of Lore's Cutting Words
// (rpg-project#1949, Kirk's ruling of 2026-12-31 on call C1: attack rolls
// and ability checks now, damage later): an offer on another creature's d20,
// seen, pending ([status.OtherRolled]), whose yes subtracts the bard's
// Bardic Inspiration die from the ROLLER's roll.
type CuttingWordsSuite struct {
	suite.Suite
	bard status.Held
}

func TestCuttingWordsSuite(t *testing.T) { suite.Run(t, new(CuttingWordsSuite)) }

func (s *CuttingWordsSuite) SetupTest() {
	s.bard = status.Held{given(s.T(), status.RulebookGame(), "cutting_words", nil)}
}

// cuttingWordsOffer is the offer: her reaction and one Bardic Inspiration
// use, the pool on her sheet.
var cuttingWordsOffer = status.Offer{To: "holder", For: "cutting words",
	Costs: effects.Cost{status.TurnCost: {status.CostReaction: 1}, status.PoolCost: {"inspiration": 1}},
	Label: "Cutting Words",
	Says: "Use your reaction and a Bardic Inspiration use to subtract your Bardic Inspiration die from this roll. " +
		"You see the d20's face, not the roll's total, nor yet whether it succeeds."}

// rolled is an enemy's d20 of kind, rolled and pending, as the bard hears
// it: seen, within 60 feet, and able to hear her, each as given; an empty
// value leaves the fact out. The roller is not her ally ([rolledBy] says
// otherwise).
func rolled(kind, seen, within, heard effects.Value) effects.Event {
	return rolledBy(status.No, kind, seen, within, heard)
}

// rolledBy is [rolled] with the roller's stance toward her (roller_ally)
// as given; an empty value leaves it out.
func rolledBy(ally, kind, seen, within, heard effects.Value) effects.Event {
	f := facts{status.FacetRollKind: kind, status.FacetRoller: "ogre-1"}
	for facet, v := range map[effects.Facet]effects.Value{status.FacetSeen: seen, status.FacetWithin60ft: within,
		status.FacetHolderHeard: heard, status.FacetRollerAlly: ally} {
		if v != "" {
			f[facet] = v
		}
	}
	return event(status.OtherRolled, f)
}

// The status plays: it is sound in the rulebook's game, says what it does,
// and no longer says it is not in play. It holds no count: the uses are
// her sheet's inspiration pool.
func (s *CuttingWordsSuite) TestItPlaysAndSaysSo() {
	s.Empty(status.RulebookGame().Check())
	st := s.bard[0]
	s.False(status.SaysNotInPlay(st), "no longer a mark")
	s.Equal("Cutting Words", st.Title)
	s.Equal("When a creature you can see within 60 feet, not your ally, that can hear you makes an attack roll or an ability check, "+
		"you may use your reaction and a Bardic Inspiration use to subtract your Bardic Inspiration die from its roll, "+
		"after it rolls and before you know whether it succeeds. Damage rolls: not yet.", st.Detail)
	s.Empty(st.Resources)
}

// An attack roll and an ability check she sees, within 60 feet, by an
// enemy that can hear her, are offered; the offer spends nothing.
func (s *CuttingWordsSuite) TestAnAttackOrACheckIsOffered() {
	for _, kind := range []effects.Value{status.RollAttack, status.RollCheck} {
		dos, after, gone := s.bard.Hear(rolled(kind, status.Yes, status.Yes, status.Yes))
		s.Equal([]status.Do{cuttingWordsOffer}, dos, kind)
		s.Empty(gone, kind)
		s.Equal(s.bard, after, "%s: offering spends nothing", kind)
	}
}

// A saving throw is the moment's, for its other users (Bend Luck), and not
// Cutting Words'.
func (s *CuttingWordsSuite) TestASaveIsNotOffered() {
	s.Empty(asked(s.bard, rolled(status.RollSave, status.Yes, status.Yes, status.Yes)))
}

// Each of "you can see", "within 60 feet", "that can hear you" and "not
// your ally" (the designs' "a hostile bard on an enemy's roll") holds the
// offer back when it is no, and answers Depends, offering nothing, when the
// courier leaves it out: the courier refuses that firing in words (law 9).
func (s *CuttingWordsSuite) TestEachConditionHoldsItBack() {
	for name, e := range map[string]effects.Event{
		"unseen":       rolled(status.RollAttack, status.No, status.Yes, status.Yes),
		"past 60 feet": rolled(status.RollAttack, status.Yes, status.No, status.Yes),
		"cannot hear":  rolled(status.RollAttack, status.Yes, status.Yes, status.No),
		"her ally":     rolledBy(status.Yes, status.RollAttack, status.Yes, status.Yes, status.Yes),
	} {
		s.Empty(asked(s.bard, e), name)
		s.Equal(effects.DoesNotApply, s.bard.Ask(e)[0].State, name)
	}
	for name, e := range map[string]effects.Event{
		"seen unsaid":     rolled(status.RollAttack, "", status.Yes, status.Yes),
		"distance unsaid": rolled(status.RollAttack, status.Yes, "", status.Yes),
		"hearing unsaid":  rolled(status.RollAttack, status.Yes, status.Yes, ""),
		"stance unsaid":   rolledBy("", status.RollAttack, status.Yes, status.Yes, status.Yes),
	} {
		s.Equal(effects.Depends, s.bard.Ask(e)[0].State, name)
	}
}

// Her own roll is not another creature's: Rolled offers nothing, with
// every fact the other creature's roll carries said yes.
func (s *CuttingWordsSuite) TestNotOnHerOwnRoll() {
	own := rolled(status.RollAttack, status.Yes, status.Yes, status.Yes)
	own.Subject = status.Rolled
	s.Empty(asked(s.bard, own))
	s.Empty(s.bard.Ask(own), "not asked at all")
}

// The yes subtracts her Bardic Inspiration die, sized by her bard level
// (1d6, 1d8 at 5, 1d10 at 10, 1d12 at 15), from the roller's pending roll;
// a no, or another offer's yes, does nothing.
func (s *CuttingWordsSuite) TestTheYesSubtractsHerDie() {
	yes := event(status.Choice, facts{status.FacetFor: "cutting words", status.FacetChoice: status.Yes})
	dos := asked(s.bard, yes)
	s.Require().Len(dos, 1)
	for level, die := range map[int]string{3: "1d6", 4: "1d6", 5: "1d8", 9: "1d8", 10: "1d10", 15: "1d12", 20: "1d12"} {
		filled, err := status.FillFor(s.bard[0], dos, map[string]int{"bard_level": level})
		s.Require().NoError(err, level)
		s.Equal([]status.Do{status.Bonus{Dice: die, Subtract: true}}, filled, "bard %d", level)
	}
	s.Empty(asked(s.bard, event(status.Choice, facts{status.FacetFor: "cutting words", status.FacetChoice: status.No})))
	s.Empty(asked(s.bard, event(status.Choice, facts{status.FacetFor: "bardic inspiration", status.FacetChoice: status.Yes})))
}

// The moment is a word an author writes too: a status in text shaped like
// Bend Luck (any creature's attack roll, check or save, seen) decodes, and
// each of its yes/no facts refuses a value it does not hold.
func (s *CuttingWordsSuite) TestTheMomentIsAnAuthorsWord() {
	bendLuck := `{"again":"ignore","effects":[` +
		`{"on":["other_rolled"],"when":[{"roll_kind":["attack","check","save"],"seen":["yes"],"within_60ft":["yes"],` +
		`"holder_heard":["yes"],"roller_ally":["no"]}],` +
		`"do":[{"kind":"offer","to":"holder","for":"bend luck","label":"Bend Luck","says":"Bend it."}]},` +
		`{"on":["choice"],"when":[{"for":["bend luck"],"choice":["yes"]}],"do":[{"kind":"bonus","dice":"1d4","subtract":true}]}]}`
	_, err := status.Decode("bend_luck", []byte(bendLuck))
	s.Require().NoError(err)
	for _, fact := range []string{"within_60ft", "holder_heard", "roller_ally"} {
		_, err = status.Decode("bad_"+fact, []byte(`{"again":"ignore","effects":[`+
			`{"on":["other_rolled"],"when":[{"`+fact+`":["maybe"]}],"do":[{"kind":"bonus","amount":1}]}]}`))
		s.Require().Error(err, "%s is yes or no", fact)
	}
}
