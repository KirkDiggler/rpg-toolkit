// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const (
	previewBody   = "fallen-guard"
	previewKey    = "brass-key"
	previewNote   = "guards-note"
	previewMarker = "carved-marker"
)

// LootPreviewSuite adds an equipped guard to the small placed-item hall.
type LootPreviewSuite struct{ suite.Suite }

func TestLootPreviewSuite(t *testing.T) { suite.Run(t, new(LootPreviewSuite)) }

func (s *LootPreviewSuite) open(caps encounter.Capabilities, intel bool, extra ...encounter.MemberInput) *encounter.Encounter {
	s.T().Helper()
	field := (&LootPlacedThingSuite{}).hall()
	key := lootRoomProp(previewKey, 2, 1)
	key.Holdable = true
	field.Placed = append(field.Placed, key, lootRoomProp(previewMarker, 4, 5))
	field.Concealments[0].Props = append(field.Concealments[0].Props, previewMarker)
	field.PropPresentations = []encounter.PropPresentation{{
		ID: previewKey, Ref: "test:props:key", Label: "Brass key", HeightScale: 1, Origin: key.Placement.Origin,
	}}
	guard := encounter.MemberInput{
		ID: previewBody, Kind: encounter.KindMonster, Position: authoredAt(2, 1),
		Equipment: []encounter.ItemGrant{cloakGrant, arrowsGrant}, HoldsProps: []encounter.PropID{previewKey},
	}
	if intel {
		field.Intel = append(field.Intel, encounter.IntelRecord{
			ID: previewNote, Reveals: encounter.RevealTargets{Concealment: "secret"},
		})
		guard.Holds = []encounter.IntelID{previewNote}
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: field,
		Members: append([]encounter.MemberInput{
			lootRoomMember(alice, 2, 2), lootRoomMember(bella, 0, 6), guard,
		}, extra...),
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Retention:    encounter.RetentionUnbounded,
		Capabilities: caps,
	})
	s.Require().NoError(err)
	return enc
}

func (s *LootPreviewSuite) downedCaps() encounter.Capabilities {
	return (&LootPlacedThingSuite{}).capabilitiesWith(
		everyoneSeesTheWholeMap{}, zeroSheets{}, &downList{down: []encounter.MemberID{previewBody}},
	)
}

func (s *LootPreviewSuite) look(enc *encounter.Encounter, in encounter.LootPreviewInput) *encounter.LootPreview {
	s.T().Helper()
	out, err := enc.LootPreview(&in)
	s.Require().NoError(err)
	return out
}

// Wrong ordering, dropped grant fields, missing prop words, or an aliased
// authored block would make this exact read (or its repeat) disagree.
func (s *LootPreviewSuite) TestBodyListsGrantsInIDOrderAndHeldPropsWithWords() {
	enc := s.open(s.downedCaps(), false)
	in := encounter.LootPreviewInput{Member: alice, Target: previewBody}
	want := &encounter.LootPreview{
		Items: []encounter.ItemGrant{arrowsGrant, cloakGrant},
		Held:  []encounter.HeldKey{{Key: previewKey, Label: "Brass key"}},
	}
	got := s.look(enc, in)
	s.Require().Equal(want, got)
	got.Items[1].Item[0] = 'X'
	got.Items[0].Count = 100
	got.Held[0].Label = "Not its words"
	s.Equal(want, s.look(enc, in), "the preview owns its copies")
}

func (s *LootPreviewSuite) TestPreviewAgreesWithWhatLootTakesAndWhatLeaveKeeps() {
	in := encounter.LootPreviewInput{Member: alice, Target: previewBody}
	s.Run("take all", func() {
		enc := s.open(s.downedCaps(), false)
		preview := s.look(enc, in)
		s.Require().Len(preview.Items, 2)
		taken, err := enc.Loot(&encounter.LootInput{Member: alice, Target: previewBody})
		s.Require().NoError(err)
		s.Equal([]encounter.TakenItem{
			{Member: alice, Grant: preview.Items[0]}, {Member: alice, Grant: preview.Items[1]},
		}, taken.Items)
		s.Equal(&encounter.LootPreview{}, s.look(enc, in), "the body now gives nothing")
	})
	s.Run("leave one", func() {
		enc := s.open(s.downedCaps(), false)
		preview := s.look(enc, in)
		s.Require().Len(preview.Items, 2)
		taken, err := enc.Loot(&encounter.LootInput{Member: alice, Target: previewBody, Leave: []string{preview.Items[1].ID}})
		s.Require().NoError(err)
		s.Equal([]encounter.TakenItem{{Member: alice, Grant: preview.Items[0]}}, taken.Items)
		s.Equal(&encounter.LootPreview{Items: []encounter.ItemGrant{preview.Items[1]}}, s.look(enc, in))
		held, err := enc.HeldProps(&encounter.ViewInput{Member: alice})
		s.Require().NoError(err)
		s.Equal([]encounter.PropID{previewKey}, held, "held props move whole")
	})
	s.Run("placed item", func() {
		enc := s.open(s.downedCaps(), false)
		preview := s.look(enc, encounter.LootPreviewInput{Member: alice, Target: theArrows})
		s.Require().Equal(&encounter.LootPreview{Items: []encounter.ItemGrant{arrowsGrant}}, preview)
		taken, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theArrows})
		s.Require().NoError(err)
		s.Equal([]encounter.TakenItem{{Member: alice, Grant: preview.Items[0]}}, taken.Items)
	})
}

