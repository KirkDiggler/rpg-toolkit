// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"
	"slices"

	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The receiver's Address ([GiveStatusReceiverOutcome.Address]) on the
// statuses path, every form the legacy receiver-address tests held (adddf575
// give_status_receiver_address_test.go): the record the receiver holds after
// the give, fresh or already held, ignored, refused or started over; zero
// only for a receiver the standing giving was not given to and for a status
// that holds nothing.

// restartWords is an ordinary status that starts over at a second giving.
const restartWords = `{"name":"Restart","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`

// emptyWords is a status that only heals as it is taken and holds nothing.
const emptyWords = `{"name":"Snack","when_given":[{"heal":2}]}`

// withAddressStatuses is the suite's site with restart and snack compiled
// in, beside fed and kept-blessing.
func (s *GiveStatusStatusesTestSuite) withAddressStatuses() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("fed", fedWords))
	maps.Copy(site, s.compiled("kept-blessing", keptWords))
	maps.Copy(site, s.compiled("restart", restartWords))
	maps.Copy(site, s.compiled("snack", emptyWords))
	held, err := status.CompileStatus(&status.CompileInput{ID: "held", Status: json.RawMessage(heldWords), Until: &status.Until{Rounds: 2}})
	s.Require().NoError(err)
	maps.Copy(site, held.Statuses)
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
}

// heldOn is what member holds after out over cast: out's write, else its
// sheet in cast.
func heldOn(cast []Participant, out *Output, member string) []status.Data {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == member {
			return ch.Statuses
		}
	}
	for _, p := range cast {
		if p.Character != nil && p.Character.ID == member {
			return p.Character.Statuses
		}
	}
	return nil
}

// requireAddress asserts member's answer names the record of id under app
// it holds after out, on the output's receivers and the outcome's alike,
// and, when fresh, that a giving effect names it too.
func (s *GiveStatusStatusesTestSuite) requireAddress(
	cast []Participant, out *GiveStatusOutput, member, id, app string, fresh bool,
) dndevents.ConditionAddress {
	s.Require().NotNil(out.Resolved)
	s.Require().True(slices.ContainsFunc(heldOn(cast, out.Resolved, member), func(d status.Data) bool {
		return d.ID == id && d.Link == app
	}), "%s holds %s under %s", member, id, app)
	want := dndevents.ConditionAddress{MemberID: member, ConditionRef: status.RefOf(id).String(), SourceID: app}
	i := slices.IndexFunc(out.Receivers, func(a GiveStatusReceiverOutcome) bool { return a.Member == member })
	s.Require().NotEqual(-1, i, "the receiver has an answer")
	s.Equal(want, out.Receivers[i].Address)
	outcome, ok := out.Resolved.Outcome.(GiveStatusOutcome)
	s.Require().True(ok)
	s.Require().Len(outcome.Receivers, len(out.Receivers))
	s.Equal(want, outcome.Receivers[i].Address)
	if fresh {
		s.True(slices.ContainsFunc(out.Effects, func(e ImposedEffect) bool {
			return e.Kind == ImposedCondition && e.RecipientID == member && e.Address == want
		}), "a fresh giving reports this record in Effects: %+v", out.Effects)
	}
	return want
}

func (s *GiveStatusStatusesTestSuite) TestReceiverAddressFreshSingleInBothForms() {
	for name, in := range map[string]GiveStatusInput{
		"Member":  {Member: heroID, StatusID: "kept-blessing", ApplicationID: "single"},
		"Members": {Members: []string{heroID}, StatusID: "kept-blessing", ApplicationID: "single"},
	} {
		s.Run(name, func() {
			cast := s.party(nil)
			out, err := s.give(in, cast...)
			s.Require().NoError(err)
			s.requireAddress(cast, out, heroID, "kept-blessing", "single", true)
		})
	}
}

func (s *GiveStatusStatusesTestSuite) TestReceiverAddressFreshGroupAndKeeperAsReceiver() {
	cast := s.party(nil)
	out, err := s.give(GiveStatusInput{Members: []string{heroID, allyID, courierClericID}, StatusID: "kept-blessing", ApplicationID: "group"}, cast...)
	s.Require().NoError(err)
	for _, member := range []string{heroID, allyID, courierClericID} {
		s.requireAddress(cast, out, member, "kept-blessing", "group", true)
	}
	kept := slices.ContainsFunc(heldOn(cast, out.Resolved, courierClericID), func(d status.Data) bool {
		return d.ID == "kept-blessing"+status.KeptSuffix
	})
	s.True(kept, "the keeper also keeps a record that is not its receipt")
}

