// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/jsontext"
	"fmt"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

const (
	// KindEndAfterGiven ends the status a number of turns or rounds after its
	// holder is given the one named.
	KindEndAfterGiven generic.KindName = "end_after_given"

	partStateWaiting  = "waiting"
	partStateCounting = "counting"

	// endAfterGivenMax is the most turns or rounds the part waits out.
	endAfterGivenMax = 1000
)

// endAfterGivenParams are the given id and the length in exactly one unit.
type endAfterGivenParams struct {
	Given         string
	Turns, Rounds int
}

func parseEndAfterGiven(declaration PartDeclaration) (endAfterGivenParams, error) {
	if declaration.OnTerminal != generic.EndApplication && declaration.OnTerminal != generic.EndAttachment {
		return endAfterGivenParams{}, fmt.Errorf("end policy must end its attachment or application")
	}
	written, err := decodeParams[struct {
		Given  string `json:"given"`
		Turns  *int   `json:"turns"`
		Rounds *int   `json:"rounds"`
	}](jsontext.Value(declaration.Params))
	if err != nil {
		return endAfterGivenParams{}, err
	}
	if strings.TrimSpace(written.Given) == "" {
		return endAfterGivenParams{}, fmt.Errorf("end_after_given requires the name of the status it waits for")
	}
	if written.Rounds != nil {
		if written.Turns != nil {
			return endAfterGivenParams{}, fmt.Errorf("end_after_given requires exactly one of turns and rounds")
		}
		if *written.Rounds < 1 || *written.Rounds > endAfterGivenMax {
			return endAfterGivenParams{}, fmt.Errorf("end_after_given requires rounds from 1 to %d", endAfterGivenMax)
		}
		return endAfterGivenParams{Given: written.Given, Rounds: *written.Rounds}, nil
	}
	if written.Turns == nil || *written.Turns < 1 || *written.Turns > endAfterGivenMax {
		return endAfterGivenParams{}, fmt.Errorf("end_after_given requires turns from 1 to %d", endAfterGivenMax)
	}
	return endAfterGivenParams{Given: written.Given, Turns: *written.Turns}, nil
}

// bindEndAfterGivenPart waits, then counts, then ends its status. It has three
// states. While it waits, only its holder being given the one named moves it,
// by the same beat, the same selector and the same guard as end_when_given; it
// then counts. In turns it counts its holder's turn ends like duration; in
// rounds it waits for a lapse of its named count. The name given again while
// it counts does nothing in either unit.
func bindEndAfterGivenPart(in *BindPartInput) (boundPart, error) {
	params, err := parseEndAfterGiven(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	waiting := machine.State{Transitions: []machine.Transition{{
		On: BeatConditionGiven, About: Holder, To: partStateCounting, When: guardOf(givenAsRecipient(params.Given)),
	}}}
	if params.Rounds > 0 {
		count := dndevents.StatusRoundCountChangedEvent{SubjectID: in.HolderID, ApplicationID: in.ApplicationID, CountName: in.Declaration.Key, Rounds: params.Rounds}
		return boundPart{recipe: machine.Recipe{
			Ref: in.Ref, Initial: partStateWaiting, Bag: machine.Bag{},
			States: map[string]machine.State{
				partStateWaiting: waiting,
				partStateCounting: {Transitions: []machine.Transition{{
					On: BeatStatusLapsed, About: Holder, To: partStateEnded, Reason: "rounds_after_given_" + params.Given,
					When: guardOf(lapseFor(in.ApplicationID, in.Declaration.Key)),
				}}},
				partStateEnded: {Terminal: true},
			},
		}, roundCountChange: func(snapshot generic.Snapshot) (dndevents.StatusRoundCountChangedEvent, bool) {
			// Entry into counting is the only nonterminal change this recipe makes.
			return count, snapshot.State == partStateCounting
		}}, nil
	}
	return boundPart{recipe: machine.Recipe{
		Ref: in.Ref, Initial: partStateWaiting, Bag: machine.Bag{keyRemaining: params.Turns},
		States: map[string]machine.State{
			partStateWaiting: waiting,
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
	if params.Rounds > 0 {
		if in.Snapshot.Bag == nil || len(in.Snapshot.Bag) != 0 {
			return nil, fmt.Errorf("end_after_given in rounds requires an explicit empty bag")
		}
		switch in.Snapshot.State {
		case partStateWaiting, partStateCounting, partStateEnded:
			return &PartInfo{AfterGiven: &AfterGivenInfo{Counting: in.Snapshot.State == partStateCounting}}, nil
		default:
			return nil, fmt.Errorf("unknown end_after_given state %q", in.Snapshot.State)
		}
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
	if params.Rounds > 0 {
		return ends(fmt.Sprintf("%d rounds after its holder is given %s (the world counts them; it keeps no count itself)", params.Rounds, params.Given)), nil
	}
	out := ends(fmt.Sprintf("%d of its holder's turns after its holder is given %s", params.Turns, params.Given))
	if info != nil && info.AfterGiven != nil && info.AfterGiven.Counting && info.AfterGiven.Remaining > 0 {
		out.Left = fmt.Sprintf("%d of its holder's turns left since its holder was given %s", info.AfterGiven.Remaining, params.Given)
	}
	return out, nil
}
