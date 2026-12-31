// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GiveStatusStatusesTestSuite gives site statuses on the statuses path:
// the cleric gives, the hero and the ally receive, and the cleric holds
// marker so every call is on the statuses path.
type GiveStatusStatusesTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *CourierTestSuite
}

func TestGiveStatusStatusesSuite(t *testing.T) {
	suite.Run(t, new(GiveStatusStatusesTestSuite))
}

func (s *GiveStatusStatusesTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("fed", fedWords))
	maps.Copy(site, s.compiled("kept-blessing", keptWords))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
}

// compiled is the site entries the author's words compile to.
func (s *GiveStatusStatusesTestSuite) compiled(id, words string) map[string]json.RawMessage {
	out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(words), AllowUnreleased: true})
	s.Require().NoError(err)
	return out.Statuses
}

// party is the hero, the ally and the cleric holding marker, each holding
// what out wrote back for them when out is given.
func (s *GiveStatusStatusesTestSuite) party(out *Output) []Participant {
	party := []Participant{s.scenes.member(heroID), s.scenes.member(allyID), s.scenes.member(courierClericID, status.Data{ID: "marker"})}
	if out == nil {
		return party
	}
	for i := range party {
		for _, ch := range out.DirtyCharacters {
			if ch.ID == party[i].Character.ID {
				party[i].Character = ch
			}
		}
	}
	return party
}

// give is a giving of id from the cleric under app to members, over cast.
func (s *GiveStatusStatusesTestSuite) give(in GiveStatusInput, cast ...Participant) (*GiveStatusOutput, error) {
	in.Interaction = &Input{
		World: s.scenes.world(), Participants: cast, Game: s.scenes.game,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	}
	if in.SourceID == "" {
		in.SourceID = courierClericID
	}
	in.Source = cookRef()
	return GiveStatus(s.ctx, &in)
}

// giveFromNothing is give with no Source: the giving names nothing that
// gave it, unless in.From does.
func (s *GiveStatusStatusesTestSuite) giveFromNothing(in GiveStatusInput, cast ...Participant) (*GiveStatusOutput, error) {
	in.Interaction = &Input{
		World: s.scenes.world(), Participants: cast, Game: s.scenes.game,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	}
	if in.SourceID == "" {
		in.SourceID = courierClericID
	}
	return GiveStatus(s.ctx, &in)
}

// TestAGivingWhoseStatusReadsNoLinkSavesNoLinkKey: fed reads no link
// ([status.Game.ReadsLink]), so given under fed-1 it is held under the
// link and its With saves no link key. Catches: a giving that fills the
// link by trial, which the game always takes, saving the key on every
// status (rpg-project#2040).
func (s *GiveStatusStatusesTestSuite) TestAGivingWhoseStatusReadsNoLinkSavesNoLinkKey() {
	reads, err := s.scenes.game.ReadsLink("fed")
	s.Require().NoError(err)
	s.Require().False(reads, "precondition: fed reads no link")

	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
	s.Require().NoError(err)

	fed, ok := status.Find(statusesOf(out.Resolved, heroID), "fed")
	s.Require().True(ok)
	s.Equal("fed-1", fed.Link)
	s.NotContains(fed.With, status.LinkHole, "fed reads no link, so none is saved")
}

func (s *GiveStatusStatusesTestSuite) TestAGivingHealsAndIsHeldUnderItsLink() {
	party := s.party(nil)
	party[0].Character.HitPoints = party[0].Character.MaxHitPoints - 5
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, party...)
	s.Require().NoError(err)

	s.Equal(map[string]string{"fed": "fed-1"}, links(statusesOf(out.Resolved, heroID)))
	s.Require().Len(out.Receivers, 1)
	s.Equal(heroID, out.Receivers[0].Member)
	s.Equal("fed-1", out.Receivers[0].Address.Link)
	s.Require().NotEmpty(out.WhenGiven, "the status's own heal")
	s.Equal(status.WhenGivenHeal, out.WhenGiven[0].Kind)
	s.Equal(2, out.WhenGiven[0].Applied)
	s.False(out.AlreadyHeld)

	again, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, s.party(out.Resolved)...)
	s.Require().NoError(err)
	s.True(again.AlreadyHeld, "its again is ignored: nothing new")
	s.False(again.StartedOver)
	s.Empty(again.WhenGiven)
}

func (s *GiveStatusStatusesTestSuite) TestTheLegacyWordsAreRefusedByName() {
	for name, in := range map[string]GiveStatusInput{
		"Library":      {Library: json.RawMessage(wellFedLibrary)},
		"WhenGiven":    {WhenGiven: []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}}},
		"Again":        {Again: status.AgainStartsOver},
		"HoldsNothing": {HoldsNothing: true, Name: "Fed", WhenGiven: []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}}},
	} {
		s.Run(name, func() {
			in.Member, in.ApplicationID = heroID, "fed-1"
			switch {
			case in.Library != nil:
				in.StatusID = "well-fed" // the library's own, so the legacy compile at construction passes
			case !in.HoldsNothing:
				in.StatusID = "fed"
			}
			_, err := s.give(in, s.party(nil)...)
			s.Require().ErrorIs(err, ErrBadAction)
			s.ErrorContains(err, name)
		})
	}

	// A relocate act carries no text (its place is the giving's), so one
	// handed in is refused as the legacy word, not for a missing text.
	_, err := s.give(GiveStatusInput{Member: heroID, ApplicationID: "fed-1", StatusID: "fed",
		WhenGiven: []status.WhenGivenAct{{Kind: status.WhenGivenRelocate}}}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "WhenGiven is the legacy path's")
}

