// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// pay_others_twin_test.go is the statuses twin of pay_others_test.go: a
// payer blessed by another member pays, on the statuses path, with the
// caster handed in or not.

// twinBlessedPayer is the hero, blessed by the cleric, carrying 20 copper,
// and the cleric keeping the blessing up.
func (s *CastStatusTestSuite) twinBlessedPayer() (hero, cleric *character.Data) {
	cast, err := s.castIn(spells.Bless, "bless-1", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(cast)
	hero, cleric = party[0].Character, party[2].Character
	s.Require().Contains(links(hero.Statuses), "blessed")
	hero.Wallet = currency.FromCopper(20)
	return hero, cleric
}

// TestTwinCanPayAnswersYesForAPayerBlessedByAnotherMember twins
// TestCanPayAnswersYesForAPayerBlessedByAnotherMember: yes for the price,
// and a plain no, not an error, for a copper more.
func (s *CastStatusTestSuite) TestTwinCanPayAnswersYesForAPayerBlessedByAnotherMember() {
	hero, cleric := s.twinBlessedPayer()
	can, err := CanPay(s.ctx, &PayInput{
		Character: hero, Others: []Participant{{Character: cleric}}, Cost: coinCost(heroID, 20), Game: s.scenes.game,
	})
	s.Require().NoError(err)
	s.True(can)

	short, err := CanPay(s.ctx, &PayInput{
		Character: hero, Others: []Participant{{Character: cleric}}, Cost: coinCost(heroID, 21), Game: s.scenes.game,
	})
	s.Require().NoError(err)
	s.False(short)
}

// TestTwinPayChargesAPayerBlessedByAnotherMember twins
// TestPayChargesAPayerBlessedByAnotherMember: the payer's sheet comes back
// with all 20 copper charged, nothing used up, the sheet handed in unchanged.
func (s *CastStatusTestSuite) TestTwinPayChargesAPayerBlessedByAnotherMember() {
	hero, cleric := s.twinBlessedPayer()
	out, err := Pay(s.ctx, &PayInput{
		Character: hero, Others: []Participant{{Character: cleric}}, Cost: coinCost(heroID, 20), Game: s.scenes.game,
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
	s.Contains(links(paid.Statuses), "blessed", "the blessing is untouched by a payment")
	s.Empty(out.UsedUp, "coin is not an item: nothing was used up")
	s.Equal(20, hero.Wallet.Copper, "the sheet handed in is not changed")
}

// TestTwinPayAsksNoCasterOfABlessedPayer twins
// TestPayRefusesABlessedPayerWhoseCasterIsNotInOthers, whose claim the
// statuses path does not keep: a payment asks the payer's statuses
// nothing ([PayInput.Others]), so a blessed payer pays the same with the
// caster handed in or not, and CanPay answers alike. Catches: a payment
// that loads a held status's keeper and refuses one it cannot find.
func (s *CastStatusTestSuite) TestTwinPayAsksNoCasterOfABlessedPayer() {
	hero, cleric := s.twinBlessedPayer()
	with, err := Pay(s.ctx, &PayInput{
		Character: hero, Others: []Participant{{Character: cleric}}, Cost: coinCost(heroID, 20), Game: s.scenes.game,
	})
	s.Require().NoError(err, "with the caster it pays")

	without, err := Pay(s.ctx, &PayInput{Character: hero, Cost: coinCost(heroID, 20), Game: s.scenes.game})
	s.Require().NoError(err, "without the caster it pays")
	s.Equal(len(with.DirtyCharacters), len(without.DirtyCharacters), "the same sheets come back")
	for _, out := range []*PayOutput{with, without} {
		for _, data := range out.DirtyCharacters {
			if data.ID == heroID {
				s.Zero(data.Wallet.Copper, "all 20 copper was charged")
			}
		}
	}

	can, err := CanPay(s.ctx, &PayInput{Character: hero, Cost: coinCost(heroID, 20), Game: s.scenes.game})
	s.Require().NoError(err)
	s.True(can, "CanPay answers the same way")
}
