// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/jsontext"
	"fmt"
	"regexp"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
)

const (
	// KindOneAtATime claims a named group a keeper keeps one giving of, and does
	// nothing else: it has no beat and no ending. A new giving that claims the
	// same group by the same keeper replaces the older one.
	KindOneAtATime generic.KindName = "one_at_a_time"

	// ConcentrationGroup is the group the concentration kind claims. A giving
	// joins it by the concentration part, never by naming it.
	ConcentrationGroup = "concentration"
)

// groupName is what a group may be called: a short id.
var groupName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

// oneAtATimeParams are what a declaration says: the group's name.
type oneAtATimeParams struct {
	Group string `json:"group"`
}

func parseOneAtATime(declaration PartDeclaration) (oneAtATimeParams, error) {
	if declaration.OnTerminal != generic.EndApplication {
		return oneAtATimeParams{}, fmt.Errorf("maintenance must end its application")
	}
	params, err := decodeParams[oneAtATimeParams](jsontext.Value(declaration.Params))
	if err != nil {
		return params, err
	}
	if !groupName.MatchString(params.Group) {
		return params, fmt.Errorf("one_at_a_time does not take the group name %q: use a short id of lowercase letters, digits and hyphens", params.Group)
	}
	if params.Group == ConcentrationGroup {
		return params, fmt.Errorf("one_at_a_time does not take the group %q: a status joins it with the concentration word", params.Group)
	}
	return params, nil
}

func validateOneAtATimePart(declaration PartDeclaration) error {
	_, err := parseOneAtATime(declaration)
	return err
}

// bindOneAtATimePart builds a part with one state and nothing in it: the claim
// is read from its declaration, so there is nothing to run.
func bindOneAtATimePart(in *BindPartInput) (boundPart, error) {
	if err := validateOneAtATimePart(in.Declaration); err != nil {
		return boundPart{}, err
	}
	return boundPart{recipe: machine.Recipe{Ref: in.Ref, Initial: partStateActive, Bag: machine.Bag{},
		States: map[string]machine.State{partStateActive: {}}}}, nil
}

func inspectOneAtATimePart(in *InspectPartInput) (*PartInfo, error) {
	if err := validateOneAtATimePart(in.Declaration); err != nil {
		return nil, err
	}
	if in.Snapshot.Bag == nil || len(in.Snapshot.Bag) != 0 || in.Snapshot.State != partStateActive {
		return nil, fmt.Errorf("one_at_a_time requires its one state and an explicit empty bag")
	}
	return &PartInfo{}, nil
}

func describeOneAtATimePart(declaration PartDeclaration) (partDescription, error) {
	params, err := parseOneAtATime(declaration)
	if err != nil {
		return partDescription{}, err
	}
	return partDescription{capabilities: PartCapabilities{Group: params.Group}}, nil
}

func sayOneAtATime(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := parseOneAtATime(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	return does(fmt.Sprintf("is one its keeper keeps one of: a new giving of the group %s by the same keeper replaces it", params.Group)), nil
}
