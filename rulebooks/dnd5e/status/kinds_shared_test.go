// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SharedPoolSuite is the bench's shared_test.go, as far as the statuses go:
// spell-slots are a status of their own, and divine-smite and shield of
// faith work "from" it. Asking and giving are the courier's; the suite
// pays by hand.
type SharedPoolSuite struct{ suite.Suite }

func TestSharedPoolSuite(t *testing.T) { suite.Run(t, new(SharedPoolSuite)) }

func (s *SharedPoolSuite) TestPaladin() {
	g := siteGame(s.T(), benchShared)
	paladin := status.Held{given(s.T(), g, "spell-slots", map[string]any{"slots": 2}),
		given(s.T(), g, "divine-smite", nil), given(s.T(), g, "shield-of-faith", nil)}
	slots := func() int { return paladin[0].Resources["slots"].Have }
	hit := event(status.Damage, facts{status.FacetWeapon: status.Yes})
	smite := status.Offer{To: "holder", For: "divine-smite", Costs: effects.Cost{"spell-slots": {"slots": 1}},
		Label: "Divine Smite", Says: "Use Divine Smite?"}

	dos, paladin := paladin.Fire(hit)
	s.Equal([]status.Offer{smite}, status.Of[status.Offer](dos), "the paladin hits")
	_, paladin, _, err := paladin.Pay(smite.Costs)
	s.Require().NoError(err)
	dos, paladin = paladin.Fire(event(status.Choice, facts{status.FacetFor: "divine-smite", status.FacetChoice: status.Yes}))
	s.Equal([]string{"2d8"}, bonusDice(dos))
	s.Equal(1, slots())

	dos, paladin = paladin.Fire(event(status.Cast, nil))
	s.Equal([]status.Do{status.Apply{Status: "shielded", To: "holder"}}, dos, "casts shield-of-faith")
	s.Equal(0, slots())

	dos, paladin = paladin.Fire(hit)
	s.Empty(dos, "hits again, no slot to smite with")
	dos, paladin = paladin.Fire(event(status.Cast, nil))
	s.Empty(dos, "casts again, no slot")
	_, paladin = paladin.Fire(event(status.LongRest, nil))
	s.Equal(2, slots(), "a long rest")

	withoutSlots := paladin[1:]
	s.Equal([]status.Answer{{Status: "shield-of-faith", State: effects.DoesNotApply, Why: `"spell-slots" is not held`, Because: effects.CauseFromNotHeld,
		At: 1, Alternative: -1, Do: []status.Do{status.Apply{Status: "shielded", To: "holder"}}}}, withoutSlots.Ask(event(status.Cast, nil)))
	dos, _ = withoutSlots.Fire(event(status.Cast, nil))
	s.Empty(dos, "with the slots taken away")
}
