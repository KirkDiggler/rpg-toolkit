package resolution

import (
	"errors"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAnOfferCostingAnUndeclaredResourceIsRefused: tempter's offer costs
// "gems", which tempter does not declare, though its purse holds a coin.
// That is the content being wrong, not the holder being short: the call
// is refused with ErrBadCost wrapping the leaf's *pools.Undeclared,
// where an empty purse only passes the offer over
// (TestAnUnpayableOfferAsksNobody).
func (s *CourierTestSuite) TestAnOfferCostingAnUndeclaredResourceIsRefused() {
	s.game = s.gameOf(strings.Replace(courierSite,
		`"costs": {"tempter": {"coins": 1}}`, `"costs": {"tempter": {"gems": 1}}`, 1))
	probe := &courierProbe{at: doused(heroID)}
	out, err := s.resolve(probe, s.member(heroID, status.Data{ID: "tempter", Have: map[string]int{"coins": 1}}))
	s.Require().ErrorIs(err, ErrBadCost)
	s.NotErrorIs(err, ErrCannotPay, "a malformed cost never reads as out of means")
	var undeclared *pools.Undeclared
	s.Require().True(errors.As(err, &undeclared), "the leaf's refusal is carried")
	s.Equal("gems", undeclared.Name)
	s.Nil(out)
}
