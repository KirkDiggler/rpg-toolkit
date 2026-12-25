// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// DepartSuite holds the #1983 gate ruling: a member who leaves a run takes
// what was held on them, and what they held, with them.
//   - A TARGET leaving: the effect another's concentration held on them comes
//     off, and the hold carries on for its other targets.
//   - A CASTER leaving: their hold ends, and its effect comes off every
//     remaining target.
//
// Every removal is told on the exit (or ended) beat, and a rest afterwards
// never meets a departed target.
type DepartSuite struct {
	suite.Suite

	characters *fakeCharacters
	stream     *fakeStream
	mgr        *session.Manager
}

func TestDepartSuite(t *testing.T) { suite.Run(t, new(DepartSuite)) }

// partyOfThree is alice, bob and carol in one hall, free roaming.
func partyOfThree() scene {
	return scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1), seatAt("carol", 3, 1)},
	}
}

// SetupTest stands bob concentrating on Bless, its effect on alice and carol.
func (s *DepartSuite) SetupTest() {
	alice, carol := armedFighter("alice"), armedFighter("carol")
	bob := withHitDice(armedFighter("bob"), 1)
	bob.Statuses = append(bob.Statuses,
		status.Data{ID: status.ConcentratingID, Link: blessLink, With: map[string]any{
			status.GiverHole: "bob", status.LinkHole: blessLink, "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.Bless().String(), status.ConcentratingSpellName: "Bless",
		}},
		status.Data{ID: status.SpellLastingID, Link: blessLink, With: map[string]any{status.LinkHole: blessLink, "turn_ends": 10}})
	for _, target := range []*character.Data{alice, carol} {
		blessed := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Blessed().ID,
			With: map[string]any{status.GiverHole: "bob", status.LinkHole: blessLink}})
		for i := range blessed {
			blessed[i].Link = blessLink
		}
		target.Statuses = append(target.Statuses, blessed...)
	}

	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"), armedFighter("carol"))
	s.stream = &fakeStream{}
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: newFakeEncounters(),
		Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), mgr, partyOfThree())
	// Launch long-rests the party, which would end the Bless: the held
	// sheets are written after it, as a rejoin's were after Join.
	rewound(s.characters, alice, bob, carol)
	lookAgainLive(s.T(), mgr, s.characters, sessions, "sess")
	s.stream.published = nil
}

// blessLink is the cast application bob's Bless is linked under.
const blessLink = "cast:bless/application/0"

// holds reports whether member's stored sheet holds the status ref names.
func (s *DepartSuite) holds(member, ref string) bool {
	data, err := s.characters.GetCharacter(context.Background(), member)
	s.Require().NoError(err)
	return slices.ContainsFunc(data.Statuses, func(held status.Data) bool { return held.ID == statusIDOf(ref) })
}

// holdTargets is who bob's Bless still holds: while bob is concentrating
// under its link, every target whose stored sheet holds a status under it.
func (s *DepartSuite) holdTargets() []string {
	linked := func(id string) bool {
		data, err := s.characters.GetCharacter(context.Background(), id)
		s.Require().NoError(err)
		return slices.ContainsFunc(data.Statuses, func(held status.Data) bool {
			return held.Link == blessLink && held.ID != status.ConcentratingID && held.ID != status.SpellLastingID
		})
	}
	bob, err := s.characters.GetCharacter(context.Background(), "bob")
	s.Require().NoError(err)
	if !slices.ContainsFunc(bob.Statuses, func(held status.Data) bool {
		return held.ID == status.ConcentratingID && held.Link == blessLink
	}) {
		return nil
	}
	var out []string
	for _, target := range []string{"alice", "carol"} {
		if linked(target) {
			out = append(out, target)
		}
	}
	return out
}

// liftedFor is every condition removal the live act stream told recipient
// since the setup cleared it, as holder:ref — the state entries a departure
// or an ending folds beside its own clock entry.
func (s *DepartSuite) liftedFor(recipient string) []string {
	var out []string
	for _, act := range s.stream.published {
		if act.Recipient != recipient {
			continue
		}
		change, ok := act.Body.(session.StateChange)
		if !ok || change.Change != session.StateConditionRemoved {
			continue
		}
		s.Require().NotNil(change.Condition)
		out = append(out, change.Party.ID+":"+change.Condition.Ref)
	}
	return out
}

func (s *DepartSuite) TestATargetLeavesAndTheHoldCarriesOnForTheOthers() {
	blessed := status.RefOf(refs.Conditions.Blessed().ID).String()

	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	s.Require().NoError(err)

	s.False(s.holds("alice", blessed), "the Bless came off alice as she left")
	s.True(s.holds("carol", blessed), "carol is still blessed")
	s.Equal([]string{"carol"}, s.holdTargets(), "bob's hold carries on, naming carol alone")
	s.Contains(s.liftedFor("carol"), "alice:"+blessed, "the removal is told on the exit beat")

	_, err = s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "bob"}},
	})
	s.Require().NoError(err, "bob's rest never meets the target who left")
}

func (s *DepartSuite) TestACasterLeavesAndTheHoldEndsForEveryTarget() {
	blessed := status.RefOf(refs.Conditions.Blessed().ID).String()

	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "bob"})
	s.Require().NoError(err)

	s.False(s.holds("alice", blessed), "alice's Bless ended with its caster's departure")
	s.False(s.holds("carol", blessed), "carol's too")
	s.Nil(s.holdTargets(), "bob holds nothing as he goes")
	told := s.liftedFor("alice")
	s.Contains(told, "alice:"+blessed)
	s.Contains(told, "carol:"+blessed)
}

func (s *DepartSuite) TestEndTakesEveryHoldWithTheParty() {
	blessed := status.RefOf(refs.Conditions.Blessed().ID).String()

	_, err := s.mgr.End(context.Background(), &session.EndInput{Session: "sess", Ending: "withdrawn"})
	s.Require().NoError(err)

	s.False(s.holds("alice", blessed))
	s.False(s.holds("carol", blessed))
	told := s.liftedFor("alice")
	s.Contains(told, "alice:"+blessed)
	s.Contains(told, "carol:"+blessed)
}

// TestARefusedEndingWritesNoDeparture: the departure is resolved in memory
// and saved only after the encounter accepts the ending, so an ending it
// refuses leaves every sheet as it was — the Bless still on all three.
func (s *DepartSuite) TestARefusedEndingWritesNoDeparture() {
	saves := s.characters.saves

	_, err := s.mgr.End(context.Background(), &session.EndInput{Session: "sess", Ending: "no-such-ending"})
	s.Require().ErrorIs(err, session.ErrNoEnding)

	s.Equal(saves, s.characters.saves, "no sheet written")
	blessed := status.RefOf(refs.Conditions.Blessed().ID).String()
	s.True(s.holds("alice", blessed))
	s.True(s.holds("carol", blessed))
	s.Equal([]string{"alice", "carol"}, s.holdTargets(), "bob's hold is untouched")
}
