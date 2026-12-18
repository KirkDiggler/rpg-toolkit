// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

type linkedEndRequest struct {
	Condition *LinkedCondition
	PartKey   string
	Scope     generic.EndScope
	Reason    string
}

type linkedTransport interface {
	endCondition(context.Context, linkedEndRequest) error
}

// LinkedCondition is one entity-local assembly in a shared application. Its
// coordinator alone owns lifetime membership. Origin, address and application
// identity are separate; no runtime pointer or transport enters its saved form.
type LinkedCondition struct {
	ref           core.Ref
	member        string
	addressSource string
	application   string
	role          LinkedRole
	origin        dndevents.ConditionOrigin
	bindings      LinkedBindings
	assembly      *generic.Assembly
	lifetime      *generic.Lifetime
	definition    generic.AssemblyInput
	transport     linkedTransport
	// concentrates is a declared capability, not a copy of mutable hold state.
	concentrates bool
	// group is the named group the giving's parts claim a keeper keeps one giving
	// of, or empty. Like concentrates it is worked out from the parts and never
	// saved. A concentrating giving claims the group dndfx.ConcentrationGroup.
	group string
	// roundChanges is the interpretation of a committed change, by part key.
	// It is rebuilt with the parts; it does not keep any world-time state.
	roundChanges map[string]func(generic.Snapshot) (dndevents.StatusRoundCountChangedEvent, bool)
	// Only newly created records announce on Apply. Restores install the same
	// part reactions without treating a transient bus as a fresh giving.
	announceNextTurnOnAttach bool
	nextTurnWaits            map[string]func(generic.Snapshot) (dndevents.NextTurnAwaitedEvent, bool)
}

var (
	_ dndevents.ConditionBehavior            = (*LinkedCondition)(nil)
	_ dndevents.ConditionAddressProvider     = (*LinkedCondition)(nil)
	_ dndevents.ConditionOriginProvider      = (*LinkedCondition)(nil)
	_ dndevents.ConditionHoldingProvider     = (*LinkedCondition)(nil)
	_ dndevents.ConditionApplicationProvider = (*LinkedCondition)(nil)
	_ contributions.ActionEffectsAssessor    = (*LinkedCondition)(nil)
)

