// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ChoiceSuite is the bench's choice_test.go, as far as the statuses go: an
// effect offers, the answer comes back as an event, and another effect of
// the same status does. Asking, paying and rolling are the courier's (the
// plan's task 5); here the suite pays by hand with Held.Pay and fires the
// answers itself.
type ChoiceSuite struct {
	suite.Suite
	game *status.Game
}

func TestChoiceSuite(t *testing.T) { suite.Run(t, new(ChoiceSuite)) }

func (s *ChoiceSuite) SetupTest() {
	s.game = siteGame(s.T(), benchChoices)
}

func (s *ChoiceSuite) TestBattleMaster() {
	fighter := status.Held{given(s.T(), s.game, "battle-master", map[string]any{"dice": 2, "dc": 13})}
	dice := func() int { return fighter[0].Resources["dice"].Have }
	hit := event(status.Damage, facts{status.FacetWeapon: status.Yes})
	trip := status.Offer{To: "holder", For: "trip attack", Costs: effects.Cost{"battle-master": {"dice": 1}},
		Label: "Trip Attack", Says: "Use Trip Attack?"}
	yes := event(status.Choice, facts{status.FacetFor: "trip attack", status.FacetChoice: status.Yes})

	// The fighter hits the ogre and takes the offer: it pays a die, adds
	// 1d8 and asks the target for a save at the DC it was given.
	dos, fighter := fighter.Fire(hit)
	s.Equal([]status.Offer{trip}, status.Of[status.Offer](dos), "offered")
	_, fighter, gone, err := fighter.Pay(trip.Costs)
	s.Require().NoError(err)
	s.Empty(gone)
	dos, fighter = fighter.Fire(yes)
	s.Equal([]string{"1d8"}, bonusDice(dos))
	s.Equal([]status.AskSave{{To: "target", Ability: status.Str, DC: 13, For: "trip attack"}}, status.Of[status.AskSave](dos))
	s.Equal(1, dice(), "dice left")

	// The ogre fails: the fighter's status gives it prone.
	dos, fighter = fighter.Fire(event(status.SaveResult, facts{status.FacetFor: "trip attack", status.FacetSave: status.Failed}))
	s.Equal([]status.Apply{{Status: "prone", To: "saver"}}, status.Of[status.Apply](dos))
	ogre := status.Held{given(s.T(), s.game, "prone", nil)}
	s.Equal(status.ModeAdvantage, rollMode(asked(ogre, event(status.Attacked, facts{status.FacetReach: status.Melee}))))

	// Holds back: no.
	dos, fighter = fighter.Fire(event(status.Choice, facts{status.FacetFor: "trip attack", status.FacetChoice: status.No}))
	s.Empty(dos, "a no adds nothing")

	// Takes it again; a passed save gives nothing.
	_, fighter, gone, err = fighter.Pay(trip.Costs)
	s.Require().NoError(err)
	s.Empty(gone, "battle-master does not end when its dice run out")
	s.Equal(0, dice(), "dice left")
	dos, fighter = fighter.Fire(event(status.SaveResult, facts{status.FacetFor: "trip attack", status.FacetSave: status.Passed}))
	s.Empty(dos)

	// With no dice left, the offer still stands but cannot be paid: the
	// courier does not ask.
	dos, fighter = fighter.Fire(hit)
	s.Equal([]status.Offer{trip}, status.Of[status.Offer](dos))
	_, _, _, err = fighter.Pay(trip.Costs)
	var short *pools.Short
	s.True(errors.As(err, &short), "cannot pay")

	// A short rest fills the dice.
	_, fighter = fighter.Fire(event(status.ShortRest, nil))
	s.Equal(2, dice(), "a short rest")
}

func (s *ChoiceSuite) TestBardicInspiration() {
	bard := status.Held{given(s.T(), s.game, "bardic-inspiration", map[string]any{"uses": 3, "die": "1d6"})}
	dos, bard := bard.Fire(event(status.Inspire, nil))
	s.Equal([]status.Apply{{Status: "inspired", To: "target", With: map[string]any{"die": "1d6"}}}, status.Of[status.Apply](dos))
	s.Equal(2, bard[0].Resources["uses"].Have, "uses left")

	rogue := status.Held{given(s.T(), s.game, "inspired", map[string]any{"die": "1d6"})}
	// The die is spent by the yes itself: a cost on the offer would empty
	// "inspired" at the payment and end it before the yes is heard.
	inspiration := status.Offer{To: "holder", For: "bardic-inspiration", Label: "Bardic Inspiration", Says: "Use Bardic Inspiration?"}

	// The rogue attacks and keeps it.
	dos, rogue = rogue.Fire(event(status.Attack, nil))
	s.Equal([]status.Offer{inspiration}, status.Of[status.Offer](dos))
	_, rogue, gone := rogue.Hear(event(status.Choice, facts{status.FacetFor: "bardic-inspiration", status.FacetChoice: status.No}))
	s.Empty(gone)
	s.Equal([]string{"inspired"}, heldNames(rogue))

	// Attacks and uses it: the die is spent, 1d6 is added, and it ends
	// emptied.
	dos, rogue, gone = rogue.Hear(event(status.Choice, facts{status.FacetFor: "bardic-inspiration", status.FacetChoice: status.Yes}))
	s.Equal([]string{"1d6"}, bonusDice(dos))
	s.Equal([]effects.Gone{{Status: "inspired", Why: effects.Emptied}}, gone)
	s.Empty(rogue)
}
