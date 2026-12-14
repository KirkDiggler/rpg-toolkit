// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// statusReceivers validates the two input forms and sends a one-element list
// through the same machine path as Member, without changing the caller's input.
func statusReceivers(in *GiveStatusInput) (*GiveStatusInput, error) {
	if len(in.Members) == 0 {
		if strings.TrimSpace(in.Member) == "" {
			return nil, fmt.Errorf("%w: a status is given to nobody", ErrBadAction)
		}
		return in, nil
	}
	if in.Member != "" {
		return nil, fmt.Errorf("%w: give a status to Member or Members, not both", ErrBadAction)
	}
	seen := make(map[string]bool, len(in.Members))
	for _, member := range in.Members {
		if strings.TrimSpace(member) == "" {
			return nil, fmt.Errorf("%w: a status is given to an empty receiver", ErrBadAction)
		}
		if seen[member] {
			return nil, fmt.Errorf("%w: duplicate receiver %q", ErrBadAction, member)
		}
		seen[member] = true
	}
	copyIn := *in
	copyIn.Members = slices.Clone(in.Members)
	if len(copyIn.Members) == 1 {
		copyIn.Member = copyIn.Members[0]
	}
	return &copyIn, nil
}

func admitStatusReceiver(cast *Participants, member string) error {
	if _, ok := cast.Character(member); ok {
		return nil
	}
	if _, ok := cast.Monster(member); ok {
		return nil
	}
	return fmt.Errorf("%w: %q is not in the run", ErrBadParticipant, member)
}

// statusRestarted ends the old bindings to remake the same giving, not to
// break the keeper's concentration. Only the benefits not remade are told as ended.
const statusRestarted = "restarted"

// startGroup admits and binds the multiple-receiver form before judging again.
func (m *giveStatusMachine) startGroup(cast *Participants) (Step, error) {
	if m.in.HoldsNothing {
		return nil, m.groupNeedsKeeper()
	}
	origin, bound, err := m.bindGroup(cast)
	if err != nil {
		return nil, err
	}
	standing := standingStatusGiving(cast, bound.CoordinatorID, m.in.ApplicationID)
	return m.startKeptGiving(cast, origin, bound, m.in.Members, standing)
}

// startKeptGiving judges again against the live coordinator, even when none
// of the requested members receives the standing giving.
func (m *giveStatusMachine) startKeptGiving(
	cast *Participants, origin dndevents.ConditionOrigin, bound *conditions.BindDefinitionOutput,
	members []string, standing *conditions.LinkedApplicationInfo,
) (Step, error) {
	answers := make([]GiveStatusReceiverOutcome, 0, len(members))
	held := 0
	ignored := standing != nil && m.in.Again != status.AgainStartsOver
	for _, member := range members {
		already := standing != nil && holdsApplicationRole(cast, member, m.in.ApplicationID, conditions.LinkedRecipient)
		if already {
			held++
		}
		answers = append(answers, GiveStatusReceiverOutcome{
			Member: member, AlreadyHeld: already, StartedOver: already && !ignored,
			NotGivenGivingStands: ignored && !already,
		})
	}
	if ignored {
		return Done{Outcome: GiveStatusOutcome{Receivers: answers}}, nil
	}
	for _, member := range members {
		if err := m.refuseUnhealable(cast, member); err != nil {
			return nil, err
		}
	}
	name := bound.Spec.Name
	if standing != nil && held == len(answers) && held == len(standing.LiveMembers) {
		return Gather{name: "give status " + name + " again", run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			return m.finishGroup(ctx, bus, name, GiveStatusOutcome{Receivers: answers}, true)
		}}, nil
	}
	if cast.applications == nil {
		return nil, fmt.Errorf("%w: giving a status requires an interaction binding", ErrBadStep)
	}
	return m.deliverApplication(cast, origin, bound, standing, func(ctx context.Context, bus events.EventBus, effects []ImposedEffect) (Step, error) {
		out := GiveStatusOutcome{Receivers: answers, Effects: effects}
		if standing != nil {
			out.reportChangedGiving(standing.Owner)
		}
		return m.finishGroup(ctx, bus, name, out, false)
	})
}

func standingStatusGiving(cast *Participants, keeper, id string) *conditions.LinkedApplicationInfo {
	for _, held := range heldConditions(cast, keeper) {
		if linked, ok := held.(*conditions.LinkedCondition); ok {
			info := linked.LinkedApplicationInfo()
			if info.ID == id && info.Role == conditions.LinkedCoordinator {
				return &info
			}
		}
	}
	return nil
}