func (s *GiveStatusStatusesTestSuite) TestReceiverAddressOrdinarySelfGiveNamesItsRecord() {
	s.withAddressStatuses()
	cast := s.party(nil)
	out, err := s.give(GiveStatusInput{Member: courierClericID, StatusID: "restart", ApplicationID: "ordinary"}, cast...)
	s.Require().NoError(err)
	s.requireAddress(cast, out, courierClericID, "restart", "ordinary", true)
}

func (s *GiveStatusStatusesTestSuite) TestReceiverAddressStandsOnIgnoredRepeatOrSameSetRestart() {
	s.withAddressStatuses()
	for _, again := range []struct {
		id         string
		startsOver bool
		kept       bool
	}{{"kept-blessing", false, true}, {"held", true, true}, {"fed", false, false}, {"restart", true, false}} {
		for name, members := range map[string][]string{
			"Member": {courierClericID}, "Members of one": {heroID}, "Members of two": {heroID, allyID},
		} {
			if len(members) > 1 && !again.kept {
				continue // only a status kept by its giver is given to several
			}
			s.Run(again.id+"/"+name, func() {
				in := GiveStatusInput{Members: members, StatusID: again.id, ApplicationID: "standing"}
				if name == "Member" {
					in.Member, in.Members = members[0], nil
				}
				first, err := s.give(in, s.party(nil)...)
				s.Require().NoError(err)
				cast := s.party(first.Resolved)
				out, err := s.give(in, cast...)
				s.Require().NoError(err)
				for i, member := range members {
					s.Require().True(out.Receivers[i].AlreadyHeld)
					s.Equal(again.startsOver, out.Receivers[i].StartedOver)
					s.requireAddress(cast, out, member, again.id, "standing", false)
				}
			})
		}
	}
}

func (s *GiveStatusStatusesTestSuite) TestReceiverAddressChangedSetNamesRetainedAndNewButNotOmitted() {
	s.withAddressStatuses()
	first, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "held", ApplicationID: "restart-address"}, s.party(nil)...)
	s.Require().NoError(err)
	cast := s.party(first.Resolved)
	out, err := s.give(GiveStatusInput{Members: []string{heroID, courierClericID}, StatusID: "held", ApplicationID: "restart-address"}, cast...)
	s.Require().NoError(err)
	s.Require().Len(out.Receivers, 2, "an omitted receiver has no answer")
	s.Equal(heroID, out.Receivers[0].Member)
	s.Equal(courierClericID, out.Receivers[1].Member)
	s.True(out.Receivers[0].StartedOver)
	s.requireAddress(cast, out, heroID, "held", "restart-address", false)
	s.requireAddress(cast, out, courierClericID, "held", "restart-address", true)
}

func (s *GiveStatusStatusesTestSuite) TestReceiverAddressAbsentForIgnoredNewcomer() {
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: "kept-blessing", ApplicationID: "ignored"}, s.party(nil)...)
	s.Require().NoError(err)
	out, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "kept-blessing", ApplicationID: "ignored"}, s.party(first.Resolved)...)
	s.Require().NoError(err)
	s.Require().Len(out.Receivers, 2)
	s.True(out.Receivers[1].NotGivenGivingStands)
	s.Equal(dndevents.ConditionAddress{}, out.Receivers[1].Address)
	s.Empty(statusesOf(out.Resolved, allyID))
}

func (s *GiveStatusStatusesTestSuite) TestReceiverAddressAbsentForStatusThatHoldsNothing() {
	s.withAddressStatuses()
	party := s.party(nil)
	party[0].Character.HitPoints = party[0].Character.MaxHitPoints - 5
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "snack", ApplicationID: "nothing"}, party...)
	s.Require().NoError(err)
	s.Require().Len(out.Receivers, 1)
	s.Len(out.Receivers[0].WhenGiven, 1, "the status did run its act")
	s.Equal(dndevents.ConditionAddress{}, out.Receivers[0].Address)
	s.NotContains(links(statusesOf(out.Resolved, heroID)), "snack")
}

// TestReceiverAddressNamesTheCopyThatRefusedIt: a second keeper's giving of
// a refused status is refused by name (by design on statuses: refusal reads
// the status, not the application), and the receiver's answer names the
// first keeper's record it holds — the copy that refused it.
func (s *GiveStatusStatusesTestSuite) TestReceiverAddressNamesTheCopyThatRefusedIt() {
	cast := s.party(nil)
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: "kept-blessing", ApplicationID: "first-keeper"}, cast...)
	s.Require().NoError(err)
	firstAddress := s.requireAddress(cast, first, heroID, "kept-blessing", "first-keeper", true)

	then := s.party(first.Resolved)
	second, err := s.give(GiveStatusInput{Member: heroID, StatusID: "kept-blessing", ApplicationID: "second-keeper", SourceID: allyID}, then...)
	s.Require().NoError(err)
	s.True(second.Receivers[0].AlreadyHeld)
	s.Equal(firstAddress, second.Receivers[0].Address)
}
