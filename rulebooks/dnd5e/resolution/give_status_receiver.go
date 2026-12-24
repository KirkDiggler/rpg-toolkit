// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// finishReceivers reads the resolved sheets once the giving has settled. Both
// clean and dirty sheets are still in the cast; Effects need not carry a
// delivery for a record to be present.
func (m *giveStatusMachine) finishReceivers(cast *Participants, out *GiveStatusOutcome) {
	if m.definitions == nil && !m.in.HoldsNothing {
		return // the statuses path answers its own receivers (give_status_statuses.go)
	}
	if len(m.in.Members) <= 1 {
		out.projectSingleReceiver(m.in.Member)
	}
	if m.in.HoldsNothing {
		return
	}
	for i := range out.Receivers {
		answer := &out.Receivers[i]
		if !answer.NotGivenGivingStands {
			answer.Address = m.receiptAddress(cast, answer.Member)
		}
	}
}

func (m *giveStatusMachine) receiptAddress(cast *Participants, member string) dndevents.ConditionAddress {
	for _, held := range heldConditions(cast, member) {
		linked, ok := held.(*conditions.LinkedCondition)
		if !ok {
			continue
		}
		info := linked.LinkedApplicationInfo()
		if info.ID == m.in.ApplicationID && info.Role == m.receiptRole {
			return linked.ConditionAddress()
		}
	}
	return dndevents.ConditionAddress{}
}
