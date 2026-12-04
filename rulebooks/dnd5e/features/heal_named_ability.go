// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"regexp"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// The bounds of an authored heal, both ends included. A refusal names them.
const (
	// HealFixedMin is the least a fixed heal gives.
	HealFixedMin = 1
	// HealFixedMax is the most a fixed heal gives.
	HealFixedMax = 1000
	// HealDiceMin is the fewest dice a heal rolls.
	HealDiceMin = 1
	// HealDiceMax is the most dice a heal rolls.
	HealDiceMax = 100
	// HealSidesMin is the fewest sides a die of a heal has.
	HealSidesMin = 2
	// HealSidesMax is the most sides a die of a heal has.
	HealSidesMax = 100
	// HealBonusMin is the least a heal's bonus is.
	HealBonusMin = -1000
	// HealBonusMax is the most a heal's bonus is.
	HealBonusMax = 1000
)

// The actions a heal can take. Left out, a heal takes no action.
const (
	// HealActionBonus is a bonus action.
	HealActionBonus = "bonus"
	// HealActionMain is the action of a turn.
	HealActionMain = "main"
)

// HealParameters are the values a heal takes: the effect an author writes in
// place and the action it costs. Each is left out when empty.
//
// With Dice, the heal is those dice plus Bonus. With no Dice it is a fixed
// heal: exactly Bonus (at least 1), and no die is rolled.
type HealParameters struct {
	// Dice is one unsigned homogeneous pool, "2d4"; empty for a fixed heal.
	Dice string `json:"dice,omitempty"`
	// Bonus is added to the dice, or is the whole heal when Dice is empty.
	Bonus int `json:"bonus,omitempty"`
	// Action is "bonus" or "main"; empty is no action.
	Action string `json:"action,omitempty"`
}

var (
	healDice    = regexp.MustCompile(`^([0-9]+)d([0-9]+)$`)
	healWritten = regexp.MustCompile(`^([0-9]+)d([0-9]+)([+-][0-9]+)?$`)
)

// healForms is the sentence's tail that shows both forms an author may write.
const healForms = "it is a whole number from 1 to 1000 (always that much), or dice with an optional bonus such as 2d4 or 1d10+1"

// healAbility is the entry for a heal a thing gives. It is not a word of `use`:
// an author writes it with `give`, and [GiveHeal] turns the written amount into
// this entry's parameters.
var healAbility = namedAbility{
	word:     "heal",
	ref:      func() core.Ref { return *refs.Actions.Heal() },
	label:    "Heal",
	giveOnly: true,
	// A heal is paid from a count: with no action and no count it would be free
	// without end.
	counted: true,
	check: func(raw json.RawMessage) error {
		_, err := decodeHealParameters(raw)
		return err
	},
	describe: describeHeal,
}

// GiveHealInput is a heal as an author wrote it.
type GiveHealInput struct {
	// Amount is the value of `heal`: a JSON whole number (a fixed heal) or JSON
	// text of dice with an optional bonus ("2d4+2").
	Amount json.RawMessage
	// Action is "bonus", "main" or empty.
	Action string
}

// GiveHealOutput is the grant's ability and its values.
type GiveHealOutput struct {
	// Ability is the ref a `give: { heal: ... }` grant carries.
	Ability core.Ref
	// Parameters are the heal's values, left out when empty.
	Parameters json.RawMessage
}

// GiveHeal turns the amount an author wrote after `heal` into the values of the
// heal ability. It refuses an amount that is neither a whole number from 1 to
// 1000 nor dice (1 to 100 of them, 2 to 100 sides) with an optional bonus from
// -1000 to 1000, with a sentence that continues "`give.heal` ...": it starts
// with what was written.
func GiveHeal(in *GiveHealInput) (*GiveHealOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("giving a heal requires input")
	}
	params := HealParameters{Action: in.Action}
	written := string(bytes.TrimSpace(in.Amount))
	if len(written) > 0 && written[0] == '"' {
		var text string
		if err := json.Unmarshal(in.Amount, &text); err != nil {
			return nil, fmt.Errorf("is %s; %s", written, healForms)
		}
		parts := healWritten.FindStringSubmatch(text)
		if parts == nil {
			return nil, fmt.Errorf("is %q; %s", text, healForms)
		}
		count, sides := atoiBig(parts[1]), atoiBig(parts[2])
		bonus := 0
		if parts[3] != "" {
			bonus = atoiBig(parts[3])
		}
		switch {
		case count < HealDiceMin || count > HealDiceMax:
			return nil, fmt.Errorf("is %q; dice are from %d to %d dice", text, HealDiceMin, HealDiceMax)
		case sides < HealSidesMin || sides > HealSidesMax:
			return nil, fmt.Errorf("is %q; a die has from %d to %d sides", text, HealSidesMin, HealSidesMax)
		case bonus < HealBonusMin || bonus > HealBonusMax:
			return nil, fmt.Errorf("is %q; a bonus is from %d to %d", text, HealBonusMin, HealBonusMax)
		}
		params.Dice, params.Bonus = fmt.Sprintf("%dd%d", count, sides), bonus
	} else {
		fixed, err := strconv.Atoi(written)
		if err != nil {
			return nil, fmt.Errorf("is %s; %s", written, healForms)
		}
		if fixed < HealFixedMin || fixed > HealFixedMax {
			return nil, fmt.Errorf("is %d; a whole number is from %d to %d", fixed, HealFixedMin, HealFixedMax)
		}
		params.Bonus = fixed
	}
	if _, err := decodeHealParameters(mustMarshal(params)); err != nil {
		return nil, err
	}
	return &GiveHealOutput{Ability: *refs.Actions.Heal(), Parameters: mustMarshal(params)}, nil
}

