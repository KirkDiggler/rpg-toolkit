// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
)

// blessedPayer is the hero, blessed by the bard, carrying 20 copper. The bard's
// sheet comes back too: the condition's owner is the caster, and a payment
// needs the caster in Others to bind it.
func (s *CastActionTestSuite) blessedPayer() (hero, bard *character.Data) {
	f := s.fixtures()
	first, err := s.blessAttempt(f.world(), baneCaster(1), f.saver(14), []string{heroID}, StaleTargetRefuse, &countingCastRoller{})
	s.Require().NoError(err)
	hero, bard = f.sheet(first, heroID), f.sheet(first, bardID)
	hero.Wallet = currency.FromCopper(20)

	return hero, bard
}

func (s *CastActionTestSuite) TestCanPayAnswersYesForAPayerBlessedByAnotherMember() {
	hero, bard := s.blessedPayer()
	can, err := CanPay(s.ctx, &PayInput{
		Character: hero, Others: []Participant{{Character: bard}}, Cost: coinCost(heroID, 20),
	})
	s.Require().NoError(err)
	s.True(can)

	// A positive for the "no" below: the same payer, short of the price, is an
	// answer and not an error.
	short, err := CanPay(s.ctx, &PayInput{
		Character: hero, Others: []Participant{{Character: bard}}, Cost: coinCost(heroID, 21),
	})
	s.Require().NoError(err)
	s.False(short)
}

func (s *CastActionTestSuite) TestPayChargesAPayerBlessedByAnotherMember() {
	hero, bard := s.blessedPayer()
	out, err := Pay(s.ctx, &PayInput{
		Character: hero, Others: []Participant{{Character: bard}}, Cost: coinCost(heroID, 20),
	})
	s.Require().NoError(err)

	var paid *character.Data
	for _, data := range out.DirtyCharacters {
		if data.ID == heroID {
			paid = data
		}
	}
	s.Require().NotNil(paid, "the payer's sheet comes back to be saved")
	s.Zero(paid.Wallet.Copper, "all 20 copper was charged")
	s.Empty(out.UsedUp, "coin is not an item: nothing was used up")
	s.Equal(20, hero.Wallet.Copper, "the sheet handed in is not changed")
}

func (s *CastActionTestSuite) TestPayRefusesABlessedPayerWhoseCasterIsNotInOthers() {
	hero, bard := s.blessedPayer()
	_, err := Pay(s.ctx, &PayInput{
		Character: hero, Others: []Participant{{Character: bard}}, Cost: coinCost(heroID, 20),
	})
	s.Require().NoError(err, "with the caster it pays")

	_, err = Pay(s.ctx, &PayInput{Character: hero, Cost: coinCost(heroID, 20)})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.Require().ErrorContains(err, "no matching live owner")

	_, err = CanPay(s.ctx, &PayInput{Character: hero, Cost: coinCost(heroID, 20)})
	s.Require().ErrorIs(err, ErrBadParticipant, "CanPay refuses the same way")
}

func (s *CastActionTestSuite) TestAPayWithNoOthersIsTheSameAsBefore() {
	paid := func(others []Participant) *PayOutput {
		out, err := Pay(s.ctx, &PayInput{Character: seekerWithCopper(s.T(), 20), Others: others, Cost: coinCost(seekerID, 12)})
		s.Require().NoError(err)

		return out
	}
	bare, empty := paid(nil), paid([]Participant{})
	s.Require().Len(bare.DirtyCharacters, 1)
	s.Require().Len(empty.DirtyCharacters, 1)
	s.Equal(8, bare.DirtyCharacters[0].Wallet.Copper)
	s.Equal(bare.DirtyCharacters[0].Wallet, empty.DirtyCharacters[0].Wallet, "nil and empty Others are one call")
	s.Equal(bare.UsedUp, empty.UsedUp)
}
