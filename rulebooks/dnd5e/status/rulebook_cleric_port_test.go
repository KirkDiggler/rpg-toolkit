// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// The old tests of the two cleric features (rulebooks/dnd5e/features), and
// where each assertion went. "courier" is the courier that raises events,
// prices costs and carries out steps; "machinery" is the old feature's
// struct, loader and bus, which the status form does not have; "feature"
// is what the old feature keeps doing beside the status.
//
// | old test, case or assertion | where it went, or why not |
// |---|---|
// | warding_flare_test.go TestEligibilityAndLifecycle "at thirty feet" | ported: TestWardingFlareOffersBeforeTheRoll |
// | … "out of range" (31 feet) | ported: TestWardingFlareReachesThirtyFeet (FacetWithin30ft, which the courier supplies) |
// | … "fog" | ported: TestWardingFlareNeedsToSeeTheAttacker |
// | … "unknown sight" | ported: TestWardingFlareNeedsToSeeTheAttacker (Depends, nothing offered) |
// | (no old test) the uses sized by the Wisdom modifier, at least 1 | character: the Light and Tempest domain rows bring the pool (classes.GetPoolsForClassAndSubclass); the status holds no count: TestTheStatusesHoldNoCount |
// | … "exhausted" (no uses) | courier: the cost names the payer's pool (TestWardingFlareCostsTheReactionAndAPoolUse); the courier prices it through the sheet and does not ask a payer who cannot pay |
// | … "incapacitated" | courier: the reaction is priced by the courier, which asks Can (CanAct) and does not ask a holder who cannot act; the old down and CanReact checks go the same way |
// | … "another target" | courier: Attacked is fired only at the target's statuses |
// | … "offering does not apply or spend the reaction" | ported: TestWardingFlareOffersBeforeTheRoll (the offer is no Mode, and Ask/Fire spend nothing) |
// | … ResourceKey and Disadvantage.SourceRef on the offer | ported in part: TestWardingFlareCostsTheReactionAndAPoolUse (the cost names the feature's pool on the payer); the source the courier shows is the offering status (Pause offer from Title/Detail) |
// | … Apply twice refused | ported: TestGivenAgainChangesNothing (Again Ignore) |
// | … Remove revokes the offer | ported: TestRemovingItRevokesTheOffers |
// | … Activate refused | machinery: a status has no standalone activation; it acts only on the events it hears |
// | … the JSON round trip (CreateFromRef, ToJSON, LoadJSON) | machinery: a held status saves as Data (kinds_saved_test.go) |
// | wrath_of_the_storm_test.go TestWrathOfTheStormIsReactionOnly | ported: TestWrathCostsTheReactionAndAPoolUse (the cost is the turn's reaction); "refuses standalone activation" is machinery as above |
// | wrath_of_the_storm_test.go TestWrathOfTheStormRoundTripsIdentity | machinery: the feature's saved identity |
// | wrath_of_the_storm_test.go TestWrathOfTheStormRequiresVisibleAttacker | ported: TestWrathNeedsToSeeTheAttackerWithin5Feet; every offer naming the wrath pool is TestWrathCostsTheReactionAndAPoolUse |
// | (no old test) the DC 8 + proficiency + Wisdom, Dexterity save, half on success | ported: TestWrathAsksTheAttackerToSave (the save at the given DC) and TestWrathDeals2d8HalfOnASave |

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The cleric family's ids and offers.
const (
	clericFlare     = "warding_flare"
	clericWrath     = "wrath_of_the_storm"
	clericFlareFor  = "warding flare"
	clericLightning = "wrath of the storm: lightning"
	clericThunder   = "wrath of the storm: thunder"
)

// ClericPortSuite gives and fires Warding Flare and Wrath of the Storm,
// written as Go values in rulebook_cleric.go.
type ClericPortSuite struct {
	suite.Suite
	game *status.Game
}

func TestClericPortSuite(t *testing.T) { suite.Run(t, new(ClericPortSuite)) }

func (s *ClericPortSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Rulebook: rulebookFamily(s.T(), rulebookCleric)})
	s.Require().NoError(err)
	s.game = g
}