func (s *LootPreviewSuite) TestPreviewDoesNotWriteOrSpend() {
	for _, target := range []encounter.MemberID{previewBody, theArrows} {
		s.Run(string(target), func() {
			enc := s.open(s.downedCaps(), false)
			before := enc.ToData()
			beforeBytes, err := json.Marshal(before)
			s.Require().NoError(err)
			viewer := &encounter.ViewInput{Member: bella}
			viewBefore, err := enc.View(viewer)
			s.Require().NoError(err)

			in := encounter.LootPreviewInput{Member: alice, Target: target}
			first := s.look(enc, in)
			s.NotEmpty(first.Items, "a successful read, not an empty no-op")
			s.Equal(first, s.look(enc, in))

			after := enc.ToData()
			s.Equal(before.Log, after.Log, "no new record entry")
			s.Equal(before.Clock, after.Clock, "no world time spent")
			afterBytes, err := json.Marshal(after)
			s.Require().NoError(err)
			s.Equal(beforeBytes, afterBytes, "checkpoint is byte-identical")
			viewAfter, err := enc.View(viewer)
			s.Require().NoError(err)
			s.Equal(viewBefore, viewAfter, "a second player's view is unchanged")
		})
	}
}

func (s *LootPreviewSuite) refusal(enc *encounter.Encounter, in *encounter.LootInput, reasons ...error) string {
	s.T().Helper()
	_, lootErr := enc.Loot(in)
	s.Require().Error(lootErr)
	var previewIn *encounter.LootPreviewInput
	if in != nil {
		previewIn = &encounter.LootPreviewInput{Member: in.Member, Target: in.Target, Range: in.Range}
	}
	_, previewErr := enc.LootPreview(previewIn)
	for _, reason := range reasons {
		s.Require().ErrorIs(lootErr, reason)
		s.Require().ErrorIs(previewErr, reason)
	}
	s.Require().EqualError(previewErr, lootErr.Error(), "the same refusal as Loot")
	return previewErr.Error()
}

func (s *LootPreviewSuite) TestPreviewRefusesForTheSameReasonsAsLoot() {
	standing := s.downedCaps()
	standing.Participation = everyoneStanding{}
	asleepCaps := s.downedCaps()
	asleepCaps.Sheets = sheetFacts{alice: {CannotAct: asleep}, bella: {}, previewBody: {}}
	enc := s.open(s.downedCaps(), false)
	for _, tc := range []struct {
		name   string
		in     *encounter.LootInput
		reason error
	}{
		{"nil", nil, encounter.ErrNilInput},
		{"empty member", &encounter.LootInput{Target: previewBody}, encounter.ErrNoMember},
		{"empty target", &encounter.LootInput{Member: alice}, encounter.ErrNoMember},
		{"negative reach", &encounter.LootInput{Member: alice, Target: previewBody, Range: -1}, encounter.ErrBadReach},
		{"unknown member", &encounter.LootInput{Member: "ghost", Target: previewBody}, encounter.ErrNotMember},
		{"body out of reach", &encounter.LootInput{Member: bella, Target: previewBody}, encounter.ErrOutOfRange},
		{"placed item out of reach", &encounter.LootInput{Member: bella, Target: theArrows}, encounter.ErrOutOfRange},
		{"not an item", &encounter.LootInput{Member: alice, Target: theVase, Range: 9}, encounter.ErrNotAnItem},
	} {
		s.Run(tc.name, func() { s.refusal(enc, tc.in, tc.reason) })
	}
	s.Run("not down before reach", func() {
		s.refusal(s.open(standing, false), &encounter.LootInput{Member: bella, Target: previewBody}, encounter.ErrNotDown)
	})
	s.Run("cannot act", func() {
		blocked := s.open(asleepCaps, false)
		for _, target := range []encounter.MemberID{previewBody, theVase} {
			s.refusal(blocked, &encounter.LootInput{Member: alice, Target: target}, encounter.ErrCannotAct)
		}
	})
	s.Run("already taken", func() {
		in := &encounter.LootInput{Member: alice, Target: theArrows}
		_, err := enc.Loot(in)
		s.Require().NoError(err)
		s.refusal(enc, in, encounter.ErrAlreadyHeld)
	})
	s.Run("closed", func() {
		_, err := enc.End(&encounter.EndInput{Ending: "withdrawn"})
		s.Require().NoError(err)
		for _, target := range []encounter.MemberID{previewBody, theArrows} {
			s.refusal(enc, &encounter.LootInput{Member: alice, Target: target}, encounter.ErrClosed)
		}
	})
}