func (s *GiveStatusStatusesTestSuite) TestAStatusTheGameDoesNotHaveIsUnknown() {
	_, err := s.give(GiveStatusInput{Member: heroID, StatusID: "well-rested", ApplicationID: "r-1"}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrUnknownStatus)
}

func (s *GiveStatusStatusesTestSuite) TestAReceiverNotInTheRunIsRefused() {
	_, err := s.give(GiveStatusInput{Member: "stranger", StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadParticipant)
}

func (s *GiveStatusStatusesTestSuite) TestSeveralReceiversNeedAStatusKeptByItsGiver() {
	_, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
}

func (s *GiveStatusStatusesTestSuite) TestAKeptStatusIsHeldByItsReceiversAndKeptByItsGiver() {
	out, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "kept-blessing", ApplicationID: "kb-1"}, s.party(nil)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{"kept-blessing": "kb-1"}, links(statusesOf(out.Resolved, heroID)))
	s.Equal(map[string]string{"kept-blessing": "kb-1"}, links(statusesOf(out.Resolved, allyID)))
	s.Equal(map[string]string{"marker": "", "kept-blessing" + status.KeptSuffix: "kb-1"}, links(statusesOf(out.Resolved, courierClericID)),
		"the giver keeps one record under the giving's link")
	s.Require().Len(out.Receivers, 2)
	for _, answer := range out.Receivers {
		s.Equal("kb-1", answer.Address.Link)
	}
}

func (s *GiveStatusStatusesTestSuite) TestAKeptStatusWhoseGiverIsAbsentIsRefused() {
	_, err := s.give(GiveStatusInput{Member: heroID, StatusID: "kept-blessing", ApplicationID: "kb-1", SourceID: "nobody"}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrNoStatusKeeperSheet)
	s.Require().ErrorIs(err, ErrBadAction)
}

func (s *GiveStatusStatusesTestSuite) TestEachReceiverDepartingReleasesTheKeepersRecordWithTheLast() {
	given, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "kept-blessing", ApplicationID: "kb-1"}, s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(given.Resolved)

	left, err := Depart(s.ctx, &DepartInput{Character: party[0].Character, Others: party[1:], Game: s.scenes.game})
	s.Require().NoError(err)
	s.Empty(links(left.Character.Statuses), "the leaver's blessing ends with them")
	s.Contains(endedWho(&Output{Ended: left.Ended}), [2]string{heroID, ref("kept-blessing")})
	for _, e := range left.Ended {
		if string(e.Address.MemberID) == heroID {
			s.Equal(string(status.ReasonDeparted), e.Reason)
		}
	}
	cleric := party[2].Character
	for _, ch := range left.DirtyCharacters {
		if ch.ID == courierClericID {
			cleric = ch
		}
	}
	s.Contains(links(cleric.Statuses), "kept-blessing"+status.KeptSuffix, "the ally still holds it, so the record stands")

	gone, err := Depart(s.ctx, &DepartInput{Character: party[1].Character, Others: []Participant{{Character: cleric}}, Game: s.scenes.game})
	s.Require().NoError(err)
	for _, ch := range gone.DirtyCharacters {
		if ch.ID == courierClericID {
			cleric = ch
		}
	}
	s.Equal(map[string]string{"marker": ""}, links(cleric.Statuses), "the last receiver gone, the record lets go")
}

// Door: GiveStatus, the courier's one landing (courier.takeStatus), for a
// MONSTER (rpg-project#2072). A stat block does not say whether its
// creature wears armor, so the Defense style, which reads only that, is
// refused when given to the wolf, naming it and the style, and the wolf is
// left as it was. A status every creature can answer (dodging) is given.
func (s *GiveStatusStatusesTestSuite) TestAMonsterIsRefusedAStatusItCannotAnswer() {
	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())

	out, err := s.give(GiveStatusInput{Member: wolfID, StatusID: "fighting_style_defense", ApplicationID: "style"},
		append(s.party(nil), Participant{Monster: fixtures.wolfData()})...)
	s.Require().ErrorIs(err, ErrGivingRefused)
	s.Require().ErrorIs(err, status.ErrCannotHold)
	s.ErrorContains(err, "cannot hold Defense")
	s.ErrorContains(err, `reads whether its holder is armored, which its sheet does not say`)
	s.Nil(out)

	out, err = s.give(GiveStatusInput{Member: wolfID, StatusID: "dodging", ApplicationID: "dodge"},
		append(s.party(nil), Participant{Monster: fixtures.wolfData()})...)
	s.Require().NoError(err)
	var wolf []status.Data
	for _, m := range out.Resolved.DirtyMonsters {
		if m.ID == wolfID {
			wolf = m.Statuses
		}
	}
	_, held := status.Find(wolf, "dodging")
	s.True(held, "the wolf holds it")
}