// clericCost is what each offer costs: the reaction and one of the
// payer's pool called key.
func clericCost(key string) effects.Cost {
	return effects.Cost{status.TurnCost: {status.CostReaction: 1}, status.PoolCost: {key: 1}}
}

// clericChoice is the answer to the offer for, fired back.
func clericChoice(forWhat effects.Value, answer effects.Value) effects.Event {
	return event(status.Choice, facts{status.FacetFor: forWhat, status.FacetChoice: answer})
}

// clericAttacked is an attack on the cleric going ahead, by a creature
// within 30 feet that it sees, or not.
func clericAttacked(seen effects.Value) effects.Event {
	return event(status.AttackProceeds, facts{status.FacetSeen: seen, status.FacetWithin30ft: status.Yes, status.FacetReach: status.Melee})
}

// clericHit is the cleric hurt by the blow of an attack from a creature it
// sees, within 5 feet or not: the blow has landed.
func clericHit(seen, within effects.Value) effects.Event {
	return event(status.Hurt, facts{status.FacetBy: status.ByAttackRoll, status.FacetSeen: seen, status.FacetWithin5ft: within})
}

var (
	clericFlareOffer = status.Offer{To: "holder", For: clericFlareFor, Costs: clericCost(clericFlare),
		Label: "Warding Flare", Says: "As a reaction, spend a use to impose disadvantage on an attack roll against you from a creature you can see within 30 feet."}
	clericLightningOffer = status.Offer{To: "holder", For: clericLightning, Costs: clericCost(clericWrath),
		Label: "Lightning", Says: "Deal 2d8 lightning damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success."}
	clericThunderOffer = status.Offer{To: "holder", For: clericThunder, Costs: clericCost(clericWrath),
		Label: "Thunder", Says: "Deal 2d8 thunder damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success."}
)

func (s *ClericPortSuite) give(id string) status.Held {
	return status.Held{given(s.T(), s.game, id, nil)}
}

// The uses are not the status's: they are a pool the domain's row brings
// the cleric's sheet. Each status is given with nothing, holds no
// resources, and nothing it does fills a count.
func (s *ClericPortSuite) TestTheStatusesHoldNoCount() {
	for _, id := range []string{clericFlare, clericWrath} {
		cleric := s.give(id)
		s.Empty(cleric[0].Resources, id)
		for _, e := range cleric[0].Effects {
			s.Empty(e.Fill, "%s, effect %q fills nothing", id, e.Name)
			s.Empty(e.Drain, "%s, effect %q drains nothing", id, e.Name)
		}
		_, rested, gone := cleric.Hear(event(status.LongRest, nil))
		s.Empty(gone, id)
		s.Equal(cleric, rested, "%s: a long rest changes nothing the status holds", id)
	}
}

func (s *ClericPortSuite) TestTheSetIsSound() {
	s.Empty(s.game.Check())
	flare := given(s.T(), s.game, clericFlare, nil)
	s.Equal("Warding Flare", flare.Title)
	s.Equal("As a reaction, spend a use to impose disadvantage on an attack roll against you from a creature you can see within 30 feet.", flare.Detail)
	wrath := given(s.T(), s.game, clericWrath, nil)
	s.Equal("Wrath of the Storm", wrath.Title)
	s.Equal("As a reaction when a creature you can see within 5 feet hits you, spend a use to deal 2d8 lightning or thunder damage to it. It makes a Dexterity saving throw and takes half damage on a success.", wrath.Detail)
}

func (s *ClericPortSuite) TestWardingFlareOffersBeforeTheRoll() {
	cleric := s.give(clericFlare)
	dos, cleric, gone := cleric.Hear(clericAttacked(status.Yes))
	s.Equal([]status.Do{clericFlareOffer}, dos, "offered, before the roll")
	s.Empty(status.Of[status.Mode](dos), "offering imposes nothing")
	s.Empty(gone)

	s.Empty(asked(cleric, clericChoice(clericFlareFor, status.No)), "a no imposes nothing")
	s.Equal([]status.Do{status.Mode{Toward: status.ModeDisadvantage}}, asked(cleric, clericChoice(clericFlareFor, status.Yes)),
		"the yes: disadvantage on the attacker's pending roll")
	s.Empty(asked(cleric, clericChoice(clericLightning, status.Yes)), "another offer's yes")
	s.Empty(asked(cleric, event(status.Attack, facts{status.FacetSeen: status.Yes})), "not on its own attacks")
}