// atoiBig reads digits (with an optional sign), and a number too large for an
// int is the largest int, which every bound refuses.
func atoiBig(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		if len(digits) > 0 && digits[0] == '-' {
			return -int(^uint(0)>>1) - 1
		}
		return int(^uint(0) >> 1)
	}
	return n
}

func mustMarshal(params HealParameters) json.RawMessage {
	raw, err := json.Marshal(params)
	if err != nil {
		panic("features: heal parameters cannot be written: " + err.Error())
	}
	return raw
}

func decodeHealParameters(raw json.RawMessage) (HealParameters, error) {
	var params HealParameters
	if len(raw) == 0 {
		return params, fmt.Errorf("heal requires parameters, for example {\"bonus\": 5}")
	}
	if err := jsonv2.Unmarshal(raw, &params, jsonv2.RejectUnknownMembers(true)); err != nil {
		return params, fmt.Errorf("heal parameters: %w", err)
	}
	switch params.Action {
	case "", HealActionBonus, HealActionMain:
	default:
		return params, fmt.Errorf("heal action %q is one of %s, %s", params.Action, HealActionBonus, HealActionMain)
	}
	if params.Bonus < HealBonusMin || params.Bonus > HealBonusMax {
		return params, fmt.Errorf("heal bonus %d must be from %d to %d", params.Bonus, HealBonusMin, HealBonusMax)
	}
	if params.Dice == "" {
		if params.Bonus < HealFixedMin || params.Bonus > HealFixedMax {
			return params, fmt.Errorf("a heal with no dice gives its bonus, which is from %d to %d; it is %d", HealFixedMin, HealFixedMax, params.Bonus)
		}
		return params, nil
	}
	parts := healDice.FindStringSubmatch(params.Dice)
	if parts == nil {
		return params, fmt.Errorf("heal dice %q must be dice such as 2d4", params.Dice)
	}
	if count := atoiBig(parts[1]); count < HealDiceMin || count > HealDiceMax {
		return params, fmt.Errorf("heal dice %q are from %d to %d dice", params.Dice, HealDiceMin, HealDiceMax)
	}
	if sides := atoiBig(parts[2]); sides < HealSidesMin || sides > HealSidesMax {
		return params, fmt.Errorf("heal dice %q: a die has from %d to %d sides", params.Dice, HealSidesMin, HealSidesMax)
	}
	return params, nil
}

// healWords says an amount the way an author reads it: "2d4+2", "1d8-1", "5".
func healWords(p HealParameters) string {
	switch {
	case p.Dice == "":
		return strconv.Itoa(p.Bonus)
	case p.Bonus > 0:
		return fmt.Sprintf("%s+%d", p.Dice, p.Bonus)
	case p.Bonus < 0:
		return fmt.Sprintf("%s%d", p.Dice, p.Bonus)
	}
	return p.Dice
}

func describeHeal(in *describeInput) (*actions.Definition, error) {
	params, err := decodeHealParameters(in.parameters)
	if err != nil {
		return nil, err
	}
	spend := &dnd5eCombat.SpendProfile{Pools: in.pools}
	switch params.Action {
	case HealActionBonus:
		spend.Slots = map[combat.ActionType]int{combat.ActionBonus: 1}
	case HealActionMain:
		spend.Slots = map[combat.ActionType]int{combat.ActionStandard: 1}
	}
	declaration := &healing.Declaration{Dice: params.Dice}
	if params.Bonus != 0 {
		declaration.Modifiers = []healing.Modifier{{Source: contributions.CloneSource(in.giver), Amount: params.Bonus}}
	}
	return &actions.Definition{
		Ref:         *refs.Actions.Heal(),
		Name:        "Heal",
		Description: fmt.Sprintf("Regain %s hit points", healWords(params)),
		Cost:        spend,
		Effect:      &actions.EffectProfile{To: actions.EffectSelf, Healing: declaration},
	}, nil
}
