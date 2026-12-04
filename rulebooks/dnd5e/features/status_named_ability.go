// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusUntil is how long a given status lasts: the author's `until`.
type StatusUntil struct {
	// Rounds is a whole number from [status.UntilRoundsMin] to
	// [status.UntilRoundsMax].
	Rounds int `json:"rounds"`
}

// StatusParameters are the values a given status takes: what an author writes
// in place beside `status` and the action the giving costs. The status is
// carried whole, so a sheet that keeps the thing keeps the status inside it.
// Each of Until and Action is left out when empty.
type StatusParameters struct {
	// ID is the status's id.
	ID string `json:"id"`
	// Until is how long the giving lasts; nil is until the status ends itself.
	Until *StatusUntil `json:"until,omitempty"`
	// Defined is the status's whole block in the words of the status table.
	Defined json.RawMessage `json:"defined"`
	// Action is "bonus" or "main"; empty is no action.
	Action string `json:"action,omitempty"`
}

// statusAbility is the entry for a status a thing gives. Like a heal it is not
// a word of `use`: an author writes it with `give`, and [GiveStatus] turns the
// written words into this entry's parameters. It describes the effect; the
// giving of the status is another's.
var statusAbility = namedAbility{
	word:     "status",
	ref:      func() core.Ref { return *refs.Actions.Status() },
	label:    "Status",
	giveOnly: true,
	// A status given is paid from a count: with no action and no count it would
	// be free without end.
	counted: true,
	check: func(raw json.RawMessage) error {
		_, _, err := decodeStatusParameters(raw)
		return err
	},
	describe: describeStatus,
}

// GiveStatusInput is a status as an author wrote it beside `give`.
type GiveStatusInput struct {
	// ID is the value of `status`, the status's id.
	ID string
	// Defined is the value of `defined`: the status's block.
	Defined json.RawMessage
	// Rounds is the value of `until.rounds`; 0 when the author wrote no `until`.
	Rounds int
	// Action is "bonus", "main" or empty.
	Action string
}

// GiveStatusOutput is the grant's ability and its values.
type GiveStatusOutput struct {
	// Ability is the ref a `give: { status: ... }` grant carries.
	Ability core.Ref
	// Parameters are the status's values.
	Parameters json.RawMessage
}

// GiveStatus turns the words an author wrote beside `status` into the values
// of the status ability. The block is compiled by the status compiler, the same
// one a line's status goes through; its own sentence is passed on. A refusal
// starts with the word it is about, "`give.defined` ..." or "`give.until` ...",
// so a caller puts the entry in front.
func GiveStatus(in *GiveStatusInput) (*GiveStatusOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("giving a status requires input")
	}
	params := StatusParameters{ID: in.ID, Defined: bytes.TrimSpace(in.Defined), Action: in.Action}
	if in.Rounds != 0 {
		params.Until = &StatusUntil{Rounds: in.Rounds}
	}
	if _, err := compileGiven(params); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("a given status cannot be written: %w", err)
	}
	return &GiveStatusOutput{Ability: *refs.Actions.Status(), Parameters: raw}, nil
}

// compileGiven judges what a given status carries: the rounds, the block and
// then the block with its rounds, each refusal naming the word it is about.
func compileGiven(p StatusParameters) (*status.CompileOutput, error) {
	if p.Until != nil && (p.Until.Rounds < status.UntilRoundsMin || p.Until.Rounds > status.UntilRoundsMax) {
		return nil, fmt.Errorf("`give.until.rounds` is %d; it is a whole number from %d to %d",
			p.Until.Rounds, status.UntilRoundsMin, status.UntilRoundsMax)
	}
	compiled, err := status.Compile(&status.CompileInput{ID: p.ID, Status: p.Defined})
	if err != nil {
		return nil, fmt.Errorf("`give.defined` for %q: %w", p.ID, err)
	}
	if p.Until == nil {
		return compiled, nil
	}
	timed, err := status.Compile(&status.CompileInput{ID: p.ID, Status: p.Defined, Until: &status.Until{Rounds: p.Until.Rounds}})
	if err != nil {
		return nil, fmt.Errorf("`give.until` for %q: %w", p.ID, err)
	}
	return timed, nil
}

func decodeStatusParameters(raw json.RawMessage) (StatusParameters, *status.CompileOutput, error) {
	var params StatusParameters
	if len(raw) == 0 {
		return params, nil, fmt.Errorf("status requires parameters, for example {\"id\": \"bulls-strength\", \"defined\": {...}}")
	}
	if err := jsonv2.Unmarshal(raw, &params, jsonv2.RejectUnknownMembers(true)); err != nil {
		return params, nil, fmt.Errorf("status parameters: %w", err)
	}
	switch params.Action {
	case "", HealActionBonus, HealActionMain:
	default:
		return params, nil, fmt.Errorf("status action %q is one of %s, %s", params.Action, HealActionBonus, HealActionMain)
	}
	compiled, err := compileGiven(params)
	if err != nil {
		return params, nil, fmt.Errorf("status parameters: %w", err)
	}
	return params, compiled, nil
}

// statusWords says what a status changes the way the status table says it: the
// said rows of its changes, or, for a status that holds nothing, of what it
// does when given; and for how long, when it is given for rounds.
func statusWords(p StatusParameters, compiled *status.CompileOutput) (string, error) {
	said, err := status.Say(&status.SayInput{ID: p.ID, Status: p.Defined})
	if err != nil {
		return "", err
	}
	prefix := "changes["
	if compiled.HoldsNothing {
		prefix = "when_given["
	}
	var rows []string
	for _, part := range said.Parts {
		if strings.HasPrefix(part.Path, prefix) {
			rows = append(rows, part.Text)
		}
	}
	text := strings.Join(rows, "; ")
	switch {
	case p.Until == nil:
	case p.Until.Rounds == 1:
		text += ", for 1 round"
	default:
		text += fmt.Sprintf(", for %d rounds", p.Until.Rounds)
	}
	return text, nil
}

func describeStatus(in *describeInput) (*actions.Definition, error) {
	params, compiled, err := decodeStatusParameters(in.parameters)
	if err != nil {
		return nil, err
	}
	words, err := statusWords(params, compiled)
	if err != nil {
		return nil, err
	}
	var rounds int
	if params.Until != nil {
		rounds = params.Until.Rounds
	}
	return &actions.Definition{
		Ref:         *refs.Actions.Status(),
		Name:        compiled.Name,
		Description: words,
		Cost:        giveSpend(params.Action, in),
		Effect: &actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{
			ID: params.ID, Defined: bytes.Clone(params.Defined), Rounds: rounds, Again: givingAgain(compiled.Again),
		}},
	}, nil
}

// giveSpend is what one use of a given effect costs: the giver's pools and, for
// "bonus" or "main", a slot of the turn.
func giveSpend(action string, in *describeInput) *dnd5eCombat.SpendProfile {
	spend := &dnd5eCombat.SpendProfile{Pools: in.pools}
	switch action {
	case HealActionBonus:
		spend.Slots = map[combat.ActionType]int{combat.ActionBonus: 1}
	case HealActionMain:
		spend.Slots = map[combat.ActionType]int{combat.ActionStandard: 1}
	}
	return spend
}

// givingAgain is what a thing's effect says a second giving does, from what the
// compiled status says; a status that holds nothing has no answer and says
// ignored, which the effect leaves out.
func givingAgain(answer status.Again) actions.StatusAgain {
	if answer == status.AgainStartsOver {
		return actions.StatusAgainStartsOver
	}
	return actions.StatusAgainIgnored
}
