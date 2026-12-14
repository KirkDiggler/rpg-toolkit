// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"

func (s *GiveStatusTestSuite) TestMissingStatusKeeperWrapsBothSentinelsAndKeepsItsSentence() {
	for _, form := range []struct {
		name    string
		member  string
		members []string
	}{
		{name: "Member", member: heroID},
		{name: "Members of one", members: []string{heroID}},
		{name: "Members of two", members: []string{heroID, companionID}},
	} {
		s.Run(form.name, func() {
			in := s.keptParty()
			request := partyGiveInput(in, s.keptStatus(keptWords), "missing-keeper", form.members...)
			request.Member, request.SourceID = form.member, "the-hall"
			out, err := GiveStatus(s.ctx, request)
			s.Nil(out)
			s.Require().ErrorIs(err, ErrBadAction)
			s.EqualError(err, `resolution: invalid action definition: status "kept-blessing" is kept up by its giver "the-hall", who has no sheet to keep it on`)
			s.ErrorIs(err, ErrNoStatusKeeperSheet)
		})
	}
}

func (s *GiveStatusTestSuite) TestOtherBadStatusGivesAreNotMissingKeeperRefusals() {
	for _, tc := range []struct {
		name, reason string
		change       func(*GiveStatusInput)
	}{
		{"missing application ID", "has no application id", func(request *GiveStatusInput) { request.ApplicationID = "" }},
		{"duplicate receivers", "duplicate receiver", func(request *GiveStatusInput) {
			request.Member, request.Members = "", []string{heroID, heroID}
		}},
		{"unhealable single receiver", "target cannot receive healing", func(request *GiveStatusInput) {
			// On this road healing is checked before binding a keeper. A
			// sheetless source does not make this a missing-keeper refusal.
			request.Member = wolfID
		}},
	} {
		s.Run(tc.name, func() {
			in := s.keptParty()
			in.Participants[3].Monster.HitPoints = 0
			request := singleStatusRequest(in, s.partyHeals(status.AgainIgnored), "other-refusal", heroID, false)
			request.SourceID = "the-hall"
			tc.change(request)
			out, err := GiveStatus(s.ctx, request)
			s.Nil(out)
			s.Require().ErrorIs(err, ErrBadAction)
			s.ErrorContains(err, tc.reason)
			s.NotErrorIs(err, ErrNoStatusKeeperSheet)
		})
	}
}
