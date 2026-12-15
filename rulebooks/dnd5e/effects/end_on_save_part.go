// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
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

	// reasonSaveFailed is the reason a failed throw gives for ending the giving.
	reasonSaveFailed = "save_failed"

	endOnSaveMinDC = 1
	endOnSaveMaxDC = 30

	// The moments the part asks at, the answers that end it and the one rule for
	// a difficulty that is not a number, as they are written in its parameters.
	saveOnTurnEnd  = "turn_end"
	saveOnDamaged  = "damaged"
	saveEndsOnWin  = "success"
	saveEndsOnLoss = "failure"
	saveDCFromHit  = "damage"
)

// endOnSaveParams are what an author's giving says. The ability and the
// difficulty are always written; the rest are optional and default to what the
// part always did: it asks at its holder's turn end, against the number, and a
// success ends it.
type endOnSaveParams struct {
	Ability abilities.Ability `json:"ability"`
	// DC is the difficulty as a number; absent when DCFrom names a rule.
	DC int `json:"dc,omitempty"`
	// On is the moment it asks: turn_end (the default) or damaged.
	On string `json:"on,omitempty"`
	// DCFrom is a rule for the difficulty instead of a number: damage is 10 or
	// half the damage of the hit, the higher, as concentration asks.
	DCFrom string `json:"dc_from,omitempty"`
	// EndsOn is the answer that ends it: success (the default) or failure.
	EndsOn string `json:"ends_on,omitempty"`
}

// endOnSaveOutputParams are the part's parameters with the owner it removes,
// kept in the part's state so the question is asked again after a load. A part
// without the optional settings writes exactly what it always did.
type endOnSaveOutputParams struct {
	Owner   dndevents.ConditionAddress `json:"owner"`
	Ability abilities.Ability          `json:"ability"`
	DC      int                        `json:"dc,omitempty"`
	On      string                     `json:"on,omitempty"`
	DCFrom  string                     `json:"dc_from,omitempty"`
	EndsOn  string                     `json:"ends_on,omitempty"`
}

func parseEndOnSave(declaration PartDeclaration) (endOnSaveParams, error) {
	if declaration.OnTerminal != generic.EndApplication {
		return endOnSaveParams{}, fmt.Errorf("maintenance must end its application")
	}
	params, err := decodeParams[endOnSaveParams](jsontext.Value(declaration.Params))
	if err != nil {
		return endOnSaveParams{}, err
	}
	return params, checkEndOnSave(params)
}

