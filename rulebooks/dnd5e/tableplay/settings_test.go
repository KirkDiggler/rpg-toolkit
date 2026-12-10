// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type SettingsSuite struct{ suite.Suite }

func TestSettingsSuite(t *testing.T) { suite.Run(t, new(SettingsSuite)) }

func (s *SettingsSuite) TestNewSitting() {
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: messHall(), Host: anyHost})
	s.Require().NoError(err)

	s.Equal([]core.EntityID{"guard-a", "guard-b"}, out.Data.Seats)
	s.Equal(core.EntityID("guard-a"), out.Data.Button)
	s.Empty(out.Data.Purses, "a purse is the host's: the sitting carries none")
	s.Equal(0, out.Data.Hands)
	s.Nil(out.Steps)
	s.Nil(out.Wallets)
	s.Equal(messHall(), out.Data.Settings)
}

func (s *SettingsSuite) TestNewSittingRefuses() {
	cases := []struct {
		name string
		edit func(*tableplay.Settings)
	}{
		{"no written game", func(x *tableplay.Settings) { x.Game.Authored = nil }},
		{"no stake", func(x *tableplay.Settings) { x.Stake = currency.FromCopper(0) }},
		{"no seats", func(x *tableplay.Settings) { x.Seats = nil }},
		{"duplicate guard", func(x *tableplay.Settings) { x.Seats[1].Member = "guard-a" }},
		{"empty member", func(x *tableplay.Settings) { x.Seats[1].Member = "" }},
		{"negative purse", func(x *tableplay.Settings) { x.Seats[1].Purse = currency.FromCopper(-1) }},
		{"nine guards", func(x *tableplay.Settings) {
			x.Seats = nil
			for i := 0; i < 9; i++ {
				x.Seats = append(x.Seats, tableplay.GuardSeat{Member: string(rune('a' + i)), Purse: currency.FromGold(1)})
			}
		}},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			settings := messHall()
			c.edit(&settings)
			out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
			s.Require().ErrorIs(err, tableplay.ErrBadSettings)
			s.Nil(out)
		})
	}
}

func (s *SettingsSuite) TestNewSittingRefusalNamesTheCause() {
	settings := messHall()
	settings.Game.Authored = nil
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings)
	s.NotErrorIs(err, tableplay.ErrNilInput)
	s.Contains(err.Error(), "no written form")
}
