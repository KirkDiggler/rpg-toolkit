// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

type rollGroupSelection struct {
	holders map[string]string
}

func newRollGroupSelection() *rollGroupSelection {
	return &rollGroupSelection{holders: map[string]string{}}
}

type rollClaimInput struct {
	Metadata dndevents.RollContributionMetadataOutput
	Applies  bool
	Name     string
}

type rollClaimOutput struct {
	Applicable bool
	Shadowed   bool
	HeldBy     string
}

func (s *rollGroupSelection) claim(in *rollClaimInput) (*rollClaimOutput, error) {
	metadata := in.Metadata
	out := &rollClaimOutput{Applicable: metadata.Applicable}
	if !metadata.Applicable || !in.Applies {
		return out, nil
	}
	if metadata.Group == "" {
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "applicable roll contribution %q declared an empty stacking group", in.Name)
	}
	if holder, held := s.holders[metadata.Group]; held {
		out.Shadowed, out.HeldBy = true, holder
		return out, nil
	}
	s.holders[metadata.Group] = in.Name
	return out, nil
}

// ConditionAddressOf derives exact identity on the named sheet. A current
// condition without a source qualifier names the exact empty-source address.
func ConditionAddressOf(memberID string, condition dndevents.ConditionBehavior) dndevents.ConditionAddress {
	if addressed, ok := condition.(dndevents.ConditionAddressProvider); ok {
		return addressed.ConditionAddress()
	}
	return dndevents.ConditionAddress{MemberID: memberID, ConditionRef: condition.Ref().String()}
}