func hasOtherLiveReceiver(giving *conditions.LinkedApplicationInfo, member string) bool {
	return slices.ContainsFunc(giving.Members, func(binding conditions.LinkedMemberBinding) bool {
		return binding.Address.MemberID != member && slices.Contains(giving.LiveMembers, binding.Key)
	})
}

// statusAdmission reads the cast as it will stand after the old giving ends.
// No actual condition changes until the full new spec has passed admission.
func statusAdmission(cast *Participants, restart *conditions.LinkedApplicationInfo) []conditions.ParticipantConditions {
	existing := applicationParticipants(cast)
	if restart == nil {
		return existing
	}
	for i, participant := range existing {
		existing[i].Conditions = slices.DeleteFunc(slices.Clone(participant.Conditions), func(held dndevents.ConditionBehavior) bool {
			if linked, ok := held.(*conditions.LinkedCondition); ok {
				info := linked.LinkedApplicationInfo()
				return info.ID == restart.ID && info.Owner == restart.Owner
			}
			return false
		})
	}
	return existing
}

// reportChangedGiving keeps the renewal of a retained benefit out of both
// lists: that receiver gets the ordinary StartedOver answer, not a fresh
// delivery or an ending. The renewed coordinator is also internal.
func (out *GiveStatusOutcome) reportChangedGiving(owner dndevents.ConditionAddress) {
	out.restartedBy = owner.MemberID
	out.Effects = slices.DeleteFunc(out.Effects, func(effect ImposedEffect) bool {
		if effect.Kind != ImposedCondition {
			return false
		}
		retained := effect.Address == owner || slices.ContainsFunc(out.Receivers, func(answer GiveStatusReceiverOutcome) bool {
			return answer.Member == effect.RecipientID && answer.AlreadyHeld
		})
		if retained {
			out.renewed = append(out.renewed, effect.Address)
		}
		return retained
	})
}

func (m *giveStatusMachine) groupNeedsKeeper() error {
	return fmt.Errorf("%w: several receivers require a status kept by its giver", ErrBadAction)
}

// bindGroup uses the definition binder for each member's concrete benefit,
// then combines those benefits under the one keeper and application identity.
func (m *giveStatusMachine) bindGroup(cast *Participants) (dndevents.ConditionOrigin, *conditions.BindDefinitionOutput, error) {
	var origin dndevents.ConditionOrigin
	var group *conditions.BindDefinitionOutput
	for _, member := range m.in.Members {
		if err := admitStatusReceiver(cast, member); err != nil {
			return origin, nil, err
		}
		from, one, err := m.bind(cast, member)
		if err != nil {
			return origin, nil, err
		}
		// Members are distinct: a receiver-kept definition cannot put every
		// coordinator on the giver, even if the giver is one of the receivers.
		if one.CoordinatorID != m.in.SourceID {
			return origin, nil, m.groupNeedsKeeper()
		}
		if group == nil {
			origin, group = from, one
		} else {
			group.Spec.Recipients = append(group.Spec.Recipients, one.Spec.Recipients...)
		}
	}
	return origin, group, nil
}

// withoutRestartBreak leaves ordinary recasts and damage breaks intact, but
// remaking this giving is not a loss of concentration or its runtime areas.
func (out GiveStatusOutcome) withoutRestartBreak(facts []dndevents.ConcentrationEndedEvent) []dndevents.ConcentrationEndedEvent {
	if out.restartedBy == "" {
		return facts
	}
	return slices.DeleteFunc(facts, func(fact dndevents.ConcentrationEndedEvent) bool {
		return fact.MaintainerID == out.restartedBy && fact.Reason == statusRestarted
	})
}

// finishGroup runs acts after every freshly applied benefit is on its sheet,
// so a heal can use the new maximum. Only an unchanged-set restart needs to
// say the giving afterward: both fresh and changed-set delivery already spoke
// for each receiver through their applied records.
func (m *giveStatusMachine) finishGroup(ctx context.Context, bus events.EventBus, name string, out GiveStatusOutcome, withoutAttachment bool) (Step, error) {
	for i, answer := range out.Receivers {
		done, err := m.runWhenGiven(ctx, bus, name, answer.Member)
		if err != nil {
			return nil, err
		}
		out.Receivers[i].WhenGiven = done
	}
	if withoutAttachment {
		for _, answer := range out.Receivers {
			if err := m.sayGivingWithoutAttachment(ctx, bus, answer.Member); err != nil {
				return nil, err
			}
		}
	}
	return Done{Outcome: out}, nil
}
