// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

func (s *CastActionTestSuite) TestAPayWithNoOthersIsTheSameAsBefore() {
	paid := func(others []Participant) *PayOutput {
		out, err := Pay(s.ctx, &PayInput{Game: rulebookGame(), Character: seekerWithCopper(s.T(), 20), Others: others, Cost: coinCost(seekerID, 12)})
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
