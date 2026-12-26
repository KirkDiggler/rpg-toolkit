// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/suite"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusActsSuite pins [checkActs] per kind of act, on acts built by hand
// (no content asks for a move, or for a when-given act outside a line's
// giving or a thing's use, today). A taken offer is pinned end to end by the
// cleric's statuses tests (cleric_reactions_statuses_test.go).
type StatusActsSuite struct {
	suite.Suite
}

func TestStatusActsSuite(t *testing.T) {
	suite.Run(t, new(StatusActsSuite))
}

// whenGivenKinds is every act a status does when given.
var whenGivenKinds = []status.WhenGivenKind{
	status.WhenGivenFadeOut, status.WhenGivenWords, status.WhenGivenFadeIn,
	status.WhenGivenRounds, status.WhenGivenRelocate, status.WhenGivenHeal,
}

// TestAMoveAStatusDirectsIsRefusedNamingIt: no verb carries out a move a
// status directs, so the call fails closed, naming the holder and status,
// never "the creature simply does not move".
func (s *StatusActsSuite) TestAMoveAStatusDirectsIsRefusedNamingIt() {
	_, err := checkActs(whenGivenCarried{}, []resolution.StatusAct{{
		Holder: "goblin", Status: "frightened",
		Move: &resolution.MoveDirective{Policy: combatActions.MoveAway, AnchorID: "alice", Speed: true},
	}})
	s.Require().ErrorIs(err, ErrUnlandedAct)
	s.Contains(err.Error(), "goblin's frightened")
}

// TestAWhenGivenActOfAGivingNoVerbCarriesOutIsRefused: each act a status
// does when given, from a giving the verb does not carry out (a cast's, a
// status giving another), fails closed naming the act.
func (s *StatusActsSuite) TestAWhenGivenActOfAGivingNoVerbCarriesOutIsRefused() {
	for _, kind := range whenGivenKinds {
		s.Run(string(kind), func() {
			_, err := checkActs(whenGivenCarried{}, []resolution.StatusAct{{
				Holder: "alice", Status: "bulls-strength", Done: resolution.WhenGivenDone{Kind: kind, ForCaller: kind != status.WhenGivenHeal},
			}})
			s.Require().ErrorIs(err, ErrUnlandedAct)
			s.Contains(err.Error(), string(kind))
		})
	}
}

// TestAWhenGivenActOfTheGivingTheVerbCarriesOutIsLanded: the same acts of
// the giving the verb names (a thing's use carries out its status's acts
// after the beat) are landed by that route and pass; the same act of
// another holder, or of another status, in the same call does not.
func (s *StatusActsSuite) TestAWhenGivenActOfTheGivingTheVerbCarriesOutIsLanded() {
	carried := whenGivenCarried{Holders: []string{"alice", "carol"}, Status: "bulls-strength"}
	for _, kind := range whenGivenKinds {
		s.Run(string(kind), func() {
			act := resolution.StatusAct{Holder: "alice", Status: "bulls-strength", Done: resolution.WhenGivenDone{Kind: kind}}
			takes, err := checkActs(carried, []resolution.StatusAct{act})
			s.Require().NoError(err)
			s.Empty(takes)

			other := act
			other.Holder = "bob"
			_, err = checkActs(carried, []resolution.StatusAct{other})
			s.ErrorIs(err, ErrUnlandedAct, "another holder's")
			other = act
			other.Status = "stone-skin"
			_, err = checkActs(carried, []resolution.StatusAct{other})
			s.ErrorIs(err, ErrUnlandedAct, "another status's")
		})
	}
}

// TestNoActsIsNothingToLand: the ordinary call asks for no act.
func (s *StatusActsSuite) TestNoActsIsNothingToLand() {
	takes, err := checkActs(whenGivenCarried{}, nil)
	s.NoError(err)
	s.Empty(takes)
}

// Refs of the two cleric statuses these tests take.
const (
	flareRef = "dnd5e:statuses:warding_flare"
	wrathRef = "dnd5e:statuses:wrath_of_the_storm"
)

