// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/jsontext"
	"fmt"
	"slices"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
)

const (
	partStateFresh  = "fresh"
	partStateActive = "active"
	partStateEnded  = "ended"
	keyRemaining    = "remaining"
	reasonDuration  = "duration"
)

type durationParams struct {
	TurnEnds  int  `json:"turn_ends"`
	SkipFirst bool `json:"skip_first,omitempty"`
	// HalvedBy are the ids of the statuses and conditions whose giving to the
	// holder halves what the count has left. Left out of the saved text when
	// empty, so a count that is halved by nothing is the bytes it always was.
	HalvedBy []string `json:"halved_by,omitempty"`
}

func parseDuration(declaration PartDeclaration) (durationParams, error) {
	if declaration.OnTerminal != generic.EndApplication {
		return durationParams{}, fmt.Errorf("duration must end its application")
	}
	params, err := decodeParams[durationParams](jsontext.Value(declaration.Params))
	if err != nil {
		return durationParams{}, err
	}
	if params.TurnEnds <= 0 {
		return durationParams{}, fmt.Errorf("duration requires positive turn_ends")
	}
	for i, name := range params.HalvedBy {
		if strings.TrimSpace(name) == "" {
			return durationParams{}, fmt.Errorf("duration requires the name of each status that halves it")
		}
		if slices.Contains(params.HalvedBy[:i], name) {
			return durationParams{}, fmt.Errorf("duration lists %s twice in halved_by", name)
		}
	}
	if params.SkipFirst && len(params.HalvedBy) > 0 {
		// In its grace state the count is held at its full number, and inspect
		// reads it as such: halving there would make a saved part unreadable.
		return durationParams{}, fmt.Errorf("duration cannot halve its count while it has a first turn it does not count")
	}
	return params, nil
}

func bindDurationPart(in *BindPartInput) (boundPart, error) {
	params, err := parseDuration(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	recipe := machine.Recipe{
		Ref: in.Ref, Initial: partStateActive, Bag: machine.Bag{keyRemaining: params.TurnEnds},
		States: map[string]machine.State{
			partStateActive: {Transitions: []machine.Transition{
				{On: BeatTurnEnd, About: Holder, When: &machine.Guard{Bag: &machine.BagLeaf{Key: keyRemaining, Op: machine.OpEq, Value: machine.IntScalar(1)}}, To: partStateEnded, Reason: reasonDuration},
				{On: BeatTurnEnd, About: Holder, Do: []machine.Act{{Add: &machine.AddAct{Key: keyRemaining, Delta: -1}}}},
			}},
			partStateEnded: {Terminal: true},
		},
	}
	// Being given one of the names halves what is left (an odd number rounds
	// down); with one left it ends the status, as end_when_given does for the
	// same name. It hears what end_when_given hears: the holder's own givings,
	// after the part is held.
	active := recipe.States[partStateActive]
	for _, name := range params.HalvedBy {
		// A giving is heard once: by the recipient's record, not the coordinator's.
		given := machine.Guard{All: []machine.Guard{
			{Fact: &machine.FactLeaf{Name: factGivenCondition, Op: machine.OpEq, Value: machine.StringScalar(name)}},
			{Fact: &machine.FactLeaf{Name: factGivenCoordinatorRecord, Op: machine.OpEq, Value: machine.BoolScalar(false)}}}}
		active.Transitions = append(active.Transitions,
			machine.Transition{On: BeatConditionGiven, About: Holder, To: partStateEnded, Reason: "given_" + name,
				When: &machine.Guard{All: []machine.Guard{given,
					{Bag: &machine.BagLeaf{Key: keyRemaining, Op: machine.OpEq, Value: machine.IntScalar(1)}}}}},
			machine.Transition{On: BeatConditionGiven, About: Holder,
				When: &machine.Guard{All: []machine.Guard{given,
					{Bag: &machine.BagLeaf{Key: keyRemaining, Op: machine.OpGte, Value: machine.IntScalar(2)}}}},
				Do: []machine.Act{{Scale: &machine.ScaleAct{Key: keyRemaining, Times: 1, Over: 2, Round: machine.RoundDown}}}})
	}
	recipe.States[partStateActive] = active
	if params.SkipFirst {
		recipe.Initial = partStateFresh
		recipe.States[partStateFresh] = machine.State{Transitions: []machine.Transition{
			{On: BeatTurnEnd, About: Holder, To: partStateActive},
		}}
	}
	return boundPart{recipe: recipe}, nil
}

func inspectDurationPart(in *InspectPartInput) (*PartInfo, error) {
	params, err := parseDuration(in.Declaration)
	if err != nil {
		return nil, err
	}
	remaining, ok := in.Snapshot.Bag[keyRemaining].(int)
	if !ok || len(in.Snapshot.Bag) != 1 || remaining < 1 || remaining > params.TurnEnds {
		return nil, fmt.Errorf("duration requires its complete valid remaining counter")
	}
	switch in.Snapshot.State {
	case partStateFresh:
		if !params.SkipFirst || remaining != params.TurnEnds {
			return nil, fmt.Errorf("duration fresh state disagrees with its grace binding")
		}
		return &PartInfo{Duration: &DurationInfo{Remaining: remaining, SkipNext: true}}, nil
	case partStateActive:
		return &PartInfo{Duration: &DurationInfo{Remaining: remaining}}, nil
	case partStateEnded:
		return &PartInfo{Duration: &DurationInfo{}}, nil
	default:
		return nil, fmt.Errorf("unknown duration state %q", in.Snapshot.State)
	}
}