func (s *LootPreviewSuite) TestProbeRefusalPrecedesCannotAct() {
	for _, name := range []string{"awake", "cannot act"} {
		s.Run(name, func() {
			const missing = "not-a-prop"
			caps := s.downedCaps()
			caps.Sight = &toggledSight{blind: map[encounter.MemberID]bool{bella: true}}
			if name == "cannot act" {
				caps.Sheets = sheetFacts{alice: {}, bella: {CannotAct: asleep}, previewBody: {}}
			}
			enc := s.open(caps, false)
			refused := func(target encounter.MemberID) string {
				got := s.refusal(enc, &encounter.LootInput{Member: bella, Target: target, Range: 99},
					encounter.ErrNoProp, encounter.ErrNotMember)
				return strings.Replace(got, string(target), "<id>", 1)
			}
			want := refused(missing)
			for _, target := range []encounter.MemberID{theLongsword, theGem, theReserved} {
				s.Equal(want, refused(target), "an unseen, hidden or reserved id is indistinguishable from a missing one")
			}
		})
	}
}

func (s *LootPreviewSuite) TestPreviewIsAvailableOffTurnButLootIsNot() {
	for _, onTurn := range []bool{true, false} {
		name := "off turn"
		if onTurn {
			name = "on turn"
		}
		fight := s.open(s.downedCaps(), false,
			encounter.MemberInput{ID: theOrc, Kind: encounter.KindMonster, Position: authoredAt(6, 0)})
		clock := clockState(s.T(), fight, alice)
		s.Require().Equal(encounter.ClockTurn, clock.Kind)
		s.Require().Equal(clock, clockState(s.T(), fight, bella), "both players share the fight")
		s.Require().Contains([]encounter.MemberID{alice, bella}, clock.Active)
		actor := clock.Active
		if !onTurn {
			actor = alice
			if clock.Active == alice {
				actor = bella
			}
		}
		for _, target := range []encounter.MemberID{previewBody, theArrows} {
			s.Run(name+"/"+string(target), func() {
				preview, previewErr := fight.LootPreview(&encounter.LootPreviewInput{Member: actor, Target: target, Range: 99})
				_, lootErr := fight.Loot(&encounter.LootInput{Member: actor, Target: target, Range: 99})
				if onTurn {
					s.Require().NoError(lootErr)
				} else {
					s.Require().ErrorIs(lootErr, encounter.ErrNotActive)
				}
				s.Require().NoError(previewErr)
				s.Contains(preview.Items, arrowsGrant)
				s.Equal(clock, clockState(s.T(), fight, actor), "neither the look nor Loot advances the turn")
			})
		}
	}
}

func (s *LootPreviewSuite) TestCreaturePreviewsNoEquipment() {
	enc := s.open(s.downedCaps(), false, encounter.MemberInput{
		ID: theOrc, Kind: encounter.KindMonster, Faction: encounter.FactionParty, Position: authoredAt(3, 1),
	})
	preview := s.look(enc, encounter.LootPreviewInput{Member: theOrc, Target: previewBody})
	s.Empty(preview.Items, "the equipped body gives no grants to a creature")
	s.Equal([]encounter.HeldKey{{Key: previewKey, Label: "Brass key"}}, preview.Held)
	taken, err := enc.Loot(&encounter.LootInput{Member: theOrc, Target: previewBody})
	s.Require().NoError(err)
	s.Empty(taken.Items)
	s.Len(s.look(enc, encounter.LootPreviewInput{Member: alice, Target: previewBody}).Items, 2, "a player can still take them")
}

func (s *LootPreviewSuite) TestPreviewNeitherListsIntelNorTeachesItsSecret() {
	enc := s.open(s.downedCaps(), true)
	in := encounter.LootPreviewInput{Member: alice, Target: previewBody}
	before, err := enc.AtlasFor(alice)
	s.Require().NoError(err)
	s.NotContains(placedByID(before), previewMarker, "the secret is not known yet")

	plain := s.open(s.downedCaps(), false)
	s.Equal(s.look(plain, in), s.look(enc, in), "carrying a record does not change the preview")
	after, err := enc.AtlasFor(alice)
	s.Require().NoError(err)
	s.Equal(before, after, "the looter learned nothing of the hidden placement")
	_, err = enc.Loot(&encounter.LootInput{Member: alice, Target: previewBody})
	s.Require().NoError(err)
	learned, err := enc.AtlasFor(alice)
	s.Require().NoError(err)
	s.Contains(placedByID(learned), previewMarker, "the secret really is learned by taking")
}