// The flare is offered once the attack proceeds, never on attacked, where
// a ward may still stop the attack and the reaction would be spent on
// nothing.
func (s *ClericPortSuite) TestWardingFlareWaitsForTheAttackToProceed() {
	cleric := s.give(clericFlare)
	seen := facts{status.FacetSeen: status.Yes, status.FacetWithin30ft: status.Yes, status.FacetReach: status.Melee}
	s.Empty(asked(cleric, event(status.Attacked, seen)), "attacked: a ward may still stop it")
	s.Equal([]status.Do{clericFlareOffer}, asked(cleric, event(status.AttackProceeds, seen)))
}

func (s *ClericPortSuite) TestWardingFlareNeedsToSeeTheAttacker() {
	cleric := s.give(clericFlare)
	s.Empty(asked(cleric, clericAttacked(status.No)), "fog: not offered")
	s.Equal(effects.DoesNotApply, cleric.Ask(clericAttacked(status.No))[0].State)

	near := facts{status.FacetWithin30ft: status.Yes}
	unknown := cleric.Ask(event(status.AttackProceeds, near))
	s.Equal(effects.Depends, unknown[0].State)
	s.Equal("seen is missing", unknown[0].Why)
	s.Empty(asked(cleric, event(status.AttackProceeds, near)), "unknown sight: not offered")
}

// "Within 30 feet" is FacetWithin30ft: a seen attacker at range within it
// is offered, one beyond it is not, and an unknown distance offers nothing.
func (s *ClericPortSuite) TestWardingFlareReachesThirtyFeet() {
	cleric := s.give(clericFlare)
	at := func(within30 effects.Value) effects.Event {
		f := facts{status.FacetSeen: status.Yes, status.FacetWithin5ft: status.No, status.FacetReach: status.Ranged}
		if within30 != "" {
			f[status.FacetWithin30ft] = within30
		}
		return event(status.AttackProceeds, f)
	}
	s.Equal([]status.Do{clericFlareOffer}, asked(cleric, at(status.Yes)), "thirty feet")
	s.Empty(asked(cleric, at(status.No)), "thirty-one feet")
	s.Equal(effects.Depends, cleric.Ask(at(""))[0].State, "unknown distance")
	s.Empty(asked(cleric, at("")))
}

func (s *ClericPortSuite) TestWardingFlareCostsTheReactionAndAPoolUse() {
	turn, payer, held := status.SplitCost(clericFlareOffer.Costs)
	s.Equal(map[string]int{status.CostReaction: 1}, turn, "the courier prices the reaction through the sheet")
	s.Equal(map[string]int{clericFlare: 1}, payer, "and one of the payer's warding_flare pool")
	s.Empty(held, "nothing is taken from a held status")
}

func (s *ClericPortSuite) TestGivenAgainChangesNothing() {
	for _, id := range []string{clericFlare, clericWrath} {
		cleric := s.give(id)
		_, after, gone := took(s.T(), cleric, given(s.T(), s.game, id, nil))
		s.Empty(gone, id)
		s.Equal([]string{id}, heldNames(after), id)
		s.Equal(cleric, after, "%s: giving it again changes nothing", id)
	}
}

func (s *ClericPortSuite) TestRemovingItRevokesTheOffers() {
	for id, e := range map[string]effects.Event{clericFlare: clericAttacked(status.Yes), clericWrath: clericHit(status.Yes, status.Yes)} {
		_, after := s.give(id).End(func(st status.Status) bool { return st.Name == id })
		s.Empty(asked(after, e), id)
	}
}