// checkEndOnSave refuses a combination the part does not know.
func checkEndOnSave(p endOnSaveParams) error {
	if err := checkSaveAbility("end_on_save", p.Ability); err != nil {
		return err
	}
	if p.On != "" && p.On != saveOnTurnEnd && p.On != saveOnDamaged {
		return fmt.Errorf("end_on_save does not know the moment %q", p.On)
	}
	if p.EndsOn != "" && p.EndsOn != saveEndsOnWin && p.EndsOn != saveEndsOnLoss {
		return fmt.Errorf("end_on_save does not know the answer %q", p.EndsOn)
	}
	if p.DCFrom != "" {
		if p.DCFrom != saveDCFromHit {
			return fmt.Errorf("end_on_save does not know the difficulty rule %q", p.DCFrom)
		}
		if p.DC != 0 {
			return fmt.Errorf("end_on_save takes a difficulty or half the damage, not both")
		}
		if p.On != saveOnDamaged {
			return fmt.Errorf("end_on_save asks for half the damage only when its holder takes damage")
		}
		return nil
	}
	if p.DC < endOnSaveMinDC || p.DC > endOnSaveMaxDC {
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
	raw, err := json.Marshal(endOnSaveOutputParams{Owner: in.Owner, Ability: params.Ability, DC: params.DC, On: params.On, DCFrom: params.DCFrom, EndsOn: params.EndsOn})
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
	if err := checkEndOnSave(endOnSaveParams{Ability: params.Ability, DC: params.DC, On: params.On, DCFrom: params.DCFrom, EndsOn: params.EndsOn}); err != nil {
		return meaning{}, err
	}
	when := "at the end of each of its turns"
	if params.On == saveOnDamaged {
		when = "when it takes damage"
	}
	if params.EndsOn == saveEndsOnLoss {
		return meaning{domain: domainMaintenance, description: "Its holder is asked for a saving throw " + when + "; a failure ends it."}, nil
	}
	return meaning{domain: domainMaintenance, description: "Its holder may throw it off with a saving throw " + when + "."}, nil
}

func checkEndOnSaveOutput(out generic.Output) error {
	if out.Amount != nil {
		return fmt.Errorf("end_on_save does not take an amount")
	}
	_, err := endOnSaveMeaning(out.Params)
	return err
}

// attachEndOnSave asks for the holder's saving throw: at the end of each of its
// holder's turns (the default), or when its holder takes damage from a hit that landed
// and did not drop it, the hits the concentration part asks on. It appends one
// follow-up to the event that triggered it and says what the answer that ends it does (the
// owner removed): a success with the reason saved, a failure with save_failed.
// It asks only about its own holder, and only while it can react. The cause is
// the part's own, never concentration.
func attachEndOnSave(ctx context.Context, bus events.EventBus, out *generic.Bound, in BindInput) (generic.Detach, error) {
	params, err := decodeParams[endOnSaveOutputParams](out.Params())
	if err != nil {
		return nil, err
	}
	if params.Owner.MemberID != out.Host().Holder {
		return nil, fmt.Errorf("end_on_save owner is not its holder")
	}
	source := in.Origin.Ref
	ask := func(dc int, cause dndevents.SaveCause) dndevents.FollowUp {
		q := saveQuestion{SaverID: out.Host().Holder, Ability: params.Ability, DC: dc, Cause: cause}
		if params.EndsOn == saveEndsOnLoss {
			q.OnFailure = dndevents.Consequence{Owner: params.Owner, Reason: reasonSaveFailed}
		} else {
			q.OnSuccess = dndevents.Consequence{Owner: params.Owner, Reason: reasonSaved}
		}
		return askForSave(q)
	}
	if params.On == saveOnDamaged {
		id, err := dndevents.DamageTakenTopic.On(bus).Subscribe(ctx, func(_ context.Context, fact *dndevents.DamageTakenEvent) error {
			if !out.CanReact() || fact == nil || fact.MemberID != out.Host().Holder || fact.Amount <= 0 || fact.DroppedToZero {
				return nil
			}
			dc := params.DC
			if params.DCFrom == saveDCFromHit {
				dc = max(concentrationFloor, fact.Amount/2)
			}
			fact.FollowUps = append(fact.FollowUps, ask(dc, dndevents.SaveCause{
				Trigger: dndevents.SaveTriggerFeature, EffectRef: &source,
				InstigatorID: fact.Cause.InstigatorID, InstigatorType: fact.Cause.InstigatorType,
			}))
			return nil
		})
		if err != nil {
			return nil, err
		}
		return detachSubscription(bus, id), nil
	}
	id, err := dndevents.TurnEndChecksTopic.On(bus).Subscribe(ctx, func(_ context.Context, event *dndevents.TurnEndChecksEvent) error {
		if !out.CanReact() || event == nil || event.SubjectID != out.Host().Holder {
			return nil
		}
		event.FollowUps = append(event.FollowUps, ask(params.DC, dndevents.SaveCause{Trigger: dndevents.SaveTriggerFeature, EffectRef: &source}))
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
	name := strings.ToLower(ability.Display())
	against := fmt.Sprintf("%d", params.DC)
	if params.DCFrom == saveDCFromHit {
		against = "10 or half the damage, the higher"
	}
	failure := params.EndsOn == saveEndsOnLoss
	if params.On == saveOnDamaged {
		if failure {
			return ends(fmt.Sprintf("when its holder takes damage and fails a %s saving throw against %s", name, against)), nil
		}
		if params.DCFrom == saveDCFromHit {
			return ends(fmt.Sprintf("when its holder takes damage and succeeds on a %s saving throw against %s", name, against)), nil
		}
		return ends(fmt.Sprintf("when its holder takes damage and succeeds on a %s saving throw of %s or more", name, against)), nil
	}
	if failure {
		return ends(fmt.Sprintf("when its holder fails a %s saving throw against %s, made at the end of each of its holder's turns", name, against)), nil
	}
	return ends(fmt.Sprintf("when its holder succeeds on a %s saving throw of %s or more, made at the end of each of its holder's turns", name, against)), nil
}
