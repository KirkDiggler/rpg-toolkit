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
	reasonConcentrationDamage = "damage"
	reasonMaintainerDown      = "caster_down"
	concentrationFloor        = 10
)

// concentrationParams are what a declaration may say: the ability of the saving
// throw it asks for. Absent, it is Constitution, and a part that says nothing is
// the part every spell and every saved sheet carries.
type concentrationParams struct {
	Ability *abilities.Ability `json:"ability,omitempty"`
}

// concentrationOutputParams are the part's parameters with the owner it ends,
// kept in the part's state. The ability is written only when the declaration
// named one, so a part without it is byte for byte what it always was.
type concentrationOutputParams struct {
	Owner   dndevents.ConditionAddress `json:"owner"`
	Ability *abilities.Ability         `json:"ability,omitempty"`
}

// concentrationAbility is the ability the part asks for: the one it names, or
// Constitution.
func concentrationAbility(named *abilities.Ability) abilities.Ability {
	if named == nil {
		return abilities.CON
	}
	return *named
}

// parseConcentration reads a declaration of the part: it ends its application,
// and takes no parameters or the one, a known ability.
func parseConcentration(declaration PartDeclaration) (concentrationParams, error) {
	if declaration.OnTerminal != generic.EndApplication {
		return concentrationParams{}, fmt.Errorf("maintenance must end its application")
	}
	if len(declaration.Params) == 0 {
		return concentrationParams{}, nil
	}
	params, err := decodeParams[concentrationParams](jsontext.Value(declaration.Params))
	if err != nil {
		return params, err
	}
	if params.Ability != nil {
		return params, checkSaveAbility("concentration", *params.Ability)
	}
	return params, nil
}

func validateConcentrationPart(declaration PartDeclaration) error {
	_, err := parseConcentration(declaration)
	return err
}

func checkUnparameterizedMaintenance(declaration PartDeclaration) error {
	if declaration.OnTerminal != generic.EndApplication {
		return fmt.Errorf("maintenance must end its application")
	}
	if len(declaration.Params) != 0 {
		_, err := decodeParams[struct{}](jsontext.Value(declaration.Params))
		return err
	}
	return nil
}

func bindConcentrationPart(in *BindPartInput) (boundPart, error) {
	declared, err := parseConcentration(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	if in.Owner.MemberID != in.HolderID || in.Owner.SourceID != in.ApplicationID {
		return boundPart{}, fmt.Errorf("concentration must bind its own maintainer/application coordinator")
	}
	params, err := json.Marshal(concentrationOutputParams{Owner: in.Owner, Ability: declared.Ability})
	if err != nil {
		return boundPart{}, err
	}
	out := generic.Output{Kind: KindConcentration, Params: params}
	if err := checkConcentrationOutput(out); err != nil {
		return boundPart{}, err
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return boundPart{}, err
	}
	return boundPart{recipe: machine.Recipe{
		Ref: in.Ref, Initial: partStateActive, Bag: machine.Bag{},
		States: map[string]machine.State{
			partStateActive: {Outputs: []jsontext.Value{raw}, Transitions: []machine.Transition{
				{On: BeatDroppedToZero, About: Holder, To: partStateEnded, Reason: reasonMaintainerDown},
			}},
			partStateEnded: {Terminal: true},
		},
	}}, nil
}

func concentrationMeaning(raw jsontext.Value) (meaning, error) {
	params, err := decodeParams[concentrationOutputParams](raw)
	if err != nil {
		return meaning{}, err
	}
	if strings.TrimSpace(params.Owner.MemberID) == "" || strings.TrimSpace(params.Owner.SourceID) == "" {
		return meaning{}, fmt.Errorf("concentration requires an exact application owner")
	}
	if _, err := core.ParseString(params.Owner.ConditionRef); err != nil {
		return meaning{}, fmt.Errorf("concentration owner ref: %w", err)
	}
	if params.Ability != nil {
		if err := checkSaveAbility("concentration", *params.Ability); err != nil {
			return meaning{}, err
		}
	}
	ability, err := abilities.GetByID(string(concentrationAbility(params.Ability)))
	if err != nil {
		return meaning{}, err
	}
	return meaning{domain: domainMaintenance, description: "Maintains this application by concentration; damage can require a " + ability.Display() + " save."}, nil
}

func checkConcentrationOutput(out generic.Output) error {
	if out.Amount != nil {
		return fmt.Errorf("concentration does not take an amount")
	}
	_, err := concentrationMeaning(out.Params)
	return err
}

func attachConcentration(ctx context.Context, bus events.EventBus, out *generic.Bound, in BindInput) (generic.Detach, error) {
	params, err := decodeParams[concentrationOutputParams](out.Params())
	if err != nil {
		return nil, err
	}
	if params.Owner.MemberID != out.Host().Holder {
		return nil, fmt.Errorf("concentration owner is not its maintainer")
	}
	id, err := dndevents.DamageTakenTopic.On(bus).Subscribe(ctx, func(_ context.Context, fact *dndevents.DamageTakenEvent) error {
		if !out.CanReact() || fact == nil || fact.MemberID != out.Host().Holder || fact.Amount <= 0 || fact.DroppedToZero {
			return nil
		}
		dc := max(concentrationFloor, fact.Amount/2)
		source := in.Origin.Ref
		fact.FollowUps = append(fact.FollowUps, askForSave(saveQuestion{
			SaverID: out.Host().Holder, Ability: concentrationAbility(params.Ability), DC: dc,
			Cause: dndevents.SaveCause{
				Trigger: dndevents.SaveTriggerConcentration, EffectRef: &source,
				InstigatorID: fact.Cause.InstigatorID, InstigatorType: fact.Cause.InstigatorType,
			},
			OnFailure: dndevents.Consequence{Owner: params.Owner, Reason: reasonConcentrationDamage},
		}))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return detachSubscription(bus, id), nil
}

func inspectConcentrationPart(in *InspectPartInput) (*PartInfo, error) {
	if err := validateConcentrationPart(in.Declaration); err != nil {
		return nil, err
	}
	if in.Snapshot.Bag == nil || len(in.Snapshot.Bag) != 0 {
		return nil, fmt.Errorf("concentration requires its explicit empty state bag")
	}
	switch in.Snapshot.State {
	case partStateActive:
		return &PartInfo{Concentration: true}, nil
	case partStateEnded:
		return &PartInfo{}, nil
	default:
		return nil, fmt.Errorf("unknown concentration state %q", in.Snapshot.State)
	}
}