// wrathDamage is Wrath of the Storm's damage on target, as the courier
// reports it.
func wrathDamage(target string, amount int) *encounter.ActivationResult {
	return &encounter.ActivationResult{Kind: encounter.ResultDamageApplied, Target: encounter.MemberID(target),
		Ref: wrathRef, Name: "Wrath of the Storm", DamageType: "lightning", Amount: amount, Requested: amount,
		Before: 20, After: 20 - amount}
}

// TestTakenOffersAreReturnedInOrderForTheLandingToPlace: a taken offer is
// not told by [checkActs]; it is handed back as a telling, in order, past
// the acts the verb carries out, for [recordTakes] to tell where the
// landing places it, naming whom it acts on.
func (s *StatusActsSuite) TestTakenOffersAreReturnedInOrderForTheLandingToPlace() {
	flare := &resolution.TakenOffer{By: "cleric", Ref: flareRef, Name: "Warding Flare"}
	wrath := &resolution.TakenOffer{By: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron"}
	carried := whenGivenCarried{Holders: []string{"alice"}, Status: "bulls-strength"}
	told, err := checkActs(carried, []resolution.StatusAct{
		{Taken: flare},
		{Holder: "alice", Status: "bulls-strength", Done: resolution.WhenGivenDone{Kind: status.WhenGivenWords}},
		{Taken: wrath},
	})
	s.Require().NoError(err)
	s.Equal([]statusTelling{
		{Actor: "cleric", Ref: flareRef, Name: "Warding Flare"},
		{Actor: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron"},
	}, told)
}

// TestDamageAStatusDealtIsAResultOfTheTakeItFollows: the damage act of the
// same holder and status, after its take in the call, is that telling's
// result; a second take of the same status keeps its own damage.
func (s *StatusActsSuite) TestDamageAStatusDealtIsAResultOfTheTakeItFollows() {
	wrath := &resolution.TakenOffer{By: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron"}
	again := &resolution.TakenOffer{By: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "bob"}
	told, err := checkActs(whenGivenCarried{}, []resolution.StatusAct{
		{Taken: wrath},
		{Holder: "cleric", Status: "wrath_of_the_storm", Damage: wrathDamage("aaron", 9)},
		{Taken: again},
		{Holder: "cleric", Status: "wrath_of_the_storm", Damage: wrathDamage("bob", 4)},
	})
	s.Require().NoError(err)
	s.Require().Len(told, 2, "no telling of its own for damage that follows its take")
	s.Equal([]encounter.ActivationResult{*wrathDamage("aaron", 9)}, told[0].Results)
	s.Equal([]encounter.ActivationResult{*wrathDamage("bob", 4)}, told[1].Results)
}

// TestDamageWithNoTakeInTheCallIsToldOnItsOwn: damage that landed on a
// resume after the take was told (the attacker's save paused) is never
// dropped: it is a telling of its own, of the same holder and status, on
// whom it landed; another holder's take does not claim it.
func (s *StatusActsSuite) TestDamageWithNoTakeInTheCallIsToldOnItsOwn() {
	other := &resolution.TakenOffer{By: "priest", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron"}
	told, err := checkActs(whenGivenCarried{}, []resolution.StatusAct{
		{Taken: other},
		{Holder: "cleric", Status: "wrath_of_the_storm", Damage: wrathDamage("aaron", 9)},
	})
	s.Require().NoError(err)
	s.Require().Len(told, 2)
	s.Empty(told[0].Results, "the priest's take does not claim the cleric's damage")
	s.Equal(statusTelling{Actor: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron",
		Results: []encounter.ActivationResult{*wrathDamage("aaron", 9)}}, told[1])
}

// TestDamageThatContinuesAnEarlierTakeIsMarkedContinued: damage landing at
// a resume, whose take was told in the call that paused
// ([resolution.StatusAct.Continues]), is a telling of that take as it was
// told, marked Continues, so it is told as its results ([tellContinued]).
func (s *StatusActsSuite) TestDamageThatContinuesAnEarlierTakeIsMarkedContinued() {
	taken := resolution.TakenOffer{By: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron"}
	told, err := checkActs(whenGivenCarried{}, []resolution.StatusAct{{
		Holder: "cleric", Status: "wrath_of_the_storm", Damage: wrathDamage("aaron", 9),
		Continues: &resolution.ContinuedTaking{Holder: "cleric", Status: "wrath_of_the_storm", Taken: taken},
	}})
	s.Require().NoError(err)
	s.Equal([]statusTelling{{Actor: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron",
		Results: []encounter.ActivationResult{*wrathDamage("aaron", 9)}, Continues: true}}, told)
	_, after, _ := placeTakes(told, nil)
	s.Equal(told, after, "it follows the record, as the take it continues did")
}

// TestConcentrationADamageActCausedRidesItsTelling: the concentration a
// status's damage checked and broke travels on its act and is told behind
// that damage, in the telling it joins.
func (s *StatusActsSuite) TestConcentrationADamageActCausedRidesItsTelling() {
	check := encounter.ConcentrationCheck{Save: encounter.CastSave{Saver: "aaron"}}
	broke := encounter.ConcentrationBreak{Caster: "aaron"}
	told, err := checkActs(whenGivenCarried{}, []resolution.StatusAct{
		{Taken: &resolution.TakenOffer{By: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron"}},
		{Holder: "cleric", Status: "wrath_of_the_storm", Damage: wrathDamage("aaron", 9),
			ConcentrationChecks: []encounter.ConcentrationCheck{check}, ConcentrationBreaks: []encounter.ConcentrationBreak{broke}},
	})
	s.Require().NoError(err)
	s.Require().Len(told, 1)
	s.Equal([]encounter.ConcentrationCheck{check}, told[0].ConcentrationChecks)
	s.Equal([]encounter.ConcentrationBreak{broke}, told[0].ConcentrationBreaks)
}

// TestAGatingSaveIsSplitFromTheRest: a save that decided whether the act
// after it happened is told before the record; the rest after, each in
// order.
func (s *StatusActsSuite) TestAGatingSaveIsSplitFromTheRest() {
	ward := resolution.SaveToTell{Source: encounter.SpellIdentity{Ref: "dnd5e:statuses:sanctuary", Name: "Sanctuary"}, Gates: true}
	wrath := resolution.SaveToTell{Source: encounter.SpellIdentity{Ref: wrathRef, Name: "Wrath of the Storm"}}
	other := resolution.SaveToTell{Source: encounter.SpellIdentity{Ref: "dnd5e:spells:x", Name: "X"}}
	gating, rest := gatingSaves([]resolution.SaveToTell{wrath, ward, other})
	s.Equal([]resolution.SaveToTell{ward}, gating)
	s.Equal([]resolution.SaveToTell{wrath, other}, rest)
}

// TestATellingThatActsOnSomeoneFollowsTheRecordWithItsSave: a telling that
// acts on someone, asked a save or did something answered the record's
// beat (Wrath, the hit) and follows it, with its own save folded in and not
// told again; any other (Flare) caused the record's beat and precedes it.
func (s *StatusActsSuite) TestATellingThatActsOnSomeoneFollowsTheRecordWithItsSave() {
	flare := statusTelling{Actor: "cleric", Ref: flareRef, Name: "Warding Flare"}
	wrath := statusTelling{Actor: "cleric", Ref: wrathRef, Name: "Wrath of the Storm", Target: "aaron"}
	wrathSave := resolution.SaveToTell{Source: encounter.SpellIdentity{Ref: wrathRef, Name: "Wrath of the Storm"},
		Save: encounter.CastSave{Saver: "aaron", DC: 13}}
	otherSave := resolution.SaveToTell{Source: encounter.SpellIdentity{Ref: "dnd5e:spells:x", Name: "X"}}

	first, after, rest := placeTakes([]statusTelling{flare, wrath}, []resolution.SaveToTell{wrathSave, otherSave})
	s.Equal([]statusTelling{flare}, first)
	s.Require().Len(after, 1)
	s.Require().NotNil(after[0].Save, "its save is told inside it")
	s.Equal(wrathSave.Save, *after[0].Save)
	s.Equal([]resolution.SaveToTell{otherSave}, rest, "and not again")

	untargeted := statusTelling{Actor: "cleric", Ref: wrathRef, Name: "Wrath of the Storm"}
	first, after, rest = placeTakes([]statusTelling{flare, untargeted}, nil)
	s.Len(first, 2, "nobody acted on, no save, nothing done: it precedes the record")
	s.Empty(after)
	s.Empty(rest)
}
