package conditions

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// foldCheckOffers folds the check-offer chain on the given bus the way the
// check machine does and hands back what was on the table.
func (s *InspiredConditionTestSuite) foldCheckOffers(bus events.EventBus, checker string) []dnd5eEvents.Offer {
	event := &dnd5eEvents.PostCheckRollOfferEvent{CheckerID: checker, Roll: 9, Total: 14}
	chain := events.NewStagedChain[*dnd5eEvents.PostCheckRollOfferEvent](combat.ModifierStages)
	modified, err := dnd5eEvents.PostCheckRollOfferChain.On(bus).PublishWithChain(s.ctx, event, chain)
	s.Require().NoError(err)
	folded, err := modified.Execute(s.ctx, event)
	s.Require().NoError(err)
	return folded.Offers
}

// TestItOffersOnTheHoldersOwnCheck: a check that missed is offered the die,
// exactly as Guidance offers its die.
func (s *InspiredConditionTestSuite) TestItOffersOnTheHoldersOwnCheck() {
	offers := s.foldCheckOffers(s.bus, "fighter-1")

	s.Require().Len(offers, 1)
	s.Equal(refs.Conditions.Inspired().String(), offers[0].Ref.String())
	s.Equal(InspiredName, offers[0].Name)
	s.Equal(InspiredOfferDescription, offers[0].Description)
	s.Equal("fighter-1", offers[0].Audience)
	s.Equal(InspiredDie, offers[0].Die)
	s.Equal("bard-1", offers[0].SourceID)
	s.Empty(s.removed, "offering costs nothing")
}

// TestTakingItOnACheckSpendsIt: the taken event names the offer, and the die
// goes, whatever roll it joined.
func (s *InspiredConditionTestSuite) TestTakingItOnACheckSpendsIt() {
	offers := s.foldCheckOffers(s.bus, "fighter-1")
	s.Require().Len(offers, 1)

	s.Require().NoError(dnd5eEvents.OfferTakenTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.OfferTakenEvent{
		Audience: offers[0].Audience, Ref: offers[0].Ref, Face: 3,
	}))

	s.Require().Len(s.removed, 1)
	s.Equal("spent", s.removed[0].Reason)
	s.False(s.condition.IsApplied())
	s.Empty(s.foldCheckOffers(s.bus, "fighter-1"), "a spent die is not offered on the next check")
}

// TestDecliningItOnACheckKeepsIt: nothing is spent unless it is taken.
func (s *InspiredConditionTestSuite) TestDecliningItOnACheckKeepsIt() {
	s.Require().Len(s.foldCheckOffers(s.bus, "fighter-1"), 1)

	s.Empty(s.removed)
	s.True(s.condition.IsApplied())
	s.Len(s.foldCheckOffers(s.bus, "fighter-1"), 1, "and it is offered again")
}

// TestAnAttackRollIsStillOffered: joining the check chain leaves the attack
// chain as it was.
func (s *InspiredConditionTestSuite) TestAnAttackRollIsStillOffered() {
	s.Len(s.foldOffers("fighter-1"), 1)
	s.Empty(s.foldOffers("wizard-1"))
}

// TestItOffersNothingOnSomebodyElsesCheck pins the filter on the check chain.
func (s *InspiredConditionTestSuite) TestItOffersNothingOnSomebodyElsesCheck() {
	s.Empty(s.foldCheckOffers(s.bus, "wizard-1"))
}

// TestGuidedAndInspiredOnOneCheckAreGatheredInTheOrderTheyWereApplied: both
// add at the conditions stage, and a stage runs its handlers in the order
// they subscribed. The check machine asks about them in that order.
func (s *InspiredConditionTestSuite) TestGuidedAndInspiredOnOneCheckAreGatheredInTheOrderTheyWereApplied() {
	guided, err := NewGuidedCondition(NewGuidedConditionInput{
		MemberID: "fighter-1", SourceID: "cleric-1", SourceRef: refs.Spells.Guidance(),
	})
	s.Require().NoError(err)

	apply := func(first, second interface {
		Apply(context.Context, events.EventBus) error
	}) []dnd5eEvents.Offer {
		bus := events.NewEventBus()
		s.Require().NoError(first.Apply(s.ctx, bus))
		s.Require().NoError(second.Apply(s.ctx, bus))
		return s.foldCheckOffers(bus, "fighter-1")
	}

	guidedFirst := apply(guided, NewInspiredCondition("fighter-1", "bard-1", InspiredDie))
	s.Require().Len(guidedFirst, 2)
	s.Equal(refs.Conditions.Guided().String(), guidedFirst[0].Ref.String())
	s.Equal(refs.Conditions.Inspired().String(), guidedFirst[1].Ref.String())

	guided2, err := NewGuidedCondition(NewGuidedConditionInput{
		MemberID: "fighter-1", SourceID: "cleric-1", SourceRef: refs.Spells.Guidance(),
	})
	s.Require().NoError(err)
	inspiredFirst := apply(NewInspiredCondition("fighter-1", "bard-1", InspiredDie), guided2)
	s.Require().Len(inspiredFirst, 2)
	s.Equal(refs.Conditions.Inspired().String(), inspiredFirst[0].Ref.String())
	s.Equal(refs.Conditions.Guided().String(), inspiredFirst[1].Ref.String())
}
