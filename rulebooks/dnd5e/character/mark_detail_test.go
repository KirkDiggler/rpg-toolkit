// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	effects "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// A STATUS THAT IS ONLY A NAME AND AN END (rpg-project#1653) is a mark: its
// status-view row must not say it "contributes its configured effects", which
// it has none of. The sentence is OUR wording, not the operator's; a status
// with changes reads exactly as it always did. "Drunk" is our placeholder.
func (s *ConcentrationKeeperSuite) statusRowOf(benefits []effects.PartDeclaration) []ConditionView {
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{
		ID: "drunk:bard-1", CoordinatorID: "bard-1",
		Origin:   dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: "drunk"}, EntityID: "bard-1"},
		Existing: []conditions.ParticipantConditions{{MemberID: "bard-1"}},
		Spec: conditions.ApplicationSpec{Name: "Drunk (placeholder)",
			CoordinatorParts: []effects.PartDeclaration{{Key: "ends", Kind: effects.KindLapse, OnTerminal: generic.EndApplication}},
			Recipients: []conditions.RecipientSpec{{MemberID: "bard-1", Ref: refs.Conditions.LinkedEffects().String(),
				AddressSourceID: "drunk-address", Parts: benefits, Lifetime: conditions.LifetimeShared}}}})
	s.Require().NoError(err)
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	s.Require().NoError(err)
	recipient, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
	s.Require().NoError(err)
	data := s.bardData()
	for _, condition := range []dndevents.ConditionBehavior{owner.Condition, recipient.Condition} {
		raw, err := condition.ToJSON()
		s.Require().NoError(err)
		data.Conditions = append(data.Conditions, raw)
	}
	loaded, err := Load(s.ctx, data)
	s.Require().NoError(err)
	status, err := loaded.StatusView(&StatusViewInput{})
	s.Require().NoError(err)

	return status.View.Conditions
}

func (s *ConcentrationKeeperSuite) TestAMarksStatusRowSaysItChangesNothing() {
	two := 2
	changes := []effects.PartDeclaration{{Key: "hp", Kind: effects.KindHitPointMaximum, Amount: &generic.Amount{Fixed: &two}, OnTerminal: generic.EndPart}}
	withChanges := s.statusRowOf(changes)
	s.Require().Len(withChanges, 1)
	s.Equal("Contributes its configured effects under one linked application.", withChanges[0].Detail,
		"positive first: a status with changes reads as it always did")

	mark := s.statusRowOf([]effects.PartDeclaration{}) // non-nil and empty: how a definition with no benefits binds
	s.Require().Len(mark, 1)
	s.Equal("Drunk (placeholder)", mark[0].Name)
	s.Equal(conditions.MarkDetail, mark[0].Detail)
	s.NotContains(mark[0].Detail, "configured effects")
}
