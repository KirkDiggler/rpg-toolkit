// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/jsontext"
	"fmt"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
)

const (
	// KindEndAfterGiven ends the status a number of its holder's turns after its
	// holder is given the one named.
	KindEndAfterGiven generic.KindName = "end_after_given"

	partStateWaiting  = "waiting"
	partStateCounting = "counting"

	// endAfterGivenMaxTurns is the most turns the part waits out.
	endAfterGivenMaxTurns = 1000
)

// endAfterGivenParams are the two things an end_after_given part holds: the id
// of the status or condition it waits for, as an author writes it in
// `status:`, and how many of its holder's turns it then counts.
type endAfterGivenParams struct {
	Given string `json:"given"`
	Turns int    `json:"turns"`
}

func parseEndAfterGiven(declaration PartDeclaration) (endAfterGivenParams, error) {
	if declaration.OnTerminal != generic.EndApplication && declaration.OnTerminal != generic.EndAttachment {
		return endAfterGivenParams{}, fmt.Errorf("end policy must end its attachment or application")
	}
	params, err := decodeParams[endAfterGivenParams](jsontext.Value(declaration.Params))
	if err != nil {
		return endAfterGivenParams{}, err
	}
	if strings.TrimSpace(params.Given) == "" {
		return endAfterGivenParams{}, fmt.Errorf("end_after_given requires the name of the status it waits for")
	}
	if params.Turns < 1 || params.Turns > endAfterGivenMaxTurns {
		return endAfterGivenParams{}, fmt.Errorf("end_after_given requires turns from 1 to %d", endAfterGivenMaxTurns)
	}
	return params, nil
}

// bindEndAfterGivenPart waits, then counts, then ends its status. It has three
// states. While it waits, only its holder being given the one named moves it,
// by the same beat, the same selector and the same guard as end_when_given; it
// then counts. While it counts, only its holder's turn ends move it, exactly
// as the duration part counts, and the last one ends the status. The name given
// again while it counts is a beat nothing in that state listens to: the count
// keeps running.
func bindEndAfterGivenPart(in *BindPartInput) (boundPart, error) {
	params, err := parseEndAfterGiven(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	return boundPart{recipe: machine.Recipe{
		Ref: in.Ref, Initial: partStateWaiting, Bag: machine.Bag{keyRemaining: params.Turns},
		States: map[string]machine.State{
			partStateWaiting: {Transitions: []machine.Transition{{
				On: BeatConditionGiven, About: Holder, To: partStateCounting,
				When: &machine.Guard{Fact: &machine.FactLeaf{Name: factGivenCondition, Op: machine.OpEq, Value: machine.StringScalar(params.Given)}},
			}}},
			partStateCounting: {Transitions: []machine.Transition{
				{On: BeatTurnEnd, About: Holder, To: partStateEnded, Reason: "after_given_" + params.Given,
					When: &machine.Guard{Bag: &machine.BagLeaf{Key: keyRemaining, Op: machine.OpEq, Value: machine.IntScalar(1)}}},
				{On: BeatTurnEnd, About: Holder, Do: []machine.Act{{Add: &machine.AddAct{Key: keyRemaining, Delta: -1}}}},
			}},
			partStateEnded: {Terminal: true},
		},
	}}, nil
}

func validateEndAfterGivenPart(declaration PartDeclaration) error {
	_, err := parseEndAfterGiven(declaration)
	return err
}

func inspectEndAfterGivenPart(in *InspectPartInput) (*PartInfo, error) {
	params, err := parseEndAfterGiven(in.Declaration)
	if err != nil {
		return nil, err
	}
	remaining, ok := in.Snapshot.Bag[keyRemaining].(int)
	if !ok || len(in.Snapshot.Bag) != 1 || remaining < 1 || remaining > params.Turns {
		return nil, fmt.Errorf("end_after_given requires its complete valid remaining counter")
	}
	switch in.Snapshot.State {
	case partStateWaiting:
		if remaining != params.Turns {
			return nil, fmt.Errorf("end_after_given waiting state disagrees with its count")
		}
		return &PartInfo{AfterGiven: &AfterGivenInfo{}}, nil
	case partStateCounting:
		return &PartInfo{AfterGiven: &AfterGivenInfo{Counting: true, Remaining: remaining}}, nil
	case partStateEnded:
		return &PartInfo{AfterGiven: &AfterGivenInfo{}}, nil
	default:
		return nil, fmt.Errorf("unknown end_after_given state %q", in.Snapshot.State)
	}
}

func sayEndAfterGiven(d PartDeclaration, info *PartInfo) (SayPartOutput, error) {
	params, err := parseEndAfterGiven(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	out := ends(fmt.Sprintf("%d of its holder's turns after its holder is given %s", params.Turns, params.Given))
	if info != nil && info.AfterGiven != nil && info.AfterGiven.Counting && info.AfterGiven.Remaining > 0 {
		out.Left = fmt.Sprintf("%d of its holder's turns left since its holder was given %s", info.AfterGiven.Remaining, params.Given)
	}
	return out, nil
}
