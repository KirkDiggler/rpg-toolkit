// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// What a boundary says it ended (rpg-project#1448, slice "a status that ends at
// a boundary says so"): the statuses an author declared, by their own name,
// once per holder, with the reason they ended.

// A linked entry whose name cannot be read is never told as the machinery.
func (s *GiveStatusTestSuite) TestAStatusEndingThatHasNoReadableNameIsRefusedNotNamedAsTheMachinery() {
	address := dnd5eEvents.ConditionAddress{
		MemberID: heroID, ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "cursed:hero",
	}
	removal := dnd5eEvents.ConditionRemovedEvent{
		MemberID: address.MemberID, ConditionRef: address.ConditionRef, SourceID: address.SourceID, Reason: "fight_ended",
	}
	reads := &endedNames{linked: map[dnd5eEvents.ConditionAddress]heldLinked{
		address: {name: "Cursed", application: "cursed:hero", role: conditions.LinkedRecipient},
	}}
	told, err := reads.statusesEnded([]dnd5eEvents.ConditionRemovedEvent{removal})
	s.Require().NoError(err)
	s.Require().Len(told, 1, "positive, from the same reader: a status whose name is read is told")

	unread := &endedNames{linked: map[dnd5eEvents.ConditionAddress]heldLinked{}}
	_, err = unread.statusesEnded([]dnd5eEvents.ConditionRemovedEvent{removal})

	s.Require().Error(err)
	s.Contains(err.Error(), "has no name that can be read, and the machinery's name is never told")
}
