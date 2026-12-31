// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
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
// named by its id in the game, never carried: the game's statuses hold it.
// Each of Until and Action is left out when empty.
type StatusParameters struct {
	// ID is the status's id in the game.
	ID string `json:"id"`
	// Until is how long the giving lasts; nil is until the status ends itself.
	Until *StatusUntil `json:"until,omitempty"`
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
	unlisted: true,
	// A status given is paid from a count: with no action and no count it would
	// be free without end.
	counted: true,
	check: func(raw json.RawMessage) error {
		_, err := decodeStatusParameters(raw)
		return err
	},
	describe: describeStatus,
}

// GiveStatusInput is a status as an author wrote it beside `give`.
type GiveStatusInput struct {
	// ID is the value of `status`, the status's id in the game.
	ID string
	// Statuses is the game the thing is given in, whose statuses must have
	// ID. Required.
	Statuses *status.Game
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
// of the status ability. The status is the game's, named by id: the game
// must have it, and a thing's giving must be able to give it, so a status
// with a hole a thing's giving cannot fill (anything beyond who gives it,
// what it came from and its link: raging's "damage_bonus", inspired's
// "die") is refused, in the game's own sentence naming the hole. A rulebook
// status counts its own rounds, and a status that holds nothing has no time
// to last, so `until` beside either is refused. A refusal
// starts with the word it is about, "`give.status` ..." or "`give.until`
// ...", so a caller puts the entry in front. A thing gives to whoever uses
// it, so a status that reads a class level or what its holder wears on a
// sheet question is refused ([status.AnyoneCanHold]): its first holder
// without one would refuse every read of that question.
func GiveStatus(in *GiveStatusInput) (*GiveStatusOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("giving a status requires input")
	}
	if in.Statuses == nil {
		return nil, fmt.Errorf("`give.status` is %q and no game was given to find it in", in.ID)
	}
	params := StatusParameters{ID: in.ID, Action: in.Action}
	if in.Rounds != 0 {
		params.Until = &StatusUntil{Rounds: in.Rounds}
	}
	if err := checkGiven(params); err != nil {
		return nil, err
	}
	if !in.Statuses.Has(in.ID) {
		return nil, fmt.Errorf("`give.status` is %q, which is not a status of the game: it names the rulebook's or one of the site's `statuses:`", in.ID)
	}
	if params.Until != nil && status.RulebookGame().Has(in.ID) {
		return nil, fmt.Errorf("`give.until` is written beside %q, a rulebook status, which counts its own rounds: remove `until`", in.ID)
	}
	given, err := in.Statuses.Give(&status.GiveInput{ID: in.ID, With: map[string]any{
		status.GiverHole: "thing", status.LinkHole: "thing",
	}})
	if errors.Is(err, status.ErrBroken) {
		return nil, fmt.Errorf("`give.status` is %q, whose entry on the world's list does not compile: %w", in.ID, err)
	}
	if err != nil {
		return nil, fmt.Errorf("`give.status` is %q, which a thing cannot give: a thing's giving fills only who gives it and its link (%v)", in.ID, err)
	}
	if err := status.AnyoneCanHold(given.Status); err != nil {
		return nil, fmt.Errorf("`give.status` is %q, which not every creature can hold, and a thing gives it to whoever uses it: %w", in.ID, err)
	}
	if params.Until != nil && given.Status.Fleeting {
		return nil, fmt.Errorf("`give.until` is written beside %q, which holds nothing, so it has no time to last: remove `until`", in.ID)
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("a given status cannot be written: %w", err)
	}
	return &GiveStatusOutput{Ability: *refs.Actions.Status(), Parameters: raw}, nil
}

// checkGiven judges what a given status carries without a game: an id the
// rules can name and rounds within bounds, each refusal naming its word.
func checkGiven(p StatusParameters) error {
	if err := status.CheckID(p.ID); err != nil {
		return fmt.Errorf("`give.status` is %q: %w", p.ID, err)
	}
	if p.Until != nil && (p.Until.Rounds < status.UntilRoundsMin || p.Until.Rounds > status.UntilRoundsMax) {
		return fmt.Errorf("`give.until.rounds` is %d; it is a whole number from %d to %d",
			p.Until.Rounds, status.UntilRoundsMin, status.UntilRoundsMax)
	}
	return nil
}

func decodeStatusParameters(raw json.RawMessage) (StatusParameters, error) {
	var params StatusParameters
	if len(raw) == 0 {
		return params, fmt.Errorf("status requires parameters, for example {\"id\": \"bulls-strength\"}")
	}
	if err := jsonv2.Unmarshal(raw, &params, jsonv2.RejectUnknownMembers(true)); err != nil {
		return params, fmt.Errorf("status parameters: %w", err)
	}
	switch params.Action {
	case "", HealActionBonus, HealActionMain:
	default:
		return params, fmt.Errorf("status action %q is one of %s, %s", params.Action, HealActionBonus, HealActionMain)
	}
	if err := checkGiven(params); err != nil {
		return params, fmt.Errorf("status parameters: %w", err)
	}
	return params, nil
}

// statusWords says what a status changes the way the status table says it:
// the said rows of its changes, or, for a status that changes nothing (it
// holds nothing), of what it does when given; a rulebook status, which has no
// author's rows, by its detail; and for how long, when it is given for
// rounds.
func statusWords(said *status.SayOutput, p StatusParameters) string {
	rows := saidRows(said, "changes[")
	if len(rows) == 0 {
		rows = saidRows(said, "when_given[")
	}
	text := strings.Join(rows, "; ")
	if len(said.Parts) == 0 {
		text = said.Sentence
	}
	switch {
	case p.Until == nil:
	case p.Until.Rounds == 1:
		text += ", for 1 round"
	default:
		text += fmt.Sprintf(", for %d rounds", p.Until.Rounds)
	}
	return text
}

// saidRows is the text of each said part under prefix, in order.
func saidRows(said *status.SayOutput, prefix string) []string {
	var rows []string
	for _, part := range said.Parts {
		if strings.HasPrefix(part.Path, prefix) {
			rows = append(rows, part.Text)
		}
	}
	return rows
}

func describeStatus(in *describeInput) (*actions.Definition, error) {
	params, err := decodeStatusParameters(in.parameters)
	if err != nil {
		return nil, err
	}
	if in.statuses == nil {
		return nil, fmt.Errorf("status %q: describing a status a thing gives needs the game it is given in", params.ID)
	}
	said, err := in.statuses.SayGiven(params.ID)
	if err != nil {
		return nil, fmt.Errorf("status parameters: %w", err)
	}
	var rounds int
	if params.Until != nil {
		rounds = params.Until.Rounds
	}
	return &actions.Definition{
		Ref:         *refs.Actions.Status(),
		Name:        said.Name,
		Description: statusWords(said, params),
		Cost:        giveSpend(params.Action, in),
		Effect: &actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{
			ID: params.ID, Rounds: rounds,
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
