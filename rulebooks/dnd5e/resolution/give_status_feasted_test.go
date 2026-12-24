// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAStatusThatRaisesTheMaximumHealsIntoItOnTheStatusesPath: the hero
// at her full base hit points is given Feasted (+2 maximum, heals 2). Its
// heal lands against the maximum the status raised: she ends at base + 2,
// and the heal applied is 2, as the legacy path's
// (TestAHealLandsAgainstTheMaximumTheStatusRaised).
func (s *GiveStatusStatusesTestSuite) TestAStatusThatRaisesTheMaximumHealsIntoItOnTheStatusesPath() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("feasted", feastedWords))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game
	party := s.party(nil)
	base := party[0].Character.MaxHitPoints
	party[0].Character.HitPoints = base

	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "feasted", ApplicationID: "feast-1"}, party...)
	s.Require().NoError(err)

	s.Require().Len(out.WhenGiven, 1)
	s.Equal(2, out.WhenGiven[0].Applied, "the heal fills the room the status made")
	s.Equal(base+2, out.WhenGiven[0].HitPointsAfter)
	sheet := dirty(out.Resolved, heroID)
	s.Require().NotNil(sheet)
	loaded, err := character.Load(s.ctx, sheet)
	s.Require().NoError(err)
	loaded.ReadStatusesIn(game)
	s.Equal(base+2, loaded.GetHitPoints(), "base + 2, under the raised maximum")
}

// feastGame is the cast site with feasted compiled from words, and hush.
func (s *GiveStatusStatusesTestSuite) feastGame(words string) *status.Game {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("feasted", words))
	maps.Copy(site, s.compiled("hush", ownHoldWords["hush"]))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game
	return game
}

// feastedHushed is Feasted that a giving of hush ends.
const feastedHushed = `{"name":"Feasted","changes":[{"max_hit_points":2}],` +
	`"when_given":[{"heal":2}],"maintenance":[{"ends_when_given":"hush"}],"again":"refused"}`

// TestFeastedEndingLowersHerToHerBaseMaximum: the hero, full at base + 2
// under Feasted, is given hush, which ends Feasted. The courier's write-back
// sets her statuses without it, and the sheet caps her current hit points
// at the maximum that is left: her base.
func (s *GiveStatusStatusesTestSuite) TestFeastedEndingLowersHerToHerBaseMaximum() {
	s.feastGame(feastedHushed)
	party := s.party(nil)
	base := party[0].Character.MaxHitPoints
	party[0].Character.HitPoints = base

	fed, err := s.give(GiveStatusInput{Member: heroID, StatusID: "feasted", ApplicationID: "feast-1"}, party...)
	s.Require().NoError(err)
	s.Require().Equal(base+2, dirty(fed.Resolved, heroID).HitPoints)

	hushed, err := s.give(GiveStatusInput{Member: heroID, StatusID: "hush", ApplicationID: "hush-1"}, s.party(fed.Resolved)...)
	s.Require().NoError(err)
	s.Contains(endedReasons(hushed.Resolved), [3]string{heroID, status.RefOf("feasted").String(), "given_hush"})
	sheet := dirty(hushed.Resolved, heroID)
	s.Require().NotNil(sheet)
	s.Equal(base, sheet.HitPoints, "Feasted's raise is gone, and so are the hit points above her base")
}

// TestFeastedStartingOverKeepsHerHitPoints: Feasted (with no heal of its
// own, so nothing refills what a write between might take) given again
// starts over, to a hero at base + 2 under it, given by someone else and
// kept by its giver alike. The old Feasted comes off and the new one is
// taken in one call; nothing between them writes her sheet without the
// raise, so she stays at base + 2.
func (s *GiveStatusStatusesTestSuite) TestFeastedStartingOverKeepsHerHitPoints() {
	for name, words := range map[string]string{
		"given": `{"name":"Feasted","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`,
		"kept":  `{"name":"Feasted","kept_by":"giver","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`,
	} {
		s.Run(name, func() {
			s.feastGame(words)
			in := GiveStatusInput{Member: heroID, StatusID: "feasted", ApplicationID: "feast-1"}
			fed, err := s.give(in, s.party(nil)...)
			s.Require().NoError(err)
			party := s.partyAfter(fed.Resolved)
			full := party[0].Character.MaxHitPoints + 2
			party[0].Character.HitPoints = full

			again, err := s.give(in, party...)
			s.Require().NoError(err)
			s.True(again.StartedOver)
			hitPoints := full
			if sheet := dirty(again.Resolved, heroID); sheet != nil {
				hitPoints = sheet.HitPoints
			}
			s.Equal(full, hitPoints, "the raise never left her sheet within the call")
		})
	}
}

// TestASheetOnTheLegacyPathIsNotCapped: with no game the hero takes the
// Dodge on the legacy path at base + 2, hit points a raise gave her that
// this call cannot see (a sheet holding a site status with no game is
// refused before anything is written, so the raise is not on it). No
// courier is loaded with no game, so nothing writes her statuses back
// ([courier.writeBack] on a nil courier), and her sheet, written back for
// the action she spent, keeps base + 2.
func (s *GiveStatusStatusesTestSuite) TestASheetOnTheLegacyPathIsNotCapped() {
	s.scenes.game = nil
	party := s.party(nil)
	hero := party[0].Character
	full := hero.MaxHitPoints + 2
	hero.HitPoints = full
	hero.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	dodge, err := NewActivation(&ActivationInput{MemberID: heroID, Ability: refs.CombatAbilities.Dodge(), Roller: dice.NewRoller(), ApplicationID: "dodge-1"})
	s.Require().NoError(err)

	out, err := s.scenes.resolve(dodge, party...)
	s.Require().NoError(err)
	sheet := dirty(out, heroID)
	s.Require().NotNil(sheet, "the action she spent is written back")
	s.Equal(full, sheet.HitPoints, "no statuses were written back, so nothing was capped")
}