func buildLinked(data LinkedConditionData, restored bool) (*LinkedCondition, error) {
	if err := validateLinkedData(data); err != nil {
		return nil, err
	}
	c := &LinkedCondition{ref: data.Ref, member: data.MemberID, addressSource: data.AddressSourceID,
		application: data.ApplicationID, role: data.Role, origin: *data.Origin,
		bindings: cloneLinkedBindings(*data.Bindings), announceNextTurnOnAttach: !restored}
	owner := c.ConditionAddress()
	if c.role == LinkedRecipient {
		owner = *c.bindings.Owner
	}
	definition := generic.AssemblyInput{Key: fmt.Sprintf("%q/%q/%q/%q", c.application, c.member, c.ref.String(), c.addressSource),
		Lifecycle: generic.AssemblyLifecycle{End: c.partEnded, Changed: c.partChanged}}
	enders := []string{"external"}
	concentrationCount := 0
	group := ""
	for _, declaration := range c.bindings.Parts {
		bound, err := dndfx.BindPart(&dndfx.BindPartInput{
			Declaration: declaration, Ref: c.ref, HolderID: c.member,
			ApplicationID: c.application, DisplayName: c.bindings.Name, Origin: c.origin, Owner: owner, Address: c.ConditionAddress(),
		})
		if err != nil {
			return nil, fmt.Errorf("linked part %q: %w", declaration.Key, err)
		}
		if bound.Capabilities.Concentration {
			concentrationCount++
		}
		if claimed := bound.Capabilities.Group; claimed != "" {
			if group != "" && (group != dndfx.ConcentrationGroup || claimed != dndfx.ConcentrationGroup) {
				return nil, fmt.Errorf("linked application claims at most one group: %q and %q", group, claimed)
			}
			group = claimed
		}
		if declaration.OnTerminal == generic.EndApplication {
			enders = append(enders, "part:"+declaration.Key)
		}
		definition.Parts = append(definition.Parts, bound.Part)
		if bound.RoundCountChange != nil {
			if c.roundChanges == nil {
				c.roundChanges = make(map[string]func(generic.Snapshot) (dndevents.StatusRoundCountChangedEvent, bool))
			}
			c.roundChanges[declaration.Key] = bound.RoundCountChange
		}
		if bound.NextTurnAwaited != nil {
			if c.nextTurnWaits == nil {
				c.nextTurnWaits = make(map[string]func(generic.Snapshot) (dndevents.NextTurnAwaitedEvent, bool))
			}
			c.nextTurnWaits[declaration.Key] = bound.NextTurnAwaited
		}
	}
	if concentrationCount > 1 {
		return nil, fmt.Errorf("linked application declares multiple concentration claims")
	}
	c.definition = definition
	c.concentrates = concentrationCount == 1
	c.group = group
	var err error
	if restored {
		c.assembly, err = generic.RestoreAssembly(generic.RestoreAssemblyInput{Definition: definition, Snapshot: data.Runtime.Parts})
	} else {
		c.assembly, err = generic.Assemble(definition)
	}
	if err != nil {
		return nil, fmt.Errorf("linked assembly: %w", err)
	}
	if c.role == LinkedCoordinator {
		members := make([]string, 0, len(c.bindings.Members))
		for _, binding := range c.bindings.Members {
			members = append(members, binding.Key)
		}
		input := generic.LifetimeInput{ID: c.application, Members: members, Enders: enders}
		if restored {
			c.lifetime, err = generic.RestoreLifetime(generic.RestoreLifetimeInput{Definition: input, Snapshot: data.Runtime.Lifetime})
		} else {
			c.lifetime, err = generic.NewLifetime(input)
		}
		if err != nil {
			return nil, fmt.Errorf("linked lifetime: %w", err)
		}
	} else if restored && data.Runtime.Lifetime != nil {
		return nil, fmt.Errorf("only a keeper's record carries lifetime authority")
	}
	if _, err := c.MaintenanceInfo(); err != nil {
		return nil, err
	}
	return c, nil
}

// Ref returns the registered attachment ref as a detached value.
func (c *LinkedCondition) Ref() *core.Ref { ref := c.ref; return &ref }

// ConditionAddress returns exact replacement identity, not origin provenance.
func (c *LinkedCondition) ConditionAddress() dndevents.ConditionAddress {
	return dndevents.ConditionAddress{MemberID: c.member, ConditionRef: c.ref.String(), SourceID: c.addressSource}
}

// IsCoordinatorRecord reports whether this is the coordinator's record of a
// shared giving, whose event is one of the giving's two with one name (the
// other is the recipient's). The coordinator's record is the keeper's
// bookkeeping and may sit on another member than the one given the status.
func (c *LinkedCondition) IsCoordinatorRecord() bool { return c.role == LinkedCoordinator }

// IsHeldByHolder reports whether this is the holder's own record, even if it
// carries no parts: a receiver's record, or a record kept by itself. A keeper's
// record is not itself a holding, even when the keeper also receives the
// condition and has a separate record for it.
func (c *LinkedCondition) IsHeldByHolder() bool {
	return c.role == LinkedRecipient || c.role == LinkedSelfKept
}

// ConditionApplication answers the application this record belongs to, for
// a keeper's record, a receiver's record and a record kept by itself alike:
// the id [LinkedCondition.LinkedApplicationInfo] gives. A linked record is
// never made without one, so it always answers true.
func (c *LinkedCondition) ConditionApplication() (string, bool) {
	return c.application, c.application != ""
}

// ConditionOrigin returns immutable source attribution by value.
func (c *LinkedCondition) ConditionOrigin() dndevents.ConditionOrigin { return c.origin }