func (s *ClericPortSuite) TestWrathNeedsToSeeTheAttackerWithin5Feet() {
	cleric := s.give(clericWrath)
	s.Equal([]status.Do{clericLightningOffer, clericThunderOffer}, asked(cleric, clericHit(status.Yes, status.Yes)),
		"visible: offered, one offer per damage type")
	s.Empty(asked(cleric, clericHit(status.No, status.Yes)), "hidden by fog")
	s.Empty(asked(cleric, clericHit(status.Yes, status.No)), "beyond 5 feet")
	s.Equal(effects.Depends, cleric.Ask(event(status.Hurt, facts{status.FacetBy: status.ByAttackRoll, status.FacetWithin5ft: status.Yes}))[0].State, "unknown sight")
	seenClose := facts{status.FacetSeen: status.Yes, status.FacetWithin5ft: status.Yes}
	s.Empty(asked(cleric, event(status.Attacked, seenClose)), "not before the roll")
	s.Empty(asked(cleric, event(status.Hit, seenClose)), "not on the hit, before its damage is rolled")
	s.Empty(asked(cleric, event(status.Hurt, facts{status.FacetBy: status.BySave, status.FacetSeen: status.Yes, status.FacetWithin5ft: status.Yes})),
		"a blow from a failed save is no hit")
}

func (s *ClericPortSuite) TestWrathCostsTheReactionAndAPoolUse() {
	for _, offer := range []status.Offer{clericLightningOffer, clericThunderOffer} {
		turn, payer, held := status.SplitCost(offer.Costs)
		s.Equal(map[string]int{status.CostReaction: 1}, turn, "the turn's reaction")
		s.Equal(map[string]int{clericWrath: 1}, payer, "and one of the payer's wrath_of_the_storm pool")
		s.Empty(held, "nothing is taken from a held status")
	}
}

func (s *ClericPortSuite) TestWrathAsksTheAttackerToSave() {
	cleric := s.give(clericWrath)
	for forWhat, want := range map[effects.Value]effects.Value{clericLightning: clericLightning, clericThunder: clericThunder} {
		dos := asked(cleric, clericChoice(forWhat, status.Yes))
		filled, err := status.FillFor(cleric[0], dos, map[string]int{"wis_mod": 2, status.NumberSaveDC: 13})
		s.Require().NoError(err)
		s.Equal([]status.Do{status.AskSave{To: "attacker", Ability: status.Dex, DC: 13, For: want}}, filled, "the holder's current DC, from the event")
		s.Empty(asked(cleric, clericChoice(forWhat, status.No)), "a no asks nothing")
	}
	filled, err := status.FillFor(cleric[0], asked(cleric, clericChoice(clericLightning, status.Yes)), map[string]int{status.NumberSaveDC: 15})
	s.Require().NoError(err)
	s.Equal(15, status.Of[status.AskSave](filled)[0].DC, "a level-up reaches it with nothing given again")
	_, err = status.FillFor(cleric[0], asked(cleric, clericChoice(clericLightning, status.Yes)), nil)
	s.EqualError(err, `no number called "save_dc"`, "no DC on the event: the save cannot be filled")
}

// 2d8 of the chosen type to the saver: whole on a failed save, half on a
// passed one. The courier rolls the dice.
func (s *ClericPortSuite) TestWrathDeals2d8HalfOnASave() {
	cleric := s.give(clericWrath)
	for forWhat, kind := range map[effects.Value]effects.Value{clericLightning: status.Lightning, clericThunder: status.Thunder} {
		for save, half := range map[effects.Value]bool{status.Failed: false, status.Passed: true} {
			dos := asked(cleric, event(status.SaveResult, facts{status.FacetFor: forWhat, status.FacetSave: save}))
			s.Equal([]status.Do{status.DealDamage{Dice: "2d8", Half: half, Type: kind, To: "saver"}}, dos, "%s %s", forWhat, save)
		}
	}
	s.Equal("half of 2d8 thunder damage to saver",
		status.SayDo(status.DealDamage{Dice: "2d8", Half: true, Type: status.Thunder, To: "saver"}))
}
