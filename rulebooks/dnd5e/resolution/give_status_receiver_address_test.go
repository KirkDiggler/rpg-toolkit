// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// withoutReceiverAddresses preserves all legacy receipt assertions. The new
// address tests check the field independently against the saved sheets.
func withoutReceiverAddresses(answers []GiveStatusReceiverOutcome) []GiveStatusReceiverOutcome {
	copyAnswers := slices.Clone(answers)
	for i := range copyAnswers {
		copyAnswers[i].Address = dndevents.ConditionAddress{}
	}
	return copyAnswers
}

// receiptRecords loads the stored records from the resolved sheet. A clean
// receiver has no writeback, so the input sheet is still its resolved state.
func (s *GiveStatusTestSuite) receiptRecords(in *Input, out *Output, member string) []*conditions.LinkedCondition {
	var stored []json.RawMessage
	found := false
	for _, participant := range in.Participants {
		if participant.ID() != member {
			continue
		}
		found = true
		if participant.Character != nil {
			stored = participant.Character.Conditions
		} else {
			stored = participant.Monster.Conditions
		}
		break
	}
	s.Require().True(found, "the receiver has a sheet")
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == member {
			stored = sheet.Conditions
		}
	}
	for _, sheet := range out.DirtyMonsters {
		if sheet.ID == member {
			stored = sheet.Conditions
		}
	}
	var records []*conditions.LinkedCondition
	for _, raw := range stored {
		condition, err := conditions.LoadJSON(raw)
		s.Require().NoError(err)
		if linked, ok := condition.(*conditions.LinkedCondition); ok {
			records = append(records, linked)
		}
	}
	return records
}

func (s *GiveStatusTestSuite) requireReceiverAddress(
	in *Input, out *GiveStatusOutput, member, application string, role conditions.LinkedRole, fresh bool,
) dndevents.ConditionAddress {
	s.Require().NotNil(out.Resolved)
	var addresses []dndevents.ConditionAddress
	for _, record := range s.receiptRecords(in, out.Resolved, member) {
		info := record.LinkedApplicationInfo()
		if info.ID == application && info.Role == role {
			addresses = append(addresses, record.ConditionAddress())
		}
	}
	s.Require().Len(addresses, 1, "exactly one matching record is held by %s", member)
	want := addresses[0]
	index := slices.IndexFunc(out.Receivers, func(answer GiveStatusReceiverOutcome) bool { return answer.Member == member })
	s.Require().NotEqual(-1, index, "the receiver has an answer")
	s.Equal(want, out.Receivers[index].Address)
	outcome, ok := out.Resolved.Outcome.(GiveStatusOutcome)
	s.Require().True(ok)
	s.Require().Len(outcome.Receivers, len(out.Receivers))
	s.Equal(want, outcome.Receivers[index].Address)
	if fresh {
		index := slices.IndexFunc(out.Effects, func(effect ImposedEffect) bool {
			return effect.Kind == ImposedCondition && effect.RecipientID == member && effect.Address == want
		})
		s.Require().NotEqual(-1, index, "a fresh giving reports this record in Effects")
	}
	return want
}
