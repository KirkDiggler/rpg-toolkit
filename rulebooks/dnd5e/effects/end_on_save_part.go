// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

const (
	// KindEndOnSave asks its holder to make a saving throw at the end of each
	// of its holder's turns, and on a success has its giving's owner removed
	// with the reason saved. A failure does nothing.
	KindEndOnSave generic.KindName = "end_on_save"

	// reasonSaved is the reason a passed throw gives for ending the giving.
	reasonSaved = "saved"

	endOnSaveMinDC = 1
	endOnSaveMaxDC = 30
)

// endOnSaveAbilities are the abilities a throw can be made with, as they are
// written in the part's parameters.
var endOnSaveAbilities = []abilities.Ability{abilities.STR, abilities.DEX, abilities.CON, abilities.INT, abilities.WIS, abilities.CHA}

// endOnSaveParams are what an author's giving says: the ability and the
// difficulty.
type endOnSaveParams struct {
	Ability abilities.Ability `json:"ability"`
	DC      int               `json:"dc"`
}

// endOnSaveOutputParams are the part's parameters with the owner it removes,
// kept in the part's state so the question is asked again after a load.
type endOnSaveOutputParams struct {
	Owner   dndevents.ConditionAddress `json:"owner"`
	Ability abilities.Ability          `json:"ability"`
	DC      int                        `json:"dc"`
}

func parseEndOnSave(declaration PartDeclaration) (endOnSaveParams, error) {
	if declaration.OnTerminal != generic.EndApplication {
		return endOnSaveParams{}, fmt.Errorf("maintenance must end its application")
	}
	params, err := decodeParams[endOnSaveParams](jsontext.Value(declaration.Params))
	if err != nil {
		return endOnSaveParams{}, err
	}
	return params, checkEndOnSave(params.Ability, params.DC)
}

func checkEndOnSave(ability abilities.Ability, dc int) error {
	if !slices.Contains(endOnSaveAbilities, ability) {
		return fmt.Errorf("end_on_save does not know the ability %q", ability)
	}
	if dc < endOnSaveMinDC || dc > endOnSaveMaxDC {
		return fmt.Errorf("end_on_save requires a difficulty from %d to %d", endOnSaveMinDC, endOnSaveMaxDC)
	}
	return nil
}

func validateEndOnSavePart(declaration PartDeclaration) error {
	_, err := parseEndOnSave(declaration)
	return err
}

// bindEndOnSavePart binds the part on its giving's own coordinator record, as
// concentration does: the owner it removes is the holder's own record of the
// giving. The asking is hand-written beside the recipe (attachEndOnSave),
// since the machine cannot ask for a roll; the recipe only holds the output.
func bindEndOnSavePart(in *BindPartInput) (boundPart, error) {
	params, err := parseEndOnSave(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	if in.Owner.MemberID != in.HolderID || in.Owner.SourceID != in.ApplicationID {
		return boundPart{}, fmt.Errorf("end_on_save must bind its own coordinator")
	}
	raw, err := json.Marshal(endOnSaveOutputParams{Owner: in.Owner, Ability: params.Ability, DC: params.DC})
	if err != nil {
		return boundPart{}, err
	}
	out := generic.Output{Kind: KindEndOnSave, Params: raw}
	if err := checkEndOnSaveOutput(out); err != nil {
		return boundPart{}, err
	}
	output, err := json.Marshal(out)
	if err != nil {
		return boundPart{}, err
	}
	return boundPart{recipe: machine.Recipe{
		Ref: in.Ref, Initial: partStateActive, Bag: machine.Bag{},
		States: map[string]machine.State{
			// One state: the part ends only by its owner being removed, which ends
			// the whole giving, so no transition of its own leads anywhere.
			partStateActive: {Outputs: []jsontext.Value{output}},
		},
	}}, nil
}

func endOnSaveMeaning(raw jsontext.Value) (meaning, error) {
	params, err := decodeParams[endOnSaveOutputParams](raw)
	if err != nil {
		return meaning{}, err
	}
	if strings.TrimSpace(params.Owner.MemberID) == "" || strings.TrimSpace(params.Owner.SourceID) == "" {
		return meaning{}, fmt.Errorf("end_on_save requires an exact application owner")
	}
	if _, err := core.ParseString(params.Owner.ConditionRef); err != nil {
		return meaning{}, fmt.Errorf("end_on_save owner ref: %w", err)
	}
	if err := checkEndOnSave(params.Ability, params.DC); err != nil {
		return meaning{}, err
	}
	return meaning{domain: domainMaintenance, description: "Its holder may throw it off with a saving throw at the end of each of its turns."}, nil
}

func checkEndOnSaveOutput(out generic.Output) error {
	if out.Amount != nil {
		return fmt.Errorf("end_on_save does not take an amount")
	}
	_, err := endOnSaveMeaning(out.Params)
	return err
}

// attachEndOnSave asks, at the end of each of its holder's turns, for the
// holder's saving throw: it appends one follow-up to the turn-end checks event
// and says what a success does (the owner removed, saved). A failure does
// nothing. It asks only about its own holder, and only while it can react.
func attachEndOnSave(ctx context.Context, bus events.EventBus, out *generic.Bound, in BindInput) (generic.Detach, error) {
	params, err := decodeParams[endOnSaveOutputParams](out.Params())
	if err != nil {
		return nil, err
	}
	if params.Owner.MemberID != out.Host().Holder {
		return nil, fmt.Errorf("end_on_save owner is not its holder")
	}
	id, err := dndevents.TurnEndChecksTopic.On(bus).Subscribe(ctx, func(_ context.Context, event *dndevents.TurnEndChecksEvent) error {
		if !out.CanReact() || event == nil || event.SubjectID != out.Host().Holder {
			return nil
		}
		source := in.Origin.Ref
		event.FollowUps = append(event.FollowUps, dndevents.FollowUp{
			SaverID: out.Host().Holder, Ability: params.Ability, DC: params.DC,
			Cause:     dndevents.SaveCause{Trigger: dndevents.SaveTriggerFeature, EffectRef: &source},
			OnSuccess: dndevents.Consequence{Owner: params.Owner, Reason: reasonSaved},
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return detachSubscription(bus, id), nil
}

func inspectEndOnSavePart(in *InspectPartInput) (*PartInfo, error) {
	if err := validateEndOnSavePart(in.Declaration); err != nil {
		return nil, err
	}
	if in.Snapshot.Bag == nil || len(in.Snapshot.Bag) != 0 {
		return nil, fmt.Errorf("end_on_save requires its explicit empty state bag")
	}
	switch in.Snapshot.State {
	case partStateActive:
		return &PartInfo{}, nil
	default:
		return nil, fmt.Errorf("unknown end_on_save state %q", in.Snapshot.State)
	}
}

func sayEndOnSave(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := parseEndOnSave(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	ability, err := abilities.GetByID(string(params.Ability))
	if err != nil {
		return SayPartOutput{}, err
	}
	return ends(fmt.Sprintf("when its holder succeeds on a %s saving throw of %d or more, made at the end of each of its holder's turns",
		strings.ToLower(ability.Display()), params.DC)), nil
}