// IsApplied reports local interaction attachment.
func (c *LinkedCondition) IsApplied() bool { return c.assembly.IsApplied() }

// Apply attaches local behavior. On a fresh attachment it reports any
// next-turn waits on the interaction bus before the sheet stores the record.
// Restoring or reattaching an existing record does not repeat that notice.
// Application graph admission/transport belongs to BindApplications in the
// caller's complete interaction; a local-only projection may attach payloads
// but cannot successfully end an unbound application.
func (c *LinkedCondition) Apply(ctx context.Context, bus events.EventBus) error {
	if err := c.assembly.Apply(ctx, bus); err != nil {
		return err
	}
	if c.announceNextTurnOnAttach && len(c.nextTurnWaits) > 0 {
		for _, part := range c.definition.Parts {
			if err := c.publishNextTurnAwaited(ctx, bus, part.Key); err != nil {
				return errors.Join(err, c.assembly.Remove(ctx, bus))
			}
		}
		c.announceNextTurnOnAttach = false
	}
	return nil
}

// Remove is local teardown only; it does not turn detachment into a gameplay end.
func (c *LinkedCondition) Remove(ctx context.Context, bus events.EventBus) error {
	return c.assembly.Remove(ctx, bus)
}

// ToJSON writes the current linked representation. Ending/ended coordinator
// state is not saveable as a live application; failed transport cannot be hidden
// by serializing an owner whose required maintenance has already terminated.
func (c *LinkedCondition) ToJSON() (json.RawMessage, error) {
	parts := c.assembly.Snapshot()
	var lifetime *generic.LifetimeSnapshot
	if c.lifetime != nil {
		snapshot := c.lifetime.Snapshot()
		if snapshot.Phase != generic.LifetimeLive {
			return nil, fmt.Errorf("cannot save a non-live linked lifetime")
		}
		for _, declaration := range c.definition.Parts {
			state := parts.Parts[declaration.Key].State
			if declaration.OnTerminal == generic.EndApplication && declaration.Compose.Recipe.States[state].Terminal {
				return nil, fmt.Errorf("cannot save ended required maintenance %q", declaration.Key)
			}
		}
		lifetime = &snapshot
	}
	bindings := cloneLinkedBindings(c.bindings)
	origin := c.origin
	return json.Marshal(LinkedConditionData{Ref: c.ref, MemberID: c.member,
		AddressSourceID: c.addressSource, ApplicationID: c.application, Role: c.role,
		Origin: &origin, Bindings: &bindings, Runtime: &LinkedRuntimeData{Parts: &parts, Lifetime: lifetime}})
}

func (c *LinkedCondition) partChanged(ctx context.Context, bus events.EventBus, change generic.AssemblyChange) error {
	if c.nextTurnWaits[change.PartKey] != nil {
		// The next-turn part re-enters active at fight end without changing
		// its snapshot. Report the wait, not a change to the sheet's state.
		return c.publishNextTurnAwaited(ctx, bus, change.PartKey)
	}
	var count dndevents.StatusRoundCountChangedEvent
	var changesCount bool
	if read := c.roundChanges[change.PartKey]; read != nil {
		count, changesCount = read(c.assembly.Snapshot().Parts[change.PartKey])
	}
	if err := dndevents.ConditionStateChangedTopic.On(bus).Publish(ctx, dndevents.ConditionStateChangedEvent{
		MemberID: c.member, ConditionRef: c.Ref(),
	}); err != nil {
		return err
	}
	if changesCount {
		return dndevents.StatusRoundCountChangedTopic.On(bus).Publish(ctx, count)
	}
	return nil
}

func (c *LinkedCondition) publishNextTurnAwaited(ctx context.Context, bus events.EventBus, key string) error {
	if read := c.nextTurnWaits[key]; read != nil {
		if event, ok := read(c.assembly.Snapshot().Parts[key]); ok {
			return dndevents.NextTurnAwaitedTopic.On(bus).Publish(ctx, event)
		}
	}
	return nil
}

