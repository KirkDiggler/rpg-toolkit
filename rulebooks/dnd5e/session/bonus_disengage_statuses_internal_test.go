// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// BonusDisengageStatusesSuite is the Nimble Escape reader
// ([bonusDisengageOf]) with a game and a goblin holding statuses and no
// condition: the trait is read from its held status, named by the rules'
// status names, and the conditions' descriptor is never asked.
type BonusDisengageStatusesSuite struct {
	suite.Suite
	game *status.Game
}

func TestBonusDisengageStatusesSuite(t *testing.T) { suite.Run(t, new(BonusDisengageStatusesSuite)) }

func (s *BonusDisengageStatusesSuite) SetupTest() {
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.game = game
}

// TestAGoblinHoldingNimbleEscapeIsReadFromItsStatus: the minted goblin
// holds Nimble Escape as a status; stripped of conditions, it is read from
// that status even with a descriptor reader that knows nothing.
func (s *BonusDisengageStatusesSuite) TestAGoblinHoldingNimbleEscapeIsReadFromItsStatus() {
	block, err := instantiate("gob-1", refs.Monsters.Goblin().String(), nil, nil)
	s.Require().NoError(err)
	block.Conditions = nil
	trait := refs.MonsterTraits.NimbleEscape().ID
	_, held := status.Find(block.Statuses, trait)
	s.Require().True(held, "precondition: the mint gives the trait as a status")

	got, err := bonusDisengageOf(block, func(core.Ref) (string, bool) { return "", false }, s.game)

	s.Require().NoError(err)
	s.Equal(status.RefOf(trait).String(), got.Ref)
	s.Equal(status.StatusNames()[trait], got.Name)
	s.NotEmpty(got.Name)
}

// TestAWolfHoldingNoTraitStatusIsNotRead: a stat block holding no Nimble
// Escape status answers nothing.
func (s *BonusDisengageStatusesSuite) TestAWolfHoldingNoTraitStatusIsNotRead() {
	block, err := instantiate("wolf-1", refs.Monsters.Wolf().String(), nil, nil)
	s.Require().NoError(err)
	block.Conditions = nil

	got, err := bonusDisengageOf(block, func(core.Ref) (string, bool) { return "", false }, s.game)

	s.Require().NoError(err)
	s.Empty(got.Ref)
}
