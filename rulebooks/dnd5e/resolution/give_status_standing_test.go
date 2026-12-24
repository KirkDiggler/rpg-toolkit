// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAStandingKeptGivingIsNotGivenAgain: the cleric keeps the blessing
// for the hero; the same giving again, to the hero and the ally, gives
// nothing to anyone (its again is ignored, and the giving stands): the
// hero already holds it, the ally is told the standing giving is not
// given again, and nothing new is written.
func (s *GiveStatusStatusesTestSuite) TestAStandingKeptGivingIsNotGivenAgain() {
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: "kept-blessing", ApplicationID: "kb-1"}, s.party(nil)...)
	s.Require().NoError(err)

	again, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "kept-blessing", ApplicationID: "kb-1"},
		s.party(first.Resolved)...)
	s.Require().NoError(err)
	s.Require().Len(again.Receivers, 2)
	s.True(again.Receivers[0].AlreadyHeld)
	s.False(again.Receivers[0].NotGivenGivingStands)
	s.False(again.Receivers[1].AlreadyHeld)
	s.True(again.Receivers[1].NotGivenGivingStands, "the ally was not given it: the giving stands")
	s.Empty(again.Receivers[1].WhenGiven)
	s.Empty(links(statusesOf(again.Resolved, allyID)))

	other, err := s.give(GiveStatusInput{Member: allyID, StatusID: "kept-blessing", ApplicationID: "kb-2"}, s.party(first.Resolved)...)
	s.Require().NoError(err)
	s.Equal("kb-2", links(statusesOf(other.Resolved, allyID))["kept-blessing"], "another giving is given")
}

// TestAHealingStatusIsRefusedForAReceiverWhoCannotBeHealed: fed heals as
// it is taken, and the dead hero is refused by name before anything is
// written, as the legacy path refused it.
func (s *GiveStatusStatusesTestSuite) TestAHealingStatusIsRefusedForAReceiverWhoCannotBeHealed() {
	party := s.party(nil)
	party[0].Character.HitPoints = 0
	party[0].Character.DeathSaveState = &saves.DeathSaveState{Dead: true, Failures: 3}
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, party...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, `give status "fed" to "hero": resolution: invalid action definition: target cannot receive healing`)
	s.Nil(out)

	out, err = s.give(GiveStatusInput{Member: heroID, StatusID: "kept-blessing", ApplicationID: "kb-1"}, party...)
	s.Require().NoError(err, "a status that does not heal is given to her")
	s.Contains(links(statusesOf(out.Resolved, heroID)), "kept-blessing")
}

// TestARemadeKeptGivingKeepsOneRecord: a kept blessing that starts over is
// given again under its link; its receivers start over, and the cleric
// still keeps exactly one record for the link, never two.
func (s *GiveStatusStatusesTestSuite) TestARemadeKeptGivingKeepsOneRecord() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("remade", strings.Replace(keptWords, `"again":"ignored"`, `"again":"starts over"`, 1)))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game

	in := GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "remade", ApplicationID: "r-1"}
	first, err := s.give(in, s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(first.Resolved)
	again, err := s.give(in, party...)
	s.Require().NoError(err)
	for _, ch := range again.Resolved.DirtyCharacters {
		if ch.ID == courierClericID {
			party[2].Character = ch
		}
	}
	s.Require().Len(again.Receivers, 2)
	s.True(again.Receivers[0].StartedOver)
	records := 0
	for _, d := range party[2].Character.Statuses {
		if d.ID == "remade"+status.KeptSuffix {
			s.Equal("r-1", d.Link)
			records++
		}
	}
	s.Equal(1, records, "one keeper record per link")
}
