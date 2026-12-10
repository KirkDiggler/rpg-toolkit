// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/jsontext"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// KindSeenAs says how its holder is seen while the part is held, in ONE of two
// kinds: what its body does ({"does":"dnd5e:activities:drunken-sway"}), which
// plays one at a time on a body, or what is drawn on its body
// ({"drawn":"dnd5e:visuals:flames"}), which stack. It changes no roll, takes no
// guard and no amount, and is in force while held; like [KindCannot] it is
// query-only: nothing is attached to a bus, and the sheet that holds the
// condition asks what its holder is seen as each time.
//
// The ids are checked by their shape only, as a placed creature's default
// activity is: three segments, module, type and id, with the type activities
// for what the body does and visuals for what is drawn. This package holds no
// list of either.
const KindSeenAs generic.KindName = "seen_as"

const (
	domainSeenAs domain = "seen as"

	// seenTypeActivity and seenTypeVisual are the type segments of the ids.
	seenTypeActivity = "activities"
	seenTypeVisual   = "visuals"
)

type seenAsParams struct {
	Does  string `json:"does,omitempty"`
	Drawn string `json:"drawn,omitempty"`
}

// parseSeenAs refuses neither kind, both kinds, an id of the wrong shape and an
// id of the other kind's type.
func parseSeenAs(raw jsontext.Value) (seenAsParams, error) {
	params, err := decodeParams[seenAsParams](raw)
	if err != nil {
		return params, fmt.Errorf("seen_as requires params saying what the body does or what is drawn: %w", err)
	}
	switch {
	case params.Does == "" && params.Drawn == "":
		return params, fmt.Errorf("seen_as requires what the body does or what is drawn on it")
	case params.Does != "" && params.Drawn != "":
		return params, fmt.Errorf("seen_as says one thing, what the body does or what is drawn on it, not both")
	case params.Does != "":
		return params, checkSeenRef("does", params.Does, seenTypeActivity, "an activity")
	default:
		return params, checkSeenRef("drawn", params.Drawn, seenTypeVisual, "a visual")
	}
}

func checkSeenRef(field, id, wantType, what string) error {
	ref, err := core.ParseString(id)
	if err != nil {
		return fmt.Errorf("seen_as %s %q is not a ref of the form module:type:id", field, id)
	}
	if ref.Type != wantType {
		return fmt.Errorf("seen_as %s %q is not %s: its type is %s, and %s's type is %s", field, id, what, ref.Type, what, wantType)
	}
	return nil
}

// SeenWords is the last part of an id, which every sentence says it by:
// "drunken-sway" for dnd5e:activities:drunken-sway, and "fast" for an id of four
// parts such as dnd5e:activities:sway:fast. One function, so the part, its
// description, a status's sentence and a story say an id the same way.
func SeenWords(id string) string {
	for i := len(id) - 1; i >= 0; i-- {
		if id[i] == ':' {
			return id[i+1:]
		}
	}
	return id
}

func seenAsMeaning(raw jsontext.Value) (meaning, error) {
	params, err := parseSeenAs(raw)
	if err != nil {
		return meaning{}, err
	}
	if params.Does != "" {
		return meaning{domain: domainSeenAs, description: "Its holder's body does " + SeenWords(params.Does) + "."}, nil
	}
	return meaning{domain: domainSeenAs, description: "Drawn on its holder: " + SeenWords(params.Drawn) + "."}, nil
}

// checkSeenAs refuses anything but one valid kind: no amount and no guard.
func checkSeenAs(out generic.Output) error {
	if _, err := parseSeenAs(jsontext.Value(out.Params)); err != nil {
		return err
	}
	if out.When != nil {
		return fmt.Errorf("seen_as does not take a guard: it is in force while held")
	}
	if out.Amount != nil {
		return fmt.Errorf("seen_as does not take an amount")
	}
	return nil
}

func seenAsPayload(decl PartDeclaration) (generic.Output, error) {
	if decl.OnTerminal != generic.EndPart {
		return generic.Output{}, fmt.Errorf("seen_as payload requires local part scope")
	}
	out := generic.Output{Kind: KindSeenAs, Params: jsontext.Value(decl.Params), When: decl.When, Amount: decl.Amount}
	if err := checkSeenAs(out); err != nil {
		return generic.Output{}, err
	}
	return out, nil
}

func validateSeenAsPart(decl PartDeclaration) error {
	_, err := seenAsPayload(decl)
	return err
}

func bindSeenAsPart(in *BindPartInput) (boundPart, error) {
	out, err := seenAsPayload(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	return payloadRecipe(in, out)
}

func inspectSeenAsPart(in *InspectPartInput) (*PartInfo, error) {
	if err := validateSeenAsPart(in.Declaration); err != nil {
		return nil, err
	}
	return inspectPayloadState(in.Snapshot)
}

func seenAsDefinition() kindDefinition {
	return kindDefinition{class: PartClassBenefit, payload: seenAsPayload, validatePart: validateSeenAsPart, part: bindSeenAsPart,
		inspectPart: inspectSeenAsPart, execution: generic.KindQuery, check: checkSeenAs, meaning: seenAsMeaning}
}

// SeenAsInput asks one bound output how it says its holder is seen.
type SeenAsInput struct {
	Output *generic.Bound
}

// SeenAsOutput is what one output says: the activity id its body does, or the
// visual id drawn on it. Both are empty when the output is of another kind.
type SeenAsOutput struct {
	Does  string
	Drawn string
}

// SeenAsOf answers how one bound output says its holder is seen. Errors: a nil
// input or output, or a seen_as output that is not exactly one valid kind.
func SeenAsOf(in *SeenAsInput) (*SeenAsOutput, error) {
	if in == nil || in.Output == nil {
		return nil, fmt.Errorf("seen as read requires a bound output")
	}
	if in.Output.Kind() != KindSeenAs {
		return &SeenAsOutput{}, nil
	}
	definition := in.Output.Definition()
	if err := checkSeenAs(definition); err != nil {
		return nil, err
	}
	params, err := parseSeenAs(jsontext.Value(definition.Params))
	if err != nil {
		return nil, err
	}
	return &SeenAsOutput{Does: params.Does, Drawn: params.Drawn}, nil
}