func (c *LinkedCondition) partEnded(ctx context.Context, bus events.EventBus, end generic.AssemblyEnd) error {
	if end.Scope == generic.EndAttachment {
		address := c.ConditionAddress()
		return dndevents.ConditionRemovedTopic.On(bus).Publish(ctx, dndevents.ConditionRemovedEvent{
			MemberID: address.MemberID, ConditionRef: address.ConditionRef, SourceID: address.SourceID,
			ApplicationID: c.application, Reason: end.Reason,
		})
	}
	if end.Scope == generic.EndPart {
		snapshot := c.assembly.Snapshot()
		for _, part := range c.definition.Parts {
			if !part.Compose.Recipe.States[snapshot.Parts[part.Key].State].Terminal {
				return nil
			}
		}
	}
	if c.transport == nil {
		return fmt.Errorf("linked application %q has no interaction transport", c.application)
	}
	return c.transport.endCondition(ctx, linkedEndRequest{Condition: c, PartKey: end.PartKey, Scope: end.Scope, Reason: end.Reason})
}

// AssessActionEffects describes local parts without interpreting lifetime links
// or inventing another holder's state. The outer selector owns group shadowing.
func (c *LinkedCondition) AssessActionEffects(in *contributions.AssessActionInput) (*contributions.AssessEffectsOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("linked action assessment requires a frame")
	}
	frame := in.Frame.Clone()
	out := &contributions.AssessEffectsOutput{}
	for _, part := range c.assembly.CurrentOutputs() {
		projection, err := c.projectOutput(part)
		if err != nil {
			return nil, err
		}
		if projection.AgainstHolder {
			continue
		}
		answer, err := dndfx.Assess(&dndfx.AssessInput{Output: part.Output, Query: dndfx.Query{Action: &frame}, Origin: c.origin, DisplayName: c.bindings.Name, Attachment: &dndfx.AttachmentIdentity{Address: c.ConditionAddress(), ApplicationID: c.application}})
		if err != nil {
			return nil, err
		}
		out.Effects = append(out.Effects, answer.Effect)
	}
	return out, nil
}

var linkedDescriptor = descriptor{
	ref:     refs.Conditions.LinkedEffects(),
	display: Display{Name: "Linked effects", Detail: "Contributes its configured effects under one linked application."},
	load:    loadAuthoredLinked, create: createAuthoredLinked, acceptsOrigin: true, linked: true, ownAction: answersNow, againstHolder: notBearing,
}

// errAuthoredSelfKept refuses the self-kept role on the generic carrier: only a
// named entry that opts in ([selfKeptNamedDescriptor]) is kept by itself.
var errAuthoredSelfKept = fmt.Errorf("only a named entry that opts in is kept by its own record")

// createAuthoredLinked is [createLinked] for the generic carrier, which is a
// keeper's or a receiver's record and never one kept by itself.
func createAuthoredLinked(in *CreateFromRefInput) (dndevents.ConditionBehavior, error) {
	var config struct {
		Role LinkedRole `json:"role"`
	}
	if err := json.Unmarshal(in.Config, &config); err == nil && config.Role == LinkedSelfKept {
		return nil, errAuthoredSelfKept
	}
	return createLinked(in)
}

// loadAuthoredLinked is [loadLinked] for the generic carrier, refusing a saved
// record kept by itself for the reason [createAuthoredLinked] refuses one.
func loadAuthoredLinked(raw json.RawMessage) (dndevents.ConditionBehavior, error) {
	var data struct {
		Role LinkedRole `json:"role"`
	}
	if err := json.Unmarshal(raw, &data); err == nil && data.Role == LinkedSelfKept {
		return nil, errAuthoredSelfKept
	}
	return loadLinked(raw)
}

// sharesGroup is whether two givings claim the same named group, which a keeper
// keeps one giving of.
func (c *LinkedCondition) sharesGroup(other *LinkedCondition) bool {
	return c.group != "" && c.group == other.group
}
